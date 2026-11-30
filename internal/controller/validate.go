package controller

import (
	"fmt"
	"regexp"
	"strings"

	registryv1alpha1 "github.com/nguiland/platform-apps-forgejo-registry-provisioner/api/v1alpha1"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/config"
	"k8s.io/apimachinery/pkg/util/validation"
)

var mavenServerIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)

func validateResourceSpec(resource *registryv1alpha1.ForgejoRegistryCredentials, endpoints []config.Endpoint) error {
	if err := validateResourceSecretNames(resource); err != nil {
		return err
	}
	return validateMavenServerIDs(resource, endpoints)
}

func validateResourceSecretNames(resource *registryv1alpha1.ForgejoRegistryCredentials) error {
	canonical := resource.Spec.CredentialsSecret.Name
	if canonical == "" {
		canonical = canonicalSecretName
	}
	if err := validateSecretName(canonical); err != nil {
		return fmt.Errorf("credentialsSecret.name: %w", err)
	}

	names := map[string]string{canonical: "credentialsSecret.name"}
	outputs := []struct {
		field    string
		name     string
		fallback string
	}{
		{
			field:    "outputs.docker.secretName",
			name:     resource.Spec.Outputs.Docker.SecretName,
			fallback: dockerSecretName,
		},
		{
			field:    "outputs.maven.secretName",
			name:     resource.Spec.Outputs.Maven.SecretName,
			fallback: mavenSecretName,
		},
		{
			field:    "outputs.npm.secretName",
			name:     resource.Spec.Outputs.NPM.SecretName,
			fallback: npmSecretName,
		},
	}
	for _, output := range outputs {
		name := output.name
		if name == "" {
			name = output.fallback
		}
		if err := validateSecretName(name); err != nil {
			return fmt.Errorf("%s: %w", output.field, err)
		}
		if previous, exists := names[name]; exists {
			return fmt.Errorf("Secret name %q is used by both %s and %s", name, previous, output.field)
		}
		names[name] = output.field
	}
	return nil
}

func validateMavenServerIDs(resource *registryv1alpha1.ForgejoRegistryCredentials, endpoints []config.Endpoint) error {
	serverID := resource.Spec.Outputs.Maven.ServerID
	if serverID == "" {
		serverID = mavenServerID
	}
	if !mavenServerIDPattern.MatchString(serverID) {
		return fmt.Errorf("outputs.maven.serverId %q must contain only letters, digits, dot, underscore, or hyphen and start with a letter or digit", serverID)
	}
	if serverID == sharedMavenServerIDPrefix {
		return fmt.Errorf("outputs.maven.serverId %q is reserved for shared package access", serverID)
	}
	mavenIDs := map[string]struct{}{}
	for _, endpoint := range endpoints {
		tenantID := serverID + "-" + endpoint.ID
		sharedID := sharedMavenServerIDPrefix + "-" + endpoint.ID
		for _, id := range []string{tenantID, sharedID} {
			if _, exists := mavenIDs[id]; exists {
				return fmt.Errorf("Maven repository/server ID %q is generated more than once; choose a different Maven serverId or endpoint ID", id)
			}
			mavenIDs[id] = struct{}{}
		}
	}
	return nil
}

func validateSecretName(name string) error {
	if problems := validation.IsDNS1123Subdomain(name); len(problems) > 0 {
		return fmt.Errorf("%q is not a valid Kubernetes Secret name: %s", name, strings.Join(problems, "; "))
	}
	return nil
}
