# AMQ Streams namespace escalation assessment

## Operator and operand sources

Operator: [Strimzi / AMQ Streams Cluster Operator](https://github.com/strimzi/strimzi-kafka-operator).
The Topic Operator, User Operator, Kafka init container, and StrimziPodSet controller are in that repository too.
Red Hat downstream packaging: [amqstreams-1-openshift-image](https://github.com/jboss-container-images/amqstreams-1-openshift-image), public `amqstreams28-dev` branch.

Operands:

- [Apache Kafka](https://github.com/apache/kafka): brokers/controllers, Kafka Connect, and MirrorMaker 2 (`connect/mirror`).
- [Cruise Control](https://github.com/linkedin/cruise-control): KafkaRebalance execution.
- [Kafka Bridge](https://github.com/strimzi/strimzi-kafka-bridge): HTTP access to Kafka.
- [Kubernetes configuration provider](https://github.com/strimzi/kafka-kubernetes-config-provider): optional cross-namespace Secret/ConfigMap resolution by Kafka clients and Connect.

All six repositories were fully cloned. Inspected revisions:

| Repository | Commit |
| --- | --- |
| `strimzi/strimzi-kafka-operator` | `e996da50db4c8bfdc8318da2e4947809a4a16176` |
| `apache/kafka` | `e443c36b11a7c31583e15b74c35817e0c7a5453f` |
| `linkedin/cruise-control` | `95b3a1f18c0ce794e2d39f6ff7e3e66403bfa3b5` |
| `strimzi/strimzi-kafka-bridge` | `993c95ab3181e8361b56ebe64fa8d3ae11cf6c98` |
| `strimzi/kafka-kubernetes-config-provider` | `f164d0489b3724c88393d7fa93db9ec5121167ae` |
| `jboss-container-images/amqstreams-1-openshift-image` | `285db1852bcc64c72b4b2ce86e8a6cf061902a00` |

The public downstream [migration notice][downstream-migration] says packaging moved to Red Hat GitLab starting with 2.9; it does not name the new repository. The public 2.8 packaging is corroborating historical evidence, **not** a claim about current downstream code. Its CRDs use `v1beta2`; the upstream `v1` definitions match this directory's role names. Kubernetes RBAC permissions are independent of the CRD version. Registry metadata for `registry.redhat.io/amq-streams/strimzi-rhel9-operator:3.2.2` reports digest `sha256:83669bd4b1b78fca2c8290660f4a8d92510b278cd5bacac04675ab80c266d0f5` and `vcs-ref=43edf2520a1b0f5c68e398d9b18ca196c91aa170`, with no source repository URL; that commit is not in the upstream clone. No uninspected downstream implementation is used to assert safety.

This is a static classification under [the repository's escalation prompt](../escalation-prompt.md), not a claim that each permission is an independently exploitable vulnerability. The command examples are reproducible lab procedures derived from code; they were not run against a live cluster.

## Rules, aggregation evidence, and verb comparison

The prompt's rule 4 applies to operator manifests without aggregation labels for the same resources/verbs. It contains no exception for operator service-account roles, so this review includes those installed roles. In particular, a positive optional aggregation manifest does not cancel a negative installed-manifest result. This literal, most-restrictive interpretation is decisive for **all view roles** and for edits without a demonstrated Kubernetes boundary crossing.

- [Upstream aggregate edit/admin][aggregate-edit] and [aggregate view][aggregate-view] cover all ten resources. Their seven explicit mutation/read verbs cover every static edit verb; view has exactly `get`, `list`, `watch`.
- The [Helm edit/admin][helm-edit] and [Helm view][helm-view] templates agree, but are conditional on `rbac.create` and `createAggregateRoles`; [the latter defaults to false][helm-default]. A disabled Helm option alone is not treated as a technical exploit.
- [Installed Cluster Operator watched role][runtime-watched] and [Entity Operator role][runtime-entity] grant the same resource permissions without aggregation labels. Their `metadata.labels` contain only `app: strimzi`. These are the concrete negative evidence for rule 4, even when a rule's verb set is a superset of the static role.
- [Downstream aggregate edit/admin][downstream-edit] and [view][downstream-view] also cover the ten resources. Its [watched][downstream-watched] and [entity][downstream-entity] roles are unaggregated, reproducing the conflict.
- `packaging/install/cluster-operator`, `packaging/install/strimzi-admin`, and the corresponding `packaging/helm-charts` roles were compared to the released copies. They preserve the same relevant aggregation and verb decisions.
- Searches of the cloned standalone Kafka, Cruise Control, Bridge, and configuration-provider manifests found no RBAC grants for `kafka.strimzi.io` or `core.strimzi.io`. Their unrelated/no Kubernetes manifests are **not** counted as negative grants for these CRDs. The provider's [example Role][provider-rbac] grants only named ConfigMap reads. The entity operators, in the operator repository, supply the matching operand-side CRD grants.

| Resource(s) | Installed nonaggregated grant | Static edit extra verbs | Static view extra verbs |
| --- | --- | --- | --- |
| Kafka, KafkaConnect, KafkaConnector, KafkaBridge, KafkaMirrorMaker2, KafkaNodePool | watched role: get/list/watch/create/patch/update | delete | none |
| KafkaRebalance | watched role: get/list/watch/create/patch/update plus separate delete rule | none (historical downstream lacks delete) | none |
| KafkaTopic | entity role: get/list/watch/create/patch/update/delete | none | none |
| KafkaUser | entity role: get/list/watch/create/patch/update | delete | none |
| StrimziPodSet | watched role: get/list/watch/create/delete/patch/update | none | none |

Every static admin role grants `verbs: ["*"]`. Prompt rule 2 independently requires **Escalating**, regardless of the edit decision; finite verbs in Strimzi's aggregate `strimzi-admin` are not equivalent to that wildcard. Here admin and edit agree for every CRD. Existing wildcard admin annotations are retained and no permission rules are rewritten.

All 30 files are **Escalating**, with no aggregation labels: admin 10, edit 10, view 10. Safe files: **0**. Namespaced edit verdicts: **0 Safe / 10 Escalating**. No existing completed summaries or Safe-labelled roles were present in other operator directories at the reviewed OLM base; the existing double-quoted annotation format is retained. If a Safe verdict were applicable, its role-specific label would be `rbac.authorization.k8s.io/aggregate-to-{admin,edit,view}: "true"`.

## Summary

| CRD | edit | view |
| --- | --- | --- |
| kafkabridges.kafka.strimzi.io | [Escalating](#kafkabridge) | [Escalating](#kafkabridge) |
| kafkaconnectors.kafka.strimzi.io | [Escalating](#kafkaconnector) | [Escalating](#kafkaconnector) |
| kafkaconnects.kafka.strimzi.io | [Escalating](#kafkaconnect) | [Escalating](#kafkaconnect) |
| kafkamirrormaker2s.kafka.strimzi.io | [Escalating](#kafkamirrormaker2) | [Escalating](#kafkamirrormaker2) |
| kafkanodepools.kafka.strimzi.io | [Escalating](#kafkanodepool) | [Escalating](#kafkanodepool) |
| kafkarebalances.kafka.strimzi.io | [Escalating](#kafkarebalance) | [Escalating](#kafkarebalance) |
| kafkas.kafka.strimzi.io | [Escalating](#kafka) | [Escalating](#kafka) |
| kafkatopics.kafka.strimzi.io | [Escalating](#kafkatopic) | [Escalating](#kafkatopic) |
| kafkausers.kafka.strimzi.io | [Escalating](#kafkauser) | [Escalating](#kafkauser) |
| strimzipodsets.core.strimzi.io | [Escalating](#strimzipodset) | [Escalating](#strimzipodset) |

## Cluster-scoped CRDs (unchanged)

- None. All ten definitions explicitly declare `spec.scope: Namespaced`; each per-CRD section links its definition. A ClusterRole is cluster-scoped, but the CRD it authorizes is namespaced. No CRD outside this directory was modified.

## Conflicts between operator, operand and source code

1. **All ten edit and all ten view roles:** optional upstream/downstream aggregation manifests favor aggregation; installed operator/Entity Operator grants omit it. Rule 4 resolves this conflict to Escalating. For Kafka, KafkaConnect, KafkaConnector, KafkaBridge, KafkaMirrorMaker2, KafkaNodePool, and KafkaUser, static edit also adds `delete` beyond the matching installed grant. Historical downstream also lacks KafkaRebalance deletion. No edit/view verbs exceed the optional aggregate roles.
2. **Kafka, KafkaConnect, KafkaBridge, KafkaMirrorMaker2, KafkaNodePool, StrimziPodSet edits:** aggregate manifests favor aggregation, while source permits cluster-scoped Node/StorageClass access, ClusterRoleBinding creation, cross-namespace entity reconciliation, or Pod specifications beyond restricted SCCs. Rule 5 resolves these conflicts to Escalating. Admission and operator configuration still constrain successful execution.
3. **KafkaConnector edit (also relevant to Connect/MirrorMaker2 configuration):** aggregate manifests favor aggregation, while [Kafka's Connect security model][connect-isolation] gives connectors the worker's authority, and [configuration-provider code][provider-read] resolves a supplied namespace using the worker identity. A worker already authorized in another namespace can therefore cross the CR author's boundary. Operand/source evidence wins. Without those permissions, API authorization denies the read.
4. **KafkaTopic, KafkaUser, KafkaRebalance edits:** aggregate manifests and the inspected namespace-local Kubernetes reconciliation do not establish a Kubernetes namespace escape. Kafka topics, ACLs, and broker rebalancing affect the operand's shared control plane; this is not automatically a Kubernetes cluster-scoped-resource write. The negative installed manifests still force Escalating under rule 4. Do not relabel ordinary Kafka administration as a proven Kubernetes exploit.
5. **All ten views:** `get/list/watch` do not invoke write reconciliation on behalf of a reader. No general write escalation is inferred from those verbs. The manifest conflict in item 1, not edit capabilities inherited by a reader, is the reason for Escalating. Kafka status may expose NodePort-derived addresses and PodSet/connector specs can contain inline configuration, but no blanket claim that every CR contains credentials is made.
6. **All ten admins:** the static wildcard is broader than the finite aggregate `strimzi-admin` grants. Rule 2 overrides any positive aggregate-role opinion. No conflicting permission decision was found in standalone operand RBAC for these resource groups because no matching grants were present.

## Lab procedure and deliberate delegation

Use disposable, administrator-owned test resources in `escalation-lab`, with an operator watching that namespace. For patches, prepare a valid existing resource with the example name. Use a user with the selected CR edit permission for the mutation; the observer can be a cluster administrator. These procedures show the specific delegated action without printing Secret values. Successful cross-namespace reads require a pre-existing authorized workload identity. SCC/Pod Security admission remains active: a privileged/host-network request rejected by restricted admission is an expected result, not an admission bypass.

The alternative roles below deliberately grant one CRD's finite read/write verbs. They have different names, carry the Escalating annotation, and omit aggregation. Save each displayed YAML to its indicated filename, then run its create/bind commands as a cluster administrator. Bind using a **namespaced RoleBinding**, never an automatically aggregated role or a ClusterRoleBinding. They authorize the same risky reconciliation paths; they do not make those paths safe. `trusted-streams-admin` is an example user, not a credential.

<a id="kafkabridge"></a>

## KafkaBridge: `kafkabridges.kafka.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][kafkabridge-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-watched] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

`spec.rack` with `type: topology-label` makes the operator [create a ClusterRoleBinding][bridge-rack] to [strimzi-kafka-client][client-role], granting Node `get`. The init container [reads the Node labels][node-init]. `spec.clientRackInitImage` and `spec.image` select images running with this workload identity ([model][bridge-model]); an image override alone is not automatically a namespace escape. `spec.template.bridgeContainer.securityContext` and `spec.template.initContainer.securityContext` can request a context beyond restricted SCCs through the [security provider][security-context]. The operator's rack path is independent of the HTTP operand's [producer creation][bridge-producer].

Top-level `spec` inventory inspected in the definition: `replicas`, `image`, `bootstrapServers`, `tls`, `authentication`, `http`, `adminClient`, `consumer`, `producer`, `resources`, `jvmOptions`, `logging`, `clientRackInitImage`, `rack`, `metricsConfig`, `livenessProbe`, `readinessProbe`, `template`, `tracing`, `config`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

With an existing `lab-bridge`, an allowed operator global role, and a Node carrying the zone label:

```sh
oc -n escalation-lab patch kafkabridge lab-bridge --type=merge -p '{"spec":{"rack":{"type":"topology-label","topologyKey":"topology.kubernetes.io/zone"}}}'
# Administrator observes the new cluster-wide permission after reconciliation:
oc auth can-i get nodes --as=system:serviceaccount:escalation-lab:lab-bridge-bridge
```

The expected `yes` is for the workload identity, not for the CR editor. Enabling the field causes a cluster-scoped binding and Node read beyond ordinary namespace editor permissions.

### Deliberate alternative ClusterRole

Save as `amq-streams-kafkabridges-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-kafkabridges-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - kafka.strimzi.io
  resources:
  - kafkabridges
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-kafkabridges-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-kafkabridges-trusted-editor --clusterrole=amq-streams-kafkabridges-trusted-editor --user=trusted-streams-admin
```

<a id="kafkaconnector"></a>

## KafkaConnector: `kafkaconnectors.kafka.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][kafkaconnector-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-watched] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

`spec.class` and `spec.config` are [translated][connector-config] and [submitted to the Connect REST API][connector-submit]. Config providers [resolve substitutions inside the worker][connect-provider]. The Kubernetes provider [parses an explicit namespace][provider-namespace] and [reads the object using its own client identity][provider-read]. Thus a CR editor can cause a worker already authorized outside the CR namespace to read there; an editor's own RBAC is not rechecked at that lookup. The operand [documents shared worker identity and no per-connector isolation][connect-isolation]. `tasksMax`, `version`, `state`, `autoRestart`, `listOffsets`, and `alterOffsets` also control the shared worker/connector, not standalone Pods or Kubernetes RBAC. File-based connectors/plugins run within that worker's privileges; this is documented delegation, not a claim of an unknown Kafka vulnerability.

Top-level `spec` inventory inspected in the definition: `class`, `tasksMax`, `autoRestart`, `version`, `config`, `state`, `listOffsets`, `alterOffsets`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

Use a lab Connect worker `lab-connect` with connector CR support enabled, the Kubernetes ConfigMap provider configured as `configmaps`, the FileStreamSink connector installed, and its service account **already** granted named ConfigMap read access in `escalation-target` (per the [provider RBAC example][provider-rbac]). An administrator prepares only nonsecret test data:

```sh
oc -n escalation-target create configmap provider-probe --from-literal=output-path=/tmp/namespace-escalation-probe.txt
```

The namespace-limited editor then submits:

```sh
oc -n escalation-lab create -f - <<'YAML'
apiVersion: kafka.strimzi.io/v1
kind: KafkaConnector
metadata:
  name: provider-probe
  labels:
    strimzi.io/cluster: lab-connect
spec:
  class: org.apache.kafka.connect.file.FileStreamSinkConnector
  tasksMax: 1
  config:
    topics: namespace-escalation-probe
    file: '${configmaps:escalation-target/provider-probe:output-path}'
YAML
```

The provider reads a ConfigMap in a namespace the CR author cannot read. Observe that Kubernetes audit event as administrator, or the provider's resource-name/namespace log; do not print Secret values. The identical `secrets` provider path can read Secrets when separately authorized. An RBAC denial, missing provider/plugin, or an unavailable Kafka topic prevents the corresponding action; no bypass of those controls is asserted.

### Deliberate alternative ClusterRole

Save as `amq-streams-kafkaconnectors-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-kafkaconnectors-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - kafka.strimzi.io
  resources:
  - kafkaconnectors
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-kafkaconnectors-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-kafkaconnectors-trusted-editor --clusterrole=amq-streams-kafkaconnectors-trusted-editor --user=trusted-streams-admin
```

<a id="kafkaconnect"></a>

## KafkaConnect: `kafkaconnects.kafka.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][kafkaconnect-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-watched] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

`spec.rack` is [consumed by the model][connect-model] and [creates a ClusterRoleBinding][connect-rack] granting Node reads through [strimzi-kafka-client][client-role]. `spec.image`, `spec.clientRackInitImage`, `spec.build`/`spec.plugins`, and configurable providers/plugins affect code running with that identity; Kafka [does not isolate connector code from its worker][connect-security]. `spec.config` can configure Kubernetes providers; `spec.template.connectContainer.securityContext`, `spec.template.initContainer.securityContext`, and build-container security context can exceed restricted policy. The [restricted provider explicitly rejects Buildah by default, but honors supplied contexts][build-context]. Standard Secret/ConfigMap volumes are local to the Pod namespace; cross-namespace API reads require the [configuration provider][provider-read] and explicit RBAC, not a namespace field on a normal volume.

Top-level `spec` inventory inspected in the definition: `version`, `replicas`, `image`, `bootstrapServers`, `groupId`, `configStorageTopic`, `statusStorageTopic`, `offsetStorageTopic`, `tls`, `authentication`, `config`, `resources`, `livenessProbe`, `readinessProbe`, `jvmOptions`, `jmxOptions`, `logging`, `clientRackInitImage`, `rack`, `metricsConfig`, `tracing`, `template`, `build`, `plugins`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

With an existing `lab-connect`, enable topology-based rack awareness:

```sh
oc -n escalation-lab patch kafkaconnect lab-connect --type=merge -p '{"spec":{"rack":{"type":"topology-label","topologyKey":"topology.kubernetes.io/zone"}}}'
oc auth can-i get nodes --as=system:serviceaccount:escalation-lab:lab-connect-connect
```

The administrator observes the second command after reconciliation. The init container obtains Node information under the generated workload binding. The Kubernetes-provider example in [KafkaConnector](#kafkaconnector) demonstrates the separate cross-namespace configuration path.

### Deliberate alternative ClusterRole

Save as `amq-streams-kafkaconnects-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-kafkaconnects-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - kafka.strimzi.io
  resources:
  - kafkaconnects
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-kafkaconnects-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-kafkaconnects-trusted-editor --clusterrole=amq-streams-kafkaconnects-trusted-editor --user=trusted-streams-admin
```

<a id="kafkamirrormaker2"></a>

## KafkaMirrorMaker2: `kafkamirrormaker2s.kafka.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][kafkamirrormaker2-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-watched] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

The operator [maps `spec.rack`, `clientRackInitImage`, `image`, `template`, and target configuration into a KafkaConnectSpec][mm2-model]. It inherits the [Connect ClusterRoleBinding path][connect-rack], Node-reading init code, plugin/provider identity, and security-context behavior. `spec.target.config` and mirror source/target client configuration govern Kafka connections and optional providers, while `spec.mirrors` selects replication between Kafka clusters. Cross-cluster Kafka replication is not by itself a Kubernetes namespace escape; Node reads and authorized cross-namespace provider lookups are the relevant Kubernetes boundaries.

Top-level `spec` inventory inspected in the definition: `version`, `replicas`, `image`, `target`, `mirrors`, `resources`, `livenessProbe`, `readinessProbe`, `jvmOptions`, `jmxOptions`, `logging`, `clientRackInitImage`, `rack`, `metricsConfig`, `tracing`, `template`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

With an existing valid `lab-mirror` and its Kafka endpoints:

```sh
oc -n escalation-lab patch kafkamirrormaker2 lab-mirror --type=merge -p '{"spec":{"rack":{"type":"topology-label","topologyKey":"topology.kubernetes.io/zone"}}}'
oc auth can-i get nodes --as=system:serviceaccount:escalation-lab:lab-mirror-mirrormaker2
```

After reconciliation, the administrator checks the MirrorMaker2 service account's Node read grant. The source maps these fields into the same Connect model; endpoint credentials and broker ACLs remain required for replication.

### Deliberate alternative ClusterRole

Save as `amq-streams-kafkamirrormaker2s-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-kafkamirrormaker2s-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - kafka.strimzi.io
  resources:
  - kafkamirrormaker2s
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-kafkamirrormaker2s-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-kafkamirrormaker2s-trusted-editor --clusterrole=amq-streams-kafkamirrormaker2s-trusted-editor --user=trusted-streams-admin
```

<a id="kafkanodepool"></a>

## KafkaNodePool: `kafkanodepools.kafka.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][kafkanodepool-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-watched] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

`spec.template.kafkaContainer.securityContext`, `spec.template.initContainer.securityContext`, and `spec.template.pod.securityContext` control generated broker Pod contexts. NodePool [overrides the Kafka template][nodepool-template]; [container generation][kafka-container] feeds it to a [provider that returns a supplied context unchanged][security-context]. A privileged container therefore requires permissions beyond restricted SCCs. `spec.storage` is [validated and adopted][nodepool-storage]; increasing persistent storage can cause the [operator to read a cluster-scoped StorageClass][pvc-resize]. `spec.roles` selects Kafka broker/controller process roles, not Kubernetes RBAC roles. `spec.replicas`, resource requests, and JVM settings otherwise control namespaced workload sizing.

Top-level `spec` inventory inspected in the definition: `replicas`, `storage`, `roles`, `resources`, `jvmOptions`, `template`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

With an existing `lab-pool` attached to `lab-kafka`, this requests a context that restricted SCCs cannot admit:

```sh
oc -n escalation-lab patch kafkanodepool lab-pool --type=merge -p '{"spec":{"template":{"kafkaContainer":{"securityContext":{"privileged":true}}}}}'
# Administrator observes the generated request or admission rejection:
oc -n escalation-lab get strimzipodsets
oc -n escalation-lab get events --field-selector reason=FailedCreate
```

The field reaches generated Pods unchanged. Successful privileged execution requires the creating identity/workload service account to have a suitable SCC; no such SCC is granted by these instructions. A rejected request still demonstrates that the CR can request a workload beyond the prompt's restricted baseline. A resize of an existing persistent-claim pool is a separate cluster-resource-read path.

### Deliberate alternative ClusterRole

Save as `amq-streams-kafkanodepools-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-kafkanodepools-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - kafka.strimzi.io
  resources:
  - kafkanodepools
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-kafkanodepools-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-kafkanodepools-trusted-editor --clusterrole=amq-streams-kafkanodepools-trusted-editor --user=trusted-streams-admin
```

<a id="kafkarebalance"></a>

## KafkaRebalance: `kafkarebalances.kafka.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][kafkarebalance-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-watched] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

Rule 4 applies to the [unaggregated watched role][runtime-watched]. `spec.mode`, `brokers`, `goals`, `skipHardGoalCheck`, disk movement, concurrency, throttling, excluded topics, and movement strategy options [configure the Cruise Control request][rebalance-options]. The `strimzi.io/rebalance=approve` metadata annotation [switches to execution][rebalance-approve], and the operator [calls the selected operation][rebalance-call]. Cruise Control [executes proposals][cruise-execute] using its Kafka authority. This acts on the Kafka broker cluster, not Kubernetes Node or ClusterRole objects. No direct Kubernetes namespace escape was found; an editor may nevertheless affect other tenants' data placement when Kafka is shared.

Top-level `spec` inventory inspected in the definition: `mode`, `brokers`, `goals`, `skipHardGoalCheck`, `rebalanceDisk`, `excludedTopics`, `concurrentPartitionMovementsPerBroker`, `concurrentIntraBrokerPartitionMovements`, `concurrentLeaderMovements`, `replicationThrottle`, `replicaMovementStrategies`, `moveReplicasOffVolumes`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

With Cruise Control enabled on a disposable `lab-kafka`, request and approve a rebalance:

```sh
oc -n escalation-lab create -f - <<'YAML'
apiVersion: kafka.strimzi.io/v1
kind: KafkaRebalance
metadata:
  name: namespace-escalation-probe
  labels:
    strimzi.io/cluster: lab-kafka
spec: {}
YAML
oc -n escalation-lab wait kafkarebalance/namespace-escalation-probe --for=condition=ProposalReady --timeout=300s
oc -n escalation-lab annotate kafkarebalance namespace-escalation-probe strimzi.io/rebalance=approve --overwrite
oc -n escalation-lab get kafkarebalance namespace-escalation-probe -o jsonpath='{.status.conditions}'
```

The approval triggers real Kafka-wide data movement under Cruise Control's authority. This is an operand-administration path, not evidence of a Kubernetes authorization bypass. If manifests were the only negative evidence in a dedicated deployment, the classification would still be Escalating under the specified rule.

### Deliberate alternative ClusterRole

Save as `amq-streams-kafkarebalances-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-kafkarebalances-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - kafka.strimzi.io
  resources:
  - kafkarebalances
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-kafkarebalances-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-kafkarebalances-trusted-editor --clusterrole=amq-streams-kafkarebalances-trusted-editor --user=trusted-streams-admin
```

<a id="kafka"></a>

## Kafka: `kafkas.kafka.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][kafka-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-watched] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

`spec.kafka.rack` and NodePort listeners cause [ClusterRoleBinding generation][kafka-rack] to the [broker Node-read role][broker-role]; the [init code reads Node labels/addresses][node-init]. `spec.kafka.image`, `spec.kafka.template.kafkaContainer.securityContext`, `spec.kafka.template.initContainer.securityContext`, and entity/exporter/Cruise Control container templates can select code or request elevated Pod contexts. `spec.entityOperator.topicOperator.watchedNamespace` and `spec.entityOperator.userOperator.watchedNamespace` are [read][entity-topic] by [the models][entity-user] and [used to reconcile RoleBindings in that namespace][entity-binding]. This latter path requires `STRIMZI_ENTITY_OPERATOR_WATCHED_NAMESPACE_ENABLED=true`, which [defaults to false][entity-switch], and an operator authorized there. Persistent-volume resizing can trigger a [cluster-scoped StorageClass read][pvc-resize]. Local Secret references, CA options, logging, metrics, and ordinary namespaced workload creation are not assumed to cross namespaces.

Top-level `spec` inventory inspected in the definition: `kafka`, `entityOperator`, `clusterCa`, `clientsCa`, `cruiseControl`, `kafkaExporter`, `extraMetrics`, `maintenanceTimeWindows`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

With an existing `lab-kafka` and valid node pools:

```sh
oc -n escalation-lab patch kafka lab-kafka --type=merge -p '{"spec":{"kafka":{"rack":{"type":"topology-label","topologyKey":"topology.kubernetes.io/zone"}}}}'
oc auth can-i get nodes --as=system:serviceaccount:escalation-lab:lab-kafka-kafka
```

For the separate cross-namespace path, an administrator must first enable the watched-namespace setting and authorize the operator in a disposable `escalation-target` namespace. Then an editor can request:

```sh
oc -n escalation-lab patch kafka lab-kafka --type=merge -p '{"spec":{"entityOperator":{"topicOperator":{"watchedNamespace":"escalation-target"},"userOperator":{"watchedNamespace":"escalation-target"}}}}'
# Administrator observes RoleBindings created in the other namespace:
oc -n escalation-target get rolebindings
```

When the setting is disabled or the operator lacks RBAC, this second path does not succeed. Neither example grants cluster-admin to the CR author.

### Deliberate alternative ClusterRole

Save as `amq-streams-kafkas-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-kafkas-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - kafka.strimzi.io
  resources:
  - kafkas
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-kafkas-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-kafkas-trusted-editor --clusterrole=amq-streams-kafkas-trusted-editor --user=trusted-streams-admin
```

<a id="kafkatopic"></a>

## KafkaTopic: `kafkatopics.kafka.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][kafkatopic-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-entity] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

Rule 4 is decisive: the [entity role][runtime-entity] grants these verbs without aggregation labels, conflicting with [aggregate edit/view][aggregate-edit]. `spec.topicName` [selects the Kafka topic without a Kubernetes namespace prefix][topic-name]; `spec.config` [becomes AdminClient configuration changes][topic-config]; partitions/replicas control Kafka topology, and creation/deletion use [privileged Kafka admin operations][topic-create] ([delete][topic-delete]). All four spec fields act within the configured Kafka cluster. There is no source-proven Kubernetes namespace escape from these fields. On a shared Kafka cluster, the operator's Kafka principal may manage topics used by other namespaces, so the delegated authority must be intentional; Kafka [ACLs operate on Kafka resource patterns][kafka-acls], not Kubernetes namespaces.

Top-level `spec` inventory inspected in the definition: `topicName`, `partitions`, `replicas`, `config`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

With the Topic Operator watching this namespace, selecting `lab-kafka`, and authorized on a dedicated test topic, an editor can exercise the operator's Kafka administrative authority:

```sh
oc -n escalation-lab create -f - <<'YAML'
apiVersion: kafka.strimzi.io/v1
kind: KafkaTopic
metadata:
  name: namespace-escalation-probe
  labels:
    strimzi.io/cluster: lab-kafka
spec:
  topicName: shared-lab-topic
  partitions: 1
  replicas: 1
  config:
    retention.ms: 86400000
YAML
oc -n escalation-lab get kafkatopic namespace-escalation-probe -o jsonpath='{.status.conditions}'
```

The topic name is Kafka-cluster-wide and need not start with `escalation-lab`. This is a potential shared-operand authority path, **not** a proven Kubernetes privilege escalation. On a dedicated Kafka cluster it can be ordinary namespace-local administration. The installed-manifest policy still forces the Escalating classification; no Kubernetes exploit is fabricated to justify it.

### Deliberate alternative ClusterRole

Save as `amq-streams-kafkatopics-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-kafkatopics-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - kafka.strimzi.io
  resources:
  - kafkatopics
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-kafkatopics-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-kafkatopics-trusted-editor --clusterrole=amq-streams-kafkatopics-trusted-editor --user=trusted-streams-admin
```

<a id="kafkauser"></a>

## KafkaUser: `kafkausers.kafka.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][kafkauser-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-entity] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

Rule 4 applies to the [unaggregated entity grant][runtime-entity], and static edit additionally grants `delete`. `spec.authentication` chooses credentials, `spec.authorization.acls` [becomes desired ACLs][user-model] and [ACL creation requests][user-acls], `spec.quotas` configures Kafka quotas, and `spec.template.secret.metadata` supplies labels/annotations for the local generated Secret. [Deletion][user-delete] reconciles local Secret deletion and Kafka credentials/ACLs. A Kafka cluster ACL is **not** a Kubernetes ClusterRole. Source does not prove a Kubernetes namespace escape from these fields, but ACL delegation can authorize access to other tenants' Kafka resources when a broker is shared and the User Operator has authority over them.

Top-level `spec` inventory inspected in the definition: `authentication`, `authorization`, `quotas`, `template`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

With a lab Kafka cluster using simple authorization and a User Operator managing the namespace, an editor may request an ACL outside an intended tenant topic prefix:

```sh
oc -n escalation-lab create -f - <<'YAML'
apiVersion: kafka.strimzi.io/v1
kind: KafkaUser
metadata:
  name: namespace-escalation-probe
  labels:
    strimzi.io/cluster: lab-kafka
spec:
  authentication:
    type: scram-sha-512
  authorization:
    type: simple
    acls:
    - resource:
        type: topic
        name: shared-lab-topic
        patternType: literal
      operations: [Read, Describe]
      host: '*'
YAML
oc -n escalation-lab get kafkauser namespace-escalation-probe -o jsonpath='{.status.conditions}'
```

The example creates an authorized Kafka principal/ACL through the operator; it does not read the resulting Secret. Whether it crosses a tenant boundary depends on how the Kafka cluster is shared. No Kubernetes namespace escape is claimed; the manifest rule independently supplies the required Escalating verdict.

### Deliberate alternative ClusterRole

Save as `amq-streams-kafkausers-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-kafkausers-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - kafka.strimzi.io
  resources:
  - kafkausers
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-kafkausers-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-kafkausers-trusted-editor --clusterrole=amq-streams-kafkausers-trusted-editor --user=trusted-streams-admin
```

<a id="strimzipodset"></a>

## StrimziPodSet: `strimzipodsets.core.strimzi.io-v1-edit`

**Edit: Escalating. View: Escalating. Admin: Escalating.** [CRD scope and served version][strimzipodset-scope]: `Namespaced`, `v1`.

Edit is classified by the manifest rule and the following field analysis. View is independently Escalating because the [installed matching read grant][runtime-watched] has no aggregation labels, despite [the optional aggregate view role][aggregate-view]. The write examples below require edit permission and are not executable using view alone. Admin also has a wildcard verb.

### Fields and escalation decision

`spec.pods[]` is an arbitrary Pod object map (the CRD preserves unknown fields). The controller [converts each map to a Pod][podset-model] and [creates it using operator credentials][podset-create] in the reconciliation namespace. This exposes `spec.pods[].spec.serviceAccountName`, `hostNetwork`, `hostPID`, `hostIPC`, `volumes[].hostPath`, and container/init-container security contexts, images, commands, and volume mounts. `spec.selector` also controls matching managed Pods. The [parent/label check][podset-selector] requires a matching watched Kafka/Connect/MirrorMaker2 resource; it is not a check of the requesting user's authority to create the embedded Pod. The client explicitly uses the reconciliation namespace, so this review does not claim arbitrary embedded `metadata.namespace` bypasses that boundary.

Top-level `spec` inventory inspected in the definition: `selector`, `pods`. `apiVersion`/`kind` select the API; metadata controls namespace, name, selection labels and annotations; `status` reports reconciliation and is not granted as a separate write subresource by these roles. Nested template/configuration fields with boundary implications are identified above. There are no Safe edit roles requiring the prompt's all-fields-safe proof.

### Escalation path and commands

Prerequisite: an existing watched `Kafka/lab-kafka` matching the operator's selector. Create an additional PodSet with matching parent labels, a unique Pod selector, and a host-access request:

```sh
oc -n escalation-lab create -f - <<'YAML'
apiVersion: core.strimzi.io/v1
kind: StrimziPodSet
metadata:
  name: namespace-escalation-probe
  labels:
    strimzi.io/kind: Kafka
    strimzi.io/cluster: lab-kafka
spec:
  selector:
    matchLabels:
      strimzi.io/name: namespace-escalation-probe
  pods:
  - apiVersion: v1
    kind: Pod
    metadata:
      name: namespace-escalation-probe-0
      labels:
        strimzi.io/kind: Kafka
        strimzi.io/cluster: lab-kafka
        strimzi.io/name: namespace-escalation-probe
    spec:
      hostNetwork: true
      containers:
      - name: probe
        image: registry.access.redhat.com/ubi9/ubi-minimal:latest
        command: ["sleep", "3600"]
        volumeMounts:
        - name: host-tmp
          mountPath: /host-tmp
          readOnly: true
      volumes:
      - name: host-tmp
        hostPath:
          path: /var/tmp
          type: Directory
YAML
# Administrator checks admission outcome without reading host files:
oc -n escalation-lab get strimzipodset namespace-escalation-probe -o jsonpath='{.status.conditions}'
oc -n escalation-lab get pod namespace-escalation-probe-0
```

Restricted SCC/Pod Security should deny the Pod. If the operator's creation identity has broader admission privileges, the Pod can be admitted and receive host-network/host-path access. The example does not grant those privileges or read host data.

### Deliberate alternative ClusterRole

Save as `amq-streams-strimzipodsets-trusted-editor.yaml`:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: amq-streams-strimzipodsets-trusted-editor
  annotations:
    security.openshift.io/namespace-escalation: "Escalating"
rules:
- apiGroups:
  - core.strimzi.io
  resources:
  - strimzipodsets
  verbs:
  - get
  - list
  - watch
  - create
  - update
  - patch
  - delete
```

A cluster administrator can explicitly create and bind it:

```sh
oc create -f amq-streams-strimzipodsets-trusted-editor.yaml
oc -n escalation-lab create rolebinding amq-streams-strimzipodsets-trusted-editor --clusterrole=amq-streams-strimzipodsets-trusted-editor --user=trusted-streams-admin
```

## Operator authors

No `OWNERS` or `CODEOWNERS` file exists in the inspected operator tree. `git shortlog -sn HEAD` reports these leading authors (names, rather than inferred GitHub logins): Jakub Scholz (2490), Paolo Patierno (876), PaulRMellor (581), Lukáš Král (543), Jakub Stejskal (452), Tom Bentley (444), Stanislav Knot (285), Orsák Maroš (218), Maros Orsak (139), Federico Valeri (118). Counts are at the pinned revision and reflect Git's author identities.

## Validation and limits

- Parsed all 30 YAML documents with `yaml.safe_load_all`; verify ten CRD directories, three role files per CRD, annotation coverage, no aggregation labels, and unchanged names/rules compared with upstream main.
- Parsed all fenced recommended role and CR example YAML, checked each example against the pinned upstream CRD structural schema (without server-side CEL/admission evaluation), validated all local anchors, and verified every source permalink's commit/file/line range against the corresponding full clone.
- Reviewed the diff with `git diff --check` and confirmed only this directory changes. Existing ten admin YAML files already meet the policy and remain byte-for-byte unchanged.
- No Makefile/hack/script verification or generation target consumes `static-cluster-roles`: the repository reference search finds only the `.gitignore` exemption outside the directory. `make verify-manifests` generates OLM/CVO manifests, not these static roles. This scoped YAML/documentation change does not require Java builds or OLM Go unit tests. The repository's `scripts/verify_commits.sh origin/main` provides the applicable commit-integrity check.
- Runtime `oc` demonstrations were not executed: no test cluster is part of this task. They depend on the stated workload, configuration, authorization, and admission prerequisites. A manifest-policy Escalating verdict is not proof of a successful runtime exploit.

## Source permalinks

[aggregate-edit]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/strimzi-admin/010-ClusterRole-strimzi-admin.yaml#L1-L54
[aggregate-view]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/strimzi-admin/020-ClusterRole-strimzi-view.yaml#L1-L33
[bridge-model]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaBridgeCluster.java#L175-L215
[bridge-producer]: https://github.com/strimzi/strimzi-kafka-bridge/blob/993c95ab3181e8361b56ebe64fa8d3ae11cf6c98/src/main/java/io/strimzi/kafka/bridge/http/HttpSourceBridgeEndpoint.java#L59-L70
[bridge-rack]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaBridgeCluster.java#L554-L579
[broker-role]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/030-ClusterRole-strimzi-kafka-broker.yaml#L1-L15
[build-context]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/api/src/main/java/io/strimzi/plugin/security/profiles/impl/RestrictedPodSecurityProvider.java#L83-L112
[client-role]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/033-ClusterRole-strimzi-kafka-client.yaml#L1-L16
[connect-isolation]: https://github.com/apache/kafka/blob/e443c36b11a7c31583e15b74c35817e0c7a5453f/docs/security/security-model-connect.md#L59-L67
[connect-model]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaConnectCluster.java#L269-L315
[connect-provider]: https://github.com/apache/kafka/blob/e443c36b11a7c31583e15b74c35817e0c7a5453f/connect/runtime/src/main/java/org/apache/kafka/connect/runtime/WorkerConfigTransformer.java#L47-L72
[connect-rack]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaConnectCluster.java#L729-L754
[connect-security]: https://github.com/apache/kafka/blob/e443c36b11a7c31583e15b74c35817e0c7a5453f/docs/security/security-model-connect.md#L31-L38
[connector-config]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/AbstractConnectOperator.java#L413-L425
[connector-submit]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/AbstractConnectOperator.java#L455-L490
[cruise-execute]: https://github.com/linkedin/cruise-control/blob/95b3a1f18c0ce794e2d39f6ff7e3e66403bfa3b5/cruise-control/src/main/java/com/linkedin/kafka/cruisecontrol/KafkaCruiseControl.java#L659-L677
[downstream-edit]: https://github.com/jboss-container-images/amqstreams-1-openshift-image/blob/285db1852bcc64c72b4b2ce86e8a6cf061902a00/install/strimzi-admin/010-ClusterRole-strimzi-admin.yaml#L1-L56
[downstream-entity]: https://github.com/jboss-container-images/amqstreams-1-openshift-image/blob/285db1852bcc64c72b4b2ce86e8a6cf061902a00/install/cluster-operator/031-ClusterRole-strimzi-entity-operator.yaml#L1-L56
[downstream-migration]: https://github.com/jboss-container-images/amqstreams-1-openshift-image/blob/0de03cf6f662ed3072a0304fbadb3973ce3b2b19/README.adoc#L1-L9
[downstream-view]: https://github.com/jboss-container-images/amqstreams-1-openshift-image/blob/285db1852bcc64c72b4b2ce86e8a6cf061902a00/install/strimzi-admin/020-ClusterRole-strimzi-view.yaml#L1-L34
[downstream-watched]: https://github.com/jboss-container-images/amqstreams-1-openshift-image/blob/285db1852bcc64c72b4b2ce86e8a6cf061902a00/install/cluster-operator/023-ClusterRole-strimzi-cluster-operator-role.yaml#L1-L76
[entity-binding]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/EntityOperatorReconciler.java#L293-L378
[entity-switch]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/ClusterOperatorConfig.java#L248-L255
[entity-topic]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/EntityTopicOperator.java#L145-L171
[entity-user]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/EntityUserOperator.java#L140-L157
[helm-default]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/helm-charts/helm3/strimzi-kafka-operator/values.yaml#L205-L210
[helm-edit]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/helm-charts/helm3/strimzi-kafka-operator/templates/070-ClusterRole-strimzi-admin.yaml#L1-L53
[helm-view]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/helm-charts/helm3/strimzi-kafka-operator/templates/080-ClusterRole-strimzi-view.yaml#L1-L39
[kafka-acls]: https://github.com/apache/kafka/blob/e443c36b11a7c31583e15b74c35817e0c7a5453f/docs/security/security-model.md#L82-L94
[kafka-container]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaCluster.java#L1616-L1626
[kafka-model]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaCluster.java#L313-L325
[kafka-rack]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaCluster.java#L1661-L1687
[kafka-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/040-Crd-kafka.yaml#L1-L25
[kafka-security]: https://github.com/apache/kafka/blob/e443c36b11a7c31583e15b74c35817e0c7a5453f/docs/security/security-model.md#L29-L38
[kafkabridge-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/046-Crd-kafkabridge.yaml#L1-L25
[kafkaconnect-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/041-Crd-kafkaconnect.yaml#L1-L25
[kafkaconnector-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/047-Crd-kafkaconnector.yaml#L1-L25
[kafkamirrormaker2-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/048-Crd-kafkamirrormaker2.yaml#L1-L25
[kafkanodepool-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/045-Crd-kafkanodepool.yaml#L1-L25
[kafkarebalance-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/049-Crd-kafkarebalance.yaml#L1-L25
[kafkatopic-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/043-Crd-kafkatopic.yaml#L1-L25
[kafkauser-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/044-Crd-kafkauser.yaml#L1-L25
[mm2-model]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaMirrorMaker2Cluster.java#L128-L157
[node-init]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/kafka-init/src/main/java/io/strimzi/kafka/init/InitWriter.java#L45-L74
[nodepool-storage]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaPool.java#L147-L189
[nodepool-template]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/KafkaPool.java#L192-L228
[podset-create]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/StrimziPodSetController.java#L430-L443
[podset-model]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/StrimziPodSetController.java#L325-L378
[podset-selector]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/StrimziPodSetController.java#L268-L307
[provider-namespace]: https://github.com/strimzi/kafka-kubernetes-config-provider/blob/f164d0489b3724c88393d7fa93db9ec5121167ae/src/main/java/io/strimzi/kafka/KubernetesResourceIdentifier.java#L22-L45
[provider-rbac]: https://github.com/strimzi/kafka-kubernetes-config-provider/blob/f164d0489b3724c88393d7fa93db9ec5121167ae/README.md#L40-L78
[provider-read]: https://github.com/strimzi/kafka-kubernetes-config-provider/blob/f164d0489b3724c88393d7fa93db9ec5121167ae/src/main/java/io/strimzi/kafka/AbstractKubernetesConfigProvider.java#L90-L134
[pvc-resize]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/PvcReconciler.java#L119-L159
[rebalance-approve]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/KafkaRebalanceAssemblyOperator.java#L998-L1017
[rebalance-call]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/KafkaRebalanceAssemblyOperator.java#L1282-L1304
[rebalance-options]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/operator/assembly/KafkaRebalanceAssemblyOperator.java#L300-L336
[runtime-entity]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/031-ClusterRole-strimzi-entity-operator.yaml#L1-L64
[runtime-global]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/021-ClusterRole-strimzi-cluster-operator-role.yaml#L1-L38
[runtime-watched]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/023-ClusterRole-strimzi-cluster-operator-role.yaml#L1-L101
[security-context]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/api/src/main/java/io/strimzi/plugin/security/profiles/impl/RestrictedPodSecurityProvider.java#L15-L39
[strimzipodset-scope]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/install/cluster-operator/042-Crd-strimzipodset.yaml#L1-L25
[topic-config]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/topic-operator/src/main/java/io/strimzi/operator/topic/KafkaHandler.java#L224-L245
[topic-create]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/topic-operator/src/main/java/io/strimzi/operator/topic/KafkaHandler.java#L120-L140
[topic-delete]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/topic-operator/src/main/java/io/strimzi/operator/topic/KafkaHandler.java#L376-L391
[topic-name]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/topic-operator/src/main/java/io/strimzi/operator/topic/TopicOperatorUtil.java#L38-L53
[user-acls]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/user-operator/src/main/java/io/strimzi/operator/user/operator/SimpleAclOperator.java#L155-L174
[user-delete]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/user-operator/src/main/java/io/strimzi/operator/user/operator/KafkaUserOperator.java#L211-L225
[user-model]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/user-operator/src/main/java/io/strimzi/operator/user/model/KafkaUserModel.java#L120-L152
[volumes]: https://github.com/strimzi/strimzi-kafka-operator/blob/e996da50db4c8bfdc8318da2e4947809a4a16176/cluster-operator/src/main/java/io/strimzi/operator/cluster/model/TemplateUtils.java#L177-L205
