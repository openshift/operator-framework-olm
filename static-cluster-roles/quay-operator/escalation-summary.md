# Quay Operator namespace escalation review

Operator: [quay/quay-operator](https://github.com/quay/quay-operator).

Operands: [Quay](https://github.com/quay/quay) (registry, mirror and migration jobs),
[Clair](https://github.com/quay/clair),
[PostgreSQL container images](https://github.com/sclorg/postgresql-container), and
[Redis container images](https://github.com/sclorg/redis-container).
[Quay Builder](https://github.com/quay/quay-builder) is an optional worker launched by
Quay's build manager, not a directly managed QuayRegistry component.

## Summary

| CRD | edit | view |
| --- | --- | --- |
| quayregistries.quay.redhat.com | [Escalating](#quayregistry-edit) | [Escalating](#quayregistry-view) |

The `quayregistries.quay.redhat.com-v1-admin` role is also
[Escalating](#quayregistry-admin). File counts: **Safe: 0; Escalating: 3**.
The admin annotation was already present; edit and view gain the same annotation.
All three roles have no aggregation labels. Their names and RBAC rules are preserved.

## Scope and source inventory

The [generated CRD](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/config/crd/bases/quay.redhat.com_quayregistries.yaml#L1-L22)
and [bundle CRD](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/bundle/manifests/quayregistries.crd.yaml#L1-L22)
both declare `scope: Namespaced`. The assigned directory contains exactly the
admin, edit and view roles for this one CRD and version `v1`.

Source links below pin the full-clone revisions reviewed on 2026-12-17; they describe
those source revisions, not a claim that every released bundle behaves identically.

| Repository | Revision | Deployment/manifests reviewed |
| --- | --- | --- |
| quay/quay-operator | `abecb33d2898f17994b54c3f38092b414abf2327` | `config/crd`, `bundle/manifests`, `config/rbac`, `kustomize`; [component selection](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/kustomize/kustomize.go#L789-L806) |
| quay/quay | `64c71713465e28f53906ea30120a43c05761bbaf` | [OpenShift deployment](https://github.com/quay/quay/blob/64c71713465e28f53906ea30120a43c05761bbaf/deploy/openshift/rosa/quay-app.yaml); [build executor](https://github.com/quay/quay/blob/64c71713465e28f53906ea30120a43c05761bbaf/buildman/manager/executor.py#L484-L733) |
| quay/clair | `a3cb66bb397b4e4d145934f272fa2c56f56c13f8` | [OpenShift manifests](https://github.com/quay/clair/blob/a3cb66bb397b4e4d145934f272fa2c56f56c13f8/contrib/openshift/manifests/manifests.yaml); [operator deployment](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/kustomize/components/clair/clair.deployment.yaml) |
| sclorg/postgresql-container | `1a57f08e0469f931f6f2da4c07fc7f1c45e3e800` | [image provenance](https://github.com/sclorg/postgresql-container/blob/1a57f08e0469f931f6f2da4c07fc7f1c45e3e800/README.md); [persistent template](https://github.com/sclorg/postgresql-container/blob/1a57f08e0469f931f6f2da4c07fc7f1c45e3e800/examples/postgresql-persistent-template.json); [Quay database](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/kustomize/components/postgres/postgres.deployment.yaml); [Clair database](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/kustomize/components/clairpostgres/postgres.deployment.yaml) |
| sclorg/redis-container | `15a8bc931a160b112a21f2fede830e217ac56cfb` | [image provenance](https://github.com/sclorg/redis-container/blob/15a8bc931a160b112a21f2fede830e217ac56cfb/README.md); [persistent template](https://github.com/sclorg/redis-container/blob/15a8bc931a160b112a21f2fede830e217ac56cfb/examples/redis-persistent-template.json); [operator deployment](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/kustomize/components/redis/redis.deployment.yaml) |
| quay/quay-builder | `0cf0bf0b975dc0dbc4d2d79a99220789fc247ac9` | [worker architecture](https://github.com/quay/quay-builder/blob/0cf0bf0b975dc0dbc4d2d79a99220789fc247ac9/README.md); [entrypoint](https://github.com/quay/quay-builder/blob/0cf0bf0b975dc0dbc4d2d79a99220789fc247ac9/entrypoint.sh) |

The operator creates an [ObjectBucketClaim](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/kustomize/components/objectstorage/quay-datastore.objectbucketclaim.yaml)
against an existing storage provider. The [active objectstorage Kustomization](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/kustomize/components/objectstorage/kustomization.yaml)
includes only that claim; the adjacent NooBaa manifest is not included. The operator
does not deploy NooBaa itself through this component. HPA, Route, TLS and monitoring
components use existing cluster APIs rather than additional operator-deployed images.

The operator's [editor role](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/config/rbac/quayregistry_editor_role.yaml) and
[viewer role](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/config/rbac/quayregistry_viewer_role.yaml) both lack aggregation
labels. The editor grants `create, delete, get, list, patch, update, watch` on
`quayregistries`; the viewer grants `get, list, watch`. Each also grants `get` on
`quayregistries/status`. Static edit's `create, update, patch, delete` is a subset,
and static view's verbs match on the main resource. Neither has extra verbs;
admin's wildcard exceeds both. YAML, JSON and chart/template searches in the
operand checkouts found no equivalent QuayRegistry aggregation grant. Their
manifests therefore provide no contrary aggregation permission; the operator's
explicit unaggregated equivalents independently trigger rule 4 of the prompt.

## Conflicts

- **View:** source analysis finds read-only access to the namespaced CR and no
  reconciliation mutation caused by `get/list/watch`. A code-only assessment
  would be Safe. The equivalent upstream viewer ClusterRole is unaggregated,
  so rule 4 and the most-restrictive rule require **Escalating**. This is a
  policy classification, not evidence that a GET itself can mutate the cluster.
- **Edit:** the ordinary workload path is namespaced and the base
  [Quay container defaults](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/kustomize/base/quay.deployment.yaml#L65-L78)
  restrict privileges, but these defaults do not cover the monitoring path or
  unrestricted security-context overrides. The operator RBAC evidence and the
  broader source behavior agree on **Escalating**; neither local defaults nor
  absence of operand aggregation overrides that result.
- No operand manifest explicitly endorses aggregation for this resource.
  Admin's wildcard independently requires **Escalating**, regardless of the
  current operator/operand behavior.

## QuayRegistry edit

**Escalating**: `quayregistries.quay.redhat.com-v1-edit`.

### Escalation path

1. A namespace editor can create or patch `spec.components` to manage
   `kind: monitoring`. The [component loop](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/kustomize/kustomize.go#L789-L806)
   includes the [monitoring resources](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/kustomize/components/monitoring/kustomization.yaml),
   including the [Grafana ConfigMap](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/kustomize/components/monitoring/quay-grafana-dashboard.configmap.yaml#L1-L11).
2. In AllNamespaces mode, with the monitoring APIs and target namespace present,
   [capability detection](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/features.go#L518-L562) enables this
   path. [Reconcile](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/quayregistry_controller.go#L1302-L1357)
   explicitly moves the ConfigMap to `openshift-config-managed` and creates or
   updates it using the operator's identity. The namespace editor cannot normally
   write there. The name is prefixed with the CR name and dashboard content uses
   the CR namespace/name; this is a specific cross-namespace write, not arbitrary
   ConfigMap access.
3. Reconcile also calls [patchNamespaceForMonitoring](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/quayregistry_controller.go#L2022-L2051),
   modifying `openshift.io/cluster-monitoring` and `quay-operator/managed-label` on the
   cluster-scoped Namespace. This call is gated on monitoring availability,
   even when the monitoring component itself is unmanaged. Deletion can also
   [clean up those labels and the external ConfigMap](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/quayregistry_controller.go#L2053-L2132).
   [Operator RBAC](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/config/rbac/role.yaml) grants ConfigMap writes and Namespace
   patch/update, supporting these actions.

Example reproduction in an authorized test cluster with a healthy existing
registry named `example-registry` in `quay-review`, an AllNamespaces operator,
and available monitoring APIs. Use a namespace editor's context for the first
block. It assumes read access in addition to the static edit role's write verbs.

```sh
# Establish the namespace permission boundary (normally no, then yes).
oc auth can-i create configmaps -n openshift-config-managed
oc auth can-i patch quayregistries.quay.redhat.com -n quay-review

# Preserve other components and enable monitoring without duplicate entries.
oc get quayregistry example-registry -n quay-review -o json |
  jq '{spec: {components: (((.spec.components // []) |
    map(select(.kind != "monitoring"))) +
    [{kind: "monitoring", managed: true}])}}' > /tmp/quay-monitoring-patch.json
oc patch quayregistry example-registry -n quay-review --type=merge \
  --patch-file=/tmp/quay-monitoring-patch.json
```

After reconciliation, a cluster administrator can verify the effects with:

```sh
oc get configmap example-registry-grafana-dashboard-quay \
  -n openshift-config-managed -o name
oc get namespace quay-review \
  -o jsonpath='{.metadata.labels.openshift\.io/cluster-monitoring}{"\n"}'
```

These are source-derived reproduction instructions, not a claim that a live
cluster exploit was run during this review. Ordinary reconciliation prerequisites
(valid configuration and ready dependencies) must be satisfied.

### Spec-field review

The [API definitions](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/apis/quay/v1/quayregistry_types.go#L157-L219) and both
CRD schemas agree on the three top-level spec fields and the component fields.
The following covers every spec field, grouping embedded Kubernetes structures
whose nested fields are passed through together. None of the local-only cases
can make the entire edit role Safe while the paths above remain reachable.

| Field | Consumption and namespace/security consequences |
| --- | --- |
| `spec.configBundleSecret` | [Reads the named Secret in the CR namespace](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/quayregistry_controller.go#L446-L462); [flattens configuration](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L516-L548) for Quay. No namespace selector is provided. Configuration can enable the conditional builder and STS paths described below; a local Secret reference alone does not prove the resulting behavior stays local. |
| `spec.readOnly` | [Drives the read-only lifecycle](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/readonly.go#L63-L115), with [rendered Quay configuration](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/kustomize/kustomize.go#L1139-L1158), registry service keys and workload/HPA changes in the CR namespace. It does not request a Kubernetes role or arbitrary namespace. |
| `spec.components[].kind`, `.managed` | [Validated component enum and definitions](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/apis/quay/v1/quayregistry_types.go#L48-L140); [selects components](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/kustomize/kustomize.go#L789-L806). Includes monitoring's cross-namespace and Namespace effects. Quay itself is [forced managed](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/apis/quay/v1/quayregistry_types.go#L560-L566). Other component paths create local workloads, PVCs, services, routes, network policies, monitoring resources and object-bucket claims. |
| `spec.components[].secretRef.name` | External TLS Secret [read/labelled in the CR namespace](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/features.go#L219-L265), with validation requiring an unmanaged component. No cross-namespace Secret reference. |
| `spec.components[].overrides.volumeSize`, `.storageClassName` | [Applied to database PVCs](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L257-L295) and [Clair storage](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L550-L582). They request storage through normal PVC admission/provisioning; naming a StorageClass is not permission to modify that cluster-scoped object. |
| `spec.components[].overrides.env[]` | Includes `name`, `value`, and `valueFrom` (`configMapKeyRef`, `secretKeyRef`, `fieldRef`, `resourceFieldRef` and their selector fields). [Copied to containers](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L91-L112) and [Jobs](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L320-L326). Secret/ConfigMap selectors are local to the pod namespace; arbitrary environment values can alter operand behavior but do not themselves grant Kubernetes permissions. |
| `spec.components[].overrides.replicas` | [Sets Deployment replicas](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L134-L165); [validation restricts use with managed HPA](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/apis/quay/v1/quayregistry_types.go#L623-L630). Local workload scaling. |
| `spec.components[].overrides.affinity` | All nodeAffinity, podAffinity and podAntiAffinity selector/weight/namespace/topology fields are [copied into PodSpec](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L114-L116). They influence scheduling, including matching pods in other namespaces, but grant no API read/write or host access. |
| `spec.components[].overrides.labels`, `.annotations` | [Copied to Deployment and pod metadata](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L176-L215); [Route overrides](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L345-L373) are also supported. Reserved workload labels are filtered. These do not set the Namespace monitoring labels; the separate reconcile path does. |
| `spec.components[].overrides.resources.requests`, `.limits` | [Copied to container resource requirements](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L192-L196), subject to normal admission, quota and scheduling. |
| `spec.components[].overrides.securityContext` | **Potential privileged workload path:** [validation checks component support, not restricted SCC compliance](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/apis/quay/v1/quayregistry_types.go#L674-L679); the entire object [replaces container contexts](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L198-L202), including [migration Jobs](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L328-L332). See below for admission limits. |
| `spec.components[].overrides.tls.enabled`, `.tls.secretRef.name` | [Selects database TLS mode](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/features.go#L733-L750); [reads explicitly referenced certs in the CR namespace](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/features.go#L871-L926). Otherwise generates/selects certificates and [mounts them in local database workloads](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/pkg/middleware/middleware.go#L584-L637). No user-selected remote namespace. |

The security-context schema accepts `allowPrivilegeEscalation`, `capabilities.add`
and `.drop`, `privileged`, `procMount`, `readOnlyRootFilesystem`, `runAsGroup`,
`runAsNonRoot`, `runAsUser`, `seLinuxOptions` (level/role/type/user),
`seccompProfile` (type/localhostProfile), and `windowsOptions`
(gmsaCredentialSpec/gmsaCredentialSpecName/hostProcess/runAsUserName).
See the [complete schema](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/config/crd/bases/quay.redhat.com_quayregistries.yaml#L1010-L1178).
Requests such as `privileged: true`, added capabilities or an unconfined seccomp
profile can exceed restricted, restricted-v2 or restricted-v3. The operator does
not grant an SCC through this field, and pod admission can reject these requests.
Successful privileged execution requires additional SCC/PSA authorization; this
review does not assume an automatic SCC bypass. The monitoring path and manifest
rule already establish Escalating without that precondition.

The Quay operand also has a conditional builder path: its
[Kubernetes executor](https://github.com/quay/quay/blob/64c71713465e28f53906ea30120a43c05761bbaf/buildman/manager/executor.py#L484-L495) accepts a
builder namespace, [requests privileged VM containers](https://github.com/quay/quay/blob/64c71713465e28f53906ea30120a43c05761bbaf/buildman/manager/executor.py#L606-L622),
and [creates Jobs](https://github.com/quay/quay/blob/64c71713465e28f53906ea30120a43c05761bbaf/buildman/manager/executor.py#L718-L733).
This requires builds to be enabled, a configured executor and credentials/SCC
rights; changing a config bundle does not manufacture those rights. The optional
[worker source](https://github.com/quay/quay-builder/blob/0cf0bf0b975dc0dbc4d2d79a99220789fc247ac9/README.md) confirms that workers use a container runtime.
The operator's [STS capability check](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/features.go#L946-L984)
likewise requires an administrator-supplied `ROLEARN`, an AWS timed-token cluster
and unmanaged S3 configuration. It then [creates a local CredentialsRequest](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/quayregistry_controller.go#L519-L589).
The IAM role comes from the operator environment, not a CR field. Its
[capability checks](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/features.go#L991-L1031)
read the cluster-scoped Infrastructure, CloudCredential and Authentication objects.
Similarly, unmanaged TLS with no explicit TLS protocol/cipher configuration can
[read the cluster APIServer TLS profile](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/controllers/quay/tls.go#L19-L87).
These are additional cluster-scoped accesses through component/configuration
choices under rule 5. They do not expose arbitrary objects or grant a general
cluster read permission to the CR author. These conditional paths must not be
mistaken for unrestricted default behavior.

## QuayRegistry view

**Escalating**: `quayregistries.quay.redhat.com-v1-view`.

The [upstream viewer role](https://github.com/quay/quay-operator/blob/abecb33d2898f17994b54c3f38092b414abf2327/config/rbac/quayregistry_viewer_role.yaml) grants
the same `get/list/watch` on `quayregistries` without any aggregation label.
Rule 4 requires Escalating despite the read-only source assessment. The static
view role has no wildcard, write verbs or access to the status subresource as a
separate resource. A normal read of the CR includes its status, but a Secret name
in the spec is not permission to read that Secret.

```sh
# With the explicitly bound viewer role, these inspect only the local CR.
oc get quayregistries.quay.redhat.com -n quay-review
oc get quayregistry example-registry -n quay-review -o yaml
oc get quayregistries.quay.redhat.com -n quay-review --watch
```

There is no demonstrated cross-namespace exploit using these read-only verbs.
The escalation classification here is the prompt's prohibition on automatic
aggregation without an equivalent aggregated upstream grant. The edit-path
commands above require additional write permissions and cannot be executed with
this role alone. Use the separate viewer alternative below for deliberate access.

## QuayRegistry admin

**Escalating**: `quayregistries.quay.redhat.com-v1-admin`.

Its `verbs: ["*"]` triggers rule 2, includes the edit escalation path, and also
covers verbs beyond the explicit upstream editor/viewer grants. Keep the existing
Escalating annotation and do not aggregate it. The edit reproduction applies to
an admin-role holder too. Prefer the explicit trusted-editor alternative below
over copying an unrestricted wildcard into another role.

## Recommended explicit delegation

A cluster administrator can save the following as `quay-explicit-roles.yaml`.
These differently named ClusterRoles deliberately omit aggregation labels and
retain the Escalating classification. The editor supports the demonstrated
monitoring path; the viewer exposes only read access. Neither grants the wildcard
admin role. Bind each only with a **RoleBinding in the approved namespace**.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: quayregistry-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["quay.redhat.com"]
  resources: ["quayregistries"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: quayregistry-explicit-viewer
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["quay.redhat.com"]
  resources: ["quayregistries"]
  verbs: ["get", "list", "watch"]
```

```sh
# Run as a cluster administrator; replace the example user names.
oc apply -f quay-explicit-roles.yaml
oc create rolebinding quayregistry-trusted-editor -n quay-review \
  --clusterrole=quayregistry-trusted-editor --user=trusted-registry-editor
oc create rolebinding quayregistry-explicit-viewer -n quay-review \
  --clusterrole=quayregistry-explicit-viewer --user=approved-registry-viewer

# Check the delegated permissions using administrator impersonation rights.
oc auth can-i patch quayregistries.quay.redhat.com -n quay-review \
  --as=trusted-registry-editor
oc auth can-i get quayregistries.quay.redhat.com -n quay-review \
  --as=approved-registry-viewer
oc auth can-i patch quayregistries.quay.redhat.com -n quay-review \
  --as=approved-registry-viewer
```

Expected answers for otherwise unprivileged users are `yes`, `yes`, `no`.
A RoleBinding confines direct CR access to the namespace; it does not confine the
operator's downstream monitoring actions to that namespace. No SCC grant is
included in these alternatives.

## Unchanged cluster-scoped ClusterRoles

None. No ClusterRole in this directory targets a cluster-scoped CRD.

## Validation

- Inspected the root Makefile, scripts and tracked instruction files. No
  static-cluster-roles generator, formatter or verification target exists.
  `generate-manifests` / `verify-manifests` operate on CVO and MicroShift manifests,
  not this directory; vendor and Go unit targets do not consume these files.
- Checked all three YAML documents for classification, unchanged rules/names,
  absence of aggregation labels and the declared CRD scope; parsed the recommended
  YAML examples and checked local Markdown anchors and pinned source links.
- Ran `git diff --check` and the repository's commit-integrity check
  (`make verify-commits PULL_BASE_SHA=origin/main`).
- No existing `escalation-summary.md` or Safe aggregation examples were present
  on the reviewed OLM main revision. Annotations retain the existing admin-role
  indentation and double-quoted value style.
- No cluster was used for the reproduction commands; validation is static.
