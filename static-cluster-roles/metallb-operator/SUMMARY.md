# MetalLB Operator Escalation Assessment

## Overview

Assessment of all 15 CRDs from the MetalLB operator (`metallb.io` and `frrk8s.metallb.io` API groups) for privilege escalation risk in aggregated ClusterRoles.

**Result: All CRDs classified as Safe.** MetalLB CRDs configure network load balancing behavior (IP address pools, BGP peering, L2 advertisements, BFD profiles) and report operational status. No CRD provides fields that enable running arbitrary containers, mounting host paths, modifying RBAC, reading arbitrary secrets, or impersonating service accounts.

**Upstream reference:** The upstream [metallb/metallb](https://github.com/metallb/metallb) and [metallb/frr-k8s](https://github.com/metallb/frr-k8s) projects do not define RBAC aggregation labels on any ClusterRoles. The upstream frr-k8s project provides editor/viewer ClusterRoles without aggregation. No upstream security documentation expresses opinions on namespace-admin vs. cluster-admin access to these CRDs.

## Namespaced CRD Escalation Summary

| CRD | edit | view |
|-----|------|------|
| [addresspools.metallb.io](#addresspoolsmetallbio) | [Safe](#addresspoolsmetallbio) | [Safe](#addresspoolsmetallbio) |
| [bfdprofiles.metallb.io](#bfdprofilesmetallbio) | [Safe](#bfdprofilesmetallbio) | [Safe](#bfdprofilesmetallbio) |
| [bgpadvertisements.metallb.io](#bgpadvertisementsmetallbio) | [Safe](#bgpadvertisementsmetallbio) | [Safe](#bgpadvertisementsmetallbio) |
| [bgppeers.metallb.io](#bgppeersmetallbio) | [Safe](#bgppeersmetallbio) | [Safe](#bgppeersmetallbio) |
| [bgpsessionstates.frrk8s.metallb.io](#bgpsessionstatesfrrk8smetallbio) | [Safe](#bgpsessionstatesfrrk8smetallbio) | [Safe](#bgpsessionstatesfrrk8smetallbio) |
| [communities.metallb.io](#communitiesmetallbio) | [Safe](#communitiesmetallbio) | [Safe](#communitiesmetallbio) |
| [configurationstates.metallb.io](#configurationstatesmetallbio) | [Safe](#configurationstatesmetallbio) | [Safe](#configurationstatesmetallbio) |
| [frrconfigurations.frrk8s.metallb.io](#frrconfigurationsfrrk8smetallbio) | [Safe](#frrconfigurationsfrrk8smetallbio) | [Safe](#frrconfigurationsfrrk8smetallbio) |
| [frrk8sconfigurations.frrk8s.metallb.io](#frrk8sconfigurationsfrrk8smetallbio) | [Safe](#frrk8sconfigurationsfrrk8smetallbio) | [Safe](#frrk8sconfigurationsfrrk8smetallbio) |
| [ipaddresspools.metallb.io](#ipaddresspoolsmetallbio) | [Safe](#ipaddresspoolsmetallbio) | [Safe](#ipaddresspoolsmetallbio) |
| [l2advertisements.metallb.io](#l2advertisementsmetallbio) | [Safe](#l2advertisementsmetallbio) | [Safe](#l2advertisementsmetallbio) |
| [metallbs.metallb.io](#metallbsmetallbio) | [Safe](#metallbsmetallbio) | [Safe](#metallbsmetallbio) |
| [servicebgpstatuses.metallb.io](#servicebgpstatusesmetallbio) | [Safe](#servicebgpstatusesmetallbio) | [Safe](#servicebgpstatusesmetallbio) |
| [servicel2statuses.metallb.io](#servicel2statusesmetallbio) | [Safe](#servicel2statusesmetallbio) | [Safe](#servicel2statusesmetallbio) |

**Cluster-scoped CRD:** [frrnodestates.frrk8s.metallb.io](#frrnodestatesfrrk8smetallbio) - Safe (status-only, no spec fields)

---

## Escalating

No CRDs in this category.

---

## IndeterminantEscalating

No CRDs in this category.

---

## Safe

All 15 MetalLB CRDs are classified as Safe. Aggregation labels have been added to all admin, edit, and view ClusterRoles.

### addresspools.metallb.io

**Scope:** Namespaced | **API versions:** v1alpha1, v1beta1 | **Classification:** Safe

**Description:** Deprecated legacy CRD for defining IP address pools used by MetalLB for load balancer service allocation. Superseded by `ipaddresspools.metallb.io`.

**Spec fields:**
- `protocol` (string) - Protocol type (layer2 or bgp)
- `addresses` ([]string) - List of IP address ranges
- `autoAssign` (bool) - Whether to auto-assign IPs from this pool
- `bgpAdvertisements` ([]object) - BGP advertisement config (aggregationLength, communities, localPref)

**Why Safe:** All fields are declarative network configuration values (IP ranges, protocol selection, BGP route attributes). No fields reference secrets, service accounts, container images, volumes, or other Kubernetes resources that could enable privilege escalation. A user with edit access can only define which IP ranges MetalLB uses for load balancer allocation.

**Verification:**
```bash
# Confirm no escalation - creating an AddressPool only configures IP allocation
oc apply -f - <<EOF
apiVersion: metallb.io/v1beta1
kind: AddressPool
metadata:
  name: test-pool
  namespace: metallb-system
spec:
  protocol: layer2
  addresses:
  - 192.168.1.100-192.168.1.200
EOF
# This only affects which IPs MetalLB assigns to LoadBalancer services
```

### bfdprofiles.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Defines Bidirectional Forwarding Detection (BFD) profiles used for fast failure detection in BGP sessions.

**Spec fields:**
- `receiveInterval` (uint32) - BFD receive interval in milliseconds
- `transmitInterval` (uint32) - BFD transmit interval in milliseconds
- `detectMultiplier` (uint32) - Detection multiplier
- `echoReceiveInterval` (uint32) - Echo receive interval
- `echoTransmitInterval` (uint32) - Echo transmit interval
- `minimumTtl` (uint32) - Minimum TTL
- `echoMode` (bool) - Enable echo mode
- `passiveMode` (bool) - Enable passive mode

**Why Safe:** All fields are numeric timing parameters and boolean flags for the BFD protocol. No fields reference any Kubernetes resources. A user with edit access can only tune BFD session timing behavior.

### bgpadvertisements.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Controls how MetalLB advertises IP addresses via BGP, including route aggregation and community tagging.

**Spec fields:**
- `aggregationLength` (int32) - IPv4 CIDR aggregation prefix length
- `aggregationLengthV6` (int32) - IPv6 CIDR aggregation prefix length
- `localPref` (uint32) - BGP LOCAL_PREF attribute
- `communities` ([]string) - BGP community string references
- `ipAddressPools` ([]string) - Names of IPAddressPool resources to advertise
- `ipAddressPoolSelectors` ([]LabelSelector) - Label selectors for IPAddressPool resources
- `nodeSelectors` ([]LabelSelector) - Node selectors for which nodes advertise
- `peers` ([]string) - Names of BGPPeer resources to advertise to

**Why Safe:** All fields are BGP routing attributes (prefix lengths, local preference, community strings) and label selectors that reference other MetalLB CRDs by name. No fields reference secrets, service accounts, images, or volumes. A user with edit access can only control BGP route advertisement behavior.

### bgppeers.metallb.io

**Scope:** Namespaced | **API versions:** v1beta1, v1beta2 | **Classification:** Safe

**Description:** Defines BGP peer routers that MetalLB establishes BGP sessions with. Includes MD5 authentication support via secret references.

**Spec fields:**
- `myASN` (uint32) - Local AS number
- `peerASN` (uint32) - Peer AS number
- `peerAddress` (string) - Peer IP address
- `peerPort` (uint16) - Peer TCP port
- `sourceAddress` (string) - Source IP for BGP session
- `nodeSelectors` ([]LabelSelector) - Which nodes peer with this router
- `password` (string) - BGP MD5 authentication password (inline, deprecated)
- `passwordSecret` (SecretReference) - Reference to a secret containing BGP MD5 auth password
- `bfdProfile` (string) - Name of a BFDProfile resource
- `routerID` (string) - BGP router ID
- `holdTime` (Duration) - BGP hold time
- `keepaliveTime` (Duration) - BGP keepalive interval
- `ebgpMultiHop` (bool) - Enable eBGP multi-hop
- `vrf` (string) - VRF name
- `connectTime` (Duration) - BGP connect retry timer
- `disableMP` (bool) - Disable multi-protocol BGP

**Notable field - `passwordSecret`:** This field references a Kubernetes Secret by name in the same namespace. The MetalLB controller reads this secret to configure BGP MD5 authentication on the TCP session with the peer router. This is **not an escalation vector** because:

1. The secret value is consumed internally by MetalLB's FRR process for TCP MD5 authentication - it is never exposed to the user via CRD status or logs
2. The secret must be of type `basic-auth` and contains a BGP protocol password, not Kubernetes credentials
3. The user creating the BGPPeer must already have namespace access where the secret resides
4. The MetalLB controller's service account reads the secret, not the user's identity - this is standard operator-managed secret consumption

**Verification:**
```bash
# Creating a BGPPeer with a secret reference does not expose the secret
oc apply -f - <<EOF
apiVersion: metallb.io/v1beta2
kind: BGPPeer
metadata:
  name: test-peer
  namespace: metallb-system
spec:
  myASN: 64500
  peerASN: 64501
  peerAddress: 10.0.0.1
  passwordSecret:
    name: bgp-auth-secret
    namespace: metallb-system
EOF
# The secret value is used by MetalLB's FRR daemon for TCP MD5 auth
# It cannot be read back from the BGPPeer status or any user-accessible API
oc get bgppeer test-peer -n metallb-system -o yaml
# passwordSecret shows the reference name only, never the secret value
```

### bgpsessionstates.frrk8s.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Status-only CRD that reports the state of BGP sessions managed by the FRR-K8s component.

**Spec fields:** None (status-only resource)

**Why Safe:** This CRD has no spec fields - it only contains status information reported by the FRR-K8s controller about BGP session states. Users can only read operational status data (session state, peer info, timers). No write operations affect cluster behavior.

### communities.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Defines named BGP community string aliases that can be referenced by BGPAdvertisement resources.

**Spec fields:**
- `communities` ([]CommunityAlias) - List of community definitions, each with:
  - `name` (string) - Alias name for the community
  - `value` (string) - BGP community string value (e.g., "65535:65281")

**Why Safe:** Fields are purely BGP community string definitions (name-value pairs). No references to any Kubernetes resources. A user with edit access can only define BGP community string aliases.

### configurationstates.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Status-only CRD that reports the validation state of the MetalLB configuration.

**Spec fields:** None (status-only resource)

**Why Safe:** This CRD has no spec fields - it only contains status information about configuration validation. No write operations affect cluster behavior.

### frrconfigurations.frrk8s.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Defines FRR (Free Range Routing) configurations for the FRR-K8s component, including BGP routers, neighbors, prefixes, and raw FRR configuration.

**Spec fields:**
- `bgp` (object) - BGP configuration:
  - `routers` ([]Router) - List of BGP routers, each with:
    - `asn` (uint32) - AS number
    - `id` (string) - Router ID
    - `vrf` (string) - VRF name
    - `neighbors` ([]Neighbor) - BGP neighbors with address, ASN, port, timers, and:
      - `password` (string) - Inline BGP MD5 password (deprecated)
      - `passwordSecret` (SecretReference) - Secret reference for BGP MD5 auth
      - `toReceive` / `toAdvertise` - Prefix filters
    - `prefixes` ([]string) - Prefixes to advertise
- `raw` (object) - Raw FRR configuration:
  - `rawConfig` (string) - Raw FRR configuration text
  - `priority` (int) - Priority for config ordering
- `nodeSelector` (LabelSelector) - Which nodes this config applies to

**Notable field - `raw.rawConfig`:** This field accepts raw FRR (Free Range Routing) configuration text that is applied to the FRR daemon running inside the FRR container. This is **not an escalation vector** because:

1. The raw config is processed by FRR's own configuration parser, which only accepts FRR routing directives (router bgp, route-map, prefix-list, etc.)
2. FRR's config language does not support shell command execution, file system access, or network socket operations beyond routing protocols
3. The FRR container runs with constrained capabilities and cannot access the host filesystem or modify Kubernetes RBAC
4. The worst case is misconfigured routing, which is an operational concern, not a privilege escalation

**Notable field - `passwordSecret`:** Same analysis as `bgppeers.metallb.io` - references a secret for BGP MD5 authentication, consumed internally by FRR.

**Verification:**
```bash
# Raw FRR config can only contain routing directives
oc apply -f - <<EOF
apiVersion: frrk8s.metallb.io/v1beta1
kind: FRRConfiguration
metadata:
  name: test-frr
  namespace: metallb-system
spec:
  raw:
    rawConfig: |
      router bgp 64500
       neighbor 10.0.0.1 remote-as 64501
  bgp:
    routers: []
EOF
# The rawConfig is parsed by FRR and only routing directives are accepted
# No shell execution, file access, or Kubernetes API access is possible
```

### frrk8sconfigurations.frrk8s.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** High-level configuration CRD for the FRR-K8s component.

**Spec fields:**
- `logLevel` (string) - Logging verbosity level

**Why Safe:** The only spec field is `logLevel`, a string enum controlling FRR-K8s logging verbosity. No references to any Kubernetes resources or security-sensitive configuration.

### frrnodestates.frrk8s.metallb.io

**Scope:** Cluster | **API version:** v1beta1 | **Classification:** Safe

**Description:** Cluster-scoped, status-only CRD that reports the FRR routing state per node.

**Spec fields:** None (status-only resource)

**Why Safe:** This is a cluster-scoped, status-only CRD with no spec fields. It reports FRR routing daemon state per node (running config, route tables). Users can only read operational status. No write operations affect cluster behavior. The admin/edit/view ClusterRoles are aggregated as the resource is read-only by nature.

### ipaddresspools.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Defines IP address pools that MetalLB uses to allocate external IPs for LoadBalancer services.

**Spec fields:**
- `addresses` ([]string) - List of IP address ranges (CIDR or range notation)
- `autoAssign` (bool) - Whether to automatically assign IPs from this pool (default: true)
- `avoidBuggyIPs` (bool) - Avoid .0 and .255 IPs
- `serviceAllocation` (object) - Service allocation policy:
  - `priority` (int) - Pool priority
  - `namespaces` ([]string) - Restrict pool to specific namespaces
  - `namespaceSelectors` ([]LabelSelector) - Label selectors for namespaces
  - `serviceSelectors` ([]LabelSelector) - Label selectors for services

**Why Safe:** All fields define IP address ranges and allocation policies. The `serviceAllocation` field uses label selectors and namespace names to control which services can use the pool, but this is a MetalLB-internal routing decision, not a Kubernetes RBAC operation. No fields reference secrets, service accounts, images, or volumes.

### l2advertisements.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Controls how MetalLB advertises IP addresses via Layer 2 (ARP/NDP).

**Spec fields:**
- `ipAddressPools` ([]string) - Names of IPAddressPool resources to advertise
- `ipAddressPoolSelectors` ([]LabelSelector) - Label selectors for IPAddressPool resources
- `nodeSelectors` ([]LabelSelector) - Node selectors for which nodes respond to ARP/NDP
- `interfaces` ([]string) - Network interfaces to use for L2 advertisement

**Why Safe:** All fields are Layer 2 networking configuration (pool references, node selectors, interface names). No fields reference secrets, service accounts, images, or volumes. A user with edit access can only control L2 advertisement behavior.

### metallbs.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** The operator's primary configuration CRD. Controls how the MetalLB operator deploys its controller and speaker components.

**Spec fields:**
- `image` (string) - Deprecated, no effect
- `nodeSelector` (map[string]string) - Speaker DaemonSet node selector
- `speakerTolerations` ([]Toleration) - Speaker DaemonSet tolerations
- `logLevel` (string) - Logging verbosity (all/debug/info/warn/error/none)
- `loadBalancerClass` (string) - LoadBalancerClass to watch
- `controllerNodeSelector` (map[string]string) - Controller Deployment node selector
- `controllerTolerations` ([]Toleration) - Controller Deployment tolerations
- `controllerConfig` (Config) - Controller deployment configuration:
  - `priorityClassName` (string) - PriorityClass name
  - `runtimeClassName` (string) - RuntimeClass name
  - `affinity` (Affinity) - Pod scheduling affinity
  - `annotations` (map[string]string) - Pod annotations
  - `resources` (ResourceRequirements) - Container resource requests/limits
- `speakerConfig` (Config) - Speaker DaemonSet configuration (same fields as controllerConfig)
- `bgpBackend` (string) - BGP implementation type (frr/native/frr-k8s/frr-k8s-external)
- `frrk8sConfig` (object) - FRR-K8s configuration:
  - `alwaysBlock` ([]string) - CIDRs to block for incoming routes
  - `namespace` (string) - FRR-K8s namespace (external mode)
  - `secretPassthrough` (bool) - Pass secret references without resolving

**Why Safe:** While this CRD has more fields than others, none enable privilege escalation:

1. **`priorityClassName` / `runtimeClassName`**: These reference existing cluster resources (PriorityClass, RuntimeClass) by name. They cannot create new resources. PriorityClasses and RuntimeClasses must be pre-created by a cluster admin. Referencing them only affects scheduling priority and container runtime for MetalLB's own operator-managed pods, not user workloads.

2. **`speakerTolerations` / `nodeSelector`**: These control where MetalLB's speaker DaemonSet runs. While the speaker runs with hostNetwork and NET_RAW/NET_ADMIN capabilities, the user cannot inject code into the speaker pods. The speaker's container image, security context, and service account are controlled by the MetalLB operator, not the CRD fields.

3. **`frrk8sConfig.secretPassthrough`**: When true, BGP secret references are forwarded to FRR-K8s without the MetalLB operator resolving them. This changes which component reads the secret, not whether the user can access it.

4. **`annotations`**: Pod annotations on MetalLB's own pods. Cannot trigger arbitrary behavior as annotations are metadata only.

5. **`resources`**: Standard resource requests/limits for MetalLB pods.

**Verification:**
```bash
# Creating a MetalLB CR only configures the operator's own deployment
oc apply -f - <<EOF
apiVersion: metallb.io/v1beta1
kind: MetalLB
metadata:
  name: metallb
  namespace: metallb-system
spec:
  logLevel: info
  controllerConfig:
    priorityClassName: system-cluster-critical
  speakerConfig:
    priorityClassName: system-node-critical
EOF
# This configures MetalLB's own pods - the user cannot inject containers,
# mount volumes, or escalate privileges through these fields
oc get pods -n metallb-system -o yaml | grep -A2 priorityClassName
# Only MetalLB operator pods are affected
```

### servicebgpstatuses.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Status-only CRD that reports the BGP advertisement status for individual services.

**Spec fields:** None (status-only resource)

**Why Safe:** This CRD has no spec fields - it only contains status information about BGP advertisement state per service. No write operations affect cluster behavior.

### servicel2statuses.metallb.io

**Scope:** Namespaced | **API version:** v1beta1 | **Classification:** Safe

**Description:** Status-only CRD that reports the L2 advertisement status for individual services.

**Spec fields:** None (status-only resource)

**Why Safe:** This CRD has no spec fields - it only contains status information about L2 advertisement state per service. No write operations affect cluster behavior.
