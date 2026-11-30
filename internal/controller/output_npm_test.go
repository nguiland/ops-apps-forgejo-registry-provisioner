package controller

import (
	"strings"
	"testing"

	registryv1alpha1 "github.com/nguiland/platform-apps-forgejo-registry-provisioner/api/v1alpha1"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/config"
)

func TestNPMSecret_MultipleEndpointsArePresent_GenerateTenantAndSharedAuth(t *testing.T) {
	resource := &registryv1alpha1.ForgejoRegistryCredentials{}
	resource.Namespace = "platform"
	secret, err := npmSecret(resource, namespaceIdentity{Organization: "platform"}, "pat", []config.Endpoint{
		{
			ID:  "external",
			URL: "https://forgejo.example.com",
		},
		{
			ID:  "internal",
			URL: "http://forgejo-http.local:3000",
		},
	}, "nguiland")
	if err != nil {
		t.Fatalf("npmSecret() error = %v", err)
	}
	if got := len(splitNonEmpty(string(secret.Data[".npmrc"]))); got != 4 {
		t.Fatalf("npm auth entry count = %d, want 4", got)
	}
}

func splitNonEmpty(value string) []string {
	var result []string
	for _, line := range strings.Split(value, "\n") {
		if line != "" {
			result = append(result, line)
		}
	}
	return result
}
