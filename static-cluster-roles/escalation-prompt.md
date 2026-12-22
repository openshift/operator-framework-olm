# Overall Objective
1. Look in static-cluster-roles for the assigned operator directory.
2. This directory contains Kubernetes ClusterRoles that are currently being created.
3. Find the source repositories for the OpenShift operator.
4. Find the source repositories for the operand (the thing being deployed). An operator may deploy multiple operand
   components, each with its own repository.
5. We need to identify any namespace scoped CRDs that would allow a user that should be contained to a namespace to
   escalate his permissions (more details below).
6. Every ClusterRole that must be assigned as either Safe or Escalating, there is no other choice.
   Keep working until you can make a determination.

# Output Contract
Every assessment PR **must** produce the same shape of output so that PRs can be reviewed uniformly.

1. The only files changed are inside `static-cluster-roles/<package>/`, where `<package>` is the package under
   assessment (see Validation Criteria 1 for the shared-CRD exception).
2. The ClusterRole YAML files in that directory are modified as described in ClusterRole Modification.
   Do not rename, add, or delete ClusterRole files.
3. Exactly one report file is created at `static-cluster-roles/<package>/escalation-assessment.md`.
   The file name is exact and lowercase. Do not use any other name (e.g. `ESCALATION-ASSESSMENT.md`,
   `escalation-summary.md`, `SUMMARY.md`, `SECURITY-REVIEW.md`) and do not create any additional markdown files.
4. The report follows the Report Template exactly.
5. The PR title and description follow the PR Template exactly.

# How to Determine Escalating
For each ClusterRole for a namespace scoped CRD, we must decide on Safe or Escalating.

1. Only analyze namespace scoped CRDs.  Cluster scoped CRDs are outside the scope of this scan: do not analyze them,
   annotate **all** of their ClusterRoles (admin, edit, and view) `security.openshift.io/namespace-escalation: "Escalating"`,
   ensure none of them are labelled for aggregation, and list them on the report's "Out of scope (cluster scoped)" line.
   Determine scope from the CRD's `spec.scope` in the operator's bundle or source.
2. Any `*` in the verbs, resources, or other field of the ClusterRole means it is escalating.
3. If the operand repository contains helm charts or manifests that do not include labels to ClusterRoleAggregation for
   the same resource and verbs, that means escalating.
   1. If the equivalent in ClusterRole in static-cluster-roles contains extra verbs compared to the operand, then it is escalating.
   2. If this conflicts with the operator or source code, call it escalating.
   3. Include links to source code showing the field is used in this way.
4. If the operator repository contains helm charts or manifests that do not include labels to ClusterRoleAggregation for
   the same resource and verbs, that means escalating.
   1. If the equivalent in ClusterRole in static-cluster-roles contains extra verbs compared to the operand, then it is escalating.
   2. If this conflicts with the operand or source code, call it escalating.
   3. Include links to source code showing the field is used in this way.
5. If the code for the operator or operand use fields in the namespace scoped CRD to take actions a normal namespace
   viewer or editor cannot perform, then it is escalating.  Examples include, but are not limited to
   1. Access to read or modify content in another namespace.
   2. Access to read or modify content in cluster scoped resources.
   3. Access to the host environment on particular nodes.
   4. Creation of pods or workload resources like Deployments, Jobs, CronJobs, ReplicaSets, StatefulSets, Daemonsets, etc
      that lead to pods in the same namespace that require more permissions than restricted, restricted-v2, or restricted-v3
      security context constraints.
   5. If this conflicts with the operand or operator, call it escalating.
   6. Include links to source code showing the field is used in this way.
6. If every field is safe from escalation, remember why each field is safe to enumerate in the markdown.
   Include links to source code showing the field is use in this way.
7. If some fields are not safe from escalation, remember each escalating field to explain the markdown.
   Include links to source code showing the field is used in this way.
8. All versions of a CRD get the same decision for each role: every version's edit ClusterRole has the same annotation,
   and every version's view ClusterRole has the same annotation. If the analysis would give different decisions for
   different versions, use Escalating for all versions.

# Report Template
The report is `static-cluster-roles/<package>/escalation-assessment.md`. Use exactly the headings below, in
exactly this order, with no additional top-level (`#`) or second-level (`##`) headings. Replace `<...>` placeholders.
All `oc` commands and YAML **must** be inside fenced code blocks (```` ```shell ```` / ```` ```yaml ````) so that
comment lines are not rendered as headings.

````markdown
# <package> namespace escalation assessment

## Repositories

- Operator:
  - <name>: <link to operator repo>
- Operand:
  - <name>: <link to operand repo>

_Use a nested list even when there is only one repository. List each repository separately, including upstream and
downstream repositories or separate operand components when relevant. Use the entry names when referring to the
repositories elsewhere in the report. If there is no separate operand, write
`- Operand: None (the operator is the operand)`._

## Summary

| CRD | admin | edit | view |
|-----|-------|------|------|
| `<crd>` | Escalating | [Escalating or Safe](#<crd-anchor>-edit) | [Escalating or Safe](#<crd-anchor>-view) |

_One row per namespace scoped CRD, sorted alphabetically. `<crd>` is the full CRD name (`<plural>.<group>`,
e.g. `cinders.cinder.openstack.org`). `<crd-anchor>` is the GitHub anchor for that name: lowercase with the dots
removed (e.g. `#cinderscinderopenstackorg-edit`). The admin column is always plain `Escalating` (wildcard verbs); the
edit and view cells are exactly `[Escalating](#<crd-anchor>-edit)` or `[Safe](#<crd-anchor>-edit)` (`-view` for view).
If the package has no namespace scoped CRDs, keep the header rows and leave the table body empty._

Out of scope (cluster scoped): <comma separated list of cluster scoped CRDs, each in backticks, or None>

## Conflicts

<conflicts between the opinions of the operator, the operand, and the source code (e.g. upstream aggregation
labels that disagree with the decision), or "None.">

## <crd> edit

**Decision:** Escalating or Safe

<one paragraph explaining the decision>

### Escalation path

_Include only when the decision is Escalating._

<the escalation path, including the `oc` commands, in a fenced shell block, that can be used to exploit it>

_If the decision rests only on rules 2–4 (wildcards, or missing upstream aggregation) and no exploit can be shown,
write "No exploit demonstrated; Escalating under rule <N>." followed by an explanation of how that rule applies._

### Opt-in ClusterRole

_Include only when the decision is Escalating._

<a recommended ClusterRole YAML, with a different name, that a cluster-admin could choose to create and bind to the
users they want to have this escalating path, plus the `oc` commands to create and bind it>

### Fields

_Include only when the decision is Safe._

<a table of every field on the custom resource, with columns Field, Purpose, Why safe, including source links>

### Sources

<bulleted list of the source links used to justify the decision>

## <crd> view

_Same structure as the edit section._
````

`<...>` placeholders must be replaced. Lines in `_italics_` above are instructions and must not appear in the report.
Repeat the `## <crd> edit` and `## <crd> view` sections for every namespace scoped CRD, in the same
order as the Summary table. When a CRD has multiple versions, cover all versions in the same section; per rule 8 they all
have the same decision for each role.

## Report Example
The example below shows the **format only**. The package, CRDs, fields, findings, and escalation paths are invented;
do not reuse them as findings for a real package. Real reports contain full content where this example uses `...`.

`````markdown
# example-operator namespace escalation assessment

## Repositories

- Operator:
  - example-operator: https://github.com/example/example-operator
- Operand:
  - example-server: https://github.com/example/example-server
  - example-agent: https://github.com/example/example-agent

## Summary

| CRD | admin | edit | view |
|-----|-------|------|------|
| `gadgets.example.com` | Escalating | [Safe](#gadgetsexamplecom-edit) | [Safe](#gadgetsexamplecom-view) |
| `widgets.example.com` | Escalating | [Escalating](#widgetsexamplecom-edit) | [Safe](#widgetsexamplecom-view) |

Out of scope (cluster scoped): `widgetclasses.example.com`

## Conflicts

The operand Helm chart labels `widgets.example.com` edit for aggregation to `edit`
([chart](https://github.com/example/example-server/blob/main/charts/rbac.yaml#L10)), but the operator copies
`spec.podTemplate` into a Deployment without restriction, so it is classified Escalating.

## gadgets.example.com edit

**Decision:** Safe

The operator only reads `spec.color` and `spec.size` to render a ConfigMap in the same namespace; no field reaches
another namespace, a cluster scoped resource, the host, or a pod spec.

### Fields

| Field | Purpose | Why safe |
|-------|---------|----------|
| `spec.color` | Display color written to a ConfigMap | Plain string, same namespace ([source](https://github.com/example/example-operator/blob/main/controllers/gadget.go#L42)) |
| `spec.size` | Number of entries in the ConfigMap | Bounded integer, same namespace ([source](https://github.com/example/example-operator/blob/main/controllers/gadget.go#L51)) |
| ... | ... | ... |

### Sources

- https://github.com/example/example-operator/blob/main/controllers/gadget.go

## gadgets.example.com view

**Decision:** Safe

Read-only verbs; the resource holds no credentials or data from other namespaces.

### Fields

| Field | Purpose | Why safe |
|-------|---------|----------|
| ... | ... | ... |

### Sources

- https://github.com/example/example-operator/blob/main/api/v1/gadget_types.go

## widgets.example.com edit

**Decision:** Escalating

`spec.podTemplate` is copied verbatim into a Deployment created by the operator's service account, which can use the
`privileged` SCC, so a namespace editor can run privileged pods.

### Escalation path

```shell
# As a user with only namespace edit on "team-a":
oc apply -n team-a -f - <<EOF
apiVersion: example.com/v1
kind: Widget
metadata:
  name: escalate
spec:
  podTemplate:
    spec:
      containers:
      - name: shell
        image: registry.example.com/shell
        securityContext:
          privileged: true
EOF
oc get pods -n team-a -l widget=escalate
```

### Opt-in ClusterRole

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: widgets.example.com-v1-edit-escalating
rules:
- apiGroups: ["example.com"]
  resources: ["widgets"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f widgets-edit-escalating.yaml
oc adm policy add-role-to-user widgets.example.com-v1-edit-escalating trusted-user -n team-a
```

### Sources

- https://github.com/example/example-operator/blob/main/controllers/widget.go#L88
- https://github.com/example/example-operator/blob/main/config/rbac/role.yaml#L12

## widgets.example.com view

**Decision:** Safe

Read-only verbs; `status` only reports replica counts.

### Fields

| Field | Purpose | Why safe |
|-------|---------|----------|
| ... | ... | ... |

### Sources

- https://github.com/example/example-operator/blob/main/api/v1/widget_types.go
`````

# ClusterRole Modification
For Safe ClusterRoles
1. set the annotation security.openshift.io/namespace-escalation: "Safe"
2. label them to be aggregated to admin, edit, view as appropriate.

For Escalating ClusterRoles
1. set the annotation security.openshift.io/namespace-escalation: "Escalating"
2. ensure they are NOT labelled for aggregation

# PR Template

## Title
The PR title **must** be exactly:

```
OPRUN-4973: static-cluster-roles: <package>: classify namespace escalation
```

## Description
The PR description **must** use exactly these sections, in this order:

````markdown
## Repositories

<the Repositories list copied from escalation-assessment.md>

## Summary

<the Summary table and "Out of scope" line copied from escalation-assessment.md, with the links removed (plain Escalating / Safe)>

## Conflicts

<the Conflicts section copied from escalation-assessment.md, or "None.">

## Validation

<the table printed by scripts/validate-escalation-assessment.py, pasted verbatim (see Running the Validator)>

## Report

The full assessment is in [`static-cluster-roles/<package>/escalation-assessment.md`](<link to the file on the PR branch>).
````

Do not paste the full report into the PR description; link to it instead so there is one source of truth.

## PR Example
The example below shows the **format only**; its content is invented.

Title:

```
OPRUN-4973: static-cluster-roles: example-operator: classify namespace escalation
```

Description:

````markdown
## Repositories

- Operator:
  - example-operator: https://github.com/example/example-operator
- Operand:
  - example-server: https://github.com/example/example-server
  - example-agent: https://github.com/example/example-agent

## Summary

| CRD | admin | edit | view |
|-----|-------|------|------|
| `gadgets.example.com` | Escalating | Safe | Safe |
| `widgets.example.com` | Escalating | Escalating | Safe |

Out of scope (cluster scoped): `widgetclasses.example.com`

## Conflicts

The operand Helm chart labels `widgets.example.com` edit for aggregation to `edit`, but the operator copies
`spec.podTemplate` into a Deployment without restriction, so it is classified Escalating.

## Validation

| # | Criterion | Met | Notes |
|---|-----------|-----|-------|
| 1 | Changes only in the package directory (shared CRDs identical across packages); no ClusterRole files added or deleted | ✅ | 7 changed file(s), all in `static-cluster-roles/example-operator/` |
| 2 | Every ClusterRole annotated `Escalating` or `Safe`; admin roles and all roles of cluster scoped CRDs `Escalating`; all versions of a CRD agree per role | ✅ | 9 ClusterRole(s): 6 Escalating, 3 Safe |
| 3 | At most one `aggregate-to-<role>: "true"` label matching the role; Escalating unlabelled, Safe labelled | ✅ | 3 labelled, 6 unlabelled; all consistent |
| 4 | `escalation-assessment.md` exists in the package directory and is the only markdown file added | ✅ | `static-cluster-roles/example-operator/escalation-assessment.md` |
| 5 | Report follows the Report Template (headings, Summary links, edit/view section per Summary CRD, commands/YAML fenced) | ✅ | 2 namespaced CRD(s), 1 out of scope |

## Report

The full assessment is in [`static-cluster-roles/example-operator/escalation-assessment.md`](https://github.com/<fork>/operator-framework-olm/blob/<branch>/static-cluster-roles/example-operator/escalation-assessment.md).
````

# Running the Validator

Validation Criteria 1–5 below are checked by `scripts/validate-escalation-assessment.py` (requires Python 3.8 or
later with PyYAML, `git`, and `gh` for `--pr`). The script is authoritative for those criteria: do not fill in their
rows by hand. Two things are not checked by the script and must be checked by you:

- **CRD scope.** The script trusts the scope you report (the Summary table versus the "Out of scope (cluster scoped)"
  line). Confirm each CRD's `spec.scope` in the operator's bundle or source before listing it.
- **Criterion 6** (PR title and description). Check it against the PR Template.

1. Before opening the PR, run it from the repository root against your branch:

   ```shell
   scripts/validate-escalation-assessment.py <package> --base upstream/main
   ```

   It checks your working tree, including uncommitted files.
2. Fix every ❌ row and rerun until none remain. The Notes column says what is wrong.
3. After opening the PR, push all changes, check out the PR head, and run it again with the PR number. With `--pr`
   the script refuses to run (exit 2) unless the local HEAD is the PR's head commit and the whole checkout is clean,
   so the table always describes the PR:

   ```shell
   scripts/validate-escalation-assessment.py <package> --base upstream/main --pr <number>
   ```

4. Paste the printed table verbatim as the `## Validation` section of the PR description. If you push further
   changes, rerun with `--pr` and update the table. The script exits 0 when no criterion fails, 1 when one does, and 2
   on a usage or tooling error.

# Validation Criteria

The PRs must meet the following criteria:

1. All changes are made to in the directory corresponding to the package being assessed. No changes files in directories corresponding to other packages unless multiple packages contain the same CRD. In this case, all overlapping ClusterRoles must have the same contents across the packages AND this must be called out in the PR description. Every copy of a ClusterRole this PR modifies that exists in another package **must** be identical to this package's copy, whether or not that copy was changed by the PR. ClusterRole files **must not** be added, deleted, or renamed, in this package or in another package's copy of a shared CRD.
2. All ClusterRoles in the package directory **must** be annotated with the `security.openshift.io/namespace-escalation` annotation. The value of the annotation **must** be one of: "Escalating" or "Safe". Admin ClusterRoles **must** be "Escalating" (their verbs are `*`), every ClusterRole of a cluster scoped CRD (listed on the report's "Out of scope (cluster scoped)" line) **must** be "Escalating", and all versions of a CRD **must** have the same annotation for each role (rule 8).
3. All ClusterRoles **must** have **at most** one `rbac.authorization.k8s.io/aggregate-to-<role>` label. And <role> **must** correspont to the role component in the ClusteRole's name. For instance, if the label should be applied to a ClusterRole called `proxyconfigpromotes.capabilities.3scale.net-v1beta1-edit.yaml` the only valid label is `rbac.authorization.k8s.io/aggregate-to-edit: "true"`. It must not be either `rbac.authorization.k8s.io/aggregate-to-admin: "true"` or `rbac.authorization.k8s.io/aggregate-to-view: "true"`. The label value **must** be `"true"`. Labels **must** agree with the annotation: "Escalating" ClusterRoles have no `aggregate-to-*` label, and "Safe" ClusterRoles have exactly the one matching their role.
4. The escalation-assessment.md file **must** exist in the directory corresponding to the package under assessment, and it **must** be the only markdown file added by the PR.
5. The escalation-assessment.md file **must** follow the Report Template: the same headings in the same order, Summary cells in the exact form described (admin `Escalating`; edit and view linking to that CRD's own section), an "Out of scope (cluster scoped)" line naming every CRD directory not in the Summary, one edit and one view section per CRD in the Summary in Summary order, each with a `**Decision:**` of Escalating or Safe and exactly the template's `###` subsections for that decision (Escalating: Escalation path, Opt-in ClusterRole, Sources; Safe: Fields, Sources), working in-page links, and all `oc`/`kubectl` commands and YAML in fenced code blocks (no `#` lines or `---`-underlined lines outside fences).
6. The PR title and description **must** follow the PR Template.
