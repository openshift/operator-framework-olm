# Overall Objective
1. Look in static-cluster-roles for the assigned operator directory.
2. This directory contains Kubernetes ClusterRoles that are currently being created.
3. Find the repository on github for the openshift operator source code.
4. Find the repository on github for the operand (the thing being deployed) source code.
5. We need to identify any namespace scoped CRDs that would allow a user that should be contained to a namespace to
   escalate his permissions (more details below).
6. Every ClusterRole that must be assigned as either Safe or Escalating, there is no other choice.
   Keep working until you can make a determination.

# How to Determine Escalating
For each ClusterRole for a namespace scoped CRD, we must decide on Safe or Escalating.

1. Only analyze namespace scoped CRDs.  Cluster scoped CRDs are outside the scope of this scan.
2. Any `*` in the verbs, resources, or other field of the ClusterRole means it is escalating.
3. If the operand repository contains helm charts or manifests that do not include labels to ClusterRoleAggregation for
   the same resource and verbs, that means escalating.
   1. If the equivalent in ClusterRole in static-cluster-roles contains extra verbs compared to the operand, then it is escalating.
   2. If this conflicts with the operator or source code, call it escalating.
   3. Include links to source code showing the field is used in this way.
4. If the operator repository contains helm charts or manifests that do not include labels to ClusterRoleAggregation for
   the same resource and verbs, that means escalating.
   1. If the equivalent in ClusterRole in static-cluster-roles contains extra verbs compared to the operand, then it is escalating.
   2. If this conflicts with the operand or source code, call it escalating.
   3. Include links to source code showing the field is used in this way.
5. If the code for the operator or operand use fields in the namespace scoped CRD to take actions a normal namespace
   viewer or editor cannot perform, then it is escalating.  Examples include, but are not limited to
   1. Access to read or modify content in another namespace.
   2. Access to read or modify content in cluster scoped resources.
   3. Access to the host environment on particular nodes.
   4. Creation of pods or workload resources like Deployments, Jobs, CronJobs, ReplicaSets, StatefulSets, Daemonsets, etc
      that lead to pods in the same namespace that require more permissions than restricted, restricted-v2, or restricted-v3
      security context constraints.
   5. If this conflicts with the operand or operator, call it escalating.
   6. Include links to source code showing the field is used in this way.
6. If every field is safe from escalation, remember why each field is safe to enumerate in the markdown.
   Include links to source code showing the field is use in this way.
7. If some fields are not safe from escalation, remember each escalating field to explain the markdown.
   Include links to source code showing the field is used in this way.

# Markdown Requirements
1. Include a link to the operator repo
2. Include a link to the operand repo
3. Create a summary section with a table, columns CRD, edit, view.  Rows CRD name (namespace scoped CRDs only)
   and in edit and view Escalating or Safe.  Link the works Escalating or Safe for each CRD directly to the section showing details.
4. For each edit ClusterRole, create a section that explains Escalating or Safe with the reasons from previous section.
5. If Escalating
   1. Explain the escalation path including `oc` commands that can be used to exploit the escalation.
   2. Produce a recommended ClusterRole yaml with a different name that a cluster-admin could choose to create and then
      bind users he wants to have this escalating path to use.
      Include the `oc` commands that would achieve this.
   3. Include the source links used to justify the decision to make it Escalating.
6. If Safe
   1. Produce a list of all fields on the custom resource, explain what they do, include source links used to justify the decision.
7. The markdown file should be called escalation-assessment.md and should be placed in the directory of the package being assessed.

# ClusterRole Modification
For Safe ClusterRoles
1. set the annotation security.openshift.io/namespace-escalation: "Safe"
2. label them to be aggregated to admin, edit, view as appropriate.

For Escalating ClusterRoles
1. set the annotation security.openshift.io/namespace-escalation: "Escalating"
2. ensure they are NOT labelled for aggregation

# PR Description
In the PR description lead with the operator repo link, operand repo link, the summary table from the markdown,
and any conflicts between opinions of the operator, operand, and source code. The next section should include a table
with the validation criteria below and whether the PR meets it. Finally, the contents of the escalation-assessment.md file 
should be appended.

# Validation Criteria

The PRs must meet the following criteria:

1. All changes are made to in the directory corresponding to the package being assessed. No changes files in directories corresponding to other packages unless multiple packages contain the same CRD. In this case, all overlapping ClusterRoles must have the same contents across the packages AND this must be called out in the PR description.
2. All ClusterRoles in the package directory **must** be annotated with the `security.openshift.io/namespace-escalation` annotation. The value of the annotation **must** be one of: "Escalating" or "Safe".
3. All ClusterRoles **must** have **at most** one `rbac.authorization.k8s.io/aggregate-to-<role>` label. And <role> **must** correspont to the role component in the ClusteRole's name. For instance, if the label should be applied to a ClusterRole called `proxyconfigpromotes.capabilities.3scale.net-v1beta1-edit.yaml` the only valid label is `rbac.authorization.k8s.io/aggregate-to-edit: "true"`. It must not be either `rbac.authorization.k8s.io/aggregate-to-admin: "true"` or `rbac.authorization.k8s.io/aggregate-to-view: "true"`.
4. The escalation-assessment.md file **must** exist in the directory corresponding to the package under assessment.
