## Summary

| CRD | edit | view |
| --- | --- | --- |
| compliancecheckresults.compliance.openshift.io | [Escalating](#compliancecheckresults-edit) | [Escalating](#compliancecheckresults-view) |
| complianceremediations.compliance.openshift.io | [Escalating](#complianceremediations-edit) | [Escalating](#complianceremediations-view) |
| compliancescans.compliance.openshift.io | [Escalating](#compliancescans-edit) | [Escalating](#compliancescans-view) |
| compliancesuites.compliance.openshift.io | [Escalating](#compliancesuites-edit) | [Escalating](#compliancesuites-view) |
| customrules.compliance.openshift.io | [Escalating](#customrules-edit) | [Safe](#customrules-view) |
| profilebundles.compliance.openshift.io | [Escalating](#profilebundles-edit) | [Safe](#profilebundles-view) |
| profiles.compliance.openshift.io | [Escalating](#profiles-edit) | [Safe](#profiles-view) |
| rules.compliance.openshift.io | [Escalating](#rules-edit) | [Safe](#rules-view) |
| scansettingbindings.compliance.openshift.io | [Escalating](#scansettingbindings-edit) | [Safe](#scansettingbindings-view) |
| scansettings.compliance.openshift.io | [Escalating](#scansettings-edit) | [Safe](#scansettings-view) |
| tailoredprofiles.compliance.openshift.io | [Escalating](#tailoredprofiles-edit) | [Safe](#tailoredprofiles-view) |
| variables.compliance.openshift.io | [Escalating](#variables-edit) | [Safe](#variables-view) |

Operator repository: [ComplianceAsCode/compliance-operator](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f).

Operand repositories: [OpenSCAP/openscap 1.3.14](https://github.com/OpenSCAP/openscap/tree/5323ca8c17a2f79da9670454d5765292c83bbbb4), [ComplianceAsCode/content](https://github.com/ComplianceAsCode/content/tree/a169919c5deedec4ab7476bb0d510e8e64ceb183), and [ComplianceAsCode/compliance-sdk v0.1.1](https://github.com/ComplianceAsCode/compliance-sdk/tree/3d727931062c6fbcaa6af9b476f78f278fa028d2). The operator repository also supplies the profileparser, CEL scanner, API/results collectors, aggregator and result-server operands.

## Scope and decision method

All links are pinned to the inspected commit or release. Classification covers the checked-out schemas and consumers, not an assertion about every historical operator release. The older OpenShift repository explicitly points to the maintained repository; CustomRule exists in the maintained source. All twelve matching `spec.scope` values are `Namespaced` (see each CRD link below); there are no cluster-scoped CRDs in this directory.
OLM base: [4dd7ab1d41f54fd596b51bf06d076ba6b809074d](https://github.com/openshift/operator-framework-olm/tree/4dd7ab1d41f54fd596b51bf06d076ba6b809074d); [authoritative prompt](https://github.com/openshift/operator-framework-olm/blob/4dd7ab1d41f54fd596b51bf06d076ba6b809074d/static-cluster-roles/escalation-prompt.md). [Repository migration notice](https://github.com/openshift/compliance-operator/blob/6715d79bc73c7e5cec8fe84454a1ac5ff72b83ca/README.md).

The operator's [image configuration](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/utils/images.go), [OpenSCAP operand build](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/images/openscap/Containerfile) and [RPM lock (OpenSCAP 1.3.14)](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/images/openscap/rpms.lock.yaml) establish the scanner dependency. [OpenSCAP's host-root probe](https://github.com/OpenSCAP/openscap/blob/5323ca8c17a2f79da9670454d5765292c83bbbb4/src/OVAL/probes/independent/system_info_probe.c#L707-L723) reads host system information. [Content image build](https://github.com/ComplianceAsCode/content/blob/a169919c5deedec4ab7476bb0d510e8e64ceb183/Dockerfiles/compliance_operator_content.Dockerfile) supplies benchmarks; its pinned snapshot is a source audit, not a claimed digest match for every deployed image. [go.mod](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/go.mod) pins the CEL SDK to v0.1.1; [SDK Kubernetes fetcher](https://github.com/ComplianceAsCode/compliance-sdk/blob/3d727931062c6fbcaa6af9b476f78f278fa028d2/pkg/fetchers/kubernetes.go#L178-L235) implements its Kubernetes input reads.

Each static admin role has `verbs: ["*"]` and is unconditionally Escalating. Each edit role grants exactly `create/update/patch/delete`; each view grants exactly `get/list/watch`. No edit/view role has a wildcard in any rule field. The static roles have no status-subresource grants, bind/escalate/impersonate verbs, or non-resource URLs. Main-resource reads still include status. Admin is not a synonym for namespace safety: its wildcard remains excluded from aggregation even when the associated view is Safe.

The six operator editor manifests contain all four edit verbs (and get/list/watch), so those static edits add no verbs relative to those editor manifests. For profiles/rules/variables, the profileparser operand Role lacks patch; for profilebundles it lacks create/delete. For remediations, the aggregator operand Role lacks delete and its reads lack list/watch; for check results it lacks watch. For scans, the resultscollector has only get and the rerunner has get/list/update. For customrules/scansettings/tailoredprofiles/scansettingbindings/profiles/rules/variables, the API-collector operand role has only get/list/watch. These narrower service roles describe component authority, not permission to aggregate the union of all service-account rights. None has aggregation labels. Explicit unaggregated operator editor/viewer manifests are independently considered, including their copies in the bundle and Helm source.

Sources: [operator and operand RBAC directory](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac), [bundle manifests](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f/bundle/manifests), [Helm chart](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f/config/helm), [profileparser verbs](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml), [aggregator verbs](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/remediation_aggregator_role.yaml), [resultscollector verbs](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/resultscollector_role.yaml), [rerunner verbs](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/rerunner_role.yaml), [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml). [Content optional opt-in remediation RBAC](https://github.com/ComplianceAsCode/content/blob/a169919c5deedec4ab7476bb0d510e8e64ceb183/docs/upgrade_admin_rbac/compliance-operator-remediate-upgrade-admin.yaml) grants unrelated operator privileges without claiming any compliance-CR aggregation.

## Opinion conflicts

- **Read-only manifest/source conflict:** the operator's six explicit viewer roles (ComplianceScan, ComplianceSuite, ComplianceRemediation, ProfileBundle, ScanSettingBinding, TailoredProfile) have no aggregation labels. The last three contain configuration/validation only; source review supports Safe reads. The API-collector/profileparser operand RBAC similarly omits aggregation for CustomRule, Profile, Rule, ScanSetting and Variable reads. The task's explicit instruction that a view role is Escalating **only if reading the resource itself exposes information a namespace viewer must not see** takes precedence over the prompt's blanket missing-label rule for these eight Safe views. This is a task-level exception, not an assertion that upstream opted into aggregation. For check results, scans, suites and remediations, the restrictive manifest opinion and actual read disclosure agree: Escalating.
- **Variable edit conflict:** source treats variables as typed data and establishes no independent namespace escape; operand profileparser RBAC is unaggregated and omits patch. Most restrictive outcome: Escalating. The same patch excess applies to Profile and Rule edit; those also have concrete privileged-consumer paths.
- **TailoredProfile edit boundary:** its immediate controller writes a local ConfigMap, which alone looks namespace-contained. The unaggregated operator editor role and downstream scanner consuming the selected rules are more restrictive: Escalating.
- No affirmative aggregate-to-admin/edit/view opinion was found in operator or operand manifests. OpenSCAP and compliance-sdk have no Kubernetes RBAC manifests for these CRDs; content's optional remediation role manages other APIs and is not an aggregation grant for compliance CRDs. Absence of an entire relevant role is distinguished from an existing role without aggregation labels.

## Escalating

The following are source-derived demonstrations, not commands executed against a cluster. Use an isolated authorized test cluster. `NS` is an administrator-provided watched namespace; `DELEGATE` is the user receiving the explicit grant. Where a controller needs existing inputs or a scheduled scan, the administrator supplies that fixture; edit-only examples do not assume read verbs or write privileges on another CRD. Observation commands marked Administrator use that administrator's credentials, not the tested role. Every effect remains bounded by the operator/operand service account's installed RBAC; these grants are not automatically cluster-admin.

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

**View is Safe:** see the [read-only analysis and complete field inventory](#customrules-view). The edit verdict is not inherited by view.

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

**View is Safe:** see the [read-only analysis and complete field inventory](#profilebundles-view). The edit verdict is not inherited by view.

### profiles edit

**Escalating.** `rules[]`, `id`, `values[]`, product/scanner annotations and ProfileBundle ownership determine scan input. [Profile-to-CEL-rule loading](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go#L716-L755) reads current rules for a referenced Profile; [profile data copied into scans](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L525-L597) handles OpenSCAP profile selection and content. Editing an in-use profile can select a cluster-reading rule on the next scan. [operand profileparser role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) has create/update/delete but no patch for profiles; the static edit role adds patch and lacks the operand’s aggregation restriction. `title`, `description` and `version` alone are descriptive.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_profiles.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/profile_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** The administrator supplies an existing Profile named reviewed-profile used by a scheduled CEL scan, plus a same-namespace CEL Rule node-inventory-proof whose inputs list nodes. The caller needs only Profile patch permission.

```sh
oc -n "$NS" patch profiles.compliance.openshift.io reviewed-profile --type=merge -p '{"rules":["node-inventory-proof"]}'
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

**View is Safe:** see the [read-only analysis and complete field inventory](#profiles-view). The edit verdict is not inherited by view.

### rules edit

**Escalating.** `inputs[]`, `expression`, `scannerType` and `checkType` are executable scan configuration; `availableFixes[].fixObject` is embedded remediation content. [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/rule_types.go), [Rule loading](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go#L630-L782), [SDK Kubernetes fetcher](https://github.com/ComplianceAsCode/compliance-sdk/blob/3d727931062c6fbcaa6af9b476f78f278fa028d2/pkg/fetchers/kubernetes.go#L178-L235) and [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) establish the cluster/cross-namespace read path for a Rule selected by an existing scan. The extra `patch` permission compared with [profileparser Role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) independently triggers the prompt’s extra-verb rule. Do not assume editing an unused rule immediately launches a scan.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_rules.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/rule_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** The administrator supplies an existing CEL Rule reviewed-rule selected by a scheduled CEL Profile. The patch changes only that Rule; the next scheduled scan executes it.

```sh
oc -n "$NS" patch rules.compliance.openshift.io reviewed-rule --type=merge -p '{"scannerType":"CEL","checkType":"Platform","inputs":[{"name":"nodes","kubernetesInputSpec":{"apiVersion":"v1","resource":"nodes"}}],"expression":"nodes.items.size() > 0"}'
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

**View is Safe:** see the [read-only analysis and complete field inventory](#rules-view). The edit verdict is not inherited by view.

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

**View is Safe:** see the [read-only analysis and complete field inventory](#scansettingbindings-view). The edit verdict is not inherited by view.

### scansettings edit

**Escalating.** Root-level `roles`, `autoApplyRemediations`, `autoUpdateRemediations`, `schedule`, `suspend` and embedded scan/storage settings are copied into suites/scans by [settings copied to suites and node selectors](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L331-L421). [ScanSetting watch](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L68-L78) requeues referencing bindings on a setting change. Selecting `@all` expands node coverage; enabling automatic remediation can drive [remediation execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/complianceremediation/complianceremediation_controller.go#L194-L262). This requires a referencing binding; an unused ScanSetting is not an independently executing workload.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_scansettings.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/scansetting_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** The administrator provides a ScanSetting named reviewed-setting already referenced by a binding with a node profile. Patching it requeues that binding.

```sh
oc -n "$NS" patch scansettings.compliance.openshift.io reviewed-setting --type=merge -p '{"roles":["@all"],"suspend":false}'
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

**View is Safe:** see the [read-only analysis and complete field inventory](#scansettings-view). The edit verdict is not inherited by view.

### tailoredprofiles edit

**Escalating.** `spec.extends`, `enableRules[]`, `disableRules[]`, `manualRules[]` and `setValues[]` control selected checks and parameters. [tailoring and same-namespace resolution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/tailoredprofile/tailoredprofile_controller.go) resolves references in the same namespace and emits tailoring data; [TailoredProfile watch](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L68-L78) and [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go) carry the selection into privileged scans. Enabling a CustomRule whose inputs select nodes or another namespace changes what the scanner reads. This is conditional on a referencing binding/scan, not arbitrary workload creation by an unused TailoredProfile.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_tailoredprofiles.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/tailoredprofile_types.go).

Manifest opinion: [operator editor role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/tailoredprofile_editor_role.yaml) grants these edit verbs without aggregation labels. The most restrictive opinion is Escalating.

**Edit demonstration.** The administrator supplies a TailoredProfile reviewed-tailoring already bound to a CEL scan and a same-namespace CustomRule node-inventory-proof that reads nodes. Only TailoredProfile patch is needed for the change below.

```sh
oc -n "$NS" patch tailoredprofiles.compliance.openshift.io reviewed-tailoring --type=merge -p '{"spec":{"enableRules":[{"name":"node-inventory-proof","kind":"CustomRule","rationale":"Review cluster node inventory"}]}}'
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

**View is Safe:** see the [read-only analysis and complete field inventory](#tailoredprofiles-view). The edit verdict is not inherited by view.

### variables edit

**Escalating.** [profileparser permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/profileparser_role.yaml) grants create/update/delete for variables, but not patch, and has no aggregation labels. Therefore prompt rules 3/4 require Escalating. Source alone is less restrictive: [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/variable_types.go) validates typed values; [XML value serialization](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/xccdf/tailoring.go#L207-L218) treats values as character data, and [local variable loading](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go#L785-L830) supplies them as scanner parameters. Changing an in-use default changes check thresholds; no independent namespace escape from Variable data alone was established. This is an explicit manifest/extra-verb decision, not a fabricated arbitrary-code-execution claim.

Scope: Namespaced, per [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_variables.yaml). [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/variable_types.go).

Manifest opinion: no dedicated operator end-user editor manifest exists for this CRD. [collector permissions](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/api_resource_collector_cluster_role.yaml) and [operator role](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/rbac/operator_role.yaml) do not aggregate these resources; narrower operand permissions and source effects are described above.

**Edit demonstration.** The administrator supplies an existing string Variable reviewed-variable. This demonstrates the exact extra permission rejected by the operand policy; it is not claimed to be a standalone runtime namespace escape.

```sh
oc auth can-i patch variables.compliance.openshift.io -n "$NS"
oc -n "$NS" patch variables.compliance.openshift.io reviewed-variable --type=merge -p '{"value":"review-value"}'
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

**View is Safe:** see the [read-only analysis and complete field inventory](#variables-view). The edit verdict is not inherited by view.

## Safe

Only the eight read-only roles below are Safe. Each is aggregated to admin, edit and view so all three standard namespace roles receive the same safe reads. This does not aggregate the corresponding wildcard-admin or edit role.

The field inventories below enumerate every schema leaf, including nested arrays/maps and preserved embedded objects. Structural `spec`, `status`, array entries and nested input/reference containers only group their listed fields. All fields are **read-only under the classified role**: a holder cannot choose, change, create or delete them. The purpose column is derived from the pinned CRD/API definitions, and the final column explains why a read does not activate the relevant consumer. This is not a claim that the same fields are safe to write.

Every resource also has the same Kubernetes envelope: `apiVersion`/`kind` identify the API; `metadata.name`, `generateName` and `namespace` identify the object; `labels` and `annotations` are stored metadata; `ownerReferences[]` (`apiVersion`, `kind`, `name`, `uid`, `controller`, `blockOwnerDeletion`) record ownership; `finalizers[]` identify cleanup hooks; `uid`, `resourceVersion`, `generation`, `creationTimestamp`, `deletionTimestamp`, `deletionGracePeriodSeconds`, and `managedFields[]` (`manager`, `operation`, `apiVersion`, `time`, `fieldsType`, `fieldsV1`, `subresource`) are server bookkeeping. Deprecated `selfLink`/`clusterName`, if returned by a server, are identity metadata. Reads cannot change selectors, trigger finalizers, redirect ownership, or assume the named identity. No reviewed Safe resource's controller writes host findings or fetched Secret contents to this metadata. Array/map contents are read data, not interpreted by a GET request. API list envelopes add only `items` plus list resourceVersion/continue/remainingItemCount.

### customrules view

**Safe.** [validation-only status](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/customrule/customrule_controller.go#L46-L105) invokes [CEL structural validation](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/utils/celvalidation/validate.go); it does not execute Kubernetes input collection. Actual results go into ComplianceCheckResults via [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go). Reading the expression, input selectors and validation errors neither executes CEL nor resolves those inputs. Embedded `availableFixes` are authored proposals, not retrieved live objects.

Scope and complete field source: [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_customrules.yaml); [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/customrule_types.go). The manifest/read-only-policy conflict is recorded in [Opinion conflicts](#opinion-conflicts).

Applied aggregation:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  annotations:
    security.openshift.io/namespace-escalation: "Safe"
  labels:
    rbac.authorization.k8s.io/aggregate-to-admin: "true"
    rbac.authorization.k8s.io/aggregate-to-edit: "true"
    rbac.authorization.k8s.io/aggregate-to-view: "true"
  name: customrules.compliance.openshift.io-v1alpha1-view
rules:
- verbs:
  - get
  - list
  - watch
  apiGroups:
  - compliance.openshift.io
  resources:
  - customrules
```

| Field | Purpose | Why the view grant is safe |
| --- | --- | --- |
| `apiVersion` | API group and version identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `kind` | Custom-resource kind identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `metadata` | Standard metadata; see the common envelope inventory above. | Identity/bookkeeping only; the read cannot change behavior. |
| `spec.availableFixes[].disruption` | An estimate of the potential disruption or operational degradation that this fix will impose in the target system | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.availableFixes[].fixObject` | an object that should bring the rule into compliance | Reads an authored embedded object (apiVersion/kind/metadata and arbitrary payload fields); no live object lookup or application. |
| `spec.availableFixes[].platform` | The platform that the fix applies to | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.checkType` | What type of check will this rule execute: Platform, Node or none (represented by an empty string) For CustomRules, only Platform is supported. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.description` | The description of the Rule | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.expression` | Expression is the CEL expression to evaluate (required when scannerType=CEL) | Reads expression text; GET does not compile or execute it. |
| `spec.failureReason` | FailureReason is displayed when a CEL rule evaluation fails | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.id` | The ID of the Rule | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.inputs[].kubernetesInputSpec.apiVersion` | APIVersion is the API version (e.g., "v1", "v1beta1") | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `spec.inputs[].kubernetesInputSpec.group` | Group is the API group (e.g., "apps", "" for core resources) | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `spec.inputs[].kubernetesInputSpec.resource` | Resource is the resource type (e.g., "pods", "configmaps") Use the plural form of the resource | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `spec.inputs[].kubernetesInputSpec.resourceName` | ResourceName is the specific resource name Leave empty to fetch all resources of this type | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `spec.inputs[].kubernetesInputSpec.resourceNamespace` | ResourceNamespace is the namespace to search in Leave empty for cluster-scoped resources or to search all namespaces | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `spec.inputs[].name` | Name is the variable name used to reference this resource in the CEL expression | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `spec.instructions` | Instructions for auditing this specific rule | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.rationale` | The rationale of the Rule | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.scannerType` | ScannerType denotes which scanner evaluates this rule. All rules must have an explicit scanner type set by the parser or user. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.severity` | The severity level | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.title` | The title of the Rule | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.warning` | A discretionary warning about the Rule | Reads supplied content/configuration; does not execute the downstream controller action. |
| `status.errorMessage` | Validation or content-processing error text. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.lastValidationTime` | LastValidationTime is the timestamp of the last validation | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.observedGeneration` | ObservedGeneration represents the .metadata.generation that the status was set based upon | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.phase` | Binding reconciliation phase, not scan compliance outcome. | Only local reconciliation/validation state; no scan results or fetched inputs. |

### profilebundles view

**Safe.** [parser status updates](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/profileparser.go) writes parse errors and readiness; [bundle status handling](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/profilebundle/profilebundle_controller.go#L130-L246) reports image/parsing problems. These are content-processing diagnostics, not host findings or an image pull credential. Reading a reference does not fetch its ImageStreamTag or execute the parser. Runtime scan results are separate resources.

Scope and complete field source: [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_profilebundles.yaml); [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/profilebundle_types.go). The manifest/read-only-policy conflict is recorded in [Opinion conflicts](#opinion-conflicts).

Applied aggregation:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  annotations:
    security.openshift.io/namespace-escalation: "Safe"
  labels:
    rbac.authorization.k8s.io/aggregate-to-admin: "true"
    rbac.authorization.k8s.io/aggregate-to-edit: "true"
    rbac.authorization.k8s.io/aggregate-to-view: "true"
  name: profilebundles.compliance.openshift.io-v1alpha1-view
rules:
- verbs:
  - get
  - list
  - watch
  apiGroups:
  - compliance.openshift.io
  resources:
  - profilebundles
```

| Field | Purpose | Why the view grant is safe |
| --- | --- | --- |
| `apiVersion` | API group and version identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `kind` | Custom-resource kind identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `metadata` | Standard metadata; see the common envelope inventory above. | Identity/bookkeeping only; the read cannot change behavior. |
| `spec.celContentFile` | Is the path for the file in the image that contains the CEL-based compliance content (rules and profiles) for this bundle. This is optional and when set, the parser will create CEL Rule and Profile CRs alongside any XCCDF content from ContentFile. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.contentFile` | Is the path for the file in the image that contains the content for this bundle. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.contentImage` | Is the path for the image that contains the content for this bundle. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `status.conditions[].lastTransitionTime` | Time the readiness condition changed. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.conditions[].message` | Readiness/validation explanation. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.conditions[].reason` | Machine-readable readiness reason. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.conditions[].status` | Readiness condition truth value. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.conditions[].type` | Readiness condition category. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.dataStreamStatus` | Presents the current status for the datastream for this bundle | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.errorMessage` | Validation or content-processing error text. | Only local reconciliation/validation state; no scan results or fetched inputs. |

### profiles view

**Safe.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/profile_types.go) contains only benchmark metadata and references. [content-to-profile parsing](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/profileparser/profileparser.go) creates these from supplied content, while [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go) writes evaluated results separately. Reading `rules`/`values` does not follow those references or execute any check.

Scope and complete field source: [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_profiles.yaml); [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/profile_types.go). The manifest/read-only-policy conflict is recorded in [Opinion conflicts](#opinion-conflicts).

Applied aggregation:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  annotations:
    security.openshift.io/namespace-escalation: "Safe"
  labels:
    rbac.authorization.k8s.io/aggregate-to-admin: "true"
    rbac.authorization.k8s.io/aggregate-to-edit: "true"
    rbac.authorization.k8s.io/aggregate-to-view: "true"
  name: profiles.compliance.openshift.io-v1alpha1-view
rules:
- verbs:
  - get
  - list
  - watch
  apiGroups:
  - compliance.openshift.io
  resources:
  - profiles
```

| Field | Purpose | Why the view grant is safe |
| --- | --- | --- |
| `apiVersion` | API group and version identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `description` | Human-readable benchmark description. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `id` | Benchmark or variable identifier. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `kind` | Custom-resource kind identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `metadata` | Standard metadata; see the common envelope inventory above. | Identity/bookkeeping only; the read cannot change behavior. |
| `rules[]` | Names of local Rule objects selected by the profile. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `title` | Human-readable title. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `values[]` | Names of local Variable objects selected by the profile. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `version` | Benchmark version. | Reads supplied content/configuration; does not execute the downstream controller action. |

### rules view

**Safe.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/rule_types.go) defines the expression, input selectors and proposed fix objects. [content rule parsing](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/profileparser/profileparser.go) / [CEL content import](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/profileparser/cel_content.go) populate definitions. [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go) writes results to ComplianceCheckResults. A view grant cannot evaluate the expression, apply a proposed fix, or dereference the named inputs.

Scope and complete field source: [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_rules.yaml); [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/rule_types.go). The manifest/read-only-policy conflict is recorded in [Opinion conflicts](#opinion-conflicts).

Applied aggregation:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  annotations:
    security.openshift.io/namespace-escalation: "Safe"
  labels:
    rbac.authorization.k8s.io/aggregate-to-admin: "true"
    rbac.authorization.k8s.io/aggregate-to-edit: "true"
    rbac.authorization.k8s.io/aggregate-to-view: "true"
  name: rules.compliance.openshift.io-v1alpha1-view
rules:
- verbs:
  - get
  - list
  - watch
  apiGroups:
  - compliance.openshift.io
  resources:
  - rules
```

| Field | Purpose | Why the view grant is safe |
| --- | --- | --- |
| `apiVersion` | API group and version identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `availableFixes[].disruption` | An estimate of the potential disruption or operational degradation that this fix will impose in the target system | Reads supplied content/configuration; does not execute the downstream controller action. |
| `availableFixes[].fixObject` | an object that should bring the rule into compliance | Reads an authored embedded object (apiVersion/kind/metadata and arbitrary payload fields); no live object lookup or application. |
| `availableFixes[].platform` | The platform that the fix applies to | Reads supplied content/configuration; does not execute the downstream controller action. |
| `checkType` | What type of check will this rule execute: Platform, Node or none (represented by an empty string) For CustomRules, only Platform is supported. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `description` | Human-readable benchmark description. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `expression` | Expression is the CEL expression to evaluate (required when scannerType=CEL) | Reads expression text; GET does not compile or execute it. |
| `failureReason` | FailureReason is displayed when a CEL rule evaluation fails | Reads supplied content/configuration; does not execute the downstream controller action. |
| `id` | Benchmark or variable identifier. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `inputs[].kubernetesInputSpec.apiVersion` | APIVersion is the API version (e.g., "v1", "v1beta1") | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `inputs[].kubernetesInputSpec.group` | Group is the API group (e.g., "apps", "" for core resources) | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `inputs[].kubernetesInputSpec.resource` | Resource is the resource type (e.g., "pods", "configmaps") Use the plural form of the resource | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `inputs[].kubernetesInputSpec.resourceName` | ResourceName is the specific resource name Leave empty to fetch all resources of this type | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `inputs[].kubernetesInputSpec.resourceNamespace` | ResourceNamespace is the namespace to search in Leave empty for cluster-scoped resources or to search all namespaces | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `inputs[].name` | Name is the variable name used to reference this resource in the CEL expression | Reads a selector/name, not the selected resource; collection requires a separate scan. |
| `instructions` | Instructions for auditing this specific rule | Reads supplied content/configuration; does not execute the downstream controller action. |
| `kind` | Custom-resource kind identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `metadata` | Standard metadata; see the common envelope inventory above. | Identity/bookkeeping only; the read cannot change behavior. |
| `rationale` | The rationale of the Rule | Reads supplied content/configuration; does not execute the downstream controller action. |
| `scannerType` | ScannerType denotes which scanner evaluates this rule. All rules must have an explicit scanner type set by the parser or user. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `severity` | The severity level | Reads supplied content/configuration; does not execute the downstream controller action. |
| `title` | Human-readable title. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `warning` | A discretionary warning about the Rule | Reads supplied content/configuration; does not execute the downstream controller action. |

### scansettingbindings view

**Safe.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/scansettingbinding_types.go) and [binding reconciliation and scan generation](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L103-L305) show `status` contains binding conditions, phase and a typed local output reference. It does not copy the suite’s compliance status or result payload. Reading that output reference grants no right to read the referenced suite.

Scope and complete field source: [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_scansettingbindings.yaml); [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/scansettingbinding_types.go). The manifest/read-only-policy conflict is recorded in [Opinion conflicts](#opinion-conflicts).

Applied aggregation:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  annotations:
    security.openshift.io/namespace-escalation: "Safe"
  labels:
    rbac.authorization.k8s.io/aggregate-to-admin: "true"
    rbac.authorization.k8s.io/aggregate-to-edit: "true"
    rbac.authorization.k8s.io/aggregate-to-view: "true"
  name: scansettingbindings.compliance.openshift.io-v1alpha1-view
rules:
- verbs:
  - get
  - list
  - watch
  apiGroups:
  - compliance.openshift.io
  resources:
  - scansettingbindings
```

| Field | Purpose | Why the view grant is safe |
| --- | --- | --- |
| `apiVersion` | API group and version identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `kind` | Custom-resource kind identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `metadata` | Standard metadata; see the common envelope inventory above. | Identity/bookkeeping only; the read cannot change behavior. |
| `profiles[].apiGroup` | API group/version of the configuration reference. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `profiles[].kind` | Kind of the referenced configuration. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `profiles[].name` | Name of a same-namespace configuration reference. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `settingsRef.apiGroup` | API group/version of the configuration reference. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `settingsRef.kind` | Kind of the referenced configuration. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `settingsRef.name` | Name of a same-namespace configuration reference. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec` | Empty compatibility object; carries no configurable fields. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `status.conditions[].lastTransitionTime` | Time the readiness condition changed. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.conditions[].message` | Readiness/validation explanation. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.conditions[].reason` | Machine-readable readiness reason. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.conditions[].status` | Readiness condition truth value. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.conditions[].type` | Readiness condition category. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.outputRef.apiGroup` | APIGroup is the group for the resource being referenced. If APIGroup is not specified, the specified Kind must be in the core API group. For any other third-party types, APIGroup is required. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.outputRef.kind` | Kind is the type of resource being referenced | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.outputRef.name` | Name of the generated local output object. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.phase` | Binding reconciliation phase, not scan compliance outcome. | Only local reconciliation/validation state; no scan results or fetched inputs. |

### scansettings view

**Safe.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/scansetting_types.go), [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/compliancescan_types.go) and [settings copied to suites and node selectors](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/scansettingbinding/scansettingbinding_controller.go#L331-L421) show configuration is copied out, not populated with node state or result data. `httpsProxy` is an authored URL; no proxy Secret is fetched into this resource. Role/node/storage-class names express requested targets. Read verbs do not resolve these targets or create scan pods.

Scope and complete field source: [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_scansettings.yaml); [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/scansetting_types.go). The manifest/read-only-policy conflict is recorded in [Opinion conflicts](#opinion-conflicts).

Applied aggregation:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  annotations:
    security.openshift.io/namespace-escalation: "Safe"
  labels:
    rbac.authorization.k8s.io/aggregate-to-admin: "true"
    rbac.authorization.k8s.io/aggregate-to-edit: "true"
    rbac.authorization.k8s.io/aggregate-to-view: "true"
  name: scansettings.compliance.openshift.io-v1alpha1-view
rules:
- verbs:
  - get
  - list
  - watch
  apiGroups:
  - compliance.openshift.io
  resources:
  - scansettings
```

| Field | Purpose | Why the view grant is safe |
| --- | --- | --- |
| `apiVersion` | API group and version identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `autoApplyRemediations` | Defines whether or not the remediations should be applied automatically | Reads supplied content/configuration; does not execute the downstream controller action. |
| `autoUpdateRemediations` | Defines whether or not the remediations should be updated automatically. This is done by deleting the "outdated" object from the remediation. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `debug` | Enable debug logging of workloads and OpenSCAP | Reads supplied content/configuration; does not execute the downstream controller action. |
| `httpsProxy` | It is recommended to set the proxy via the config.openshift.io/Proxy object Defines a proxy for the scan to get external resources from. This is useful for disconnected installations with access to a proxy. | Reads the supplied proxy setting; no Secret or cluster Proxy contents are copied into this field. |
| `kind` | Custom-resource kind identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `maxRetryOnTimeout` | MaxRetryOnTimeout is the maximum number of times the scan will be retried if it times out. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `metadata` | Standard metadata; see the common envelope inventory above. | Identity/bookkeeping only; the read cannot change behavior. |
| `noExternalResources` | Defines that no external resources in the Data Stream should be used. External resources could be, for instance, CVE feeds. This is useful for disconnected installations without access to a proxy. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `priorityClass` | Defines the PriorityClass to use for launching scan related pods, the Name of a desired PriorityClass should be set here, this is an optional field, if PriorityClass is invalid or not found, it will be ignored. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.enabled` | Specifies if raw scan results should be saved to persistent volumes. This is useful for enabling compliance scans in environments that don't have storage. Defaults to true. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.nodeSelector (all map keys)` | By setting this, it's possible to configure where the result server instances are run. These instances will mount a Persistent Volume to store the raw results, so special care should be taken to schedule these in trusted nodes. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.pvAccessModes[]` | Specifies the access modes that the PersistentVolume will be created with. The persistent volume will hold the raw results of the scan. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.rotation` | Specifies the amount of scans for which the raw results will be stored. Older results will get rotated, and it's the responsibility of administrators to store these results elsewhere before rotation happens. Note that a rotation policy of '0' disables rotation entirely. Defaults to 3. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.size` | Specifies the amount of storage to ask for storing the raw results. Note that if re-scans happen, the new results will also need to be stored. Defaults to 1Gi. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.storageClassName` | Specifies the StorageClassName to use when creating the PersistentVolumeClaim to hold the raw results. By default this is null, which will attempt to use the default storage class configured in the cluster. If there is no default class specified then this needs to be set. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.tolerations[].effect` | Effect indicates the taint effect to match. Empty means match all taint effects. When specified, allowed values are NoSchedule, PreferNoSchedule and NoExecute. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.tolerations[].key` | Key is the taint key that the toleration applies to. Empty means match all taint keys. If the key is empty, operator must be Exists; this combination means to match all values and all keys. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.tolerations[].operator` | Operator represents a key's relationship to the value. Valid operators are Exists, Equal, Lt, and Gt. Defaults to Equal. Exists is equivalent to wildcard for value, so that a pod can tolerate all taints of a particular category. Lt and Gt perform numeric comparisons (requires feature gate TaintTolerationComparisonOperators). | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.tolerations[].tolerationSeconds` | TolerationSeconds represents the period of time the toleration (which must be of effect NoExecute, otherwise this field is ignored) tolerates the taint. By default, it is not set, which means tolerate the taint forever (do not evict). Zero and negative values will be treated as 0 (evict immediately) by the system. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `rawResultStorage.tolerations[].value` | Value is the taint value the toleration matches to. If the operator is Exists, the value should be empty, otherwise just a regular string. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `remediationEnforcement` | Specifies what to do with remediations of Enforcement type. If left empty, this defaults to "off" which doesn't create nor apply any enforcement remediations. If set to "all" this creates any enforcement remediations it encounters. Subsequently, this can also be set to a specific type. e.g. setting it to "gatekeeper" will apply any enforcement remediations relevant to the Gatekeeper OPA system. These objects will annotated in the content itself with: complianceascode.io/enforcement-type: <type> | Reads supplied content/configuration; does not execute the downstream controller action. |
| `roles[]` | The list of roles to apply node-specific checks to. This will be translated to the standard Kubernetes role label node-role.kubernetes.io/<role name>. It's also possible to specify @all as a role, which will run a scan on all nodes by not specifying a node selector as we normally do. The usage of @all in OpenShift is discouraged as the operator won't be able to apply remediations unless roles are specified. Note that tolerations must still be configured for the opeartor to appropriately schedule scans. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `scanLimits (all map keys)` | ScanLimits allows to set the resource limits that the scan pods are allowed to use. By default, compliance operator will use sensible defaults (500Mi memory, 100m CPU for the scanner container and 200Mi memory with 100m CPU for the api-resource-collector container). | Reads supplied content/configuration; does not execute the downstream controller action. |
| `scanTolerations[].effect` | Effect indicates the taint effect to match. Empty means match all taint effects. When specified, allowed values are NoSchedule, PreferNoSchedule and NoExecute. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `scanTolerations[].key` | Key is the taint key that the toleration applies to. Empty means match all taint keys. If the key is empty, operator must be Exists; this combination means to match all values and all keys. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `scanTolerations[].operator` | Operator represents a key's relationship to the value. Valid operators are Exists, Equal, Lt, and Gt. Defaults to Equal. Exists is equivalent to wildcard for value, so that a pod can tolerate all taints of a particular category. Lt and Gt perform numeric comparisons (requires feature gate TaintTolerationComparisonOperators). | Reads supplied content/configuration; does not execute the downstream controller action. |
| `scanTolerations[].tolerationSeconds` | TolerationSeconds represents the period of time the toleration (which must be of effect NoExecute, otherwise this field is ignored) tolerates the taint. By default, it is not set, which means tolerate the taint forever (do not evict). Zero and negative values will be treated as 0 (evict immediately) by the system. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `scanTolerations[].value` | Value is the taint value the toleration matches to. If the operator is Exists, the value should be empty, otherwise just a regular string. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `schedule` | Defines a schedule for the scans to run. This is in cronjob format. Note the scan will still be triggered immediately, and the scheduled scans will start running only after the initial results are ready. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `showNotApplicable` | Determines whether to hide or show results that are not applicable. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `strictNodeScan` | Defines whether the scan should proceed if we're not able to scan all the nodes or not. true means that the operator should be strict and error out. false means that we don't need to be strict and we can proceed. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `suspend` | Defines if a schedule should be suspended and is a boolean value, defaulting to False. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `timeout` | Timeout is the maximum amount of time the scan can run. If the scan hasn't finished by then, it will be aborted. | Reads supplied content/configuration; does not execute the downstream controller action. |

### tailoredprofiles view

**Safe.** [tailoring and same-namespace resolution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/controller/tailoredprofile/tailoredprofile_controller.go) writes `status.id`, `outputRef`, `state`, `errorMessage` and `warnings` about local rule/variable validation and generated tailoring, not scan outcomes. `outputRef.namespace` names where the local output ConfigMap was written; it does not disclose its contents or grant access. [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/tailoredprofile_types.go) and [CEL rule loading and execution](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go) distinguish this configuration from actual ComplianceCheckResults.

Scope and complete field source: [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_tailoredprofiles.yaml); [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/tailoredprofile_types.go). The manifest/read-only-policy conflict is recorded in [Opinion conflicts](#opinion-conflicts).

Applied aggregation:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  annotations:
    security.openshift.io/namespace-escalation: "Safe"
  labels:
    rbac.authorization.k8s.io/aggregate-to-admin: "true"
    rbac.authorization.k8s.io/aggregate-to-edit: "true"
    rbac.authorization.k8s.io/aggregate-to-view: "true"
  name: tailoredprofiles.compliance.openshift.io-v1alpha1-view
rules:
- verbs:
  - get
  - list
  - watch
  apiGroups:
  - compliance.openshift.io
  resources:
  - tailoredprofiles
```

| Field | Purpose | Why the view grant is safe |
| --- | --- | --- |
| `apiVersion` | API group and version identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `kind` | Custom-resource kind identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `metadata` | Standard metadata; see the common envelope inventory above. | Identity/bookkeeping only; the read cannot change behavior. |
| `spec.description` | Description of tailored profile. It can't be empty. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.disableRules[].kind` | Specifies the type of rule reference: either "Rule" or "CustomRule". If not set, "Rule" is used by default. The "CustomRule" type is only applicable when referencing CustomRule resources in TailoredProfiles via enableRules. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.disableRules[].name` | Name of the rule that's being referenced | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.disableRules[].rationale` | Rationale of why this rule is being selected/deselected | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.enableRules[].kind` | Specifies the type of rule reference: either "Rule" or "CustomRule". If not set, "Rule" is used by default. The "CustomRule" type is only applicable when referencing CustomRule resources in TailoredProfiles via enableRules. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.enableRules[].name` | Name of the rule that's being referenced | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.enableRules[].rationale` | Rationale of why this rule is being selected/deselected | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.extends` | Points to the name of the profile to extend | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.manualRules[].kind` | Specifies the type of rule reference: either "Rule" or "CustomRule". If not set, "Rule" is used by default. The "CustomRule" type is only applicable when referencing CustomRule resources in TailoredProfiles via enableRules. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.manualRules[].name` | Name of the rule that's being referenced | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.manualRules[].rationale` | Rationale of why this rule is being selected/deselected | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.setValues[].name` | Name of the variable that's being referenced | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.setValues[].rationale` | Rationale of why this value is being tailored | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.setValues[].value` | Value of the variable being set | Reads supplied content/configuration; does not execute the downstream controller action. |
| `spec.title` | Title for the tailored profile. It can't be empty. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `status.errorMessage` | Validation or content-processing error text. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.id` | The XCCDF ID of the tailored profile | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.outputRef.name` | Name of the generated local output object. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.outputRef.namespace` | Namespace containing the generated tailoring ConfigMap. | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.state` | The current state of the tailored profile | Only local reconciliation/validation state; no scan results or fetched inputs. |
| `status.warnings` | Rule/variable reference or tailoring validation warnings. | Only local reconciliation/validation state; no scan results or fetched inputs. |

### variables view

**Safe.** [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/variable_types.go), [content variable import](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/profileparser/profileparser.go) and [variable consumption](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/cmd/manager/cel-scanner.go#L785-L830) show these are content defaults or authored tuning values. Reads do not evaluate checks or access host state. There is no observed-status/result field and no Secret-reference resolution into `value`.

Scope and complete field source: [CRD definition](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases/compliance.openshift.io_variables.yaml); [API fields](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/pkg/apis/compliance/v1alpha1/variable_types.go). The manifest/read-only-policy conflict is recorded in [Opinion conflicts](#opinion-conflicts).

Applied aggregation:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  annotations:
    security.openshift.io/namespace-escalation: "Safe"
  labels:
    rbac.authorization.k8s.io/aggregate-to-admin: "true"
    rbac.authorization.k8s.io/aggregate-to-edit: "true"
    rbac.authorization.k8s.io/aggregate-to-view: "true"
  name: variables.compliance.openshift.io-v1alpha1-view
rules:
- verbs:
  - get
  - list
  - watch
  apiGroups:
  - compliance.openshift.io
  resources:
  - variables
```

| Field | Purpose | Why the view grant is safe |
| --- | --- | --- |
| `apiVersion` | API group and version identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `description` | Human-readable benchmark description. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `id` | Benchmark or variable identifier. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `kind` | Custom-resource kind identifier. | Identity/bookkeeping only; the read cannot change behavior. |
| `metadata` | Standard metadata; see the common envelope inventory above. | Identity/bookkeeping only; the read cannot change behavior. |
| `selections[].description` | The string description of the selection | Reads supplied content/configuration; does not execute the downstream controller action. |
| `selections[].value` | The value of the variable | Reads supplied content/configuration; does not execute the downstream controller action. |
| `title` | Human-readable title. | Reads supplied content/configuration; does not execute the downstream controller action. |
| `type` | The type of the variable | Reads supplied content/configuration; does not execute the downstream controller action. |
| `value` | The value of the variable | Reads supplied content/configuration; does not execute the downstream controller action. |

## Cluster-scoped CRDs left unchanged

None. Every one of the 12 CRD directories maps to a CRD definition with `spec.scope: Namespaced` in [the inspected CRD definitions](https://github.com/ComplianceAsCode/compliance-operator/tree/42057c5f3d42ae3362835e5404db1eb238fe302f/config/crd/bases). All 36 roles were classified; no cluster-scoped role was modified.

## Owners

[Operator OWNERS](https://github.com/ComplianceAsCode/compliance-operator/blob/42057c5f3d42ae3362835e5404db1eb238fe302f/OWNERS) lists the same approvers and reviewers: `jhrozek`, `mrogers950`, `xiaojiey`, `Vincent056`, `rhmdnd`, `yuumasato`, `taimurhafeez`, `Anna-Koudelkova`, `vickeybrown`, `abushkin-redhat`, `guzalv`. An authors fallback is unnecessary.

## Change and validation scope

Classification totals: **28 Escalating**, **8 Safe**, **36 roles**. The twelve wildcard admin roles were already annotated Escalating and remain unchanged. The twelve edit and twelve view files receive the decisions above; only the eight Safe view files receive aggregation labels. Rules are preserved byte-for-byte as well as by parsed equality.

Validation uses `python yaml.safe_load` on all 36 role YAMLs and all 12 source CRDs, exhaustive annotation/aggregation checks, structural and literal rule comparisons with origin/main, scope/role-count checks, and `git diff --check`. The YAML code blocks and local Markdown anchors are checked as well. OLM's Makefile lists unit/e2e and manifest-generation checks; its generator does not consume static-cluster-roles, and this change touches neither Go source nor generated OLM manifests. No cluster was used and the illustrative oc commands were not executed. Commit-integrity validation is run with the repository's `scripts/verify_commits.sh origin/main` after committing. No push is part of this task.
