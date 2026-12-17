# Keystone operator namespace escalation review

Operator: [openstack-k8s-operators/keystone-operator](https://github.com/openstack-k8s-operators/keystone-operator).

Operand: [OpenStack Keystone](https://github.com/openstack/keystone), the identity,
authorization and service catalog service. The operator's [README][operator-readme]
identifies Keystone and its TCIB container packaging; the [bootstrap job][bootstrap]
executes `keystone-manage bootstrap`, implemented by the [operand][operand-bootstrap].
The operand's [README][operand-readme] independently identifies the service.
TCIB is image packaging, not a separate identity-service operand.

Sources are pinned to operator commit `e453e2f9e880f97bdddb8ba02a775354595ba7b1`,
operand commit `077fafc4144c0bee61c057cb5f0a1a335eedf5cc`, and the operator's
[pinned lib-common dependency][operator-dependencies]
`fca0758a014d91802bfddd150f27d686effbac82`.
These source revisions establish the behavior reviewed here; installed versions
and admission policies must be checked before running the examples.

## Summary

| CRD | edit | view |
| --- | --- | --- |
| keystoneapis.keystone.openstack.org | [Escalating](#keystoneapi-edit) | [Escalating](#keystoneapi-view) |
| keystoneendpoints.keystone.openstack.org | [Escalating](#keystoneendpoint-edit) | [Escalating](#keystoneendpoint-view) |
| keystoneservices.keystone.openstack.org | [Escalating](#keystoneservice-edit) | [Escalating](#keystoneservice-view) |

All three CRDs declare `spec.scope: Namespaced` in their operator manifests:
[KeystoneAPI][api-crd], [KeystoneEndpoint][endpoint-crd], and
[KeystoneService][service-crd]. All nine ClusterRoles are **Escalating**:
three admin, three edit and three view; **Safe: 0**. There are no cluster-scoped
CRDs or corresponding roles in this directory to leave unchanged. The three
admin roles were already correctly annotated and remain byte-for-byte unchanged.

## Manifest comparison and conflicts

The operator publishes explicit editor/viewer ClusterRoles for all three
resources. Their only labels are `app.kubernetes.io/name` and
`app.kubernetes.io/managed-by`; none has an aggregation label:

| Resource | Operator editor | Operator viewer | Comparison with static roles |
| --- | --- | --- | --- |
| keystoneapis | [editor][api-editor] | [viewer][api-viewer] | edit verbs are a subset; view verbs match |
| keystoneendpoints | [editor][endpoint-editor] | [viewer][endpoint-viewer] | edit verbs are a subset; view verbs match |
| keystoneservices | [editor][service-editor] | [viewer][service-viewer] | edit verbs are a subset; view verbs match |

Each operator editor grants `create, delete, get, list, patch, update, watch`
on its primary resource, and each viewer grants `get, list, watch`. Both also
grant `get` on `/status`. The static edit roles grant only
`create, update, patch, delete`, and static viewers grant `get, list, watch` on
the primary resource. Thus edit/view have **no extra verbs** relative to their
operator equivalents. Missing aggregation labels independently require
**Escalating** under rule 4 of [the review prompt](../escalation-prompt.md).

The inspected [operand tree][operand-tree] contains no Helm chart or Kubernetes
ClusterRole manifest for `keystone.openstack.org`; its policy is OpenStack API
authorization, not Kubernetes role aggregation. There is no applicable operand
aggregation opinion or verb comparison. Its [endpoint policy][operand-endpoint]
and [service policy][operand-service] require admin permission for catalog
writes, supporting the controller-based edit findings below.

Conflicts resolved by taking the most restrictive result:

- The operator viewer manifests describe monitoring/limited viewing, and the
  static view verbs cannot mutate a CR or initiate reconciliation. That
  read-only behavior would not itself demonstrate an escalation, but the
  manifests omit aggregation labels. Rule 4 wins: all three viewers are
  **Escalating**. No read-only exploit is claimed.
- The operator editor manifests describe users managing resources without
  controlling RBAC or others' permissions. In practice KeystoneAPI reconciliation
  grants SCC use to a workload service account, and KeystoneService grants
  OpenStack roles to a user; KeystoneEndpoint delegates admin catalog writes.
  The comments are not a namespace-safety guarantee. The manifest and code rules
  both require **Escalating**.
- There is no conflicting operand aggregation policy. Operand admin-only writes
  agree with the source-based edit classification. Project-scoped OpenStack
  `admin` assignment is not automatically a system-scoped or Kubernetes admin grant.

## Admin roles

The [API admin](keystoneapis.keystone.openstack.org/keystoneapis.keystone.openstack.org-v1beta1-admin.yaml),
[endpoint admin](keystoneendpoints.keystone.openstack.org/keystoneendpoints.keystone.openstack.org-v1beta1-admin.yaml),
and [service admin](keystoneservices.keystone.openstack.org/keystoneservices.keystone.openstack.org-v1beta1-admin.yaml)
each grant `verbs: ["*"]`. Rule 2 makes them **Escalating**, independently of
controller behavior. They have no aggregation labels. Prefer the explicitly
enumerated opt-in roles below when delegating these operations.

## KeystoneAPI edit

`keystoneapis.keystone.openstack.org-v1beta1-edit`: **Escalating** under the
manifest rule ([editor][api-editor]) and the following source-based paths.

- `spec.containerImage` selects code for the Deployment, database synchronization
  and bootstrap jobs. `spec.replicas` controls how many API pods run. The
  [Deployment][deployment] uses a controller-selected service account, fixed
  Keystone UID/GID and the supplied image. [Reconciliation][scc-grant] gives that
  account `use` of the cluster-scoped `nonroot-v2` SCC through a namespaced
  Role/RoleBinding ([helper implementation][rbac-helper]). The
  [security-context helper][security-helper] sets `runAsUser`/`fsGroup` explicitly,
  and [Keystone's UID/GID are 42425][users]. This exceeds restricted SCC access
  in ordinary OpenShift namespaces whose assigned UID range excludes 42425.
  A restricted-looking Go helper name does not make these workloads compatible
  with `restricted`, `restricted-v2` or `restricted-v3` SCCs in those namespaces.
- `spec.adminUser`, `adminProject`, `region`, and `secret` control
  [bootstrap][bootstrap]. It consumes `secret` key `AdminPassword` and supplies
  `OS_BOOTSTRAP_*` inputs to Keystone. The [operand bootstrap][operand-bootstrap]
  creates or resets the admin user and grants project and system admin roles.
  Separately, `passwordSelectors.admin` selects the secret key used by the
  [operator's system-scoped admin client][admin-client]; the bootstrap job's key
  is hard-coded to `AdminPassword`. These are OpenStack administrative effects
  beyond Kubernetes namespace edit permissions, not cross-namespace Secret reads.
- `spec.externalKeystoneAPI` and `override.service.{internal,public}.endpointURL`
  can select an external identity service. [External reconciliation][external-api]
  copies the URLs into status, then [the admin client][scoped-client] uses the
  selected internal URL with `adminUser` and the selected secret password.
  This crosses the namespace boundary through the operator's outbound connection;
  the URL does not establish ownership of the remote service. [Validation][api-validation]
  checks external endpoint configuration, not Kubernetes namespace ownership.
- `spec.customServiceConfig`, `defaultConfigOverwrite`, `enableSecureRBAC`, and
  `httpdCustomization.customConfigSecret` influence the shared identity service's
  configuration. [Rendering][config-render] incorporates custom data and httpd
  configuration; [the config template][config-template] uses `enableSecureRBAC`
  for `enforce_scope` and `enforce_new_defaults`. The
  [volume builder][volumes] mounts the generated config, Fernet token keys and
  credential keys into the user-selected image. `extraMounts[].extraVol[]`
  supplies additional volumes/mounts to that workload. These controls must be
  delegated together with the workload's identity-service authority.

Boundary checks: the [schema][api-schema] exposes Secret references in `secret`,
TLS configuration, httpd customization and `federatedRealmConfig`; the
[controller][secret-reads], [httpd configuration lookup][config-render] and
[federation lookup][federation-reads] resolve these using the CR namespace. Secret names
alone do not prove a cross-namespace read, nor does a Secret reference alone
exceed ordinary namespace edit permissions. `topologyRef.namespace` is explicitly
validated against the CR namespace ([validation][api-validation]). Database,
Memcached and network attachment lookups likewise use the CR namespace
([controller][local-dependencies]). The current extra-volume schema has no
`hostPath`; no host filesystem or host-network bypass is asserted. The proven
SCC and OpenStack administrative paths already make the role Escalating.

### Escalation example

These are source-derived reproduction instructions, not commands executed as
part of this review. Use an administrator-prepared disposable OpenShift namespace
`keystone-review` with a working local KeystoneAPI named `keystone`, initially
one replica, its database/Memcached/Secrets and the reviewed operator. Its UID
range must exclude 42425. For this `oc patch` step, the test user needs the opt-in
API edit role below **and `get` on `keystoneapis` in `keystone-review`**, because
some oc/kubectl clients read the named object before sending the PATCH. For
example, the administrator can additionally bind
`keystoneapis.keystone.openstack.org-v1beta1-view` with a RoleBinding in that
namespace. The test user must have no direct SCC-use grant.

```sh
# As the delegated user: this single CR write requests another nonroot-v2 pod.
oc -n keystone-review patch keystoneapis.keystone.openstack.org keystone \
  --type=merge -p '{"spec":{"replicas":2}}'

# As the administrator: observe the namespace range and resulting SCC/UID.
oc get namespace keystone-review \
  -o jsonpath='{.metadata.annotations.openshift\.io/sa\.scc\.uid-range}{"\n"}'
oc -n keystone-review get pods \
  -o custom-columns='NAME:.metadata.name,SCC:.metadata.annotations.openshift\.io/scc,UID:.spec.securityContext.runAsUser,SA:.spec.serviceAccountName'
oc -n keystone-review get roles,rolebindings -o yaml
```

Expected evidence is a Keystone pod admitted under `nonroot-v2` with UID 42425
and an operator-created role/binding allowing that SCC. A `Forbidden` error
saying the user cannot `get` `keystoneapis` means the client's preliminary read
failed before the PATCH; correct the read permission and retry. This is distinct
from a pod-admission failure after the CR update succeeds, which should be
investigated through workload events and SCC admission errors. Admission failure or
different deployed source must be investigated rather than treated as a
successful reproduction. This example does not require exposing credentials
or running a privileged container.

### Explicit opt-in role

Save as `keystoneapi-explicit-editor.yaml`. This differently named role has
only the reviewed edit verbs and deliberately has no aggregation labels.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: keystoneapi-explicit-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: [keystone.openstack.org]
  resources: [keystoneapis]
  verbs: [create, update, patch, delete]
```

```sh
# As cluster-admin; replace trusted-user with the intended identity.
oc create -f keystoneapi-explicit-editor.yaml
oc -n keystone-review create rolebinding keystoneapi-explicit-editor \
  --clusterrole=keystoneapi-explicit-editor --user=trusted-user
```

The RoleBinding limits Kubernetes authorization to this namespace; it does not
confine the operator's SCC or external OpenStack side effects.

## KeystoneAPI view

`keystoneapis.keystone.openstack.org-v1beta1-view`: **Escalating** because
[the equivalent viewer][api-viewer] lacks aggregation labels (rule 4).
It grants only `get/list/watch`, not Secret reads or mutation. The API edit
paths above do not arise from view access alone. See the [conflict analysis](#manifest-comparison-and-conflicts).

## KeystoneEndpoint edit

`keystoneendpoints.keystone.openstack.org-v1beta1-edit`: **Escalating** under
the manifest rule ([editor][endpoint-editor]) and the catalog mutation path.

The complete spec consists of `serviceName` and the `endpoints` URL map
([types][endpoint-types]). The [reconciler][endpoint-auth] finds a KeystoneAPI in
the same namespace and obtains a system-scoped admin client. It resolves
`serviceName` to a ready KeystoneService in that namespace
([lookup][endpoint-lookup]), then [creates or updates catalog endpoints][endpoint-write]
with the supplied `endpoints.public`, `endpoints.internal` or `endpoints.admin`
URL. Removing entries can [delete registered endpoints][endpoint-delete].
Those catalog entries belong to the shared OpenStack identity service, not a
Kubernetes namespace. The [operand policy][operand-endpoint] requires admin for
these operations. URL changes can redirect catalog consumers outside the
namespace; neither read access to credentials nor control over another
namespace's CR is required. The operator need not itself fetch the supplied
service URL for the catalog mutation to be an escalation.

### Escalation example

Prerequisites: the disposable deployment described above, a ready
KeystoneService named `review-service`, and no other controller managing the
test endpoint. The delegated user needs the opt-in endpoint edit role below.

```sh
# As the delegated user: publish a URL outside the namespace via admin credentials.
oc -n keystone-review create -f - <<'YAML'
apiVersion: keystone.openstack.org/v1beta1
kind: KeystoneEndpoint
metadata:
  name: review-endpoint
spec:
  serviceName: review-service
  endpoints:
    public: https://catalog-review.invalid/v3
YAML

# As the administrator: observe the ID/URL after successful reconciliation.
oc -n keystone-review get keystoneendpoints.keystone.openstack.org review-endpoint \
  -o jsonpath='{.status.endpointIDs}{"\n"}{.status.endpoints}{"\n"}{.status.conditions}{"\n"}'
```

The reserved `.invalid` hostname demonstrates catalog redirection without a
credential-collection server. Success requires the controller to report the
registered endpoint ID and URL; a CR write alone is not evidence that the remote
operation succeeded. The read-back uses the administrator's account because the
edit-only role does not grant `get`. These commands have not been run here.

### Explicit opt-in role

Save as `keystoneendpoint-explicit-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: keystoneendpoint-explicit-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: [keystone.openstack.org]
  resources: [keystoneendpoints]
  verbs: [create, update, patch, delete]
```

```sh
# As cluster-admin.
oc create -f keystoneendpoint-explicit-editor.yaml
oc -n keystone-review create rolebinding keystoneendpoint-explicit-editor \
  --clusterrole=keystoneendpoint-explicit-editor --user=trusted-user
```

## KeystoneEndpoint view

`keystoneendpoints.keystone.openstack.org-v1beta1-view`: **Escalating** because
[the equivalent viewer][endpoint-viewer] lacks aggregation labels (rule 4).
Read-only access exposes catalog URLs, IDs and conditions but cannot write
endpoints. This is the manifest-rule conflict, not a demonstrated read-triggered
catalog modification.

## KeystoneService edit

`keystoneservices.keystone.openstack.org-v1beta1-edit`: **Escalating** under
the manifest rule ([editor][service-editor]) and the service/user administration path.

All spec fields and their effects are visible in the [types][service-types]:

- `serviceType` and `serviceName` select an existing OpenStack service or name a
  new one. `serviceDescription` and `enabled` create/update that service using
  [the admin-authenticated reconciler][service-write]. This can alter a shared
  service's availability; [operand service policy][operand-service] requires admin.
- `serviceUser`, `secret` and `passwordSelector` cause the controller to read a
  password from a same-namespace Secret, create the named user in the `default`
  domain, create/find the `service` project, and assign **both `admin` and
  `service` roles on that project** ([implementation][service-user]). This is an
  OpenStack privilege grant. It is not a Kubernetes cluster-admin grant, and
  this code does not assign system admin to the service user.
- The controller authenticates using [KeystoneAPI admin credentials][service-auth],
  not the requesting Kubernetes user's OpenStack identity. Deleting the CR can
  also [delete the corresponding user and service][service-delete].

Secret lookup is namespace-local; the escalation is using the operator's
OpenStack authority to create privileged users and shared catalog entries.
Effects can reach an external Keystone selected by the namespace's KeystoneAPI.

### Escalation example

Prerequisites: the disposable deployment above. The administrator provisions a
test-only Secret `review-service-password` with key `password` and an approved
disposable password; no real credential value is embedded here. No existing
OpenStack user or service should use the test name. The delegated user needs
only the opt-in service edit role below, not Secret read permission.

```sh
# As the delegated user: ask the operator to create an OpenStack service user.
oc -n keystone-review create -f - <<'YAML'
apiVersion: keystone.openstack.org/v1beta1
kind: KeystoneService
metadata:
  name: review-service
spec:
  serviceType: review
  serviceName: review-service
  serviceDescription: Namespace delegation review
  enabled: true
  serviceUser: review-service
  secret: review-service-password
  passwordSelector: password
YAML

# As the administrator: observe service/user reconciliation without reading passwords.
oc -n keystone-review get keystoneservices.keystone.openstack.org review-service \
  -o jsonpath='{.status.serviceID}{"\n"}{.status.conditions}{"\n"}'
```

After successful user reconciliation, the source path assigns `admin` and
`service` on project `service`. An OpenStack administrator can independently
confirm that assignment through its existing authenticated administrative client.
No authentication attempt or credential disclosure is necessary for this review.
These commands are documented, not executed.

### Explicit opt-in role

Save as `keystoneservice-explicit-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: keystoneservice-explicit-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: [keystone.openstack.org]
  resources: [keystoneservices]
  verbs: [create, update, patch, delete]
```

```sh
# As cluster-admin.
oc create -f keystoneservice-explicit-editor.yaml
oc -n keystone-review create rolebinding keystoneservice-explicit-editor \
  --clusterrole=keystoneservice-explicit-editor --user=trusted-user
```

## KeystoneService view

`keystoneservices.keystone.openstack.org-v1beta1-view`: **Escalating** because
[the equivalent viewer][service-viewer] lacks aggregation labels (rule 4).
`get/list/watch` can reveal service metadata and Secret/key names, but do not
grant access to Secret values or invoke user/role creation. The most-restrictive
manifest rule decides this classification.

## Operator owners

[OWNERS][owners] lists `openstack-approvers` and `security-approvers` for both
approvers and reviewers. Expanding [OWNERS_ALIASES][owner-aliases] yields, for
both lists: `abays`, `dprince`, `stuggi`, `afaranha`, `d34dh0r53`, `Deydra71`,
`dmendiza`, `jagee`, `mauricioharley`, `millevy`, `vakwetu`, `xek`.

## Validation and conventions

The CRD/version/role filenames and quoted annotation follow neighboring
Barbican/TangServer roles and the merged
[admin-annotation change](https://github.com/openshift/operator-framework-olm/commit/e0354ed4a5c8aef6df26e53b651eba1e82b33aa7).
The recent [TangServer correction](https://github.com/openshift/operator-framework-olm/commit/b986952dbd894823d856bae6b6d1ffd34f2043bc)
also retains this layout. No existing static-role aggregation labels or escalation
summary files were present in the reviewed base. No Safe role is produced here,
so no aggregation label is added.

Validation covers YAML parsing, nine-role coverage, absence of aggregation labels,
unchanged role names/rules, unchanged admin manifests, namespaced CRD scopes,
embedded example YAML and shell syntax, Markdown source links/anchors, and a
diff restricted to this operator directory. The repository Makefile has no target
that verifies `static-cluster-roles`; its manifest generator targets OLM/CVO
manifests. No live cluster or OpenStack reproduction was performed.

[operator-readme]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/README.md#L1-L22
[bootstrap]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/keystone/bootstrap.go#L35-L136
[operand-bootstrap]: https://github.com/openstack/keystone/blob/077fafc4144c0bee61c057cb5f0a1a335eedf5cc/keystone/cmd/bootstrap.py#L210-L317
[operand-readme]: https://github.com/openstack/keystone/blob/077fafc4144c0bee61c057cb5f0a1a335eedf5cc/README.rst#L1-L11
[operator-dependencies]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/go.mod#L12-L19
[api-crd]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/crd/bases/keystone.openstack.org_keystoneapis.yaml#L1-L18
[endpoint-crd]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/crd/bases/keystone.openstack.org_keystoneendpoints.yaml#L1-L18
[service-crd]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/crd/bases/keystone.openstack.org_keystoneservices.yaml#L1-L18
[operand-tree]: https://github.com/openstack/keystone/tree/077fafc4144c0bee61c057cb5f0a1a335eedf5cc
[operand-endpoint]: https://github.com/openstack/keystone/blob/077fafc4144c0bee61c057cb5f0a1a335eedf5cc/keystone/common/policies/endpoint.py#L54-L99
[operand-service]: https://github.com/openstack/keystone/blob/077fafc4144c0bee61c057cb5f0a1a335eedf5cc/keystone/common/policies/service.py#L54-L95
[deployment]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/keystone/deployment.go#L165-L205
[scc-grant]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneapi_controller.go#L565-L590
[rbac-helper]: https://github.com/openstack-k8s-operators/lib-common/blob/fca0758a014d91802bfddd150f27d686effbac82/modules/common/rbac/rbac.go#L31-L140
[security-helper]: https://github.com/openstack-k8s-operators/lib-common/blob/fca0758a014d91802bfddd150f27d686effbac82/modules/common/pod/security.go#L23-L80
[users]: https://github.com/openstack-k8s-operators/lib-common/blob/fca0758a014d91802bfddd150f27d686effbac82/modules/users/registry.go#L84-L85
[admin-client]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/api/v1beta1/keystoneapi.go#L120-L154
[external-api]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneapi_controller.go#L804-L898
[scoped-client]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/api/v1beta1/keystoneapi.go#L175-L225
[api-validation]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/api/v1beta1/keystoneapi_webhook.go#L109-L130
[config-render]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneapi_controller.go#L1613-L1665
[config-template]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/templates/keystoneapi/config/keystone.conf#L28-L30
[volumes]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/keystone/volumes.go#L26-L160
[api-schema]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/crd/bases/keystone.openstack.org_keystoneapis.yaml
[secret-reads]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneapi_controller.go#L937-L1007
[local-dependencies]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneapi_controller.go#L1125-L1367
[endpoint-types]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/api/v1beta1/keystoneendpoint_types.go#L26-L34
[endpoint-auth]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneendpoint_controller.go#L150-L220
[endpoint-lookup]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneendpoint_controller.go#L376-L401
[endpoint-write]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneendpoint_controller.go#L504-L558
[endpoint-delete]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneendpoint_controller.go#L469-L500
[service-types]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/api/v1beta1/keystoneservice_types.go#L26-L51
[service-write]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneservice_controller.go#L420-L482
[service-user]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneservice_controller.go#L484-L567
[service-auth]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneservice_controller.go#L156-L247
[service-delete]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneservice_controller.go#L258-L317
[owners]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/OWNERS
[owner-aliases]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/OWNERS_ALIASES
[api-editor]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/rbac/keystoneapi_editor_role.yaml
[api-viewer]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/rbac/keystoneapi_viewer_role.yaml
[endpoint-editor]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/rbac/keystoneendpoint_editor_role.yaml
[endpoint-viewer]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/rbac/keystoneendpoint_viewer_role.yaml
[service-editor]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/rbac/keystoneservice_editor_role.yaml
[service-viewer]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/config/rbac/keystoneservice_viewer_role.yaml
[federation-reads]: https://github.com/openstack-k8s-operators/keystone-operator/blob/e453e2f9e880f97bdddb8ba02a775354595ba7b1/internal/controller/keystoneapi_controller.go#L2006-L2017
