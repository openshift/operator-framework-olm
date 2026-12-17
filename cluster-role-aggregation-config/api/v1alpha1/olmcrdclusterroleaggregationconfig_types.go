package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// OLMCRDClusterRoleAggregationConfigKind is the kind name for OLMCRDClusterRoleAggregationConfig resources.
	OLMCRDClusterRoleAggregationConfigKind = "OLMCRDClusterRoleAggregationConfig"

	// OLMCRDClusterRoleAggregationConfigName is the name of the singleton
	// OLMCRDClusterRoleAggregationConfig resource.
	OLMCRDClusterRoleAggregationConfigName = "cluster"

	// AllOperators is the wildcard entry matching every operator in
	// spec.forceOn and spec.forceOff.
	AllOperators = "*"

	// MigratedConditionType reports whether OLM has performed the one-time
	// migration that populates status.unvettedMigratedOn.
	MigratedConditionType = "Migrated"
)

// OLMCRDClusterRoleAggregationConfigSpec is owned by the cluster-admin and is
// honored for every operator, including Red Hat operators.
//
// Matching rules: an entry naming the operator's package takes precedence
// over the "*" wildcard. When both lists match at the same level of
// specificity, forceOff wins.
//
// +kubebuilder:validation:XValidation:rule="!has(self.forceOn) || !has(self.forceOff) || self.forceOn.all(p, p == '*' || !(p in self.forceOff))",message="an operator may not be named in both forceOn and forceOff"
type OLMCRDClusterRoleAggregationConfigSpec struct {
	// forceOff lists operators whose generated provided-API ClusterRoles must
	// never carry the aggregate-to-{admin,edit,view} labels.
	// Entries are operator package names, or "*" to match all operators.
	// +optional
	// +listType=set
	// +kubebuilder:validation:MaxItems=1024
	// +kubebuilder:validation:items:MinLength=1
	// +kubebuilder:validation:items:MaxLength=253
	// +kubebuilder:validation:items:Pattern=`^(\*|[a-z0-9]([-a-z0-9.]*[a-z0-9])?)$`
	ForceOff []string `json:"forceOff,omitempty"`

	// forceOn lists operators whose generated provided-API ClusterRoles always
	// carry the aggregate-to-{admin,edit,view} labels (the insecure legacy
	// behavior). Entries are operator package names, or "*" to match all
	// operators.
	// +optional
	// +listType=set
	// +kubebuilder:validation:MaxItems=1024
	// +kubebuilder:validation:items:MinLength=1
	// +kubebuilder:validation:items:MaxLength=253
	// +kubebuilder:validation:items:Pattern=`^(\*|[a-z0-9]([-a-z0-9.]*[a-z0-9])?)$`
	ForceOn []string `json:"forceOn,omitempty"`
}

// OLMCRDClusterRoleAggregationConfigStatus is written only by OLM. Once
// migrated is true, migrated and unvettedMigratedOn are immutable.
//
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.migrated) || !oldSelf.migrated || (has(self.migrated) && self.migrated && (has(self.unvettedMigratedOn) ? self.unvettedMigratedOn : []) == (has(oldSelf.unvettedMigratedOn) ? oldSelf.unvettedMigratedOn : []))",message="migration is write-once"
type OLMCRDClusterRoleAggregationConfigStatus struct {
	// migrated is set to true by OLM in the same status update that populates
	// unvettedMigratedOn. While false, OLM keeps the legacy (aggregating)
	// behavior for all operators.
	// +optional
	Migrated bool `json:"migrated,omitempty"`

	// unvettedMigratedOn lists every operator that was installed at migration
	// time and is not a Red Hat operator. These operators keep the legacy
	// aggregating behavior unless a cluster-admin names them in spec.forceOff.
	// Never contains a Red Hat operator.
	// +optional
	// +listType=map
	// +listMapKey=package
	// +listMapKey=namespace
	// +kubebuilder:validation:MaxItems=4096
	UnvettedMigratedOn []MigratedOperator `json:"unvettedMigratedOn,omitempty"`

	// conditions describe the state of the migration and of ClusterRole
	// reconciliation (e.g. Migrated).
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// MigratedOperator identifies an operator installation captured during migration.
type MigratedOperator struct {
	// package is the operator package name.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	Package string `json:"package"`

	// namespace is the namespace the operator was installed in.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	Namespace string `json:"namespace"`

	// csv is the ClusterServiceVersion observed at migration time. Informational only.
	// +optional
	CSV string `json:"csv,omitempty"`

	// catalogSource is the "<namespace>/<name>" of the CatalogSource observed
	// at migration time. Informational only.
	// +optional
	CatalogSource string `json:"catalogSource,omitempty"`
}

// +genclient
// +genclient:nonNamespaced
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:resource:categories=olm,scope=Cluster,shortName=crdaggconfig
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Migrated",type=boolean,JSONPath=`.status.migrated`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`
// +kubebuilder:validation:XValidation:rule="self.metadata.name == 'cluster'",message="only a single OLMCRDClusterRoleAggregationConfig named 'cluster' is allowed"

// OLMCRDClusterRoleAggregationConfig controls, per operator, whether OLM adds
// the aggregate-to-{admin,edit,view} labels to the ClusterRoles it generates
// for namespace-scoped provided APIs.
type OLMCRDClusterRoleAggregationConfig struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +optional
	Spec OLMCRDClusterRoleAggregationConfigSpec `json:"spec,omitzero"`
	// +optional
	Status OLMCRDClusterRoleAggregationConfigStatus `json:"status,omitzero"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +kubebuilder:object:root=true

// OLMCRDClusterRoleAggregationConfigList is a list of OLMCRDClusterRoleAggregationConfig resources.
type OLMCRDClusterRoleAggregationConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []OLMCRDClusterRoleAggregationConfig `json:"items"`
}

func init() {
	SchemeBuilder.Register(&OLMCRDClusterRoleAggregationConfig{}, &OLMCRDClusterRoleAggregationConfigList{})
}
