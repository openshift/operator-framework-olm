# Escalation assessment: local-storage-operator

## Summary: NAMESPACED ClusterRoles (edit/view)

These ClusterRoles grant access to namespaced resources in `local.storage.openshift.io`.
The table covers edit and view; all five admin roles are **Escalating** because
`verbs: ["*"]` is always escalating under this assessment policy.

| CRD | Version | Edit ClusterRole | View ClusterRole |
| --- | --- | --- | --- |
| LocalVolume | v1 | [Escalating](#localvolume-escalating) | [Safe](#localvolume-safe) |
| LocalVolumeSet | v1alpha1 | [Escalating](#localvolumeset-escalating) | [Safe](#localvolumeset-safe) |
| LocalVolumeDiscovery | v1alpha1 | [Escalating](#localvolumediscovery-escalating) | [Safe](#localvolumediscovery-safe) |
| LocalVolumeDiscoveryResult | v1alpha1 | [Escalating](#localvolumediscoveryresult-escalating) | [Safe](#localvolumediscoveryresult-safe) |
| LocalVolumeDeviceLink | v1 | [Escalating](#localvolumedevicelink-escalating) | [Safe](#localvolumedevicelink-safe) |

Role names follow `<plural>.local.storage.openshift.io-<version>-<admin|edit|view>`.
There are **10 Escalating** roles (admin and edit) and **5 Safe** roles (view).
Each manifest has the `security.openshift.io/namespace-escalation` annotation.
Only Safe view roles have `rbac.authorization.k8s.io/aggregate-to-view: "true"`;
Escalating roles have no aggregation labels.

- Operator repository: https://github.com/openshift/local-storage-operator
- Operand repository: https://github.com/kubernetes-sigs/sig-storage-local-static-provisioner

## Opinion conflicts

No aggregation opinions found — no conflicts

This applies to both the operator and operand source.

## Assessment scope and examples

The classifications apply to the supplied ClusterRoles: edit grants `create`,
`update`, `patch`, and `delete`; view grants `get`, `list`, and `watch`; admin
uses `*`. These rules name the main resources and do not grant `/status` access.
Deleting or changing storage configuration also carries availability and integrity
risks, so all four edit verbs remain outside aggregation.

The `oc` examples below illustrate abuse paths for a principal with the corresponding
write permissions in a namespace watched by an installed operator. They have not
been executed against a cluster. Use a disposable test cluster with disposable
storage; `/dev/sda`, `worker-0`, and `local-pv-example` illustrate targets and must
be replaced with lab resources. Controller validation, device eligibility checks,
and existing PV/link state constrain the outcome. The examples demonstrate risky
inputs, not a claim that every input bypasses those checks.

## Escalating

### LocalVolume escalating

**Roles:** `localvolumes.local.storage.openshift.io-v1-admin` and
`localvolumes.local.storage.openshift.io-v1-edit`.

Creating a LocalVolume triggers privileged diskmaker/provisioner DaemonSets with
host block-device access. `spec.storageClassDevices[].devicePaths` selects host
paths such as `/dev/sda`. Provisioning those devices can expose host data through
PVs and subsequent PVC/pod use. Setting
`spec.storageClassDevices[].forceWipeDevicesAndDestroyAllData` to `true` requests
removal of leftover device data, crossing the namespace-to-host storage boundary.
The example leaves wiping disabled; selecting a host device is itself privileged.
Admin is additionally Escalating because it grants `*` verbs.

```bash
oc create -f - <<'YAML'
apiVersion: local.storage.openshift.io/v1
kind: LocalVolume
metadata:
  name: assessment-host-device
  namespace: openshift-local-storage
spec:
  storageClassDevices:
  - storageClassName: assessment-host-device
    volumeMode: Block
    devicePaths: ["/dev/sda"]
    forceWipeDevicesAndDestroyAllData: false
YAML
```

Source: [LocalVolume fields](https://github.com/openshift/local-storage-operator/blob/main/api/v1/localvolume_types.go).

### LocalVolumeSet escalating

**Roles:** `localvolumesets.local.storage.openshift.io-v1alpha1-admin` and
`localvolumesets.local.storage.openshift.io-v1alpha1-edit`.

Creating a LocalVolumeSet causes privileged DaemonSets to select host devices
using `spec.deviceInclusionSpec` and provision local PVs. Broad type/size filters
can include sensitive host storage, including OS disk candidates at the filter
stage. Device eligibility checks may exclude mounted or boot devices; broad
filters do not establish a bypass of those protections. Namespace writers still
control host-device selection and provisioning, which is reserved for cluster
administrators. Admin also grants `*` verbs.

```bash
oc create -f - <<'YAML'
apiVersion: local.storage.openshift.io/v1alpha1
kind: LocalVolumeSet
metadata:
  name: assessment-broad-devices
  namespace: openshift-local-storage
spec:
  storageClassName: assessment-broad-devices
  volumeMode: Block
  deviceInclusionSpec:
    deviceTypes: ["disk", "part"]
    minSize: 1Gi
YAML
```

Source: [LocalVolumeSet fields](https://github.com/openshift/local-storage-operator/blob/main/api/v1alpha1/localvolumeset_types.go).

### LocalVolumeDiscovery escalating

**Roles:** `localvolumediscoveries.local.storage.openshift.io-v1alpha1-admin` and
`localvolumediscoveries.local.storage.openshift.io-v1alpha1-edit`.

Creating a discovery object triggers privileged discovery DaemonSets.
`spec.nodeSelector` chooses the nodes on which host devices are enumerated;
tolerations can further affect placement. This lets a namespace writer initiate
privileged host inspection and reveal topology in discovery results, including
device paths, sizes, models, and serial numbers. This is the escalation boundary
for this assessment; discovery alone does not grant an interactive privileged
shell. Admin also grants `*` verbs.

```bash
oc create -f - <<'YAML'
apiVersion: local.storage.openshift.io/v1alpha1
kind: LocalVolumeDiscovery
metadata:
  name: auto-discover-devices
  namespace: openshift-local-storage
spec:
  nodeSelector:
    nodeSelectorTerms:
    - matchExpressions:
      - key: kubernetes.io/hostname
        operator: In
        values: ["worker-0"]
YAML
# Reading results additionally requires the corresponding view permission.
oc get localvolumediscoveryresults -n openshift-local-storage -o yaml
```

Source: [LocalVolumeDiscovery fields](https://github.com/openshift/local-storage-operator/blob/main/api/v1alpha1/localvolumediscovery_types.go).

### LocalVolumeDiscoveryResult escalating

**Roles:** `localvolumediscoveryresults.local.storage.openshift.io-v1alpha1-admin` and
`localvolumediscoveryresults.local.storage.openshift.io-v1alpha1-edit`.

`spec.nodeName` associates a device inventory with a host. Creating results with
arbitrary node names or changing that association can misrepresent which host an
inventory describes, affecting provisioning decisions made from that inventory.
The requested policy classifies these writes as Escalating because they allow
untrusted modification of host-topology records. Admin also grants `*` verbs.

`status.discoveredDevices` carries the device information. Falsifying it is an
additional inventory-poisoning path **only when the principal also has write
permission on `localvolumediscoveryresults/status`**. These manifests do not grant
that permission, even in the admin role: wildcard verbs on the main resource do
not match the status subresource. Creating an object with inline `status` does
not populate status when the status subresource is enabled. The second command
therefore explicitly requires a separate status grant. This assessment does not
claim a verified automatic provisioning bypass from fabricated results.

```bash
# Main-resource write: inject an inventory record associated with a chosen node.
oc create -f - <<'YAML'
apiVersion: local.storage.openshift.io/v1alpha1
kind: LocalVolumeDiscoveryResult
metadata:
  name: assessment-false-inventory
  namespace: openshift-local-storage
spec:
  nodeName: worker-0
YAML
# Additional status write permission is required for this fabricated device data.
oc patch localvolumediscoveryresults assessment-false-inventory \
  -n openshift-local-storage --subresource=status --type=merge \
  -p '{"status":{"discoveredDevices":[{"deviceID":"/dev/disk/by-id/assessment-disk","path":"/dev/sda","model":"assessment","type":"disk","vendor":"assessment","serial":"assessment-001","size":107374182400,"property":"NonRotational","fstype":"","status":{"state":"Available"}}]}}'
```

Source: [LocalVolumeDiscoveryResult fields and status subresource](https://github.com/openshift/local-storage-operator/blob/main/api/v1alpha1/localvolumediscoveryresult_types.go).

### LocalVolumeDeviceLink escalating

**Roles:** `localvolumedevicelinks.local.storage.openshift.io-v1-admin` and
`localvolumedevicelinks.local.storage.openshift.io-v1-edit`.

`spec.persistentVolumeName`, `spec.nodeName`, and `spec.policy` influence the
association between a PV and host block-device symlinks. `PreferredLinkTarget`
requests changing the symlink to the operator-observed preferred target;
`CurrentLinkTarget` retains the current target. Allowing namespace writers to
make this choice changes host storage behavior and can disrupt or misdirect
access to devices. An effective change depends on a corresponding PV and
operator-observed link state; the policy is not an arbitrary target-path field.
Admin also grants `*` verbs.

```bash
oc create -f - <<'YAML'
apiVersion: local.storage.openshift.io/v1
kind: LocalVolumeDeviceLink
metadata:
  name: assessment-device-link
  namespace: openshift-local-storage
spec:
  persistentVolumeName: local-pv-example
  nodeName: worker-0
  policy: PreferredLinkTarget
YAML
# A writer can also change policy on an existing operator-managed link.
oc patch localvolumedevicelinks assessment-device-link \
  -n openshift-local-storage --type=merge \
  -p '{"spec":{"policy":"CurrentLinkTarget"}}'
```

Source: [LocalVolumeDeviceLink fields and policy semantics](https://github.com/openshift/local-storage-operator/blob/main/api/v1/localvolumedevicelink_types.go).

## Safe

All five view roles grant only `get`, `list`, and `watch`, carry
`security.openshift.io/namespace-escalation: "Safe"`, and aggregate to view.
Reading a field does not confer permission to apply its value to a resource or
to access the referenced host device.

### LocalVolume safe

**Role:** `localvolumes.local.storage.openshift.io-v1-view`.
Reading device paths, storage-class configuration, the wipe flag, and observed
conditions cannot change them, start privileged DaemonSets, wipe disks, or mount
host devices. These fields contain configuration and status, not credentials.

### LocalVolumeSet safe

**Role:** `localvolumesets.local.storage.openshift.io-v1alpha1-view`.
Reading device filters, node selectors, storage-class names, and provisioning
counts cannot change selection rules or cause PV provisioning. Read access
cannot schedule the privileged workloads that act on these settings.

### LocalVolumeDiscovery safe

**Role:** `localvolumediscoveries.local.storage.openshift.io-v1alpha1-view`.
Reading node selectors, tolerations, discovery phase, and conditions cannot
trigger host enumeration or alter placement of privileged discovery pods.

### LocalVolumeDiscoveryResult safe

**Role:** `localvolumediscoveryresults.local.storage.openshift.io-v1alpha1-view`.
Reading node names and discovered device paths, sizes, models, serials, and
availability reveals inventory but does not grant device access. View cannot
inject records, modify node associations, or falsify device status, so it cannot
perform the integrity attacks described above.

### LocalVolumeDeviceLink safe

**Role:** `localvolumedevicelinks.local.storage.openshift.io-v1-view`.
Reading PV/node references, policies, current/preferred link targets, and
filesystem identifiers cannot change host symlinks or PV bindings. Those values
are descriptive, not credentials or authority to access the referenced device.

## Recommended ClusterRoles for cluster-admin binding

Keep the following roles unaggregated and reserve their bindings for trusted
cluster administrators. Each rule covers all escalating verbs for its CRD:
`*` includes the admin wildcard and edit's `create`, `update`, `patch`, and
`delete`. The resources deliberately match the assessed manifests; they do not
add status or other subresources. A cluster administrator already has these
permissions through `cluster-admin`; these examples document the boundary for
explicit delegation, not a need to expand that built-in role.

### LocalVolume cluster-admin role

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: local-storage-operator-localvolumes-cluster-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["local.storage.openshift.io"]
  resources: ["localvolumes"]
  verbs: ["*"]
```

### LocalVolumeSet cluster-admin role

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: local-storage-operator-localvolumesets-cluster-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["local.storage.openshift.io"]
  resources: ["localvolumesets"]
  verbs: ["*"]
```

### LocalVolumeDiscovery cluster-admin role

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: local-storage-operator-localvolumediscoveries-cluster-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["local.storage.openshift.io"]
  resources: ["localvolumediscoveries"]
  verbs: ["*"]
```

### LocalVolumeDiscoveryResult cluster-admin role

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: local-storage-operator-localvolumediscoveryresults-cluster-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["local.storage.openshift.io"]
  resources: ["localvolumediscoveryresults"]
  verbs: ["*"]
```

### LocalVolumeDeviceLink cluster-admin role

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: local-storage-operator-localvolumedevicelinks-cluster-admin
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups: ["local.storage.openshift.io"]
  resources: ["localvolumedevicelinks"]
  verbs: ["*"]
```
