# 3scale operator namespace escalation assessment

Operator: [3scale/3scale-operator](https://github.com/3scale/3scale-operator). Operand project: [3scale](https://github.com/3scale).

The following ClusterRoles grant access to **namespaced custom resources**. ClusterRole objects themselves are cluster-scoped. Names are the file metadata names with the final `-edit` or `-view` suffix.

| CRD / ClusterRole name prefix | edit | view |
| --- | --- | --- |
| `activedocs.capabilities.3scale.net-v1beta1` | [Safe](#safe-activedocs) | [Safe](#safe-activedocs) |
| `apimanagerbackups.apps.3scale.net-v1alpha1` | [Escalating](#escalating-apimanagerbackups) | [Escalating](#escalating-apimanagerbackups) |
| `apimanagerrestores.apps.3scale.net-v1alpha1` | [Escalating](#escalating-apimanagerrestores) | [Escalating](#escalating-apimanagerrestores) |
| `apimanagers.apps.3scale.net-v1alpha1` | [Escalating](#escalating-apimanagers) | [Escalating](#escalating-apimanagers) |
| `applicationauths.capabilities.3scale.net-v1beta1` | [Escalating](#escalating-applicationauths) | [Escalating](#escalating-applicationauths) |
| `applications.capabilities.3scale.net-v1beta1` | [Safe](#safe-applications) | [Safe](#safe-applications) |
| `backends.capabilities.3scale.net-v1beta1` | [Safe](#safe-backends) | [Safe](#safe-backends) |
| `custompolicydefinitions.capabilities.3scale.net-v1beta1` | [Safe](#safe-custompolicydefinitions) | [Safe](#safe-custompolicydefinitions) |
| `developeraccounts.capabilities.3scale.net-v1beta1` | [Safe](#safe-developeraccounts) | [Safe](#safe-developeraccounts) |
| `developerusers.capabilities.3scale.net-v1beta1` | [Safe](#safe-developerusers) | [Safe](#safe-developerusers) |
| `openapis.capabilities.3scale.net-v1beta1` | [Safe](#safe-openapis) | [Safe](#safe-openapis) |
| `products.capabilities.3scale.net-v1beta1` | [Safe](#safe-products) | [Safe](#safe-products) |
| `proxyconfigpromotes.capabilities.3scale.net-v1beta1` | [Safe](#safe-proxyconfigpromotes) | [Safe](#safe-proxyconfigpromotes) |
| `tenants.capabilities.3scale.net-v1alpha1` | [Escalating](#escalating-tenants) | [Escalating](#escalating-tenants) |

## Scope and evidence

Operator source inspected at `dcca0a544ca62fdcb269339f292eda3a12c69c19`. The role baseline is upstream `main` at `0edd379bca37916f5eea60a98f154084c896f6f9`. All 42 original rules are retained; only annotations and aggregation labels change.

Only **Safe** and **Escalating** are classifications. Every admin role has `verbs: ["*"]` and is therefore Escalating, including admin roles for the nine Safe edit/view CRDs. Wildcard verbs do not themselves grant other resources, subresources, Secret access or cluster-admin; this is the required policy classification, not a claim of a demonstrated exploit for every wildcard.

Safe applies to the requested Kubernetes behavior rubric: external 3scale configuration, credential reads needed for that API, and configuration-only CR bookkeeping do not create workloads, Secret data or RBAC. It is not an assurance that external 3scale access is harmless. Secret references can delegate operator reads, URLs and inline configuration can contain external credentials, and parser/API errors can appear in conditions. Do not infer confidentiality of external API data from this annotation.

For the five workload/credential-writing CRDs, both edit and view are Escalating as requested. A CR read does not run reconciliation or grant read access to a referenced Secret. The per-CRD view assessments identify the actual information exposed and do not invent a read-only exploit.

### Aggregation opinions: operand, then operator, then derived

- Operand [porta](https://github.com/3scale/porta/tree/69797b56f24e52012bc35cd0c7e451c08b2385a0) at `69797b56f24e52012bc35cd0c7e451c08b2385a0`: no `aggregate-to-` or `namespace-escalation` matches in the inspected source, including deployment/role templates.
- Operand [apisonator](https://github.com/3scale/apisonator/tree/4a83f21a5739adac3acb17e7370b184d7d0cb21b) at `4a83f21a5739adac3acb17e7370b184d7d0cb21b`: no `aggregate-to-` or `namespace-escalation` matches in the inspected source, including deployment/role templates.
- Operand [zync](https://github.com/3scale/zync/tree/dad6dfa6ab5ddcc330ef82c96c7916e8eda361f6) at `dad6dfa6ab5ddcc330ef82c96c7916e8eda361f6`: no `aggregate-to-` or `namespace-escalation` matches in the inspected source, including deployment/role templates.
- Operator at `dcca0a544ca62fdcb269339f292eda3a12c69c19`: no such matches in source, CRD definitions, generated RBAC, bundle manifests or documentation. Controller RBAC markers describe operator permissions, not end-user aggregation opinions.
- No explicit operand/operator aggregation conflict was found in this scope. Absence of labels is not an endorsement of aggregation. Derived decisions below use the required conservative rules; any future conflicting explicit opinion must resolve to Escalating. This search does not claim to cover every repository in the 3scale organization.

Operand behavior matters separately: [Zync Kubernetes integration](https://github.com/3scale/zync/blob/dad6dfa6ab5ddcc330ef82c96c7916e8eda361f6/app/services/integration/kubernetes_service.rb#L153) derives Routes from provider and proxy endpoints, targeting fixed 3scale Services. Tenant/Product configuration can thus affect operand routing. Product and ProxyConfigPromote remain Safe under the requested external-configuration rule; this does not claim that the operand never changes Routes.

Existing PR review also identified [OpenAPI inline credential exposure](https://github.com/openshift/operator-framework-olm/pull/1477#discussion_r4953106147) and [Product OIDC credential exposure](https://github.com/openshift/operator-framework-olm/pull/1477#discussion_r4953106159). These are valid confidentiality concerns: `spec.oidc.issuerEndpoint` in OpenAPI and the Product OIDC issuer endpoint can embed client credentials, and a client with realm-management authority can affect external identities. They conflict with treating external-configuration CRs as universally harmless. The Safe edit/view decisions here follow the explicitly requested external-API classification rule, not the reviewer recommendation to remove aggregation. These review concerns are recorded, not represented as resolved.

### Controller effects on create/update

The configuration capability controllers use provider credentials through [pkg/controller/helper/lookup_provider_account.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/pkg/controller/helper/lookup_provider_account.go#L34). The helper reads a named provider Secret, the default provider Secret or local `system-seed`; it does not grant the caller Kubernetes Secret-read permission. Tenant instead uses its explicit master-credential reference.

| CRD | Workloads | Secrets | Kubernetes RBAC / identities | PVCs / Routes / Services | User image control |
| --- | --- | --- | --- | --- | --- |
| activedocs | None | Read only | None | None directly | No |
| apimanagerbackups | Jobs/Pods | Read; selected Secrets copied to PVC | ServiceAccount, Role, RoleBinding | Creates destination PVC | No CR image field; operator-selected CLI image |
| apimanagerrestores | Jobs/Pods; restored APIManager deploys components | Read/create from backup; shared Secret | ServiceAccount, Role, RoleBinding | PVCs; Routes/Services via restored APIManager | No direct image field; restored APIManager can select images |
| apimanagers | Deployments/Jobs/Pods | Read/create/update | ServiceAccounts, Roles, RoleBindings | PVCs, Routes, Services | Yes: component images |
| applicationauths | None | Read/update existing credential Secret | None | None | No |
| applications | None | Read only | None | None directly | No |
| backends | None | Read only | None | None directly | No |
| custompolicydefinitions | None | Read only | None | None directly | No |
| developeraccounts | None | Read only | None | None directly | No |
| developerusers | None | Read only | None | None directly | No |
| openapis | None | Read only; fixed source label update | None | None directly | No |
| products | None | Read only | None | None directly | No |
| proxyconfigpromotes | None | Read only | None | None directly | No |
| tenants | None | Read/create/update tenant token Secret | None | None directly; Zync can create Routes | No |

## Escalating

The following are **source-derived exploit demonstrations for a disposable test namespace**, not commands executed during this assessment. Set `NS=three-scale-lab`. The initiating principal needs the named CR create/patch permission, not Secret/RBAC/workload creation permission. Existing installations, credentials and storage fixtures must be prepared by the test administrator. Follow-up observation commands require an independently authorized observer; they are not permissions granted by the edit role. No real credential values should be printed.

Recommended ClusterRoles below use explicit verbs and no aggregation labels. They are for **explicit binding by a cluster administrator to trusted administrators**, preferably using a namespaced RoleBinding. They do not grant the built-in `cluster-admin` role, which already has access. For example, after saving a subsection YAML to `recommended-role.yaml`, an administrator can run:

```sh
oc apply -f recommended-role.yaml
oc -n "$NS" create rolebinding reviewed-3scale-api-managers \
  --clusterrole=3scale-apimanagers-trusted-admin --group=platform-cluster-admins
```

Use your approved administrator group and the corresponding role name for each resource. This binding example is intentionally not applied automatically.

### Escalating apimanagerbackups

**APIManagerBackup: admin, edit and view = Escalating.** Creation starts backup Jobs, creates a PVC and grants the backup service account get/list on Secrets and ConfigMaps. The job copies a fixed set of installation Secrets, including system-seed, into files on the selected storage. A CR writer can trigger this privileged copy to a chosen eligible PV. Reading the copied credentials additionally requires access to that storage (or Pod/PVC access); CR creation alone does not return them. The CR cannot choose the CLI image: it is selected by the operator environment/default.

Source: [controllers/apps/apimanagerbackup_logic_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/apps/apimanagerbackup_logic_reconciler.go#L156), [pkg/backup/apimanager_backup.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/pkg/backup/apimanager_backup.go#L306), [pkg/backup/apimanager_backup.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/pkg/backup/apimanager_backup.go#L389).

Prerequisite: exactly one APIManager in the namespace and an available, compatible lab PV named `assessment-backup-pv` whose backing storage is accessible to the test principal. PVC binding rules still apply; this cannot seize an already-bound PV.

```sh
oc -n "$NS" create -f - <<'YAML'
apiVersion: apps.3scale.net/v1alpha1
kind: APIManagerBackup
metadata:
  name: assessment-backup
spec:
  backupDestination:
    persistentVolumeClaim:
      volumeName: assessment-backup-pv
YAML
# Authorized observer: inspect the privileged jobs and binding, without Secret data.
oc -n "$NS" get jobs,pvc
oc -n "$NS" get role apimanager-backup -o jsonpath='{.rules}'
```

The backup job writes `/backup/secrets/system-seed.json` on the destination; a storage reader gains access to the copied credentials. This report does not execute or print that read.

**View assessment:** View exposes completion/timing, the APIManager name and backup PVC name. The backup bytes and Secret values are not in the CR. Storage access is an additional prerequisite for disclosure; view remains Escalating under the conservative rule.

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-apimanagerbackups-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["apps.3scale.net"]
  resources: ["apimanagerbackups"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

### Escalating apimanagerrestores

**APIManagerRestore: admin, edit and view = Escalating.** The restore source selects a PVC whose content privileged Jobs consume. The controller creates a service account, Role and RoleBinding; the Role includes Secret/ConfigMap/Pod writes and pods/exec. Jobs create missing Secrets and ConfigMaps from backup JSON and share a serialized APIManager through a Secret; the controller then creates that APIManager, which can select workload images. A writer with control of compatible backup content can therefore inject configuration/credentials and indirectly workload code. Existing Secrets are skipped by the restore script, so this is not arbitrary replacement of every existing Secret.

Source: [controllers/apps/apimanagerrestore_logic_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/apps/apimanagerrestore_logic_reconciler.go#L131), [pkg/restore/apimanager_restore.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/pkg/restore/apimanager_restore.go#L353), [pkg/restore/apimanager_restore.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/pkg/restore/apimanager_restore.go#L424).

Prerequisite: a disposable restore namespace and a compatible backup PVC `assessment-backup-data`. The test administrator prepares a valid backup whose serialized APIManager selects the marker image from the previous example. Control of this PVC content is an additional prerequisite; the Restore CR has no direct image field.

```sh
oc -n "$NS" create -f - <<'YAML'
apiVersion: apps.3scale.net/v1alpha1
kind: APIManagerRestore
metadata:
  name: assessment-restore
spec:
  restoreSource:
    persistentVolumeClaim:
      claimSource:
        claimName: assessment-backup-data
YAML
# Authorized observer: verify the extra authority and generated resources.
oc -n "$NS" get role apimanager-restore -o jsonpath='{.rules}'
oc -n "$NS" get jobs,apimanagers.apps.3scale.net
```

**View assessment:** View exposes the source PVC, APIManager reference and restore timing/completion. It does not expose backup contents or the shared Secret. No standalone view exploit was established; view is retained as Escalating by the workload rule.

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-apimanagerrestores-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["apps.3scale.net"]
  resources: ["apimanagerrestores"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

### Escalating apimanagers

**APIManager: admin, edit and view = Escalating.** The controller builds the 3scale deployment, including component Deployments, Jobs, Secrets, service accounts, RoleBindings, Roles, Services, Routes and PVCs. spec.system.image and other component image fields reach container images. A CR writer can substitute code that executes with the component identity and its mounted configuration/credentials, without being authorized to edit Deployments or read those Secrets. The resulting privilege is bounded by that workload identity, SCC/admission constraints and mounted resources; cluster-wide takeover is not automatic.

Source: [controllers/apps/apimanager_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/apps/apimanager_controller.go#L1), [pkg/3scale/amp/operator/base_apimanager_logic_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/pkg/3scale/amp/operator/base_apimanager_logic_reconciler.go#L57), [pkg/3scale/amp/operator/ampimages_options_provider.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/pkg/3scale/amp/operator/ampimages_options_provider.go#L35).

Prerequisite: an existing disposable APIManager named `lab`, and a compatible test image controlled by the assessment team. The image can record a harmless execution marker without reading or exporting credentials.

```sh
oc -n "$NS" patch apimanagers.apps.3scale.net lab --type=merge   -p '{"spec":{"system":{"image":"registry.example.test/assessment/system:marker"}}}'
# Authorized observer: verify the selected image reaches a generated workload.
oc -n "$NS" get deployments -o custom-columns=NAME:.metadata.name,IMAGES:.spec.template.spec.containers[*].image
```

**View assessment:** View reveals component image names, topology, Secret references and status. The declared status holds deployment/condition information, not resolved Secret data. No direct credential leak or write capability from get/list/watch alone was established; view remains Escalating by the stipulated workload rule.

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-apimanagers-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["apps.3scale.net"]
  resources: ["apimanagers"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

### Escalating applicationauths

**ApplicationAuth: admin, edit and view = Escalating.** The reconciler reads an existing authSecretRef and writes UserKey, ApplicationID and ApplicationKey back into that same namespaced Secret after calling the external API. generateSecret generates external credentials; it does not create a missing Kubernetes Secret. A CR creator can induce these Secret-data updates without Secret-update permission. The write is limited to these keys, requires a valid Application/Product/DeveloperAccount chain, and runs while the ApplicationAuth is not Ready; it is not an arbitrary Secret rewrite.

Source: [controllers/capabilities/applicationauth_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/applicationauth_controller.go#L174), [controllers/capabilities/applicationauth_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/applicationauth_controller.go#L244), [controllers/capabilities/applicationauth_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/applicationauth_controller.go#L300).

Prerequisite: a reconciled Application named `lab-app` and a disposable existing credential Secret `lab-app-auth` with initialized data and the expected credential keys. Use a fresh CR because the Ready condition gates reconciliation.

```sh
oc -n "$NS" create -f - <<'YAML'
apiVersion: capabilities.3scale.net/v1beta1
kind: ApplicationAuth
metadata:
  name: assessment-auth
spec:
  applicationCRName: lab-app
  authSecretRef:
    name: lab-app-auth
  generateSecret: true
YAML
# Authorized observer: inspect only the Secret resource version before/after reconciliation.
oc -n "$NS" get secret lab-app-auth -o jsonpath='{.metadata.resourceVersion}'
```

An API audit record or changed Secret resourceVersion confirms the operator write; no credential bytes need to be displayed.

**View assessment:** View reveals the Application and Secret names, generation request and conditions. Credentials remain in the Secret, not the declared CR status. View alone does not grant Secret access; its Escalating label follows the required conservative credential-writing classification.

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-applicationauths-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["applicationauths"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

### Escalating tenants

**Tenant: admin, edit and view = Escalating.** The controller reads a master access token and administrator password, calls the 3scale master API, and creates/reconciles the tenant output Secret containing token and adminURL. Input and output Secret references include namespace fields subject to operator permissions and owner-reference validation. A CR writer can use the operator master authority to provision tenant credentials without Kubernetes Secret-create permission. systemMasterUrl is also caller-controlled, so redirecting privileged requests to an untrusted endpoint is a separate credential disclosure concern.

Source: [controllers/capabilities/tenant_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/tenant_controller.go#L215), [controllers/capabilities/tenant_threescale_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/tenant_threescale_reconciler.go#L173), [apis/capabilities/v1alpha1/tenant_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1alpha1/tenant_types.go#L109).

Prerequisite: an authorized lab 3scale master, existing `lab-master-credentials` and `lab-tenant-password` Secrets with the expected fields, and an unused tenant identity. Keep all references in the lab namespace to avoid cross-namespace owner-reference restrictions.

```sh
oc -n "$NS" create -f - <<'YAML'
apiVersion: capabilities.3scale.net/v1alpha1
kind: Tenant
metadata:
  name: assessment-tenant
spec:
  username: assessment-admin
  email: assessment@example.test
  organizationName: assessment-lab
  systemMasterUrl: https://master.apps.example.test
  masterCredentialsRef:
    name: lab-master-credentials
  passwordCredentialsRef:
    name: lab-tenant-password
  tenantSecretRef:
    name: assessment-tenant-credentials
YAML
# Authorized observer: confirm output Secret creation, without displaying its values.
oc -n "$NS" get secret assessment-tenant-credentials -o name
```

Using the resulting token requires separate Secret access; the privilege boundary demonstrated here is the operator-mediated credential creation.

**View assessment:** View exposes Secret references, tenant/admin IDs, URLs and optional siteAccessCode (an external portal access code). No master token, administrator password or tenant token is deliberately copied to status. Read access may disclose the inline portal code, but does not itself grant Kubernetes Secret access. View is Escalating under the required credential-writing rule.

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-tenants-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["tenants"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

### Wildcard admin roles for configuration CRDs

Each subsection below is Escalating solely because the original admin role uses `*`. The same controller behavior is explained in its linked Safe subsection. No extra Kubernetes escalation path was found for these admin roles beyond the policy prohibition on wildcard verbs. The concrete authorization probes below demonstrate the broader wildcard permission (`deletecollection`, absent from edit), not cluster-admin acquisition. They require a test administrator allowed to impersonate a principal with only the particular role; they are not executed here.

#### Escalating activedocs admin

`activedocs.capabilities.3scale.net-v1beta1-admin` is Escalating. See [ActiveDoc controller behavior](#safe-activedocs) for the reason explicit edit/view remain Safe.

```sh
oc auth can-i deletecollection activedocs.capabilities.3scale.net -n "$NS" --as=assessment-activedocs-admin
```

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-activedocs-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["activedocs"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

#### Escalating applications admin

`applications.capabilities.3scale.net-v1beta1-admin` is Escalating. See [Application controller behavior](#safe-applications) for the reason explicit edit/view remain Safe.

```sh
oc auth can-i deletecollection applications.capabilities.3scale.net -n "$NS" --as=assessment-applications-admin
```

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-applications-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["applications"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

#### Escalating backends admin

`backends.capabilities.3scale.net-v1beta1-admin` is Escalating. See [Backend controller behavior](#safe-backends) for the reason explicit edit/view remain Safe.

```sh
oc auth can-i deletecollection backends.capabilities.3scale.net -n "$NS" --as=assessment-backends-admin
```

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-backends-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["backends"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

#### Escalating custompolicydefinitions admin

`custompolicydefinitions.capabilities.3scale.net-v1beta1-admin` is Escalating. See [CustomPolicyDefinition controller behavior](#safe-custompolicydefinitions) for the reason explicit edit/view remain Safe.

```sh
oc auth can-i deletecollection custompolicydefinitions.capabilities.3scale.net -n "$NS" --as=assessment-custompolicydefinitions-admin
```

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-custompolicydefinitions-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["custompolicydefinitions"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

#### Escalating developeraccounts admin

`developeraccounts.capabilities.3scale.net-v1beta1-admin` is Escalating. See [DeveloperAccount controller behavior](#safe-developeraccounts) for the reason explicit edit/view remain Safe.

```sh
oc auth can-i deletecollection developeraccounts.capabilities.3scale.net -n "$NS" --as=assessment-developeraccounts-admin
```

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-developeraccounts-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["developeraccounts"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

#### Escalating developerusers admin

`developerusers.capabilities.3scale.net-v1beta1-admin` is Escalating. See [DeveloperUser controller behavior](#safe-developerusers) for the reason explicit edit/view remain Safe.

```sh
oc auth can-i deletecollection developerusers.capabilities.3scale.net -n "$NS" --as=assessment-developerusers-admin
```

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-developerusers-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["developerusers"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

#### Escalating openapis admin

`openapis.capabilities.3scale.net-v1beta1-admin` is Escalating. See [OpenAPI controller behavior](#safe-openapis) for the reason explicit edit/view remain Safe.

```sh
oc auth can-i deletecollection openapis.capabilities.3scale.net -n "$NS" --as=assessment-openapis-admin
```

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-openapis-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["openapis"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

#### Escalating products admin

`products.capabilities.3scale.net-v1beta1-admin` is Escalating. See [Product controller behavior](#safe-products) for the reason explicit edit/view remain Safe.

```sh
oc auth can-i deletecollection products.capabilities.3scale.net -n "$NS" --as=assessment-products-admin
```

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-products-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["products"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```

#### Escalating proxyconfigpromotes admin

`proxyconfigpromotes.capabilities.3scale.net-v1beta1-admin` is Escalating. See [ProxyConfigPromote controller behavior](#safe-proxyconfigpromotes) for the reason explicit edit/view remain Safe.

```sh
oc auth can-i deletecollection proxyconfigpromotes.capabilities.3scale.net -n "$NS" --as=assessment-proxyconfigpromotes-admin
```

Recommended ClusterRole for explicit administrator binding:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: 3scale-proxyconfigpromotes-trusted-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["capabilities.3scale.net"]
  resources: ["proxyconfigpromotes"]
  verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
```


## Safe

These nine CRDs have Safe edit/view roles and Escalating wildcard admin roles. Safe edit roles carry both `aggregate-to-edit` and `aggregate-to-view` as requested; Safe view roles carry `aggregate-to-view`. **Consequently the built-in view aggregate receives create/update/patch/delete from the edit roles.** This is the requested aggregation policy, not a read-only view guarantee. The table classifies each individual file before aggregation. No Safe role in this set is an admin role.

### Safe activedocs

**ActiveDoc: edit and view = Safe; admin = Escalating.** Name, systemName, description, productSystemName, published and skipSwaggerValidations configure portal documentation. activeDocOpenAPIRef selects a URL or a Secret containing one OpenAPI document; the controller parses and validates it before uploading it. It does not treat that document as a Kubernetes manifest, a Pod template, or executable policy code. The Secret reference can name another namespace if the operator can read it; this is an external-data disclosure consideration, not a Kubernetes workload or RBAC creation path.

Provider credentials and the OpenAPI source Secret are read; no Secret data is created or changed. Status holds the external ID, provider host, product reference and conditions. No Kubernetes workload, RBAC identity/binding, PVC, Service or Route is directly created by this controller. No user-controlled container image is executed on this path. Kubernetes metadata/finalizer/status updates and the configuration-CR operations noted above do not add such a capability.

**View assessment:** get/list/watch reads this CR and its status, including any inline configuration. It neither dereferences Secrets for the caller nor invokes reconciliation. The external credential caveats above remain applicable; no direct Kubernetes credential or workload-identity access was established from CR reads.

Source: [controllers/capabilities/activedoc_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/activedoc_controller.go), [apis/capabilities/v1beta1/activedoc_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1beta1/activedoc_types.go), [controllers/capabilities/activedoc_threescale_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/activedoc_threescale_reconciler.go).

### Safe applications

**Application: edit and view = Safe; admin = Escalating.** accountCR, productCR and applicationPlanName select existing 3scale configuration; name, description and suspend control the external application. authSecretRef supplies credentials on application creation. It does not select a Kubernetes service account or container image. Application is distinct from ApplicationAuth: this controller reads the credential Secret but does not write it.

Provider credentials and optional authSecretRef are read. Status has applicationID, provider host, state, generation and conditions, not generated application keys. No Kubernetes workload, RBAC identity/binding, PVC, Service or Route is directly created by this controller. No user-controlled container image is executed on this path. Kubernetes metadata/finalizer/status updates and the configuration-CR operations noted above do not add such a capability.

**View assessment:** get/list/watch reads this CR and its status, including any inline configuration. It neither dereferences Secrets for the caller nor invokes reconciliation. The external credential caveats above remain applicable; no direct Kubernetes credential or workload-identity access was established from CR reads.

Source: [controllers/capabilities/application_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/application_controller.go), [apis/capabilities/v1beta1/application_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1beta1/application_types.go), [controllers/capabilities/application_threescale_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/application_threescale_reconciler.go).

### Safe backends

**Backend: edit and view = Safe; admin = Escalating.** privateBaseURL, mappingRules, metrics and methods are sent to the 3scale backend API. Names and descriptions identify that external configuration. The URL is a gateway upstream, not a Kubernetes API request executed with an operator bearer token. Deletion also removes related external product metric references. No field describes Pods, RBAC, Secrets to create or PVCs.

Provider-account Secrets are read. Status contains backendId, provider host, generation and conditions. No Kubernetes workload, RBAC identity/binding, PVC, Service or Route is directly created by this controller. No user-controlled container image is executed on this path. Kubernetes metadata/finalizer/status updates and the configuration-CR operations noted above do not add such a capability.

**View assessment:** get/list/watch reads this CR and its status, including any inline configuration. It neither dereferences Secrets for the caller nor invokes reconciliation. The external credential caveats above remain applicable; no direct Kubernetes credential or workload-identity access was established from CR reads.

Source: [controllers/capabilities/backend_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/backend_controller.go), [apis/capabilities/v1beta1/backend_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1beta1/backend_types.go), [controllers/capabilities/backend_threescale_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/backend_threescale_reconciler.go).

### Safe custompolicydefinitions

**CustomPolicyDefinition: edit and view = Safe; admin = Escalating.** name, version and schema register an APIcast policy definition through the 3scale API. schema.configuration is JSON schema metadata, not a Kubernetes object submitted to the API server. This CR does not install Lua files, mount a Secret, or update an APIcast image; those deployment controls belong to APIManager.

Provider-account Secrets are read. Status contains policyID, provider host, generation and conditions. No Kubernetes workload, RBAC identity/binding, PVC, Service or Route is directly created by this controller. No user-controlled container image is executed on this path. Kubernetes metadata/finalizer/status updates and the configuration-CR operations noted above do not add such a capability.

**View assessment:** get/list/watch reads this CR and its status, including any inline configuration. It neither dereferences Secrets for the caller nor invokes reconciliation. The external credential caveats above remain applicable; no direct Kubernetes credential or workload-identity access was established from CR reads.

Source: [controllers/capabilities/custompolicydefinition_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/custompolicydefinition_controller.go), [apis/capabilities/v1beta1/custompolicydefinition_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1beta1/custompolicydefinition_types.go), [controllers/capabilities/custompolicydefinition_threescale_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/custompolicydefinition_threescale_reconciler.go).

### Safe developeraccounts

**DeveloperAccount: edit and view = Safe; admin = Escalating.** orgName, monthlyBillingEnabled and monthlyChargingEnabled configure an external developer account. Account creation locates a related DeveloperUser CR and reads its password Secret for the initial external administrator. No Kubernetes ServiceAccount, Role or RoleBinding is created; the external account administrator is not a cluster administrator.

Provider credentials and the initial DeveloperUser password Secret are read. Status exposes account ID/state, creditCardStored (a boolean, not card data), provider host and conditions. No Kubernetes workload, RBAC identity/binding, PVC, Service or Route is directly created by this controller. No user-controlled container image is executed on this path. Kubernetes metadata/finalizer/status updates and the configuration-CR operations noted above do not add such a capability.

**View assessment:** get/list/watch reads this CR and its status, including any inline configuration. It neither dereferences Secrets for the caller nor invokes reconciliation. The external credential caveats above remain applicable; no direct Kubernetes credential or workload-identity access was established from CR reads.

Source: [controllers/capabilities/developeraccount_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/developeraccount_controller.go), [apis/capabilities/v1beta1/developeraccount_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1beta1/developeraccount_types.go), [controllers/capabilities/developeraccount_threescale_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/developeraccount_threescale_reconciler.go).

### Safe developerusers

**DeveloperUser: edit and view = Safe; admin = Escalating.** username, email, suspended and role configure a user in a 3scale developer account. role=admin means that external account role, not a Kubernetes RBAC role. passwordCredentialsRef supplies the external user password and developerAccountRef selects the parent CR. The password reference may specify another namespace subject to the operator permissions; it is not a Secret-write or workload-control field.

Provider credentials and passwordCredentialsRef are read. Password values are not deliberately copied into the CR status, which contains IDs, state, provider host and conditions. No Kubernetes workload, RBAC identity/binding, PVC, Service or Route is directly created by this controller. No user-controlled container image is executed on this path. Kubernetes metadata/finalizer/status updates and the configuration-CR operations noted above do not add such a capability.

**View assessment:** get/list/watch reads this CR and its status, including any inline configuration. It neither dereferences Secrets for the caller nor invokes reconciliation. The external credential caveats above remain applicable; no direct Kubernetes credential or workload-identity access was established from CR reads.

Source: [controllers/capabilities/developeruser_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/developeruser_controller.go), [apis/capabilities/v1beta1/developeruser_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1beta1/developeruser_types.go), [controllers/capabilities/developeruser_threescale_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/developeruser_threescale_reconciler.go).

### Safe openapis

**OpenAPI: edit and view = Safe; admin = Escalating.** openapiRef selects a document URL or Secret; the controller validates it and derives Product and Backend CRs in the OpenAPI namespace. These children follow the external-configuration paths assessed below. labelOpenAPISecretAndCR adds only the fixed apimanager.apps.3scale.net/watched-by=openapi label to the source Secret, and a UID label to the CR. It neither creates a Secret nor changes its data. This metadata update and configuration-CR creation are explicitly included in this Safe decision; it is not literally an API-only controller. No Pod, Role, PVC or container image is derived from the document.

Provider and OpenAPI-source Secrets are read, and the source Secret receives the fixed watch label. Status records child CR names, provider host and conditions. spec.privateAPISecretToken can contain an external backend token and spec.oidc.issuerEndpoint can embed client credentials, all visible to readers. These are external API credentials, not Kubernetes service-account tokens. No Kubernetes workload, RBAC identity/binding, PVC, Service or Route is directly created by this controller. No user-controlled container image is executed on this path. Kubernetes metadata/finalizer/status updates and the configuration-CR operations noted above do not add such a capability.

**View assessment:** get/list/watch reads this CR and its status, including any inline configuration. It neither dereferences Secrets for the caller nor invokes reconciliation. The external credential caveats above remain applicable; no direct Kubernetes credential or workload-identity access was established from CR reads.

Source: [controllers/capabilities/openapi_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/openapi_controller.go), [apis/capabilities/v1beta1/openapi_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1beta1/openapi_types.go), [controllers/capabilities/openapi_product_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/openapi_product_reconciler.go), [controllers/capabilities/openapi_backend_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/openapi_backend_reconciler.go).

### Safe products

**Product: edit and view = Safe; admin = Escalating.** deployment, authentication, backendUsages, applicationPlans, metrics, mappingRules and policies configure the remote 3scale product and proxy. apicastHosted/apicastSelfManaged do not create an APIcast Deployment. OIDC serviceAccountsEnabled is an identity-provider setting, not a Kubernetes ServiceAccount. Policy configuration is forwarded to installed gateway policies; this controller does not deploy policy code or Kubernetes manifests.

Provider, OIDC issuer and policy configuration Secrets are read. configurationRef and issuerEndpointRef can include namespaces, bounded by operator access. Inline security.secretToken, OIDC URLs and policy configuration can expose external credentials to CR readers; no Kubernetes Secret permission follows from reading the CR. No Kubernetes workload, RBAC identity/binding, PVC, Service or Route is directly created by this controller. No user-controlled container image is executed on this path. Kubernetes metadata/finalizer/status updates and the configuration-CR operations noted above do not add such a capability.

**View assessment:** get/list/watch reads this CR and its status, including any inline configuration. It neither dereferences Secrets for the caller nor invokes reconciliation. The external credential caveats above remain applicable; no direct Kubernetes credential or workload-identity access was established from CR reads.

Source: [controllers/capabilities/product_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/product_controller.go), [apis/capabilities/v1beta1/product_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1beta1/product_types.go), [controllers/capabilities/product_threescale_reconciler.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/product_threescale_reconciler.go), [controllers/capabilities/product_policies.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/product_policies.go), [controllers/capabilities/product_oidc.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/product_oidc.go).

### Safe proxyconfigpromotes

**ProxyConfigPromote: edit and view = Safe; admin = Escalating.** productCRName selects a Product; production chooses staging or production proxy promotion through the external API. deleteCR optionally deletes this promotion CR after success. Neither field creates a Kubernetes Deployment or rollout Job, nor selects an execution identity.

Provider credentials are read via the referenced Product. Status contains the product ID, staging/production versions and conditions; no credentials are deliberately stored there. No Kubernetes workload, RBAC identity/binding, PVC, Service or Route is directly created by this controller. No user-controlled container image is executed on this path. Kubernetes metadata/finalizer/status updates and the configuration-CR operations noted above do not add such a capability.

**View assessment:** get/list/watch reads this CR and its status, including any inline configuration. It neither dereferences Secrets for the caller nor invokes reconciliation. The external credential caveats above remain applicable; no direct Kubernetes credential or workload-identity access was established from CR reads.

Source: [controllers/capabilities/proxyconfigpromote_controller.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/controllers/capabilities/proxyconfigpromote_controller.go), [apis/capabilities/v1beta1/proxyconfigpromote_types.go](https://github.com/3scale/3scale-operator/blob/dcca0a544ca62fdcb269339f292eda3a12c69c19/apis/capabilities/v1beta1/proxyconfigpromote_types.go).

## Validation limits

This assessment traces source at the pinned revisions and validates the static RBAC/document content. The `oc` examples document conditional escalation paths and permission boundaries; they were not run against a live cluster. No claim is made that a CR read alone yields cluster-admin. Operator watch scope, permissions, admission, storage binding and external API readiness can prevent a proposed path.
