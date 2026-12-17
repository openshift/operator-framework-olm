Look in static-cluster-roles for each subdirectory with each operator. You’ll need to find the repository on github where the openshift operator source code is and you’ll need to find the source code for the operand (the thing being deployed). Each of these directories contains kubernetes clusterroles that are currently being created. Record the source code repo and from there you can find the operand projects it installs for individual CRDs. We need to identify any namespaced CRDs that would allow a user that should be contained to a namespace to see or modify content in the cluster scoped types or in other namespaces.
This includes the ability to learn about the host environment on particular nodes.

For each cluster-role in static-cluster-roles, you need to decide if it is

    Safe or Escalating - there is no other choice, it must be one of these. If you're not sure, keep looking.
    A ClusterRole with verbs * is always escalating.
    If escalating, explain the escalation path including oc commands that can be used to exploit the escalation.
    If escalating, produce a recommended ClusterRole yaml that a cluster-admin could choose to create and then bind users he wants to have this escalating path to use. Include the oc commands that would achieve this.
    If safe, indicate is going to be aggregated in the form of a ClusterRole yaml with an explanation of why each field the user can control of cannot be used to escalate in a per-resource list.

For Safe ClusterRoles

    set the annotation security.openshift.io/namespace-escalation: "Safe"
    label them to be aggregated to admin, edit, view as appropriate.

For Escalating ClusterRoles

    set the annotation security.openshift.io/namespace-escalation: "Escalating"
    ensure they are NOT labelled for aggregation

Produce a markdown summary of all the changes and be sure to include the various paths and information indicated above in separate sections Escalating and Safe with subsections for each CRD.

When making the safe and escalating decision, be sure to check the code for the operator project and operand project to see what its opinion about permissions aggregation are, summarize them, and consider them authoritative (operand first, operator second, derived from source third). Point out when they have conflicts and use the most restrictive.

In the markdown

    Include a link to the operator repo
    Include a link to the operand repo
    Lead the the markdown with a table summarizing namespaced cluster roles for edit and view. Put Escalating or Safe in the cells and link them to the sections showing the details.

In the PR description lead with the operator repo link, operand repo link, the table from the markdown, and any conflicts between opinions of the operator, operand, and source code.