package controller

const (
	ManagedOutputLabel           = "registry.nguiland.org/managed-output" // Exported because it is used in the main package
	bootstrapNamespaceAnnotation = "registry.nguiland.org/bootstrap-namespace"
	sharedOrganizationAnnotation = "registry.nguiland.org/shared-organization"
	registryResourceName         = "registry"
	canonicalSecretName          = "forgejo-package-registry"
	packageRegistryTokenName     = "package-registry"
	mavenServerID                = "forgejo"
	sharedMavenServerIDPrefix    = "forgejo-shared"
	dockerSecretName             = "forgejo-docker-config"
	mavenSecretName              = "forgejo-maven-settings"
	npmSecretName                = "forgejo-npm-config"
	forgejoEmailSuffix           = "@registry.invalid"
	dockerOutputAnnotation       = "registry.nguiland.org/output.docker"
	mavenOutputAnnotation        = "registry.nguiland.org/output.maven"
	npmOutputAnnotation          = "registry.nguiland.org/output.npm"
	usernameKey                  = "username"
	passwordKey                  = "password"
	readyCondition               = "Ready"
	reasonSucceeded              = "ReconciliationSucceeded"
	reasonFailed                 = "ForgejoProvisioningFailed"
	reasonSecretFailed           = "SecretReconciliationFailed"
	reasonTenantMissing          = "TenantNotFound"
)
