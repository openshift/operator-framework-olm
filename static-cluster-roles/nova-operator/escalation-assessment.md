# Escalation Assessment: nova-operator

## Summary

`nova-operator` is **not directly installable using OLM**. It is installed and managed by the
[`openstack-operator`](../openstack-operator), which deploys it as part of the Red Hat OpenStack Services on
OpenShift control plane. Because of this, the ClusterRole aggregation assessment for the APIs provided by
`nova-operator` will happen at the `openstack-operator` level.

However, since the `nova-operator` package appeared in the OpenShift 4.16 catalog, its static ClusterRoles are still
shipped here. To be safe, all of its ClusterRoles are annotated as
`security.openshift.io/namespace-escalation: "Escalating"` and are **not** labeled for aggregation to the
`admin`, `edit`, or `view` roles.

| CRD | admin | edit | view |
|-----|-------|------|------|
| `nova.nova.openstack.org` | Escalating | Escalating | Escalating |
| `novaapis.nova.openstack.org` | Escalating | Escalating | Escalating |
| `novacells.nova.openstack.org` | Escalating | Escalating | Escalating |
| `novacomputes.nova.openstack.org` | Escalating | Escalating | Escalating |
| `novaconductors.nova.openstack.org` | Escalating | Escalating | Escalating |
| `novametadata.nova.openstack.org` | Escalating | Escalating | Escalating |
| `novanovncproxies.nova.openstack.org` | Escalating | Escalating | Escalating |
| `novaschedulers.nova.openstack.org` | Escalating | Escalating | Escalating |

## ClusterRole Modification

For every ClusterRole in this package:

1. The annotation `security.openshift.io/namespace-escalation: "Escalating"` is set.
2. No `rbac.authorization.k8s.io/aggregate-to-*` labels are applied.

A cluster-admin who wants to grant access to these APIs can bind the relevant ClusterRole explicitly, e.g.:

```shell
oc adm policy add-role-to-user <clusterrole-name> <user> -n <namespace>
```
