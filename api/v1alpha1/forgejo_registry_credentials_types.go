package v1alpha1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// ForgejoRegistryCredentials describes package-registry credential outputs for one namespace.
// The controller creates this resource as "registry" for namespaces carrying the configured tenant label.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=frc
// +kubebuilder:printcolumn:name="Tenant",type=string,JSONPath=`.status.tenantName`
// +kubebuilder:printcolumn:name="Organization",type=string,JSONPath=`.status.organizationName`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
type ForgejoRegistryCredentials struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ForgejoRegistryCredentialsSpec   `json:"spec,omitempty"`
	Status ForgejoRegistryCredentialsStatus `json:"status,omitempty"`
}

type ForgejoRegistryCredentialsSpec struct {
	// +kubebuilder:default={"name":"forgejo-package-registry"}
	CredentialsSecret SecretOutputSpec `json:"credentialsSecret,omitempty"`
	Outputs           RegistryOutputs  `json:"outputs,omitempty"`
}

type SecretOutputSpec struct {
	// +kubebuilder:default=forgejo-package-registry
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`
}

type RegistryOutputs struct {
	Docker DockerOutputSpec `json:"docker,omitempty"`
	Maven  MavenOutputSpec  `json:"maven,omitempty"`
	NPM    NPMOutputSpec    `json:"npm,omitempty"`
}

type DockerOutputSpec struct {
	// +kubebuilder:default=true
	Enabled *bool `json:"enabled,omitempty"`
	// +kubebuilder:default=forgejo-docker-config
	SecretName string `json:"secretName,omitempty"`
}

type MavenOutputSpec struct {
	// +kubebuilder:default=true
	Enabled *bool `json:"enabled,omitempty"`
	// +kubebuilder:default=forgejo-maven-settings
	SecretName string `json:"secretName,omitempty"`
	// +kubebuilder:default=forgejo
	// +kubebuilder:validation:MinLength=1
	ServerID string `json:"serverId,omitempty"`
}

type NPMOutputSpec struct {
	// +kubebuilder:default=true
	Enabled *bool `json:"enabled,omitempty"`
	// +kubebuilder:default=forgejo-npm-config
	SecretName string `json:"secretName,omitempty"`
}

type ForgejoRegistryCredentialsStatus struct {
	ObservedGeneration int64              `json:"observedGeneration,omitempty"`
	TenantName         string             `json:"tenantName,omitempty"`
	OrganizationName   string             `json:"organizationName,omitempty"`
	AccountName        string             `json:"accountName,omitempty"`
	PublisherTeamName  string             `json:"publisherTeamName,omitempty"`
	Conditions         []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
type ForgejoRegistryCredentialsList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ForgejoRegistryCredentials `json:"items"`
}

func (s *ForgejoRegistryCredentials) OutputEnabled(enabled *bool) bool {
	return enabled == nil || *enabled
}
