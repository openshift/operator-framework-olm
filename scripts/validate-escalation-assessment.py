#!/usr/bin/env python3
"""Validate one static ClusterRole assessment and print its PR checklist."""

import argparse
from collections import Counter, defaultdict
from dataclasses import dataclass, field
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys


SCR = Path("static-cluster-roles")
REPORT_NAME = "escalation-assessment.md"
ANNOTATION = "security.openshift.io/namespace-escalation"
LABEL_DOMAIN = "rbac.authorization.k8s.io/"
AGGREGATE_PREFIX = LABEL_DOMAIN + "aggregate-to-"
SUBSECTIONS = {
    "Escalating": ["Escalation path", "Opt-in ClusterRole", "Sources"],
    "Safe": ["Fields", "Sources"],
}
FIXED_HEADINGS = ["Repositories", "Summary", "Conflicts"]
OUT_OF_SCOPE = "Out of scope (cluster scoped):"
CRITERIA = (
    "Changes only in the package directory (shared CRDs identical across packages); no ClusterRole files added or deleted",
    "Every ClusterRole annotated `Escalating` or `Safe`; admin roles and all roles of cluster scoped CRDs `Escalating`; all versions of a CRD agree per role",
    'At most one `aggregate-to-<role>: "true"` label matching the role; Escalating unlabelled, Safe labelled',
    "`escalation-assessment.md` exists in the package directory and is the only markdown file added",
    "Report follows the Report Template (headings, Summary links, edit/view section per Summary CRD, commands/YAML fenced)",
)


class ValidatorError(Exception):
    """The requested assessment could not be run."""


class Parser(argparse.ArgumentParser):
    def error(self, message):
        prefix = "unrecognized arguments: "
        if message.startswith(prefix) and message[len(prefix):].startswith("-"):
            message = "unknown option: " + message[len(prefix):].split()[0]
        super().error(message)


def run(*args):
    result = subprocess.run(args, capture_output=True, check=True)
    return os.fsdecode(result.stdout)


def git(root, *args):
    return run("git", "-C", root, *args)


def verify_pr(root, pr, repo):
    try:
        head = run("gh", "pr", "view", pr, "-R", repo, "--json", "headRefOid", "--jq", ".headRefOid").strip()
    except subprocess.CalledProcessError as exc:
        raise ValidatorError(f"cannot read PR {pr} from {repo} with gh") from exc
    if not head:
        raise ValidatorError(f"cannot read PR {pr} from {repo} with gh")
    local = git(root, "rev-parse", "HEAD").strip()
    if local != head:
        raise ValidatorError(f"local HEAD {local} is not the head of PR {pr} ({head}); check out the PR head")
    dirty = git(root, "status", "--porcelain", "--untracked-files=all")
    if dirty:
        examples = ", ".join(dirty.splitlines()[:3])
        raise ValidatorError(f"uncommitted changes in the checkout (e.g. {examples}); commit and push them, then rerun")


def changes_since(root, merge_base):
    # NUL separators keep tabs, newlines, and non-ASCII names unambiguous.
    fields = git(root, "diff", "--no-renames", "--name-status", "-z", merge_base, "--").split("\0")[:-1]
    changes = {Path(path): status for status, path in zip(fields[::2], fields[1::2])}
    for path in git(root, "ls-files", "-z", "--others", "--exclude-standard").split("\0"):
        if path:
            changes.setdefault(Path(path), "A")
    return dict(sorted(changes.items(), key=lambda item: item[0].as_posix()))


def list_notes(items, limit=5):
    listed = ", ".join(f"`{item}`" for item in items[:limit])
    return listed + (f", and {len(items) - limit} more" if len(items) > limit else "")


def result(success_note, *errors):
    errors = [error for error in errors if error]
    return (False, "; ".join(errors)) if errors else (True, success_note)


def problem(label, items, limit=5):
    return f"{label}: {list_notes(items, limit)}" if items else ""


def is_role(path):
    return path.suffix in {".yaml", ".yml"}


def check_changes(root, pkg, changes):
    pkg_rel = SCR / pkg
    outside, added_deleted = [], []
    shared, mismatched = set(), set()
    for path, status in changes.items():
        if pkg_rel in path.parents:
            if is_role(path) and status in {"A", "D"}:
                added_deleted.append(f"{status} {path.relative_to(pkg_rel)}")
            elif is_role(path) and status == "M":
                crd = path.parent.name
                for package in (root / SCR).iterdir():
                    copy = package / crd / path.name
                    if package.name == pkg or not copy.is_file():
                        continue
                    if (root / path).read_bytes() == copy.read_bytes():
                        shared.add(f"{package.name}/{crd}")
                    else:
                        mismatched.add(f"{copy.relative_to(root)} (differs from {pkg})")
        elif len(path.parts) >= 4 and path.parts[0] == SCR.name and (root / pkg_rel / path.parts[2]).is_dir():
            _, other, crd, *filename = path.parts
            counterpart = root / pkg_rel / crd / Path(*filename)
            if status in {"A", "D"}:
                mismatched.add(f"{path} ({'added' if status == 'A' else 'deleted'})")
            elif not counterpart.is_file():
                mismatched.add(f"{path} (no counterpart in {pkg})")
            elif counterpart.read_bytes() != (root / path).read_bytes():
                mismatched.add(f"{path} (differs from {pkg})")
            else:
                shared.add(f"{other}/{crd}")
        else:
            outside.append(path)

    note = f"{len(changes)} changed file(s)"
    if shared:
        note += f"; shared CRDs identical in: {list_notes(sorted(shared))} (call out in PR description)"
    else:
        note += f", all in `{pkg_rel}/`"
    return result(note, problem("Outside package", outside),
                  problem("Shared CRD files not identical to this package", sorted(mismatched)),
                  problem("ClusterRole files added (A) or deleted (D)", added_deleted))


@dataclass
class Role:
    path: Path
    decision: object = None
    labels: dict = field(default_factory=dict)
    error: str = ""

    @property
    def crd(self):
        return self.path.parent.name

    @property
    def tier(self):
        return self.path.stem.rsplit("-", 1)[-1]

    @property
    def version(self):
        stem = self.path.stem
        prefix = self.crd + "-"
        return (stem[len(prefix):] if stem.startswith(prefix) else stem).rsplit("-", 1)[0]


def mapping(value):
    if value is None:
        return {}
    if not isinstance(value, dict):
        raise ValueError("expected a YAML mapping")
    return value


def read_roles(paths, yaml):
    roles = []
    for path in paths:
        role = Role(path)
        roles.append(role)
        try:
            # A role file describes one object. Reject multi-document streams
            # rather than taking annotation and label data from different objects.
            document = yaml.safe_load(path.read_bytes())
            metadata = mapping(mapping(document).get("metadata"))
            role.decision = mapping(metadata.get("annotations")).get(ANNOTATION)
            role.labels = {key[len(LABEL_DOMAIN):]: val for key, val in mapping(metadata.get("labels")).items()
                           if isinstance(key, str) and key.startswith(AGGREGATE_PREFIX)}
        except (yaml.YAMLError, ValueError):
            role.error = f"{path.stem}: unparseable YAML"
    return roles


def check_annotations(roles, out_of_scope):
    if not roles:
        return False, "No ClusterRole files in the package directory"
    bad, admin, cluster = [], [], []
    counts, versions = Counter(), defaultdict(list)
    for role in roles:
        if role.error:
            bad.append(role.error)
            continue
        decision = role.decision
        if decision not in ("Escalating", "Safe"):
            bad.append(f"{role.path.stem}={decision if decision is not None else '<missing>'}")
            continue
        counts[decision] += 1
        versions[role.crd, role.tier].append((role.version, decision))
        if decision == "Safe":
            if role.tier == "admin":
                admin.append(f"{role.path.stem}=Safe")
            elif role.crd in out_of_scope:
                cluster.append(f"{role.path.stem}=Safe")
    disagreements = []
    for (crd, tier), pairs in sorted(versions.items()):
        if len({decision for _, decision in pairs}) > 1:
            details = ", ".join(f"{version}={decision}" for version, decision in sorted(pairs))
            disagreements.append(f"{crd} {tier} ({details})")
    return result(f"{len(roles)} ClusterRole(s): {counts['Escalating']} Escalating, {counts['Safe']} Safe",
                  problem("Missing/invalid annotation", bad), problem("admin role not Escalating", admin),
                  problem("cluster scoped CRD role not Escalating", cluster),
                  problem("versions disagree, use Escalating for all versions", disagreements))


def check_labels(roles):
    bad, labelled = [], 0
    for role in roles:
        if role.error:
            bad.append(role.error)
            continue
        count = len(role.labels)
        labelled += bool(count)
        key, value = next(iter(role.labels.items()), (None, None))
        label = f"aggregate-to-{role.tier}"
        issue = ""
        if count > 1:
            issue = f"{count} aggregate-to labels"
        elif count and key != label:
            issue = f"{key} does not match role {role.tier}"
        elif count and value != "true":
            issue = f'{key} must be the string "true" (found {value!r})'
        elif count and role.decision == "Escalating":
            issue = f"Escalating but labelled {key}"
        elif not count and role.decision == "Safe":
            issue = f"Safe but missing {label}"
        if issue:
            bad.append(f"{role.path.stem}: {issue}")
    return result(f"{labelled} labelled, {len(roles) - labelled} unlabelled; all consistent", list_notes(bad))


@dataclass
class Section:
    title: str
    subsections: list = field(default_factory=list)
    decision: str = ""


@dataclass
class Report:
    titles: list = field(default_factory=list)
    sections: list = field(default_factory=list)
    anchors: set = field(default_factory=set)
    links: list = field(default_factory=list)
    setext: list = field(default_factory=list)
    commands: list = field(default_factory=list)
    summary: list = field(default_factory=list)
    out_of_scope: str = None

    @property
    def cluster_crds(self):
        return re.findall(r"`([^`]+)`", self.out_of_scope or "")


def anchor(heading):
    return re.sub(r"[^a-z0-9 _-]", "", heading.lower()).replace(" ", "-")


def read_report(text):
    report = Report()
    section, fence, previous = None, "", ""
    for raw in text.splitlines():
        line = raw.lstrip(" ").rstrip(" \t")
        if fence:
            if len(line) >= len(fence) and not line.strip(fence[0]):
                fence = ""
            continue
        if raw.startswith(("    ", "\t")):
            previous = ""
            continue
        marker = re.match(r"`{3,}|~{3,}", line)
        if marker:
            fence, previous = marker[0], ""
            continue
        heading = re.fullmatch(r"(#{1,6})(?: +(.*)|$)", line)
        if heading:
            level = len(heading[1])
            title = re.sub(r" +#+$", "", heading[2] or "")
            report.anchors.add(anchor(title))
            if level == 1:
                report.titles.append(title)
                section = None
            elif level == 2:
                section = Section(title)
                report.sections.append(section)
            elif level == 3 and section is not None:
                section.subsections.append(title)
            previous = ""
            continue
        if previous and re.fullmatch(r"-+|=+", line):
            report.setext.append(previous)
            previous = ""
            continue
        if section is not None:
            if section.title == "Summary":
                row = re.match(r"^\|\s*`([^`]+)`\s*\|", line)
                if row:
                    report.summary.append((row[1], line))
                elif line.startswith(OUT_OF_SCOPE):
                    report.out_of_scope = line[len(OUT_OF_SCOPE):].strip()
            if not section.decision and line.startswith("**Decision:**"):
                section.decision = line[len("**Decision:**"):].strip()
        if re.match(r"^(?:(?:\$ )?(?:oc|kubectl) |(?:apiVersion|kind):)", line):
            report.commands.append(line)
        report.links.extend(re.findall(r"\]\(#([^)]*)\)", line))
        previous = "" if line.startswith("|") else line
    return report


def check_report_file(report, report_rel, changes):
    extra = [path for path, status in changes.items() if status == "A" and path != report_rel
             and path.suffix in {".md", ".MD", ".markdown"}]
    return result(f"`{report_rel}`", f"Missing `{report_rel}`" if report is None else "",
                  problem("Other markdown added", extra))


def check_report(report, report_rel, pkg, crds):
    if report is None:
        return False, f"Missing `{report_rel}`"
    title = f"{pkg} namespace escalation assessment"
    errors = [
        f"title must be `# {title}`" if report.titles[:1] != [title] else "",
        problem("`#` lines outside code fences", report.titles[1:], 3),
        problem("lines rendered as headings by a following ---/=== line (fence them)", report.setext, 3),
        problem("commands/YAML outside code fences", report.commands, 3),
    ]
    headings = [section.title for section in report.sections]
    for index, want in enumerate(FIXED_HEADINGS):
        found = headings[index] if index < len(headings) else "<none>"
        if found != want:
            errors.append(f"heading {index + 1} must be `## {want}` (found `## {found}`)")

    bad_admin, bad_cells = [], []
    summary_crds = []
    for crd, row in report.summary:
        summary_crds.append(crd)
        cells = [cell.strip() for cell in row.split("|")] + [""] * 3
        if cells[2] != "Escalating":
            bad_admin.append(crd)
        for tier, cell in zip(("edit", "view"), cells[3:5]):
            target = anchor(f"{crd} {tier}")
            if cell not in {f"[{decision}](#{target})" for decision in SUBSECTIONS}:
                bad_cells.append(crd)
                break
    errors.extend([
        problem("Summary admin cell must be `Escalating`", bad_admin),
        problem("Summary edit/view cells must link to the CRD's own section as `Escalating` or `Safe`", bad_cells),
    ])

    cluster_crds = report.cluster_crds
    if report.out_of_scope is None:
        errors.append(f"missing `{OUT_OF_SCOPE} ...` line under the Summary table")
    elif report.out_of_scope != "None" and "`" not in report.out_of_scope:
        errors.append(f"out-of-scope CRD names must each be in backticks, or `None` (found `{report.out_of_scope}`)")
    listed = summary_crds + cluster_crds
    errors.extend([
        problem("CRDs in neither Summary nor out-of-scope", sorted(crds - set(listed))),
        problem("listed CRDs with no directory", [crd for crd in listed if crd not in crds]),
    ])
    expected = [f"{crd} {tier}" for crd in summary_crds for tier in ("edit", "view")]
    actual = headings[len(FIXED_HEADINGS):]
    absent = [f"## {name}" for name in expected if name not in actual]
    extra = [f"## {name}" for name in actual if name not in expected]
    errors.extend([problem("missing sections", absent), problem("unexpected sections", extra)])
    if not absent and not extra and actual != expected:
        errors.append("edit/view sections are not in Summary order")

    bad_decisions, bad_subsections = [], []
    for section in report.sections[len(FIXED_HEADINGS):]:
        if not section.title.endswith((" edit", " view")):
            continue
        want = SUBSECTIONS.get(section.decision)
        if want is None:
            bad_decisions.append(section.title)
        elif section.subsections != want:
            found = ", ".join(section.subsections) or "none"
            bad_subsections.append(f"{section.title} ({section.decision}) needs ### {', '.join(want)} (found {found})")
    broken = list(dict.fromkeys(f"#{link}" for link in report.links if link not in report.anchors))
    errors.extend([
        problem("`**Decision:**` must be Escalating or Safe in", bad_decisions),
        problem("section subsections", bad_subsections, 3),
        problem("broken links", broken),
    ])
    return result(f"{len(summary_crds)} namespaced CRD(s), {len(cluster_crds)} out of scope", *errors)


def validate(args, yaml):
    if not shutil.which("git"):
        raise ValidatorError("git is required")
    if args.pr and not shutil.which("gh"):
        raise ValidatorError("gh is required for --pr")
    try:
        root = Path(args.root or run("git", "rev-parse", "--show-toplevel").rstrip("\n")).resolve()
    except subprocess.CalledProcessError as exc:
        raise ValidatorError("not in a git repository; use --root") from exc
    pkg_rel = SCR / args.package
    package = root / pkg_rel
    if not package.is_dir():
        raise ValidatorError(f"package directory not found: {pkg_rel}")
    try:
        base = git(root, "merge-base", "--", args.base, "HEAD").strip()
    except subprocess.CalledProcessError as exc:
        raise ValidatorError(f"cannot compute merge-base of '{args.base}' and HEAD") from exc
    if args.pr:
        verify_pr(root, args.pr, args.repo)
    changes = changes_since(root, base)
    entries = list(package.iterdir())
    crds = {path.name for path in entries if path.is_dir() and not path.is_symlink()}
    # Check the actual filename, even on a case-insensitive filesystem.
    report_path = next((path for path in entries if path.name == REPORT_NAME and path.is_file()
                        and not path.is_symlink()), None)
    report = read_report(report_path.read_text(encoding="utf-8")) if report_path else None
    roles = read_roles(sorted(path for path in package.rglob("*") if is_role(path) and path.is_file()
                              and not path.is_symlink()), yaml)
    report_rel = pkg_rel / REPORT_NAME
    return (
        check_changes(root, args.package, changes),
        check_annotations(roles, report.cluster_crds if report else []),
        check_labels(roles),
        check_report_file(report, report_rel, changes),
        check_report(report, report_rel, args.package, crds),
    )


def main():
    parser = Parser(allow_abbrev=False, description=__doc__,
                    epilog="Criterion 6 (PR title and description) is not checked by this script.")
    parser.add_argument("package", help="package directory name under static-cluster-roles")
    parser.add_argument("--base", default="upstream/main", help="base Git ref (default: upstream/main)")
    parser.add_argument("--root", help="repository root (default: detected by Git)")
    parser.add_argument("--pr", metavar="NUMBER", help="require a clean checkout of this PR's head (requires gh)")
    parser.add_argument("--repo", default="openshift/operator-framework-olm", help="GitHub owner/name for --pr")
    args = parser.parse_args()
    if not args.package or args.package in (".", "..") or "/" in args.package:
        parser.error("expected a single package directory name")
    if args.pr is not None and not re.fullmatch(r"[0-9]+", args.pr):
        parser.error("--pr requires a PR number")
    try:
        import yaml
    except ImportError:
        print("error: PyYAML is required (install with python3 -m pip install PyYAML)", file=sys.stderr)
        return 2
    try:
        results = validate(args, yaml)
    except (ValidatorError, OSError, UnicodeError, subprocess.CalledProcessError) as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 2

    print("| # | Criterion | Met | Notes |\n|---|-----------|-----|-------|")
    for index, (criterion, (ok, note)) in enumerate(zip(CRITERIA, results), 1):
        note = note.replace("\n", r"\n").replace("\r", r"\r").replace("|", r"\|")
        print(f"| {index} | {criterion} | {'✅' if ok else '❌'} | {note} |")
    return int(not all(ok for ok, _ in results))


if __name__ == "__main__":
    sys.exit(main())
