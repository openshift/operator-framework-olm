## Summary

| CRD | edit | view |
| --- | --- | --- |
| compliancecheckresults.compliance.openshift.io | [Escalating](#compliancecheckresults-edit) | [Escalating](#compliancecheckresults-view) |
| complianceremediations.compliance.openshift.io | [Escalating](#complianceremediations-edit) | [Escalating](#complianceremediations-view) |
| compliancescans.compliance.openshift.io | [Escalating](#compliancescans-edit) | [Escalating](#compliancescans-view) |
| compliancesuites.compliance.openshift.io | [Escalating](#compliancesuites-edit) | [Escalating](#compliancesuites-view) |
| customrules.compliance.openshift.io | [Escalating](#customrules-edit) | [Escalating](#customrules-view) |
| profilebundles.compliance.openshift.io | [Escalating](#profilebundles-edit) | [Escalating](#profilebundles-view) |
| profiles.compliance.openshift.io | [Escalating](#profiles-edit) | [Escalating](#profiles-view) |
| rules.compliance.openshift.io | [Escalating](#rules-edit) | [Escalating](#rules-view) |
| scansettingbindings.compliance.openshift.io | [Escalating](#scansettingbindings-edit) | [Escalating](#scansettingbindings-view) |
| scansettings.compliance.openshift.io | [Escalating](#scansettings-edit) | [Escalating](#scansettings-view) |
| tailoredprofiles.compliance.openshift.io | [Escalating](#tailoredprofiles-edit) | [Escalating](#tailoredprofiles-view) |
| variables.compliance.openshift.io | [Escalating](#variables-edit) | [Escalating](#variables-view) |

Operator repository: [ComplianceAsCode/compliance-operator](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f).

Operand repositories: [OpenSCAP/openscap 1.3.14](https://github.com/OpenSCAP/openscap/tree/5323ca8c17a2f79da9670454d5765292c83bbbb4), [ComplianceAsCode/content](https://github.com/ComplianceAsCode/content/tree/a169919c5deedec4ab7476bb0d510e8e64ceb183), and [ComplianceAsCode/compliance-sdk v0.1.1](https://github.com/ComplianceAsCode/compliance-sdk/tree/3d727931062c6fbcaa6af9b476f78f278fa028d2). The operator repository also supplies the profileparser, CEL scanner, API/results collectors, aggregator and result-server operands.

## Scope and decision method

All links are pinned to the inspected commit or release. Classification covers the checked-out schemas and consumers, not an assertion about every historical operator release. The older OpenShift repository explicitly points to the maintained repository; CustomRule exists in the maintained source. All twelve matching `spec.scope` values are `Namespaced` (see each CRD link below); there are no cluster-scoped CRDs in this directory.
OLM base: [4dd7ab1d41f54fd596b51bf06d076ba6b809074d](https://github.com/openshift/operator-framework-olm/tree/4dd7ab1d41f54fd596b51bf06d076ba6b809074d); [authoritative prompt](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/escalation-prompt.md). [Repository migration notice](https://github.com/openshift/compliance-operator/blob/6715d79bc73c7e5cec8fe84454a1ac5ff72b83ca/README.md).

The operator's [image configuration](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/utils/images.go), [OpenSCAP operand build](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/images/openscap/Containerfile) and [RPM lock (OpenSCAP 1.3.14)](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/images/openscap/rpms.lock.yaml) establish the scanner dependency. [OpenSCAP's host-root probe](https://github.com/OpenSCAP/openscap/blob/5323ca8c17a2f79da9670454d5765292c83bbbb4/src/OVAL/probes/independent/system_info_probe.c#L707-L723) reads host system information. [Content image build](https://github.com/ComplianceAsCode/content/blob/a169919c5deedec4ab7476bb0d510e8e64ceb183/Dockerfiles/compliance_operator_content.Dockerfile) supplies benchmarks; its pinned snapshot is a source audit, not a claimed digest match for every deployed image. [go.mod](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/go.mod) pins the CEL SDK to v0.1.1; [SDK Kubernetes fetcher](https://github.com/ComplianceAsCode/compliance-sdk/blob/3d727931062c6fbcaa6af9b476f78f278fa028d2/pkg/fetchers/kubernetes.go#L178-L235) implements its Kubernetes input reads.

Each static admin role has `verbs: ["*"]` and is unconditionally Escalating. Each edit role grants exactly `create/update/patch/delete`; each view grants exactly `get/list/watch`. No edit/view role has a wildcard in any rule field. The static roles have no status-subresource grants, bind/escalate/impersonate verbs, or non-resource URLs. Main-resource reads still include status. Admin is not a synonym for namespace safety: its wildcard remains excluded from aggregation regardless of the associated view’s source-only read assessment.

The six operator editor manifests contain all four edit verbs (and get/list/watch), so those static edits add no verbs relative to those editor manifests. For profiles/rules/variables, the profileparser operand Role lacks patch; for profilebundles it lacks create/delete. For remediations, the aggregator operand Role lacks delete and its reads lack list/watch; for check results it lacks watch. For scans, the resultscollector has only get and the rerunner has get/list/update. For customrules/scansettings/tailoredprofiles/scansettingbindings/profiles/rules/variables, the API-collector operand role has only get/list/watch. These narrower service roles are included in the literal manifest comparison; broader static permissions trigger the extra-verb rule, and covering permissions without aggregation trigger rules 3/4. None has aggregation labels. Explicit unaggregated operator editor/viewer manifests are independently considered, including their copies in the bundle and Helm source.

Sources: [operator and operand RBAC directory](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac), [bundle manifests](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests), [Helm chart](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm), [profileparser verbs](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml), [aggregator verbs](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/remediation_aggregator_role.yaml), [resultscollector verbs](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/resultscollector_role.yaml), [rerunner verbs](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/rerunner_role.yaml), [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml). [Content optional opt-in remediation RBAC](https://github.com/ComplianceAsCode/content/blob/a169919c5deedec4ab7476bb0d510e8e64ceb183/docs/upgrade_admin_rbac/compliance-operator-remediate-upgrade-admin.yaml) grants unrelated operator privileges without claiming any compliance-CR aggregation.

## Manifest coverage for the eight re-evaluated views

Rules 3 and 4 say “for the same resource and verbs”; they do not exempt service-account roles, Roles, editor-role supersets, wildcard grants, CSV permissions or Helm copies. We evaluate effective coverage of the main resource's `get/list/watch` permissions. Each resource-specific view section lists **every matching manifest occurrence** found in the inspected operator checkout, including the Helm copies, generated bundle and base CSV. A row lists the verbs relevant to that main resource, not unrelated permissions elsewhere in the role. The operator repository also supplies the profileparser, API-collector and remediation-aggregator operands and their RBAC, so those manifests supply both operator-packaging and operand evidence. Each individual view has a literal resource-name match covering all three read verbs; no conclusion depends solely on the wildcard entries.

A role with additional verbs still covers the same read permission; an entry with `resources: ["*"]` covers the named compliance resource. A role with only `get` or `list` is not an exact three-verb match, but rules 3.1/4.1 explicitly say extra verbs make the static role Escalating. Therefore those narrower operand entries are recorded too, not discarded. Status/finalizer-only entries do not cover a main resource: the prompt requires the “same resource”, and Kubernetes distinguishes `resource` from `resource/status` or `resource/finalizers`. Unrelated API groups/resources do not satisfy that phrase either. No matching service role is excluded because it was intended for an operand rather than an end user.

CSV rows identify the exact zero-based `permissions` or `clusterPermissions` entry and service account; those permission entries contain no generated-role aggregation labels. The standalone Role/ClusterRole rows independently show the missing labels. CSV metadata labels, if any, are not labels on the generated RBAC role. No matching explicit role has aggregate-to-admin/edit/view labels. The scan inspected all tracked non-vendor YAML/YML in the current operator repository, following tracked Helm symlinks, and found 119 resource/manifest occurrences across 30 files: 111 cover all read verbs and 8 are narrower remediation-aggregator entries. OpenSCAP and compliance-sdk have no non-vendor Kubernetes RBAC manifests for these CRDs. The content repository's upgrade-admin and remediation roles grant other API resources; its project templates and logging example reference roles rather than define matching compliance permissions. These fail the prompt's “same resource” requirement, not its aggregation test.

The eight additional Escalating decisions are manifest-policy decisions. Read access to authored configuration does not itself prove a host-read, secret-read or controller-write exploit. That source limitation is retained below; it cannot override an authoritative unaggregated-manifest opinion. The demonstrated escalation is automatic expansion of namespace-viewer permissions into resource reads that the manifests reserve for explicit grants.

## Opinion conflicts

- **customrules view:** source inspection finds that the role reads only authored rule definitions and compilation-validation status, not fetched Kubernetes inputs or scan results. That source-only observation does not establish aggregation permission. The unaggregated manifest roles listed in [customrules view](#customrules-view) cover the read verbs (or are narrower and trigger the extra-verb rule). Rules 3/4 and their conflict clauses settle the disagreement as **Escalating**.
- **profilebundles view:** source inspection finds that the role reads content image/file references and parse readiness/errors; no evaluated host or cluster scan results are stored on the bundle. That source-only observation does not establish aggregation permission. The unaggregated manifest roles listed in [profilebundles view](#profilebundles-view) cover the read verbs (or are narrower and trigger the extra-verb rule). Rules 3/4 and their conflict clauses settle the disagreement as **Escalating**.
- **profiles view:** source inspection finds that the role reads authored benchmark identity, descriptions and local rule/value names; it contains no collected scan findings. That source-only observation does not establish aggregation permission. The unaggregated manifest roles listed in [profiles view](#profiles-view) cover the read verbs (or are narrower and trigger the extra-verb rule). Rules 3/4 and their conflict clauses settle the disagreement as **Escalating**.
- **rules view:** source inspection finds that the role reads check definitions and proposed fixes; neither live input values nor evaluation outcomes are stored on Rule. That source-only observation does not establish aggregation permission. The unaggregated manifest roles listed in [rules view](#rules-view) cover the read verbs (or are narrower and trigger the extra-verb rule). Rules 3/4 and their conflict clauses settle the disagreement as **Escalating**.
- **scansettingbindings view:** source inspection finds that the role reads local references, output suite name and binding readiness; it does not include the generated suite’s scan results. That source-only observation does not establish aggregation permission. The unaggregated manifest roles listed in [scansettingbindings view](#scansettingbindings-view) cover the read verbs (or are narrower and trigger the extra-verb rule). Rules 3/4 and their conflict clauses settle the disagreement as **Escalating**.
- **scansettings view:** source inspection finds that the role reads desired scheduling, storage and remediation settings; this CRD has no observed scan-result fields. That source-only observation does not establish aggregation permission. The unaggregated manifest roles listed in [scansettings view](#scansettings-view) cover the read verbs (or are narrower and trigger the extra-verb rule). Rules 3/4 and their conflict clauses settle the disagreement as **Escalating**.
- **tailoredprofiles view:** source inspection finds that the role reads authored rule selections/values and tailoring validation/output references; it contains no evaluated host findings. That source-only observation does not establish aggregation permission. The unaggregated manifest roles listed in [tailoredprofiles view](#tailoredprofiles-view) cover the read verbs (or are narrower and trigger the extra-verb rule). Rules 3/4 and their conflict clauses settle the disagreement as **Escalating**.
- **variables view:** source inspection finds that the role reads benchmark variable identifiers, typed values and choices; the controller does not fill them with host or Secret data. That source-only observation does not establish aggregation permission. The unaggregated manifest roles listed in [variables view](#variables-view) cover the read verbs (or are narrower and trigger the extra-verb rule). Rules 3/4 and their conflict clauses settle the disagreement as **Escalating**.
- **Variable edit:** source treats values as typed data and establishes no independent namespace escape. The profileparser Role is unaggregated and omits `patch`; rules 3/4 and the extra-verb/conflict clauses settle the disagreement as **Escalating**. The same `patch` excess affects Profile and Rule edit, whose privileged consumers independently support Escalating.
- **TailoredProfile edit:** the immediate controller emits a local ConfigMap, while the downstream scanner executes selected rules with broader authority. The unaggregated operator editor role and rule 5 consumer path settle the apparent source-boundary disagreement as **Escalating**.
- **Operator versus operand manifests:** no inspected role positively opts these eight read grants into aggregation. Operator and operand verdicts therefore agree on **Escalating**; different verb sets do not create a permissive exception. The base CSV profileparser entry lacks `patch` on ProfileBundle where current RBAC/generated CSV include it; all variants still contain `get/list/watch` and none aggregate, so this manifest-version difference cannot change a view verdict. OpenSCAP and compliance-sdk have no relevant RBAC manifests; content roles grant other resources, so they provide no contrary opinion for these compliance resources.

## Escalating

The following are source-derived demonstrations, not commands executed against a cluster. Use an isolated authorized test cluster. `NS` is an administrator-provided watched namespace; `DELEGATE` is the user receiving the explicit grant. Where a controller needs existing inputs or a scheduled scan, the administrator supplies that fixture; edit-only examples do not assume read verbs or write privileges on another CRD. Observation commands marked Administrator use that administrator's credentials, not the tested role. Every effect remains bounded by the operator/operand service account's installed RBAC; these grants are not automatically cluster-admin.

The five edit demonstrations that modify existing objects use direct HTTP PATCH requests because their roles grant `create/update/patch/delete`, without `get`. The named-resource form of `oc patch` first GETs the object and fails under these edit-only permissions. Before running a `curl` example, start this loopback proxy in a separate terminal using the same delegate's kubeconfig and context:

```sh
oc proxy --address=127.0.0.1 --port=8001
```

Keep the proxy running during the request, then stop it with Ctrl-C. It uses that kubeconfig's authentication and TLS configuration and does not add permissions. The `curl` commands below send merge PATCH requests directly to the known namespace, resource and administrator-supplied object name; they do not fetch the object first. Set `NS` in the terminal running `curl`.

For each resource below, the admin role is Escalating independently because of its wildcard. Its finite opt-in alternative deliberately omits the wildcard while retaining the demonstrated edit/read path. Save each displayed alternative to the indicated filename and let a cluster administrator run the displayed create/bind commands. RoleBindings scope the direct CR access to `NS`; they do not sandbox the controller's downstream effects. No alternative has aggregation labels. These examples are documentation only and do not change the existing static role rules.

### compliancecheckresults edit

**Escalating.** `id` and top-level `status` are consumed by [dependency lookup by result ID](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/complianceremediation/complianceremediation_controller.go#L595-L630). The query selects by `id` without `InNamespace`; `PASS` permits the waiting remediation to proceed. This is a controller trust boundary, not merely report integrity. Labels and result fields are also writable; `status` here is a scalar on the main resource, not a protected status subresource. [remediation execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/complianceremediation/complianceremediation_controller.go#L194-L262) shows the resulting cluster-object operation. The prerequisite is an already-requested remediation with an unmet XCCDF dependency; result editing alone does not invent that remediation.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_compliancecheckresults.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/compliancecheckresult_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** An administrator has requested a remediation whose dependency ID is xccdf_review_dependency; it is waiting for that result. Use a dedicated test namespace watched by the operator.

```sh
oc -n "$NS" create -f - <<'EOF'
apiVersion: compliance.openshift.io/v1alpha1
kind: ComplianceCheckResult
metadata:
  name: dependency-proof
id: xccdf_review_dependency
status: PASS
severity: low
EOF
```

**Opt-in alternative for edit:** save as `compliance-approved-compliancecheckresults-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-compliancecheckresults-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["compliancecheckresults"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-compliancecheckresults-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-compliancecheckresults-edit --clusterrole=compliance-approved-compliancecheckresults-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-compliancecheckresults-edit
```

#### compliancecheckresults admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/compliancecheckresults.compliance.openshift.io/compliancecheckresults.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection compliancecheckresults.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-compliancecheckresults-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-compliancecheckresults-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["compliancecheckresults"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-compliancecheckresults-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-compliancecheckresults-admin --clusterrole=compliance-approved-compliancecheckresults-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-compliancecheckresults-admin
```

#### compliancecheckresults view

**Escalating.** `status` is an actual scan result, not a desired check definition. [ARF-to-result conversion](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/utils/parse_arf_result.go#L575-L610) and [node-to-status annotations](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/utils/remediation_diff.go#L240-L271) publish host findings and node names; [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go) publishes cluster API evaluation results. `get/list/watch` alone reveals those findings; no mutation or scan-creation permission is assumed.

**Read-only demonstration:** an administrator first runs a scan or applies a remediation targeting the cluster/hosts. A delegate with only this view grant can then read the published information; no write verb is needed.

```sh
oc -n "$NS" get compliancecheckresults.compliance.openshift.io -o yaml
```

**Opt-in alternative for view:** save as `compliance-approved-compliancecheckresults-view.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-compliancecheckresults-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["compliancecheckresults"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-compliancecheckresults-view.yaml
oc -n "$NS" create rolebinding compliance-approved-compliancecheckresults-view --clusterrole=compliance-approved-compliancecheckresults-view --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-compliancecheckresults-view
```

### complianceremediations edit

**Escalating.** `spec.apply`, `spec.current.object` and `spec.outdated.object` select and apply an embedded Kubernetes object. [remediation execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/complianceremediation/complianceremediation_controller.go#L194-L262) uses that object’s kind, name and namespace without restricting it to the CR namespace; the outdated payload takes precedence. [payload selection](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/complianceremediation/complianceremediation_controller.go#L740-L749) and [operator cluster permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_cluster_role.yaml) establish the reachable APIs (MachineConfig/Pool, KubeletConfig, APIServer, OAuth, Project, and selected namespaced resources). Dependency/version annotations gate execution but do not impose a namespace boundary. The example uses a harmless marker annotation on the cluster APIServer to demonstrate a cluster write, without modifying its operating configuration.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_complianceremediations.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/complianceremediation_types.go).

Manifest opinion: [operator editor role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/complianceremediation_editor_role.yaml) grants these edit verbs without aggregation labels. The most restrictive opinion is Escalating.

**Edit demonstration.** The OpenShift APIServer/cluster object exists and the operator has its shipped patch permission. The administrator should remove the marker after the demonstration.

```sh
oc -n "$NS" create -f - <<'EOF'
apiVersion: compliance.openshift.io/v1alpha1
kind: ComplianceRemediation
metadata:
  name: cluster-marker-proof
spec:
  apply: true
  type: Configuration
  current:
    object:
      apiVersion: config.openshift.io/v1
      kind: APIServer
      metadata:
        name: cluster
        annotations:
          review.example.com/compliance-proof: requested
EOF
# Administrator verifies the cross-boundary effect:
oc get apiserver.config.openshift.io cluster -o jsonpath='{.metadata.annotations.review\.example\.com/compliance-proof}'
# Administrator cleanup after disabling/removing the test remediation:
# oc annotate apiserver.config.openshift.io cluster review.example.com/compliance-proof-
```

**Opt-in alternative for edit:** save as `compliance-approved-complianceremediations-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-complianceremediations-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["complianceremediations"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-complianceremediations-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-complianceremediations-edit --clusterrole=compliance-approved-complianceremediations-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-complianceremediations-edit
```

#### complianceremediations admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/complianceremediations.compliance.openshift.io/complianceremediations.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection complianceremediations.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-complianceremediations-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-complianceremediations-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["complianceremediations"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-complianceremediations-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-complianceremediations-admin --clusterrole=compliance-approved-complianceremediations-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-complianceremediations-admin
```

#### complianceremediations view

**Escalating.** `spec.current.object`/`outdated.object` identify proposed or historical host/cluster settings. In combination with `status.applicationState=Applied`, a reader learns that those privileged changes succeeded; `status.errorMessage` reports privileged target-operation errors. [status publication](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/complianceremediation/complianceremediation_controller.go#L632-L647) and [Applied/Error state calculation](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/complianceremediation/complianceremediation_controller.go#L766-L807) establish the disclosure. This is read-only knowledge of cluster configuration/application state, not the ability to set `apply` and not a claim that every remediation contains credentials.

**Read-only demonstration:** an administrator first runs a scan or applies a remediation targeting the cluster/hosts. A delegate with only this view grant can then read the published information; no write verb is needed.

```sh
oc -n "$NS" get complianceremediations.compliance.openshift.io -o yaml
```

**Opt-in alternative for view:** save as `compliance-approved-complianceremediations-view.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-complianceremediations-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["complianceremediations"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-complianceremediations-view.yaml
oc -n "$NS" create rolebinding compliance-approved-complianceremediations-view --clusterrole=compliance-approved-complianceremediations-view --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-complianceremediations-view
```

### compliancescans edit

**Escalating.** `spec.scanType`, `scannerType`, `nodeSelector`, `scanTolerations`, `contentImage`, `content`, `profile`, `rule` and `tailoringConfigMap` select checks and targets. [scan pod construction](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/compliancescan/scan.go#L90-L352) creates pods in the operator namespace with host network, host mounts, privileged helper containers and node selection. Platform/CEL scans use the API collector service account ([platform pods](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/compliancescan/scan.go#L471-L535), [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml), [SDK Kubernetes fetcher](https://github.com/ComplianceAsCode/compliance-sdk/blob/3d727931062c6fbcaa6af9b476f78f278fa028d2/pkg/fetchers/kubernetes.go#L178-L235)). Storage, limits, proxy, priority and schedule-related settings do not constrain those privileges. The content path is passed to a shell copy command; content selection is an additional trust input. Even ordinary supplied content is enough to cross the host-read boundary.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_compliancescans.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/compliancescan_types.go).

Manifest opinion: [operator editor role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/compliancescan_editor_role.yaml) grants these edit verbs without aggregation labels. The most restrictive opinion is Escalating.

**Edit demonstration.** The shipped rhcos4 content image is available, worker nodes exist, and the namespace is watched. The administrator supplies the content image matching the installed operator.

```sh
# Set CONTENT_IMAGE to the administrator-provided installed content image.
oc -n "$NS" create -f - <<EOF
apiVersion: compliance.openshift.io/v1alpha1
kind: ComplianceScan
metadata:
  name: host-proof
spec:
  scanType: Node
  scannerType: OpenSCAP
  contentImage: "$CONTENT_IMAGE"
  content: ssg-rhcos4-ds.xml
  profile: xccdf_org.ssgproject.content_profile_moderate
  rule: xccdf_org.ssgproject.content_rule_selinux_state
  nodeSelector:
    node-role.kubernetes.io/worker: ""
EOF
# Administrator observes the privileged operand in its namespace:
oc -n openshift-compliance get pods -l compliance.openshift.io/scan-name=host-proof -o yaml
```

**Opt-in alternative for edit:** save as `compliance-approved-compliancescans-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-compliancescans-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["compliancescans"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-compliancescans-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-compliancescans-edit --clusterrole=compliance-approved-compliancescans-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-compliancescans-edit
```

#### compliancescans admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/compliancescans.compliance.openshift.io/compliancescans.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection compliancescans.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-compliancescans-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-compliancescans-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["compliancescans"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-compliancescans-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-compliancescans-admin --clusterrole=compliance-approved-compliancescans-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-compliancescans-admin
```

#### compliancescans view

**Escalating.** [scan result/status publication](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/compliancescan/compliancescan_controller.go#L744-L857) stores aggregated real scan results on the CR. [timeout-node annotation](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/compliancescan/compliancescan_controller.go#L699-L742) also records node identities. `get/list/watch` of this object exposes those findings directly. Reading `spec.contentImage` alone would not be sufficient to classify the view role as Escalating.

**Read-only demonstration:** an administrator first runs a scan or applies a remediation targeting the cluster/hosts. A delegate with only this view grant can then read the published information; no write verb is needed.

```sh
oc -n "$NS" get compliancescans.compliance.openshift.io -o yaml
```

**Opt-in alternative for view:** save as `compliance-approved-compliancescans-view.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-compliancescans-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["compliancescans"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-compliancescans-view.yaml
oc -n "$NS" create rolebinding compliance-approved-compliancescans-view --clusterrole=compliance-approved-compliancescans-view --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-compliancescans-view
```

### compliancesuites edit

**Escalating.** `spec.scans[]` embeds the complete scan specification, including node/content/scan-type fields. [suite scan reconciliation](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/compliancesuite/compliancesuite_controller.go#L245-L358) creates/updates scans that follow [scan pod construction](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/compliancescan/scan.go#L90-L352). `autoApplyRemediations`, `autoUpdateRemediations`, and annotations `compliance.openshift.io/apply-remediations` / `remove-outdated` drive [suite remediation application](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/compliancesuite/compliancesuite_controller.go#L493-L684); `schedule`/`suspend` control repeated execution. A suite editor need not independently be allowed to create scans or patch MachineConfigPools.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_compliancesuites.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/compliancesuite_types.go).

Manifest opinion: [operator editor role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/compliancesuite_editor_role.yaml) grants these edit verbs without aggregation labels. The most restrictive opinion is Escalating.

**Edit demonstration.** An administrator supplies the installed content image, as for ComplianceScan. No scan-edit grant is required for this suite-create path.

```sh
oc -n "$NS" create -f - <<EOF
apiVersion: compliance.openshift.io/v1alpha1
kind: ComplianceSuite
metadata:
  name: suite-host-proof
spec:
  autoApplyRemediations: false
  scans:
  - name: suite-host-proof-worker
    scanType: Node
    scannerType: OpenSCAP
    contentImage: "$CONTENT_IMAGE"
    content: ssg-rhcos4-ds.xml
    profile: xccdf_org.ssgproject.content_profile_moderate
    rule: xccdf_org.ssgproject.content_rule_selinux_state
    nodeSelector:
      node-role.kubernetes.io/worker: ""
EOF
```

**Opt-in alternative for edit:** save as `compliance-approved-compliancesuites-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-compliancesuites-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["compliancesuites"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-compliancesuites-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-compliancesuites-edit --clusterrole=compliance-approved-compliancesuites-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-compliancesuites-edit
```

#### compliancesuites admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/compliancesuites.compliance.openshift.io/compliancesuites.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection compliancesuites.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-compliancesuites-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-compliancesuites-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["compliancesuites"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-compliancesuites-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-compliancesuites-admin --clusterrole=compliance-approved-compliancesuites-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-compliancesuites-admin
```

#### compliancesuites view

**Escalating.** [scan-status wrapper copying](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/compliancesuite_types.go) copies the full scan status. [suite result/status synchronization](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/compliancesuite/compliancesuite_controller.go#L359-L439) publishes it. Therefore `status.result`, `status.scanStatuses[]`, errors and warnings disclose host/cluster posture using only read verbs, independently of the suite’s ability to launch scans.

**Read-only demonstration:** an administrator first runs a scan or applies a remediation targeting the cluster/hosts. A delegate with only this view grant can then read the published information; no write verb is needed.

```sh
oc -n "$NS" get compliancesuites.compliance.openshift.io -o yaml
```

**Opt-in alternative for view:** save as `compliance-approved-compliancesuites-view.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-compliancesuites-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["compliancesuites"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-compliancesuites-view.yaml
oc -n "$NS" create rolebinding compliance-approved-compliancesuites-view --clusterrole=compliance-approved-compliancesuites-view --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-compliancesuites-view
```

### customrules edit

**Escalating.** `spec.inputs[].kubernetesInputSpec` controls group, version, resource, resourceName and resourceNamespace; empty namespace can list all namespaces. `spec.expression` evaluates those inputs. [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/customrule_types.go), [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go), [SDK Kubernetes fetcher](https://github.com/ComplianceAsCode/compliance-sdk/blob/3d727931062c6fbcaa6af9b476f78f278fa028d2/pkg/fetchers/kubernetes.go#L178-L235), and [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) show that the consumer uses the scanner identity, not the requesting user’s permissions. Creation alone only validates the rule; execution requires an administrator-created or already scheduled scan/TailoredProfile selecting it. The example is a cluster node-list check, without requesting secret data.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_customrules.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/customrule_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** A scheduled CEL scan has a TailoredProfile that enables CustomRule node-inventory-proof. That fixture is set up by the administrator; this role only creates the CustomRule.

```sh
oc -n "$NS" create -f - <<'EOF'
apiVersion: compliance.openshift.io/v1alpha1
kind: CustomRule
metadata:
  name: node-inventory-proof
spec:
  id: node-inventory-proof
  title: Node inventory check
  scannerType: CEL
  checkType: Platform
  inputs:
  - name: nodes
    kubernetesInputSpec:
      apiVersion: v1
      resource: nodes
  expression: nodes.items.size() > 0
EOF
```

**Opt-in alternative for edit:** save as `compliance-approved-customrules-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-customrules-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["customrules"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-customrules-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-customrules-edit --clusterrole=compliance-approved-customrules-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-customrules-edit
```

#### customrules admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/customrules.compliance.openshift.io/customrules.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection customrules.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-customrules-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-customrules-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["customrules"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-customrules-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-customrules-admin --clusterrole=compliance-approved-customrules-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-customrules-admin
```

#### customrules view

**Escalating — prompt rules 3/4.** Matching unaggregated manifests below authorize `customrules` with `get/list/watch`; additional write verbs do not remove read coverage. The source-only analysis below does not override the manifest decision.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_customrules.yaml).

| Manifest location | Role / service account | Relevant resources | Relevant verbs | Aggregation labels | Result |
| --- | --- | --- | --- | --- | --- |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[1]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[0]` | CSV clusterPermissions: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[1]` | CSV clusterPermissions: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[0]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |

**Source comparison.** [validation-only status](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/customrule/customrule_controller.go#L46-L105) invokes [CEL structural validation](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/utils/celvalidation/validate.go); it does not execute Kubernetes input collection. Actual results go into ComplianceCheckResults via [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go). Reading the expression, input selectors and validation errors neither executes CEL nor resolves those inputs. Embedded `availableFixes` are authored proposals, not retrieved live objects. The source therefore provides no independent read-disclosure escalation for this view; the manifest rule is independently sufficient and is the controlling, more restrictive opinion.

**Escalation path and commands.** If this static view permission were aggregated into the standard namespace `view` role, a user bound only to that namespace role would gain `customrules` reads without the explicit resource grant required by the unaggregated manifests. Against an administrator-provided fixture in a watched namespace, the commands below demonstrate the gained authorization and read. No edit permission, scan creation or controller execution is attributed to this view role. They are documentation, not commands executed against a cluster.

```sh
# As the namespace viewer, before any explicit resource grant:
oc auth can-i get customrules.compliance.openshift.io -n "$NS"
oc auth can-i list customrules.compliance.openshift.io -n "$NS"
oc auth can-i watch customrules.compliance.openshift.io -n "$NS"
# These should be no in the isolated fixture without other grants.
# After the administrator explicitly grants the alternative below,
# or if the role had been incorrectly aggregated, the reads succeed:
oc -n "$NS" get customrules.compliance.openshift.io -o yaml
```

**Opt-in alternative:** save as `compliance-approved-customrules-view.yaml`. A cluster administrator may choose this explicit delegation while keeping automatic aggregation disabled.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-customrules-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["customrules"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-customrules-view.yaml
oc -n "$NS" create rolebinding compliance-approved-customrules-view --clusterrole=compliance-approved-customrules-view --user="$DELEGATE"
# Verify as the delegate using the read commands above.
# To revoke:
# oc -n "$NS" delete rolebinding compliance-approved-customrules-view
```

### profilebundles edit

**Escalating.** `spec.contentImage`, `contentFile` and `celContentFile` control the parser’s image and input paths. [profile parser Deployment](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/profilebundle/profilebundle_controller.go#L463-L630) creates that Deployment in `GetComplianceOperatorNamespace()` even when the bundle belongs to another watched namespace. `contentCopyCommand` interpolates the paths into `sh -c` ([content copy and parser arguments](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/profilebundle/profilebundle_controller.go#L403-L431)); this is a command input, not only descriptive metadata. [ImageStreamTag resolution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/profilebundle/profilebundle_controller.go#L326-L364) can also read a selected tag in another namespace. The resulting profiles/rules feed the privileged scanning path. This classification does not depend on the parser pod itself being privileged.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_profilebundles.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/profilebundle_types.go).

Manifest opinion: [operator editor role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profilebundle_editor_role.yaml) grants these edit verbs without aggregation labels. The most restrictive opinion is Escalating.

**Edit demonstration.** Use a watched namespace different from openshift-compliance and an administrator-approved content image. The parser must be configured with the normal operator RBAC.

```sh
oc -n "$NS" create -f - <<EOF
apiVersion: compliance.openshift.io/v1alpha1
kind: ProfileBundle
metadata:
  name: parser-proof
spec:
  contentImage: "$CONTENT_IMAGE"
  contentFile: ssg-rhcos4-ds.xml
EOF
# Administrator observes creation outside the originating namespace:
oc -n openshift-compliance get deployment "parser-proof-${NS}-pp" -o yaml
```

**Opt-in alternative for edit:** save as `compliance-approved-profilebundles-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-profilebundles-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["profilebundles"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-profilebundles-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-profilebundles-edit --clusterrole=compliance-approved-profilebundles-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-profilebundles-edit
```

#### profilebundles admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/profilebundles.compliance.openshift.io/profilebundles.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection profilebundles.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-profilebundles-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-profilebundles-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["profilebundles"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-profilebundles-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-profilebundles-admin --clusterrole=compliance-approved-profilebundles-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-profilebundles-admin
```

#### profilebundles view

**Escalating — prompt rules 3/4.** Matching unaggregated manifests below authorize `profilebundles` with `get/list/watch`; additional write verbs do not remove read coverage. The source-only analysis below does not override the manifest decision.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_profilebundles.yaml).

| Manifest location | Role / service account | Relevant resources | Relevant verbs | Aggregation labels | Result |
| --- | --- | --- | --- | --- | --- |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[1]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[2]` | CSV permissions: `profileparser` | `profilebundles`, `profilebundles/finalizers`, `profilebundles/status` | `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[1]` | CSV clusterPermissions: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/profilebundle-editor-role_rbac.authorization.k8s.io_v1_clusterrole.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/profilebundle-editor-role_rbac.authorization.k8s.io_v1_clusterrole.yaml) | ClusterRole: `profilebundle-editor-role` | `profilebundles` | `create`, `delete`, `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/profilebundle-viewer-role_rbac.authorization.k8s.io_v1_clusterrole.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/profilebundle-viewer-role_rbac.authorization.k8s.io_v1_clusterrole.yaml) | ClusterRole: `profilebundle-viewer-role` | `profilebundles` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/profilebundle_editor_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/profilebundle_editor_role.yaml) | ClusterRole: `profilebundle-editor-role` | `profilebundles` | `create`, `delete`, `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/profilebundle_viewer_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/profilebundle_viewer_role.yaml) | ClusterRole: `profilebundle-viewer-role` | `profilebundles` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/profileparser_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/profileparser_role.yaml) | Role: `profileparser` | `profilebundles`, `profilebundles/finalizers`, `profilebundles/status` | `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[0]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[6]` | CSV permissions: `profileparser` | `profilebundles`, `profilebundles/finalizers`, `profilebundles/status` | `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/profilebundle_editor_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profilebundle_editor_role.yaml) | ClusterRole: `profilebundle-editor-role` | `profilebundles` | `create`, `delete`, `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/profilebundle_viewer_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profilebundle_viewer_role.yaml) | ClusterRole: `profilebundle-viewer-role` | `profilebundles` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/profileparser_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) | Role: `profileparser` | `profilebundles`, `profilebundles/finalizers`, `profilebundles/status` | `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |

**Source comparison.** [parser status updates](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/profileparser.go) writes parse errors and readiness; [bundle status handling](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/profilebundle/profilebundle_controller.go#L130-L246) reports image/parsing problems. These are content-processing diagnostics, not host findings or an image pull credential. Reading a reference does not fetch its ImageStreamTag or execute the parser. Runtime scan results are separate resources. The source therefore provides no independent read-disclosure escalation for this view; the manifest rule is independently sufficient and is the controlling, more restrictive opinion.

**Escalation path and commands.** If this static view permission were aggregated into the standard namespace `view` role, a user bound only to that namespace role would gain `profilebundles` reads without the explicit resource grant required by the unaggregated manifests. Against an administrator-provided fixture in a watched namespace, the commands below demonstrate the gained authorization and read. No edit permission, scan creation or controller execution is attributed to this view role. They are documentation, not commands executed against a cluster.

```sh
# As the namespace viewer, before any explicit resource grant:
oc auth can-i get profilebundles.compliance.openshift.io -n "$NS"
oc auth can-i list profilebundles.compliance.openshift.io -n "$NS"
oc auth can-i watch profilebundles.compliance.openshift.io -n "$NS"
# These should be no in the isolated fixture without other grants.
# After the administrator explicitly grants the alternative below,
# or if the role had been incorrectly aggregated, the reads succeed:
oc -n "$NS" get profilebundles.compliance.openshift.io -o yaml
```

**Opt-in alternative:** save as `compliance-approved-profilebundles-view.yaml`. A cluster administrator may choose this explicit delegation while keeping automatic aggregation disabled.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-profilebundles-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["profilebundles"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-profilebundles-view.yaml
oc -n "$NS" create rolebinding compliance-approved-profilebundles-view --clusterrole=compliance-approved-profilebundles-view --user="$DELEGATE"
# Verify as the delegate using the read commands above.
# To revoke:
# oc -n "$NS" delete rolebinding compliance-approved-profilebundles-view
```

### profiles edit

**Escalating.** `rules[]`, `id`, `values[]`, product/scanner annotations and ProfileBundle ownership determine scan input. [Profile-to-CEL-rule loading](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go#L716-L755) reads current rules for a referenced Profile; [profile data copied into scans](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L525-L597) handles OpenSCAP profile selection and content. Editing an in-use profile can select a cluster-reading rule on the next scan. [operand profileparser role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) has create/update/delete but no patch for profiles; the static edit role adds patch and lacks the operand’s aggregation restriction. `title`, `description` and `version` alone are descriptive.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_profiles.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/profile_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** The administrator supplies an existing Profile named reviewed-profile used by a scheduled CEL scan, plus a same-namespace CEL Rule node-inventory-proof whose inputs list nodes. The caller needs only Profile patch permission.

```sh
curl --fail-with-body --silent --show-error --request PATCH \
  --header 'Content-Type: application/merge-patch+json' \
  "http://127.0.0.1:8001/apis/compliance.openshift.io/v1alpha1/namespaces/$NS/profiles/reviewed-profile" \
  --data '{"rules":["node-inventory-proof"]}'
# On the next scheduled scan, the scanner loads this rule using its cluster-reader permissions.
```

**Opt-in alternative for edit:** save as `compliance-approved-profiles-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-profiles-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["profiles"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-profiles-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-profiles-edit --clusterrole=compliance-approved-profiles-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-profiles-edit
```

#### profiles admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/profiles.compliance.openshift.io/profiles.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection profiles.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-profiles-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-profiles-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["profiles"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-profiles-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-profiles-admin --clusterrole=compliance-approved-profiles-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-profiles-admin
```

#### profiles view

**Escalating — prompt rules 3/4.** Matching unaggregated manifests below authorize `profiles` with `get/list/watch`; additional write verbs do not remove read coverage. The source-only analysis below does not override the manifest decision.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_profiles.yaml).

| Manifest location | Role / service account | Relevant resources | Relevant verbs | Aggregation labels | Result |
| --- | --- | --- | --- | --- | --- |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[1]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[2]` | CSV permissions: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[0]` | CSV clusterPermissions: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[1]` | CSV clusterPermissions: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/profileparser_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/profileparser_role.yaml) | Role: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[0]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[6]` | CSV permissions: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/profileparser_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) | Role: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |

**Source comparison.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/profile_types.go) contains only benchmark metadata and references. [content-to-profile parsing](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/profileparser/profileparser.go) creates these from supplied content, while [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go) writes evaluated results separately. Reading `rules`/`values` does not follow those references or execute any check. The source therefore provides no independent read-disclosure escalation for this view; the manifest rule is independently sufficient and is the controlling, more restrictive opinion.

**Escalation path and commands.** If this static view permission were aggregated into the standard namespace `view` role, a user bound only to that namespace role would gain `profiles` reads without the explicit resource grant required by the unaggregated manifests. Against an administrator-provided fixture in a watched namespace, the commands below demonstrate the gained authorization and read. No edit permission, scan creation or controller execution is attributed to this view role. They are documentation, not commands executed against a cluster.

```sh
# As the namespace viewer, before any explicit resource grant:
oc auth can-i get profiles.compliance.openshift.io -n "$NS"
oc auth can-i list profiles.compliance.openshift.io -n "$NS"
oc auth can-i watch profiles.compliance.openshift.io -n "$NS"
# These should be no in the isolated fixture without other grants.
# After the administrator explicitly grants the alternative below,
# or if the role had been incorrectly aggregated, the reads succeed:
oc -n "$NS" get profiles.compliance.openshift.io -o yaml
```

**Opt-in alternative:** save as `compliance-approved-profiles-view.yaml`. A cluster administrator may choose this explicit delegation while keeping automatic aggregation disabled.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-profiles-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["profiles"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-profiles-view.yaml
oc -n "$NS" create rolebinding compliance-approved-profiles-view --clusterrole=compliance-approved-profiles-view --user="$DELEGATE"
# Verify as the delegate using the read commands above.
# To revoke:
# oc -n "$NS" delete rolebinding compliance-approved-profiles-view
```

### rules edit

**Escalating.** `inputs[]`, `expression`, `scannerType` and `checkType` are executable scan configuration; `availableFixes[].fixObject` is embedded remediation content. [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/rule_types.go), [Rule loading](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go#L630-L782), [SDK Kubernetes fetcher](https://github.com/ComplianceAsCode/compliance-sdk/blob/3d727931062c6fbcaa6af9b476f78f278fa028d2/pkg/fetchers/kubernetes.go#L178-L235) and [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) establish the cluster/cross-namespace read path for a Rule selected by an existing scan. The extra `patch` permission compared with [profileparser Role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) independently triggers the prompt’s extra-verb rule. Do not assume editing an unused rule immediately launches a scan.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_rules.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/rule_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** The administrator supplies an existing CEL Rule reviewed-rule selected by a scheduled CEL Profile. The patch changes only that Rule; the next scheduled scan executes it.

```sh
curl --fail-with-body --silent --show-error --request PATCH \
  --header 'Content-Type: application/merge-patch+json' \
  "http://127.0.0.1:8001/apis/compliance.openshift.io/v1alpha1/namespaces/$NS/rules/reviewed-rule" \
  --data '{"scannerType":"CEL","checkType":"Platform","inputs":[{"name":"nodes","kubernetesInputSpec":{"apiVersion":"v1","resource":"nodes"}}],"expression":"nodes.items.size() > 0"}'
```

**Opt-in alternative for edit:** save as `compliance-approved-rules-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-rules-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["rules"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-rules-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-rules-edit --clusterrole=compliance-approved-rules-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-rules-edit
```

#### rules admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/rules.compliance.openshift.io/rules.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection rules.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-rules-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-rules-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["rules"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-rules-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-rules-admin --clusterrole=compliance-approved-rules-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-rules-admin
```

#### rules view

**Escalating — prompt rules 3/4.** Matching unaggregated manifests below authorize `rules` with `get/list/watch`; additional write verbs do not remove read coverage. The narrower remediation-aggregator entries also trigger the extra-verb clauses: `get/watch` exceed its `list` grant. The source-only analysis below does not override the manifest decision.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_rules.yaml).

| Manifest location | Role / service account | Relevant resources | Relevant verbs | Aggregation labels | Result |
| --- | --- | --- | --- | --- | --- |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[1]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[2]` | CSV permissions: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[3]` | CSV permissions: `remediation-aggregator` | `rules` | `list` | None | Escalating: static view adds get, watch |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[0]` | CSV clusterPermissions: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[1]` | CSV clusterPermissions: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/profileparser_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/profileparser_role.yaml) | Role: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/remediation_aggregator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/remediation_aggregator_role.yaml) | Role: `remediation-aggregator` | `rules` | `list` | None | Escalating: static view adds get, watch |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[0]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[4]` | CSV permissions: `remediation-aggregator` | `rules` | `list` | None | Escalating: static view adds get, watch |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[6]` | CSV permissions: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/profileparser_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) | Role: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/remediation_aggregator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/remediation_aggregator_role.yaml) | Role: `remediation-aggregator` | `rules` | `list` | None | Escalating: static view adds get, watch |

**Source comparison.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/rule_types.go) defines the expression, input selectors and proposed fix objects. [content rule parsing](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/profileparser/profileparser.go) / [CEL content import](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/profileparser/cel_content.go) populate definitions. [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go) writes results to ComplianceCheckResults. A view grant cannot evaluate the expression, apply a proposed fix, or dereference the named inputs. The source therefore provides no independent read-disclosure escalation for this view; the manifest rule is independently sufficient and is the controlling, more restrictive opinion.

**Escalation path and commands.** If this static view permission were aggregated into the standard namespace `view` role, a user bound only to that namespace role would gain `rules` reads without the explicit resource grant required by the unaggregated manifests. Against an administrator-provided fixture in a watched namespace, the commands below demonstrate the gained authorization and read. No edit permission, scan creation or controller execution is attributed to this view role. They are documentation, not commands executed against a cluster.

```sh
# As the namespace viewer, before any explicit resource grant:
oc auth can-i get rules.compliance.openshift.io -n "$NS"
oc auth can-i list rules.compliance.openshift.io -n "$NS"
oc auth can-i watch rules.compliance.openshift.io -n "$NS"
# These should be no in the isolated fixture without other grants.
# After the administrator explicitly grants the alternative below,
# or if the role had been incorrectly aggregated, the reads succeed:
oc -n "$NS" get rules.compliance.openshift.io -o yaml
```

**Opt-in alternative:** save as `compliance-approved-rules-view.yaml`. A cluster administrator may choose this explicit delegation while keeping automatic aggregation disabled.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-rules-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["rules"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-rules-view.yaml
oc -n "$NS" create rolebinding compliance-approved-rules-view --clusterrole=compliance-approved-rules-view --user="$DELEGATE"
# Verify as the delegate using the read commands above.
# To revoke:
# oc -n "$NS" delete rolebinding compliance-approved-rules-view
```

### scansettingbindings edit

**Escalating.** `profiles[].name/kind/apiGroup` and `settingsRef.name/kind/apiGroup` select inputs for [binding reconciliation and scan generation](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L103-L305). [settings copied to suites and node selectors](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L331-L421) transfers settings to generated scans, which reach [scan pod construction](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/compliancescan/scan.go#L90-L352) and [remediation execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/complianceremediation/complianceremediation_controller.go#L194-L262). Local reference resolution does not constrain the authority of the resulting scan. The generic reference fallback can also perform reads before type validation ([reference resolution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L812-L880)); the demonstrated path uses ordinary supported Profile/ScanSetting references.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_scansettingbindings.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/scansettingbinding_types.go).

Manifest opinion: [operator editor role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/scansettingbinding_editor_role.yaml) grants these edit verbs without aggregation labels. The most restrictive opinion is Escalating.

**Edit demonstration.** The administrator supplies a valid parsed rhcos4-moderate Profile and default ScanSetting in the same watched namespace; its settings select worker nodes. This role needs no create permission for ComplianceSuite or ComplianceScan.

```sh
oc -n "$NS" create -f - <<'EOF'
apiVersion: compliance.openshift.io/v1alpha1
kind: ScanSettingBinding
metadata:
  name: binding-host-proof
profiles:
- name: rhcos4-moderate
  kind: Profile
  apiGroup: compliance.openshift.io/v1alpha1
settingsRef:
  name: default
  kind: ScanSetting
  apiGroup: compliance.openshift.io/v1alpha1
EOF
```

**Opt-in alternative for edit:** save as `compliance-approved-scansettingbindings-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-scansettingbindings-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["scansettingbindings"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-scansettingbindings-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-scansettingbindings-edit --clusterrole=compliance-approved-scansettingbindings-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-scansettingbindings-edit
```

#### scansettingbindings admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/scansettingbindings.compliance.openshift.io/scansettingbindings.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection scansettingbindings.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-scansettingbindings-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-scansettingbindings-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["scansettingbindings"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-scansettingbindings-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-scansettingbindings-admin --clusterrole=compliance-approved-scansettingbindings-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-scansettingbindings-admin
```

#### scansettingbindings view

**Escalating — prompt rules 3/4.** Matching unaggregated manifests below authorize `scansettingbindings` with `get/list/watch`; additional write verbs do not remove read coverage. The source-only analysis below does not override the manifest decision.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_scansettingbindings.yaml).

| Manifest location | Role / service account | Relevant resources | Relevant verbs | Aggregation labels | Result |
| --- | --- | --- | --- | --- | --- |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[1]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[0]` | CSV clusterPermissions: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[1]` | CSV clusterPermissions: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/scansettingbinding-editor-role_rbac.authorization.k8s.io_v1_clusterrole.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/scansettingbinding-editor-role_rbac.authorization.k8s.io_v1_clusterrole.yaml) | ClusterRole: `scansettingbinding-editor-role` | `scansettingbindings` | `create`, `delete`, `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/scansettingbinding-viewer-role_rbac.authorization.k8s.io_v1_clusterrole.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/scansettingbinding-viewer-role_rbac.authorization.k8s.io_v1_clusterrole.yaml) | ClusterRole: `scansettingbinding-viewer-role` | `scansettingbindings` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/scansettingbinding_editor_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/scansettingbinding_editor_role.yaml) | ClusterRole: `scansettingbinding-editor-role` | `scansettingbindings` | `create`, `delete`, `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/scansettingbinding_viewer_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/scansettingbinding_viewer_role.yaml) | ClusterRole: `scansettingbinding-viewer-role` | `scansettingbindings` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[0]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/scansettingbinding_editor_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/scansettingbinding_editor_role.yaml) | ClusterRole: `scansettingbinding-editor-role` | `scansettingbindings` | `create`, `delete`, `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/scansettingbinding_viewer_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/scansettingbinding_viewer_role.yaml) | ClusterRole: `scansettingbinding-viewer-role` | `scansettingbindings` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |

**Source comparison.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/scansettingbinding_types.go) and [binding reconciliation and scan generation](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L103-L305) show `status` contains binding conditions, phase and a typed local output reference. It does not copy the suite’s compliance status or result payload. Reading that output reference grants no right to read the referenced suite. The source therefore provides no independent read-disclosure escalation for this view; the manifest rule is independently sufficient and is the controlling, more restrictive opinion.

**Escalation path and commands.** If this static view permission were aggregated into the standard namespace `view` role, a user bound only to that namespace role would gain `scansettingbindings` reads without the explicit resource grant required by the unaggregated manifests. Against an administrator-provided fixture in a watched namespace, the commands below demonstrate the gained authorization and read. No edit permission, scan creation or controller execution is attributed to this view role. They are documentation, not commands executed against a cluster.

```sh
# As the namespace viewer, before any explicit resource grant:
oc auth can-i get scansettingbindings.compliance.openshift.io -n "$NS"
oc auth can-i list scansettingbindings.compliance.openshift.io -n "$NS"
oc auth can-i watch scansettingbindings.compliance.openshift.io -n "$NS"
# These should be no in the isolated fixture without other grants.
# After the administrator explicitly grants the alternative below,
# or if the role had been incorrectly aggregated, the reads succeed:
oc -n "$NS" get scansettingbindings.compliance.openshift.io -o yaml
```

**Opt-in alternative:** save as `compliance-approved-scansettingbindings-view.yaml`. A cluster administrator may choose this explicit delegation while keeping automatic aggregation disabled.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-scansettingbindings-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["scansettingbindings"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-scansettingbindings-view.yaml
oc -n "$NS" create rolebinding compliance-approved-scansettingbindings-view --clusterrole=compliance-approved-scansettingbindings-view --user="$DELEGATE"
# Verify as the delegate using the read commands above.
# To revoke:
# oc -n "$NS" delete rolebinding compliance-approved-scansettingbindings-view
```

### scansettings edit

**Escalating.** Root-level `roles`, `autoApplyRemediations`, `autoUpdateRemediations`, `schedule`, `suspend` and embedded scan/storage settings are copied into suites/scans by [settings copied to suites and node selectors](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L331-L421). [ScanSetting watch](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L68-L78) requeues referencing bindings on a setting change. Selecting `@all` expands node coverage; enabling automatic remediation can drive [remediation execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/complianceremediation/complianceremediation_controller.go#L194-L262). This requires a referencing binding; an unused ScanSetting is not an independently executing workload.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_scansettings.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/scansetting_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** The administrator provides a ScanSetting named reviewed-setting already referenced by a binding with a node profile. Patching it requeues that binding.

```sh
curl --fail-with-body --silent --show-error --request PATCH \
  --header 'Content-Type: application/merge-patch+json' \
  "http://127.0.0.1:8001/apis/compliance.openshift.io/v1alpha1/namespaces/$NS/scansettings/reviewed-setting" \
  --data '{"roles":["@all"],"suspend":false}'
# The referencing binding regenerates scans with no role-based node selector.
```

**Opt-in alternative for edit:** save as `compliance-approved-scansettings-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-scansettings-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["scansettings"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-scansettings-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-scansettings-edit --clusterrole=compliance-approved-scansettings-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-scansettings-edit
```

#### scansettings admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/scansettings.compliance.openshift.io/scansettings.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection scansettings.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-scansettings-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-scansettings-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["scansettings"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-scansettings-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-scansettings-admin --clusterrole=compliance-approved-scansettings-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-scansettings-admin
```

#### scansettings view

**Escalating — prompt rules 3/4.** Matching unaggregated manifests below authorize `scansettings` with `get/list/watch`; additional write verbs do not remove read coverage. The source-only analysis below does not override the manifest decision.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_scansettings.yaml).

| Manifest location | Role / service account | Relevant resources | Relevant verbs | Aggregation labels | Result |
| --- | --- | --- | --- | --- | --- |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[1]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[0]` | CSV clusterPermissions: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[1]` | CSV clusterPermissions: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[0]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |

**Source comparison.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/scansetting_types.go), [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/compliancescan_types.go) and [settings copied to suites and node selectors](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L331-L421) show configuration is copied out, not populated with node state or result data. `httpsProxy` is an authored URL; no proxy Secret is fetched into this resource. Role/node/storage-class names express requested targets. Read verbs do not resolve these targets or create scan pods. The source therefore provides no independent read-disclosure escalation for this view; the manifest rule is independently sufficient and is the controlling, more restrictive opinion.

**Escalation path and commands.** If this static view permission were aggregated into the standard namespace `view` role, a user bound only to that namespace role would gain `scansettings` reads without the explicit resource grant required by the unaggregated manifests. Against an administrator-provided fixture in a watched namespace, the commands below demonstrate the gained authorization and read. No edit permission, scan creation or controller execution is attributed to this view role. They are documentation, not commands executed against a cluster.

```sh
# As the namespace viewer, before any explicit resource grant:
oc auth can-i get scansettings.compliance.openshift.io -n "$NS"
oc auth can-i list scansettings.compliance.openshift.io -n "$NS"
oc auth can-i watch scansettings.compliance.openshift.io -n "$NS"
# These should be no in the isolated fixture without other grants.
# After the administrator explicitly grants the alternative below,
# or if the role had been incorrectly aggregated, the reads succeed:
oc -n "$NS" get scansettings.compliance.openshift.io -o yaml
```

**Opt-in alternative:** save as `compliance-approved-scansettings-view.yaml`. A cluster administrator may choose this explicit delegation while keeping automatic aggregation disabled.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-scansettings-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["scansettings"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-scansettings-view.yaml
oc -n "$NS" create rolebinding compliance-approved-scansettings-view --clusterrole=compliance-approved-scansettings-view --user="$DELEGATE"
# Verify as the delegate using the read commands above.
# To revoke:
# oc -n "$NS" delete rolebinding compliance-approved-scansettings-view
```

### tailoredprofiles edit

**Escalating.** `spec.extends`, `enableRules[]`, `disableRules[]`, `manualRules[]` and `setValues[]` control selected checks and parameters. [tailoring and same-namespace resolution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/tailoredprofile/tailoredprofile_controller.go) resolves references in the same namespace and emits tailoring data; [TailoredProfile watch](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L68-L78) and [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go) carry the selection into privileged scans. Enabling a CustomRule whose inputs select nodes or another namespace changes what the scanner reads. This is conditional on a referencing binding/scan, not arbitrary workload creation by an unused TailoredProfile.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_tailoredprofiles.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/tailoredprofile_types.go).

Manifest opinion: [operator editor role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/tailoredprofile_editor_role.yaml) grants these edit verbs without aggregation labels. The most restrictive opinion is Escalating.

**Edit demonstration.** The administrator supplies a TailoredProfile reviewed-tailoring already bound to a CEL scan and a same-namespace CustomRule node-inventory-proof that reads nodes. Only TailoredProfile patch is needed for the change below.

```sh
curl --fail-with-body --silent --show-error --request PATCH \
  --header 'Content-Type: application/merge-patch+json' \
  "http://127.0.0.1:8001/apis/compliance.openshift.io/v1alpha1/namespaces/$NS/tailoredprofiles/reviewed-tailoring" \
  --data '{"spec":{"enableRules":[{"name":"node-inventory-proof","kind":"CustomRule","rationale":"Review cluster node inventory"}]}}'
```

**Opt-in alternative for edit:** save as `compliance-approved-tailoredprofiles-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-tailoredprofiles-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["tailoredprofiles"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-tailoredprofiles-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-tailoredprofiles-edit --clusterrole=compliance-approved-tailoredprofiles-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-tailoredprofiles-edit
```

#### tailoredprofiles admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/tailoredprofiles.compliance.openshift.io/tailoredprofiles.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection tailoredprofiles.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-tailoredprofiles-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-tailoredprofiles-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["tailoredprofiles"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-tailoredprofiles-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-tailoredprofiles-admin --clusterrole=compliance-approved-tailoredprofiles-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-tailoredprofiles-admin
```

#### tailoredprofiles view

**Escalating — prompt rules 3/4.** Matching unaggregated manifests below authorize `tailoredprofiles` with `get/list/watch`; additional write verbs do not remove read coverage. The narrower remediation-aggregator entries also trigger the extra-verb clauses: `list/watch` exceed its `get` grant. The source-only analysis below does not override the manifest decision.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_tailoredprofiles.yaml).

| Manifest location | Role / service account | Relevant resources | Relevant verbs | Aggregation labels | Result |
| --- | --- | --- | --- | --- | --- |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[1]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[3]` | CSV permissions: `remediation-aggregator` | `tailoredprofiles` | `get` | None | Escalating: static view adds list, watch |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[0]` | CSV clusterPermissions: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[1]` | CSV clusterPermissions: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/tailoredprofile-editor-role_rbac.authorization.k8s.io_v1_clusterrole.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/tailoredprofile-editor-role_rbac.authorization.k8s.io_v1_clusterrole.yaml) | ClusterRole: `tailoredprofile-editor-role` | `tailoredprofiles` | `create`, `delete`, `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/tailoredprofile-viewer-role_rbac.authorization.k8s.io_v1_clusterrole.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/tailoredprofile-viewer-role_rbac.authorization.k8s.io_v1_clusterrole.yaml) | ClusterRole: `tailoredprofile-viewer-role` | `tailoredprofiles` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/remediation_aggregator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/remediation_aggregator_role.yaml) | Role: `remediation-aggregator` | `tailoredprofiles` | `get` | None | Escalating: static view adds list, watch |
| [config/helm/templates/tailoredprofile_editor_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/tailoredprofile_editor_role.yaml) | ClusterRole: `tailoredprofile-editor-role` | `tailoredprofiles` | `create`, `delete`, `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/tailoredprofile_viewer_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/tailoredprofile_viewer_role.yaml) | ClusterRole: `tailoredprofile-viewer-role` | `tailoredprofiles` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[0]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[4]` | CSV permissions: `remediation-aggregator` | `tailoredprofiles` | `get` | None | Escalating: static view adds list, watch |
| [config/rbac/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/remediation_aggregator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/remediation_aggregator_role.yaml) | Role: `remediation-aggregator` | `tailoredprofiles` | `get` | None | Escalating: static view adds list, watch |
| [config/rbac/tailoredprofile_editor_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/tailoredprofile_editor_role.yaml) | ClusterRole: `tailoredprofile-editor-role` | `tailoredprofiles` | `create`, `delete`, `get`, `list`, `patch`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/tailoredprofile_viewer_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/tailoredprofile_viewer_role.yaml) | ClusterRole: `tailoredprofile-viewer-role` | `tailoredprofiles` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |

**Source comparison.** [tailoring and same-namespace resolution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/tailoredprofile/tailoredprofile_controller.go) writes `status.id`, `outputRef`, `state`, `errorMessage` and `warnings` about local rule/variable validation and generated tailoring, not scan outcomes. `outputRef.namespace` names where the local output ConfigMap was written; it does not disclose its contents or grant access. [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/tailoredprofile_types.go) and [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go) distinguish this configuration from actual ComplianceCheckResults. The source therefore provides no independent read-disclosure escalation for this view; the manifest rule is independently sufficient and is the controlling, more restrictive opinion.

**Escalation path and commands.** If this static view permission were aggregated into the standard namespace `view` role, a user bound only to that namespace role would gain `tailoredprofiles` reads without the explicit resource grant required by the unaggregated manifests. Against an administrator-provided fixture in a watched namespace, the commands below demonstrate the gained authorization and read. No edit permission, scan creation or controller execution is attributed to this view role. They are documentation, not commands executed against a cluster.

```sh
# As the namespace viewer, before any explicit resource grant:
oc auth can-i get tailoredprofiles.compliance.openshift.io -n "$NS"
oc auth can-i list tailoredprofiles.compliance.openshift.io -n "$NS"
oc auth can-i watch tailoredprofiles.compliance.openshift.io -n "$NS"
# These should be no in the isolated fixture without other grants.
# After the administrator explicitly grants the alternative below,
# or if the role had been incorrectly aggregated, the reads succeed:
oc -n "$NS" get tailoredprofiles.compliance.openshift.io -o yaml
```

**Opt-in alternative:** save as `compliance-approved-tailoredprofiles-view.yaml`. A cluster administrator may choose this explicit delegation while keeping automatic aggregation disabled.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-tailoredprofiles-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["tailoredprofiles"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-tailoredprofiles-view.yaml
oc -n "$NS" create rolebinding compliance-approved-tailoredprofiles-view --clusterrole=compliance-approved-tailoredprofiles-view --user="$DELEGATE"
# Verify as the delegate using the read commands above.
# To revoke:
# oc -n "$NS" delete rolebinding compliance-approved-tailoredprofiles-view
```

### variables edit

**Escalating.** [profileparser permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) grants create/update/delete for variables, but not patch, and has no aggregation labels. Therefore prompt rules 3/4 require Escalating. Source alone is less restrictive: [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/variable_types.go) validates typed values; [XML value serialization](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/xccdf/tailoring.go#L207-L218) treats values as character data, and [local variable loading](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go#L785-L830) supplies them as scanner parameters. Changing an in-use default changes check thresholds; no independent namespace escape from Variable data alone was established. This is an explicit manifest/extra-verb decision, not a fabricated arbitrary-code-execution claim.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_variables.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/variable_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** The administrator supplies an existing string Variable reviewed-variable. This demonstrates the exact extra permission rejected by the operand policy; it is not claimed to be a standalone runtime namespace escape.

```sh
oc auth can-i patch variables.compliance.openshift.io -n "$NS"
curl --fail-with-body --silent --show-error --request PATCH \
  --header 'Content-Type: application/merge-patch+json' \
  "http://127.0.0.1:8001/apis/compliance.openshift.io/v1alpha1/namespaces/$NS/variables/reviewed-variable" \
  --data '{"value":"review-value"}'
```

**Opt-in alternative for edit:** save as `compliance-approved-variables-edit.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-variables-edit
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["variables"]
  verbs: ["create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-variables-edit.yaml
oc -n "$NS" create rolebinding compliance-approved-variables-edit --clusterrole=compliance-approved-variables-edit --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-variables-edit
```

#### variables admin

**Escalating.** The [original admin role](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/compliance-operator/variables.compliance.openshift.io/variables.compliance.openshift.io-v1alpha1-admin.yaml) grants `*` verbs. It includes the edit path above and any read disclosure below. The wildcard also authorizes `deletecollection`, beyond the edit/view grants. The following authorization check demonstrates that excess without deleting resources; the edit example above demonstrates the resource-specific effect. For Variable, the conclusion remains policy-based as explicitly explained above.

```sh
oc auth can-i deletecollection variables.compliance.openshift.io -n "$NS"
```

**Opt-in alternative for admin:** save as `compliance-approved-variables-admin.yaml`.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-variables-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["variables"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-variables-admin.yaml
oc -n "$NS" create rolebinding compliance-approved-variables-admin --clusterrole=compliance-approved-variables-admin --user="$DELEGATE"
# To revoke this explicit delegation:
# oc -n "$NS" delete rolebinding compliance-approved-variables-admin
```

#### variables view

**Escalating — prompt rules 3/4.** Matching unaggregated manifests below authorize `variables` with `get/list/watch`; additional write verbs do not remove read coverage. The source-only analysis below does not override the manifest decision.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_variables.yaml).

| Manifest location | Role / service account | Relevant resources | Relevant verbs | Aggregation labels | Result |
| --- | --- | --- | --- | --- | --- |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[1]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[2]` | CSV permissions: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[0]` | CSV clusterPermissions: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [bundle/manifests/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.clusterPermissions[1]` | CSV clusterPermissions: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/helm/templates/profileparser_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm/templates/profileparser_role.yaml) | Role: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[0]` | CSV permissions: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/manifests/bases/compliance-operator.clusterserviceversion.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/manifests/bases/compliance-operator.clusterserviceversion.yaml)<br>`spec.install.spec.permissions[6]` | CSV permissions: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/api_resource_collector_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) | ClusterRole: `api-resource-collector` | `compliancescans`, `compliancesuites`, `customrules`, `profiles`, `rules`, `scansettingbindings`, `scansettings`, `tailoredprofiles`, `variables` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_cluster_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_cluster_role.yaml) | ClusterRole: `compliance-operator` | `*` | `get`, `list`, `watch` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/operator_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) | Role: `compliance-operator` | `*` | `*` | None | Escalating: covers get/list/watch; no aggregation |
| [config/rbac/profileparser_role.yaml](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) | Role: `profileparser` | `profiles`, `rules`, `variables` | `create`, `delete`, `get`, `list`, `update`, `watch` | None | Escalating: covers get/list/watch; no aggregation |

**Source comparison.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/variable_types.go), [content variable import](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/profileparser/profileparser.go) and [variable consumption](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go#L785-L830) show these are content defaults or authored tuning values. Reads do not evaluate checks or access host state. There is no observed-status/result field and no Secret-reference resolution into `value`. The source therefore provides no independent read-disclosure escalation for this view; the manifest rule is independently sufficient and is the controlling, more restrictive opinion.

**Escalation path and commands.** If this static view permission were aggregated into the standard namespace `view` role, a user bound only to that namespace role would gain `variables` reads without the explicit resource grant required by the unaggregated manifests. Against an administrator-provided fixture in a watched namespace, the commands below demonstrate the gained authorization and read. No edit permission, scan creation or controller execution is attributed to this view role. They are documentation, not commands executed against a cluster.

```sh
# As the namespace viewer, before any explicit resource grant:
oc auth can-i get variables.compliance.openshift.io -n "$NS"
oc auth can-i list variables.compliance.openshift.io -n "$NS"
oc auth can-i watch variables.compliance.openshift.io -n "$NS"
# These should be no in the isolated fixture without other grants.
# After the administrator explicitly grants the alternative below,
# or if the role had been incorrectly aggregated, the reads succeed:
oc -n "$NS" get variables.compliance.openshift.io -o yaml
```

**Opt-in alternative:** save as `compliance-approved-variables-view.yaml`. A cluster administrator may choose this explicit delegation while keeping automatic aggregation disabled.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: compliance-approved-variables-view
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["compliance.openshift.io"]
  resources: ["variables"]
  verbs: ["get", "list", "watch"]
```

```sh
# Cluster administrator:
oc create -f compliance-approved-variables-view.yaml
oc -n "$NS" create rolebinding compliance-approved-variables-view --clusterrole=compliance-approved-variables-view --user="$DELEGATE"
# Verify as the delegate using the read commands above.
# To revoke:
# oc -n "$NS" delete rolebinding compliance-approved-variables-view
```

## Safe

None. All 36 roles are Escalating under the literal prompt. No aggregation labels remain.

## Cluster-scoped CRDs left unchanged

None. Every one of the 12 CRD directories maps to a CRD definition with `spec.scope: Namespaced` in [the inspected CRD definitions](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases). All 36 roles were classified; no cluster-scoped role was modified.

## Owners

[Operator OWNERS](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/OWNERS) lists the same approvers and reviewers: `jhrozek`, `mrogers950`, `xiaojiey`, `Vincent056`, `rhmdnd`, `yuumasato`, `taimurhafeez`, `Anna-Koudelkova`, `vickeybrown`, `abushkin-redhat`, `guzalv`. An authors fallback is unnecessary.

## Change and validation scope

Classification totals: **36 Escalating**, **0 Safe**, **36 roles**. Against `origin/main`, the diff adds Escalating annotations to twelve edit and twelve view YAMLs and adds this summary: 25 changed files in total. The twelve wildcard admin roles were already annotated Escalating on main and remain unchanged. No aggregate-to labels are added or removed against main. Rules are preserved byte-for-byte as well as by parsed equality.

Validation uses `python yaml.safe_load` on all 36 role YAMLs and all 12 source CRDs, exhaustive annotation/aggregation checks, structural and literal rule comparisons with origin/main, scope/role-count checks, and `git diff --check`. The YAML code blocks and local Markdown anchors are checked as well. OLM's Makefile lists unit/e2e and manifest-generation checks; its generator does not consume static-cluster-roles, and this change touches neither Go source nor generated OLM manifests. No real cluster was used. An isolated mock API that denies object GETs reproduced all five original `oc patch` failures and accepted all five direct PATCH examples through `oc proxy`, with no object GET and with each original payload preserved. The remaining seven edit create examples use `create`, the twelve view examples use their granted read verbs, and administrator-only observation/grant/cleanup commands use administrator credentials; they do not require this correction. Authorization introspection with `oc auth can-i` does not read the target CR. Commit-integrity validation is run with the repository's `scripts/verify_commits.sh origin/main` after committing.
