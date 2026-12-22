#!/usr/bin/env bash
# Tests for scripts/validate-escalation-assessment.py.
# Each test builds a throwaway git repo with a static-cluster-roles tree, makes
# "PR" changes on a branch, runs the validator, and asserts on the table rows.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VALIDATOR="${HERE}/validate-escalation-assessment.py"
PYTHON="$(command -v python3)" || { echo 'python3 is required' >&2; exit 2; }
PASS=0
FAIL=0
SCRATCH="$(mktemp -d)"
trap 'rm -rf "$SCRATCH"' EXIT
# All fixture repos and files live under $SCRATCH and are removed on exit.
tmpdir() { mktemp -d "${SCRATCH}/t.XXXXXX"; }
FAILED_TESTS=()

# ---------- fixture helpers ----------

# role_yaml <name> <annotation|""> [label-role]
role_yaml() {
  local name="$1" ann="$2" label="${3:-}"
  echo "apiVersion: rbac.authorization.k8s.io/v1"
  echo "kind: ClusterRole"
  echo "metadata:"
  if [[ -n "$ann" ]]; then
    echo "  annotations:"
    echo "    security.openshift.io/namespace-escalation: \"${ann}\""
  fi
  if [[ -n "$label" ]]; then
    echo "  labels:"
    echo "    rbac.authorization.k8s.io/aggregate-to-${label}: \"true\""
  fi
  echo "  name: ${name}"
  echo "rules:"
  echo "- verbs: [\"get\"]"
  echo "  apiGroups: [\"example.com\"]"
  echo "  resources: [\"things\"]"
}

# add_crd <repo> <package> <crd> <admin-ann> <edit-ann> <view-ann>
# Writes v1 admin/edit/view roles. Safe roles get the matching aggregate label.
add_crd() {
  local repo="$1" pkg="$2" crd="$3"
  local dir="${repo}/static-cluster-roles/${pkg}/${crd}"
  mkdir -p "$dir"
  local role ann label
  for role in admin edit view; do
    case "$role" in admin) ann="$4" ;; edit) ann="$5" ;; view) ann="$6" ;; esac
    label=""
    [[ "$ann" == "Safe" ]] && label="$role"
    role_yaml "${crd}-v1-${role}" "$ann" "$label" >"${dir}/${crd}-v1-${role}.yaml"
  done
}

# valid_report <package> <crd>... : prints a report following the Report Template.
# escalating_section <heading>: a section following the template for Escalating.
escalating_section() {
  echo
  echo "## $1"
  echo
  echo "**Decision:** Escalating"
  echo
  echo "### Escalation path"
  echo
  echo '```shell'
  echo "# a comment inside a fence is fine"
  echo "oc get pods"
  echo '```'
  echo
  echo "### Opt-in ClusterRole"
  echo
  echo '```yaml'
  echo "kind: ClusterRole"
  echo '```'
  echo
  echo "### Sources"
  echo
  echo "- https://example.com"
}

valid_report() {
  local pkg="$1"; shift
  local crd anchor
  echo "# ${pkg} namespace escalation assessment"
  echo
  echo "## Repositories"
  echo
  echo "- Operator:"
  echo "  - op: https://github.com/example/op"
  echo "- Operand:"
  echo "  - operand: https://github.com/example/operand"
  echo
  echo "## Summary"
  echo
  echo "| CRD | admin | edit | view |"
  echo "|-----|-------|------|------|"
  for crd in "$@"; do
    anchor="$(echo "$crd" | tr -d '.')"
    echo "| \`${crd}\` | Escalating | [Escalating](#${anchor}-edit) | [Escalating](#${anchor}-view) |"
  done
  echo
  echo "Out of scope (cluster scoped): None"
  echo
  echo "## Conflicts"
  echo
  echo "None."
  for crd in "$@"; do
    escalating_section "${crd} edit"
    escalating_section "${crd} view"
  done
}



# new_repo: creates repo with package pkg-a (one CRD, all Escalating) on main,
# then checks out branch "pr". Echoes repo path.
new_repo() {
  local repo
  repo="$(tmpdir)"
  git -C "$repo" init -q -b main
  git -C "$repo" config user.email t@example.com
  git -C "$repo" config user.name t
  mkdir -p "${repo}/static-cluster-roles"
  echo "prompt" >"${repo}/static-cluster-roles/escalation-prompt.md"
  add_crd "$repo" pkg-a widgets.example.com Escalating "" ""
  add_crd "$repo" pkg-b gadgets.example.com Escalating "" ""
  git -C "$repo" add -A && git -C "$repo" commit -q -m base
  git -C "$repo" checkout -q -b pr
  echo "$repo"
}

# make_pr_valid <repo>: turns pkg-a into a fully valid assessment on branch pr.
make_pr_valid() {
  local repo="$1"
  add_crd "$repo" pkg-a widgets.example.com Escalating Escalating Escalating
  valid_report pkg-a widgets.example.com >"${repo}/static-cluster-roles/pkg-a/escalation-assessment.md"
}

commit_all() { git -C "$1" add -A && git -C "$1" commit -q -m "${2:-change}"; }

# run_validator <repo> <args...> : sets OUT and RC
run_validator() {
  local repo="$1"; shift
  OUT="$(cd "$repo" && "$PYTHON" "$VALIDATOR" "$@" --root "$repo" --base main 2>"${repo}.stderr")"
  RC=$?
  ERR="$(cat "${repo}.stderr")"
}

# row <n> : prints the Met column for criterion n
met() { echo "$OUT" | awk -F'|' -v n="$1" '$2 ~ "^ *"n" *$" {gsub(/ /,"",$4); print $4}'; }
notes() { echo "$OUT" | awk -F'|' -v n="$1" '$2 ~ "^ *"n" *$" {print $5}'; }

# ---------- assertions ----------

CURRENT=""
assert_eq() { # <desc> <expected> <actual>
  if [[ "$2" != "$3" ]]; then
    echo "  FAIL [$CURRENT] $1: expected '$2', got '$3'"
    return 1
  fi
}
assert_contains() { # <desc> <needle> <haystack>
  if [[ "$3" != *"$2"* ]]; then
    echo "  FAIL [$CURRENT] $1: expected to contain '$2', got '$3'"
    return 1
  fi
}

run_test() {
  CURRENT="$1"
  if "$1"; then PASS=$((PASS + 1)); else FAIL=$((FAIL + 1)); FAILED_TESTS+=("$1"); fi
}

# ---------- Task 1: criteria 1-4 ----------

test_all_escalating_package_passes_1_to_4() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "✅" "$(met 1)" && assert_eq "row2" "✅" "$(met 2)" &&
    assert_eq "row3" "✅" "$(met 3)" && assert_eq "row4" "✅" "$(met 4)"
}

test_change_outside_package_fails_1() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  echo "x" >"${r}/README.md"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "❌" "$(met 1)" && assert_contains "row1 notes" "README.md" "$(notes 1)" && assert_eq "exit" "1" "$RC"
}

test_shared_crd_identical_passes_1() {
  local r; r="$(new_repo)"
  # pkg-c shares widgets.example.com with pkg-a
  add_crd "$r" pkg-c widgets.example.com Escalating "" ""
  git -C "$r" checkout -q main && commit_all "$r" shared && git -C "$r" checkout -q pr && git -C "$r" merge -q main
  make_pr_valid "$r"
  add_crd "$r" pkg-c widgets.example.com Escalating Escalating Escalating
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "✅" "$(met 1)" && assert_contains "row1 notes" "pkg-c" "$(notes 1)"
}

test_shared_crd_differing_fails_1() {
  local r; r="$(new_repo)"
  add_crd "$r" pkg-c widgets.example.com Escalating "" ""
  git -C "$r" checkout -q main && commit_all "$r" shared && git -C "$r" checkout -q pr && git -C "$r" merge -q main
  make_pr_valid "$r"
  add_crd "$r" pkg-c widgets.example.com Escalating Escalating Safe
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "❌" "$(met 1)"
}

test_missing_annotation_fails_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v1-edit "" >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-edit.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row2" "❌" "$(met 2)" && assert_contains "row2 notes" "widgets.example.com-v1-edit" "$(notes 2)"
}

test_admin_safe_fails_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v1-admin Safe admin >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-admin.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row2" "❌" "$(met 2)" && assert_contains "row2 notes" "admin" "$(notes 2)"
}

test_safe_with_wrong_label_fails_3() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v1-edit Safe view >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-edit.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row3" "❌" "$(met 3)"
}

test_escalating_with_label_fails_3() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v1-edit Escalating edit >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-edit.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row3" "❌" "$(met 3)" && assert_eq "exit" "1" "$RC"
}

test_safe_without_label_fails_3() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v1-edit Safe "" >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-edit.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row3" "❌" "$(met 3)"
}

test_safe_with_matching_label_passes_3() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v1-view Safe view >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-view.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row3" "✅" "$(met 3)"
}

test_second_markdown_fails_4() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  echo "x" >"${r}/static-cluster-roles/pkg-a/SUMMARY.md"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row4" "❌" "$(met 4)" && assert_contains "row4 notes" "SUMMARY.md" "$(notes 4)" && assert_eq "exit" "1" "$RC"
}

test_missing_report_fails_4() {
  local r; r="$(new_repo)"; add_crd "$r" pkg-a widgets.example.com Escalating Escalating Escalating; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row4" "❌" "$(met 4)"
}

test_uppercase_report_name_is_missing_4_and_5() {
  # Must be deterministic on case-insensitive filesystems (macOS) too.
  local r; r="$(new_repo)"; make_pr_valid "$r"
  rm "${r}/static-cluster-roles/pkg-a/escalation-assessment.md"
  valid_report pkg-a widgets.example.com >"${r}/static-cluster-roles/pkg-a/ESCALATION-ASSESSMENT.md"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row4" "❌" "$(met 4)" && assert_contains "row4 notes" "Missing" "$(notes 4)" &&
    assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "Missing" "$(notes 5)"
}

test_unknown_package_exits_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  run_validator "$r" no-such-package
  assert_eq "exit" "2" "$RC" && assert_eq "no table" "" "$OUT"
}

test_main_commits_after_fork_are_ignored_1() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  git -C "$r" checkout -q main
  echo "y" >"${r}/OTHER.md"; commit_all "$r" "main moves on"
  git -C "$r" checkout -q pr
  run_validator "$r" pkg-a
  assert_eq "row1" "✅" "$(met 1)"
}

test_missing_pyyaml_exits_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  # -I -S disables user and site packages without uninstalling PyYAML.
  OUT="$(cd "$r" && "$PYTHON" -I -S "$VALIDATOR" pkg-a --root "$r" --base main 2>"${r}.stderr")"; RC=$?
  ERR="$(cat "${r}.stderr")"
  assert_eq "exit" "2" "$RC" && assert_contains "stderr" "PyYAML" "$ERR" && assert_eq "no table" "" "$OUT"
}

test_passes_without_yq_or_gh() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  local bin; bin="$(tmpdir)"
  ln -s "$(command -v git)" "$bin/git"
  OUT="$(cd "$r" && PATH="$bin" "$PYTHON" "$VALIDATOR" pkg-a --root "$r" --base main)"; RC=$?
  assert_eq "exit" "0" "$RC" && assert_eq "row5" "✅" "$(met 5)"
}

# ---------- criterion 5 ----------

REPORT_REL=static-cluster-roles/pkg-a/escalation-assessment.md

# with_report <repo> <sed-expr> : rewrite the valid report through sed, then commit
edit_report() {
  local r="$1" expr="$2" f="$1/${REPORT_REL}"
  sed -e "$expr" "$f" >"$f.new" && mv "$f.new" "$f"
}

test_valid_report_passes_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "✅" "$(met 5)"
}

test_missing_conflicts_section_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" 's/^## Conflicts$/## Notes/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "Conflicts" "$(notes 5)" && assert_eq "exit" "1" "$RC"
}

test_crd_not_listed_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  add_crd "$r" pkg-a sprockets.example.com Escalating Escalating Escalating; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "sprockets.example.com" "$(notes 5)"
}

test_crd_listed_out_of_scope_passes_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  add_crd "$r" pkg-a sprockets.example.com Escalating Escalating Escalating
  edit_report "$r" 's/^Out of scope (cluster scoped): None$/Out of scope (cluster scoped): `sprockets.example.com`/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "✅" "$(met 5)"
}

test_missing_view_section_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" 's/^## widgets.example.com view$/## widgets view/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "widgets.example.com view" "$(notes 5)"
}

test_broken_anchor_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" 's/(#widgetsexamplecom-edit)/(#widgets-edit)/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "#widgets-edit" "$(notes 5)"
}

test_heading_outside_fence_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf '\n# stray comment\noc get pods\n' >>"$r/${REPORT_REL}"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "stray comment" "$(notes 5)"
}

test_wrong_title_heading_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" '1s/.*/# pkg-a review/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)"
}

test_no_report_fails_5() {
  local r; r="$(new_repo)"; add_crd "$r" pkg-a widgets.example.com Escalating Escalating Escalating; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)"
}









# ---------- review fixes ----------

# fake_gh <repo> <head-sha> : installs a stub gh that reports the given PR head
# sha. Echoes the bin dir.
fake_gh() {
  local r="$1" sha="$2" bin; bin="$(tmpdir)"
  cat >"${bin}/gh" <<EOF
#!/usr/bin/env bash
json=""; while [[ \$# -gt 0 ]]; do [[ "\$1" == "--json" ]] && json="\$2"; shift; done
case "\$json" in
  headRefOid) echo "${sha}" ;;
  *) exit 1 ;;
esac
EOF
  chmod +x "${bin}/gh"
  echo "$bin"
}

test_unfenced_oc_command_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf '\noc adm policy add-cluster-role-to-user cluster-admin me\n' >>"$r/${REPORT_REL}"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "oc adm policy" "$(notes 5)"
}

test_unfenced_yaml_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf '\napiVersion: v1\nkind: Pod\n' >>"$r/${REPORT_REL}"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "apiVersion" "$(notes 5)"
}

test_indented_code_block_command_passes_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf '\n    oc get pods\n' >>"$r/${REPORT_REL}"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "✅" "$(met 5)"
}

test_indented_heading_outside_fence_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf '\n  # stray\n' >>"$r/${REPORT_REL}"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "stray" "$(notes 5)"
}

test_setext_heading_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf '\nname: foo\n---\n' >>"$r/${REPORT_REL}"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "name: foo" "$(notes 5)"
}

test_horizontal_rule_after_blank_line_passes_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf '\n---\n' >>"$r/${REPORT_REL}"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "✅" "$(met 5)"
}

test_summary_cell_without_link_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" 's/\[Escalating\](#widgetsexamplecom-view)/Escalating/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "widgets.example.com" "$(notes 5)"
}

test_summary_link_to_other_section_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" 's/(#widgetsexamplecom-edit)/(#repositories)/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "widgets.example.com" "$(notes 5)"
}

test_summary_admin_not_escalating_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" 's/^| `widgets.example.com` | Escalating |/| `widgets.example.com` | Safe |/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "admin" "$(notes 5)"
}

test_coderabbit_marker_in_report_does_not_hide_stray_heading_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf '\n<!-- This is an auto-generated comment: release notes by coderabbit.ai -->\n# stray\n' >>"$r/${REPORT_REL}"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)"
}

test_out_of_scope_without_backticks_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  add_crd "$r" pkg-a sprockets.example.com Escalating Escalating Escalating
  edit_report "$r" 's/^Out of scope (cluster scoped): None$/Out of scope (cluster scoped): sprockets.example.com/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "backticks" "$(notes 5)"
}

test_all_cluster_scoped_package_passes_5() {
  local r; r="$(new_repo)"
  add_crd "$r" pkg-a widgets.example.com Escalating Escalating Escalating
  { valid_report pkg-a | sed 's/^Out of scope (cluster scoped): None$/Out of scope (cluster scoped): `widgets.example.com`/'; } \
    >"${r}/${REPORT_REL}"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "✅" "$(met 5)"
}

test_cluster_scoped_role_safe_fails_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  add_crd "$r" pkg-a sprockets.example.com Escalating Safe Safe
  edit_report "$r" 's/^Out of scope (cluster scoped): None$/Out of scope (cluster scoped): `sprockets.example.com`/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row2" "❌" "$(met 2)" && assert_contains "row2 notes" "cluster scoped" "$(notes 2)"
}

test_label_value_false_fails_3() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v1-view Safe view | sed 's/aggregate-to-view: "true"/aggregate-to-view: "false"/' \
    >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-view.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row3" "❌" "$(met 3)" && assert_contains "row3 notes" "true" "$(notes 3)"
}

test_unannotated_yml_file_fails_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v2-edit "" >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v2-edit.yml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row2" "❌" "$(met 2)"
}

test_zero_role_files_fails_2() {
  local r; r="$(new_repo)"
  mkdir -p "${r}/static-cluster-roles/pkg-z"; echo "# x" >"${r}/static-cluster-roles/pkg-z/escalation-assessment.md"
  commit_all "$r"
  run_validator "$r" pkg-z
  assert_eq "row2" "❌" "$(met 2)" && assert_eq "exit" "1" "$RC"
}

test_rename_from_other_package_fails_1() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  git -C "$r" mv static-cluster-roles/pkg-b/gadgets.example.com static-cluster-roles/pkg-a/gadgets.example.com
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "❌" "$(met 1)" && assert_contains "row1 notes" "pkg-b" "$(notes 1)"
}

test_role_file_deleted_fails_1() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  git -C "$r" rm -qf static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-view.yaml
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "❌" "$(met 1)" && assert_contains "row1 notes" "widgets.example.com-v1-view.yaml" "$(notes 1)"
}

test_role_file_added_fails_1() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v1-extra Escalating >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-extra.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "❌" "$(met 1)" && assert_contains "row1 notes" "widgets.example.com-v1-extra.yaml" "$(notes 1)"
}

test_shared_crd_overlapping_files_identical_passes_1() {
  # pkg-c has an extra version of the shared CRD; only overlapping files must match.
  local r; r="$(new_repo)"
  add_crd "$r" pkg-c widgets.example.com Escalating "" ""
  role_yaml widgets.example.com-v2-admin Escalating >"${r}/static-cluster-roles/pkg-c/widgets.example.com/widgets.example.com-v2-admin.yaml"
  git -C "$r" checkout -q main && commit_all "$r" shared && git -C "$r" checkout -q pr && git -C "$r" merge -q main
  make_pr_valid "$r"
  add_crd "$r" pkg-c widgets.example.com Escalating Escalating Escalating
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "✅" "$(met 1)"
}

test_shared_crd_file_without_counterpart_fails_1() {
  local r; r="$(new_repo)"
  add_crd "$r" pkg-c widgets.example.com Escalating "" ""
  role_yaml widgets.example.com-v2-edit "" >"${r}/static-cluster-roles/pkg-c/widgets.example.com/widgets.example.com-v2-edit.yaml"
  git -C "$r" checkout -q main && commit_all "$r" shared && git -C "$r" checkout -q pr && git -C "$r" merge -q main
  make_pr_valid "$r"
  add_crd "$r" pkg-c widgets.example.com Escalating Escalating Escalating
  role_yaml widgets.example.com-v2-edit Escalating >"${r}/static-cluster-roles/pkg-c/widgets.example.com/widgets.example.com-v2-edit.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "❌" "$(met 1)" && assert_contains "row1 notes" "v2-edit" "$(notes 1)"
}

test_non_ascii_filename_in_package_passes_1() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  echo x >"${r}/static-cluster-roles/pkg-a/widgets.example.com/notes-é.txt"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "✅" "$(met 1)"
}

test_option_without_value_exits_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  OUT="$(cd "$r" && "$PYTHON" "$VALIDATOR" pkg-a --root "$r" --base 2>"${r}.stderr")"; RC=$?
  assert_eq "exit" "2" "$RC" && assert_contains "stderr" "--base" "$(cat "${r}.stderr")"
}

test_missing_gh_with_pr_exits_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  local bin; bin="$(tmpdir)"
  ln -s "$(command -v git)" "$bin/git"
  OUT="$(cd "$r" && PATH="$bin" "$PYTHON" "$VALIDATOR" pkg-a --root "$r" --base main --pr 1 2>"${r}.stderr")"; RC=$?
  assert_eq "exit" "2" "$RC" && assert_contains "stderr" "gh" "$(cat "${r}.stderr")" && assert_eq "no table" "" "$OUT"
}

test_pr_matching_head_runs() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  local bin; bin="$(fake_gh "$r" "$(git -C "$r" rev-parse HEAD)")"
  OUT="$(cd "$r" && PATH="${bin}:$PATH" "$PYTHON" "$VALIDATOR" pkg-a --root "$r" --base main --pr 7 2>"${r}.stderr")"; RC=$?
  assert_eq "exit" "0" "$RC" && assert_eq "row5" "✅" "$(met 5)"
}

test_pr_head_mismatch_exits_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  local bin; bin="$(fake_gh "$r" "0000000000000000000000000000000000000000")"
  OUT="$(cd "$r" && PATH="${bin}:$PATH" "$PYTHON" "$VALIDATOR" pkg-a --root "$r" --base main --pr 7 2>"${r}.stderr")"; RC=$?
  assert_eq "exit" "2" "$RC" && assert_contains "stderr" "head" "$(cat "${r}.stderr")" && assert_eq "no table" "" "$OUT"
}

test_pr_uncommitted_changes_exits_2() {
  local r; r="$(new_repo)"; add_crd "$r" pkg-a widgets.example.com Escalating Escalating Escalating; commit_all "$r"
  valid_report pkg-a widgets.example.com >"${r}/${REPORT_REL}"   # untracked, never committed
  local bin; bin="$(fake_gh "$r" "$(git -C "$r" rev-parse HEAD)")"
  OUT="$(cd "$r" && PATH="${bin}:$PATH" "$PYTHON" "$VALIDATOR" pkg-a --root "$r" --base main --pr 7 2>"${r}.stderr")"; RC=$?
  assert_eq "exit" "2" "$RC" && assert_contains "stderr" "uncommitted" "$(cat "${r}.stderr")"
}

test_table_has_five_rows_and_no_criterion_6() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row6" "" "$(met 6)" && assert_eq "rows" "5" "$(echo "$OUT" | grep -c '^| [0-9] |')" && assert_eq "exit" "0" "$RC"
}

test_title_file_option_rejected() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  echo t >"$r.title"; echo b >"$r.body"
  run_validator "$r" pkg-a --title-file "$r.title" --body-file "$r.body"
  assert_eq "exit" "2" "$RC" && assert_contains "stderr" "unknown option: --title-file" "$ERR"
}


# ---------- coderabbit fixes ----------

# set_role <repo> <pkg> <crd> <version> <role> <ann> [label]
set_role() {
  local dir="$1/static-cluster-roles/$2/$3"; mkdir -p "$dir"
  role_yaml "$3-$4-$5" "$6" "${7:-}" >"${dir}/$3-$4-$5.yaml"
}

# share_crd <repo>: pkg-c gets an identical copy of pkg-a's widgets.example.com on main.
share_crd() {
  local r="$1"
  git -C "$r" checkout -q main
  add_crd "$r" pkg-c widgets.example.com Escalating "" ""
  commit_all "$r" shared
  git -C "$r" checkout -q pr && git -C "$r" merge -q main
}

test_malformed_role_yaml_fails_2_and_3() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf 'metadata: [unclosed\n' >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-edit.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row2" "❌" "$(met 2)" && assert_contains "row2 notes" "widgets.example.com-v1-edit" "$(notes 2)" &&
    assert_eq "row3" "❌" "$(met 3)" && assert_contains "row3 notes" "widgets.example.com-v1-edit" "$(notes 3)"
}

test_unquoted_yaml_yes_is_not_a_true_label_3() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  local role="${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-view.yaml"
  role_yaml widgets.example.com-v1-view Safe view | sed 's/"true"/yes/' >"$role"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row3" "❌" "$(met 3)" && assert_contains "row3 notes" "must be" "$(notes 3)"
}

test_unchanged_shared_counterpart_differs_fails_1() {
  local r; r="$(new_repo)"; share_crd "$r"
  make_pr_valid "$r"; commit_all "$r"   # pkg-a changes; pkg-c's copy is left as it was
  run_validator "$r" pkg-a
  assert_eq "row1" "❌" "$(met 1)" && assert_contains "row1 notes" "pkg-c" "$(notes 1)"
}

test_partially_updated_shared_counterpart_fails_1() {
  local r; r="$(new_repo)"; share_crd "$r"
  make_pr_valid "$r"
  cp "${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-edit.yaml" "${r}/static-cluster-roles/pkg-c/widgets.example.com/"
  commit_all "$r"   # pkg-c edit updated, view not
  run_validator "$r" pkg-a
  assert_eq "row1" "❌" "$(met 1)" && assert_contains "row1 notes" "v1-view" "$(notes 1)"
}

test_identical_role_added_in_other_package_fails_1() {
  # pkg-c's copy lacks the edit role on main; the PR adds one identical to pkg-a's.
  local r; r="$(new_repo)"; share_crd "$r"
  git -C "$r" checkout -q main
  git -C "$r" rm -q static-cluster-roles/pkg-c/widgets.example.com/widgets.example.com-v1-edit.yaml
  commit_all "$r" "pkg-c without edit"; git -C "$r" checkout -q pr; git -C "$r" merge -q main
  make_pr_valid "$r"
  add_crd "$r" pkg-c widgets.example.com Escalating Escalating Escalating
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row1" "❌" "$(met 1)" && assert_contains "row1 notes" "pkg-c/widgets.example.com/widgets.example.com-v1-edit.yaml" "$(notes 1)"
}

test_pr_uncommitted_change_in_other_package_exits_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"; commit_all "$r"
  echo "# local edit" >>"${r}/static-cluster-roles/pkg-b/gadgets.example.com/gadgets.example.com-v1-view.yaml"
  local bin; bin="$(fake_gh "$r" "$(git -C "$r" rev-parse HEAD)")"
  OUT="$(cd "$r" && PATH="${bin}:$PATH" "$PYTHON" "$VALIDATOR" pkg-a --root "$r" --base main --pr 7 2>"${r}.stderr")"; RC=$?
  assert_eq "exit" "2" "$RC" && assert_contains "stderr" "uncommitted" "$(cat "${r}.stderr")"
}

test_fenced_summary_example_ignored_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" '/^- Operand:/a\
\
```markdown\
## Summary\
| `bogus.example.com` | Safe | Safe | Safe |\
Out of scope (cluster scoped): `other.example.com`\
## Not real\
```'
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "✅" "$(met 5)"
}

test_link_inside_fence_ignored_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  printf '\n```yaml\ndescription: "[example](#external-section)"\n```\n' >>"$r/${REPORT_REL}"; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "✅" "$(met 5)"
}

test_lookalike_label_prefix_not_counted_3() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  role_yaml widgets.example.com-v1-view Safe view |
    sed 's#^    rbac.authorization.k8s.io/aggregate-to-view: "true"#&\n    rbac-authorization.k8s.io/aggregate-to-view: "true"#' \
    >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-view.yaml"
  commit_all "$r"
  grep -q 'rbac-authorization' "${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-view.yaml" || { echo "  fixture broken"; return 1; }
  run_validator "$r" pkg-a
  assert_eq "row3" "✅" "$(met 3)"
}

test_escalating_section_missing_optin_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" '0,/^### Opt-in ClusterRole$/s//### Something else/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "Opt-in ClusterRole" "$(notes 5)"
}

test_safe_section_with_escalating_subsections_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" '0,/^\*\*Decision:\*\* Escalating$/s//**Decision:** Safe/'
  edit_report "$r" 's/\[Escalating\](#widgetsexamplecom-edit)/[Safe](#widgetsexamplecom-edit)/'
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "Fields" "$(notes 5)"
}

test_safe_section_following_template_passes_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  # Replace the view section with a Safe one: Decision, Fields, Sources.
  local f="$r/${REPORT_REL}"
  awk '/^## widgets.example.com view$/ {exit} {print}' "$f" >"$f.new"
  printf '## widgets.example.com view\n\n**Decision:** Safe\n\n### Fields\n\n| Field | Purpose | Why safe |\n|---|---|---|\n| x | y | z |\n\n### Sources\n\n- https://example.com\n' >>"$f.new"
  mv "$f.new" "$f"
  edit_report "$r" 's/\[Escalating\](#widgetsexamplecom-view)/[Safe](#widgetsexamplecom-view)/'
  role_yaml widgets.example.com-v1-view Safe view >"${r}/static-cluster-roles/pkg-a/widgets.example.com/widgets.example.com-v1-view.yaml"
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "✅" "$(met 5)" && assert_eq "exit" "0" "$RC"
}

test_missing_decision_fails_5() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  edit_report "$r" '0,/^\*\*Decision:\*\* Escalating$/s//**Decision:** Maybe/'; commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row5" "❌" "$(met 5)" && assert_contains "row5 notes" "Decision" "$(notes 5)"
}

test_versions_disagree_fails_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  git -C "$r" checkout -q main
  set_role "$r" pkg-a widgets.example.com v2 admin Escalating
  set_role "$r" pkg-a widgets.example.com v2 edit ""
  set_role "$r" pkg-a widgets.example.com v2 view ""
  commit_all "$r" v2; git -C "$r" checkout -q pr; git -C "$r" merge -q main
  set_role "$r" pkg-a widgets.example.com v2 edit Safe edit
  set_role "$r" pkg-a widgets.example.com v2 view Escalating
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row2" "❌" "$(met 2)" && assert_contains "row2 notes" "widgets.example.com edit" "$(notes 2)"
}

test_versions_agree_passes_2() {
  local r; r="$(new_repo)"; make_pr_valid "$r"
  git -C "$r" checkout -q main
  set_role "$r" pkg-a widgets.example.com v2 admin Escalating
  set_role "$r" pkg-a widgets.example.com v2 edit ""
  set_role "$r" pkg-a widgets.example.com v2 view ""
  commit_all "$r" v2; git -C "$r" checkout -q pr; git -C "$r" merge -q main
  set_role "$r" pkg-a widgets.example.com v2 edit Escalating
  set_role "$r" pkg-a widgets.example.com v2 view Escalating
  commit_all "$r"
  run_validator "$r" pkg-a
  assert_eq "row2" "✅" "$(met 2)"
}

# ---------- run ----------

TESTS=()
if [[ $# -gt 0 ]]; then TESTS=("$@"); else
  while read -r fn; do TESTS+=("$fn"); done < <(declare -F | awk '{print $3}' | grep '^test_')
fi
for t in "${TESTS[@]}"; do run_test "$t"; done

echo "${PASS} passed, ${FAIL} failed"
if [[ $FAIL -gt 0 ]]; then printf '  failed: %s\n' "${FAILED_TESTS[@]}"; exit 1; fi
