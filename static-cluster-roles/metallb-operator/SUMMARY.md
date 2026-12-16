# MetalLB Operator namespace escalation assessment

| Namespaced ClusterRole prefix (append `-edit` or `-view`) | edit | view |
| --- | --- | --- |
| `addresspools.metallb.io-v1alpha1` | [Safe](#network-configuration) | [Safe](#network-configuration) |
| `addresspools.metallb.io-v1beta1` | [Safe](#network-configuration) | [Safe](#network-configuration) |
| `bfdprofiles.metallb.io-v1beta1` | [Safe](#network-configuration) | [Safe](#network-configuration) |
| `bgpadvertisements.metallb.io-v1beta1` | [Safe](#network-configuration) | [Safe](#network-configuration) |
| `bgppeers.metallb.io-v1beta1` | [Escalating](#bgp-credentials) | [Escalating](#bgp-credentials) |
| `bgppeers.metallb.io-v1beta2` | [Escalating](#bgp-credentials) | [Escalating](#bgp-credentials) |
| `bgpsessionstates.frrk8s.metallb.io-v1beta1` | [Safe](#operational-status) | [Safe](#operational-status) |
| `communities.metallb.io-v1beta1` | [Safe](#network-configuration) | [Safe](#network-configuration) |
| `configurationstates.metallb.io-v1beta1` | [Safe](#operational-status) | [Safe](#operational-status) |
| `frrconfigurations.frrk8s.metallb.io-v1beta1` | [Escalating](#frr-configuration) | [Escalating](#frr-configuration) |
| `frrk8sconfigurations.frrk8s.metallb.io-v1beta1` | [Safe](#frr-k8s-log-level) | [Safe](#frr-k8s-log-level) |
| `ipaddresspools.metallb.io-v1beta1` | [Safe](#network-configuration) | [Safe](#network-configuration) |
| `l2advertisements.metallb.io-v1beta1` | [Safe](#network-configuration) | [Safe](#network-configuration) |
| `metallbs.metallb.io-v1beta1` | [Escalating](#operand-pod-configuration) | [Safe](#metallb-observation) |
| `servicebgpstatuses.metallb.io-v1beta1` | [Safe](#operational-status) | [Safe](#operational-status) |
| `servicel2statuses.metallb.io-v1beta1` | [Safe](#operational-status) | [Safe](#operational-status) |

Operator: [openshift/metallb-operator](https://github.com/openshift/metallb-operator).
Operands: [metallb/metallb](https://github.com/metallb/metallb) and [metallb/frr-k8s](https://github.com/metallb/frr-k8s).

Scope: 51 ClusterRoles for 15 CRDs, including all checked-in API versions. The table covers 32 roles for namespaced resources. The cluster-scoped `frrnodestates.frrk8s.metallb.io-v1beta1-edit` and `-view` roles are [Safe](#frr-node-status); a namespace RoleBinding cannot grant access to that cluster-scoped resource.

All 17 admin roles are [Escalating](#wildcard-admin-roles). In total, 24 roles are Escalating and 27 are Safe. Each role has `security.openshift.io/namespace-escalation` set to its classification. Escalating roles have no aggregation labels. Safe edit roles have both `rbac.authorization.k8s.io/aggregate-to-edit: "true"` and `rbac.authorization.k8s.io/aggregate-to-view: "true"`; Safe view roles have only `rbac.authorization.k8s.io/aggregate-to-view: "true"`. This requested convention also aggregates Safe write permissions into view; it does not make the resulting view role read-only. Role names, API groups, resources, and verbs are unchanged.

This is a source-based privilege assessment, not a live-cluster exploit test. Safe means no identified privilege or credential escalation through the assessed permissions; it does not imply that configuration changes or status deletion cannot disrupt networking. Source links below pin the reviewed revisions; deployed versions or additional admission integrations can change the risk.

## Escalating

### Wildcard admin roles

Every `*-admin` role grants `verbs: ["*"]`. The wildcard includes all current and future verbs for the named resource, beyond the explicitly assessed edit/view permissions. Per the classification convention, all 17 are Escalating, including admin roles for status resources. None is aggregated into admin, edit, or view.

### BGP credentials

Both BGPPeer versions support an inline `spec.password`: see [v1beta1](https://github.com/metallb/metallb/blob/ed8e0d8d0b8471c897286a965a55f8437232ea40/api/v1beta1/bgppeer_types.go) and [v1beta2](https://github.com/metallb/metallb/blob/ed8e0d8d0b8471c897286a965a55f8437232ea40/api/v1beta2/bgppeer_types.go). A view role can retrieve credentials with get/list/watch. An edit role can also obtain an existing object's fields from a successful patch/update response, without a separate get grant. Both roles are Escalating for both versions.

A `passwordSecret` reference does not redact existing inline passwords. The [consumer](https://github.com/metallb/metallb/blob/ed8e0d8d0b8471c897286a965a55f8437232ea40/internal/config/config.go) resolves a basic-auth Secret from the deployment namespace for BGP authentication. Namespace membership alone does not establish permission to read that Secret, and the Secret's type does not prove its contents are harmless.

### FRR configuration

FRRConfiguration supports inline neighbor passwords and raw configuration text in its [API](https://github.com/metallb/frr-k8s/blob/01790835cf4eda96d93a92e3b5b800d5cb22f85a/api/v1beta1/frrconfiguration_types.go). Both edit and view are Escalating for the credential disclosure reason above.

Edit additionally controls raw configuration: [joinRawConfigs](https://github.com/metallb/frr-k8s/blob/01790835cf4eda96d93a92e3b5b800d5cb22f85a/internal/controller/api_to_config.go) concatenates it into the [FRR template](https://github.com/metallb/frr-k8s/blob/01790835cf4eda96d93a92e3b5b800d5cb22f85a/internal/frr/templates/frr.tmpl). The [deployment](https://github.com/metallb/frr-k8s/blob/01790835cf4eda96d93a92e3b5b800d5cb22f85a/config/frr-k8s/frr-k8s.yaml) uses host networking and elevated capabilities. This path bypasses the typed routing API; the source does not justify claiming that arbitrary raw directives are confined to harmless routing settings. Upstream explicitly marks raw configuration unsupported and experimental.

### Operand pod configuration

MetalLB edit is conservatively Escalating because `controllerConfig.annotations` and `speakerConfig.annotations` are copied without a key allowlist into operand pod annotations by [controllerValues and speakerValues](https://github.com/openshift/metallb-operator/blob/21e1f66e556d0e3b3fe59727c71f429916c0bcd1/pkg/helm/metallb.go). Annotation-driven admission injectors can use such fields to inject or configure containers under the operand's service account. Exploitability depends on installed admission integrations; unrestricted annotation forwarding cannot be assumed inert for general aggregation. The same configuration also selects runtime classes and scheduling for operator-managed pods. The [API](https://github.com/openshift/metallb-operator/blob/21e1f66e556d0e3b3fe59727c71f429916c0bcd1/api/v1beta1/metallb_types.go) marks the legacy image override as ineffective; the classification does not rely on that field.

## Safe

### Network configuration

Edit and view are Safe for AddressPool (both versions), IPAddressPool, BFDProfile, BGPAdvertisement, Community, and L2Advertisement. Their fields define IP ranges, allocation selectors, BFD timers, route attributes, peer/pool references, and advertising interfaces or nodes. They do not carry inline credentials, arbitrary pod templates, raw daemon configuration, or RBAC grants. See the [MetalLB API types](https://github.com/metallb/metallb/tree/ed8e0d8d0b8471c897286a965a55f8437232ea40/api/v1beta1) and historical [AddressPool types](https://github.com/metallb/metallb/tree/v0.13.12/api). Changes can disrupt IP allocation or routing, including services in other namespaces; these operational effects remain relevant when granting access.

### Operational status

Edit and view are Safe for BGPSessionState, ConfigurationState, ServiceBGPStatus, and ServiceL2Status. These report session, configuration-validation, or service-advertisement state, rather than requesting privileged workload creation. See [BGPSessionState](https://github.com/metallb/frr-k8s/blob/01790835cf4eda96d93a92e3b5b800d5cb22f85a/api/v1beta1/bgp_session_state_types.go) and the [MetalLB status types](https://github.com/metallb/metallb/tree/ed8e0d8d0b8471c897286a965a55f8437232ea40/api/v1beta1). Edit grants create/update/patch/delete on the main resources, so users can remove or interfere with status objects. It does not grant the separate `/status` subresource. These writes are not read-only, but no privilege escalation path was identified from them.

### FRR-K8s log level

FRRK8sConfiguration edit and view are Safe: the [spec](https://github.com/metallb/frr-k8s/blob/01790835cf4eda96d93a92e3b5b800d5cb22f85a/api/v1beta1/frrk8sconfiguration.go) exposes an enumerated log level, not a workload template, secret payload, or arbitrary FRR configuration. Increased logging can affect operational volume; it does not itself grant additional Kubernetes permissions.

### MetalLB observation

MetalLB view is Safe. The [spec and status](https://github.com/openshift/metallb-operator/blob/21e1f66e556d0e3b3fe59727c71f429916c0bcd1/api/v1beta1/metallb_types.go) describe deployment settings and conditions, without inline BGP passwords. Reading them does not change the operand pod configuration described in the Escalating section.

### FRR node status

FRRNodeState edit and view are Safe for the reviewed implementation. It is [cluster-scoped with an empty spec](https://github.com/metallb/frr-k8s/blob/01790835cf4eda96d93a92e3b5b800d5cb22f85a/api/v1beta1/frr_node_state_types.go). The [status publisher](https://github.com/metallb/frr-k8s/blob/01790835cf4eda96d93a92e3b5b800d5cb22f85a/internal/controller/frrstate_controller.go) applies `cleanPasswords` to the running configuration and reload result before publishing them, redacting BGP password lines. This is not a guarantee that every possible secret embedded in arbitrary raw configuration is sanitized. Read access reveals routing topology; edit access can create/delete status objects when granted through a cluster-wide binding, but cannot configure FRR through the empty spec or write `/status` through these rules. The wildcard admin role remains Escalating.
