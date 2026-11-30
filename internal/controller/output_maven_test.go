package controller

import (
	"strings"
	"testing"

	registryv1alpha1 "github.com/nguiland/platform-apps-forgejo-registry-provisioner/api/v1alpha1"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/config"
)

func TestMavenSecret_MultipleEndpointsArePresent_GenerateTenantAndSharedRepositories(t *testing.T) {
	resource := &registryv1alpha1.ForgejoRegistryCredentials{}
	resource.Namespace = "platform"
	secret, err := mavenSecret(resource, namespaceIdentity{
		Organization: "platform",
		Account:      "platform-bot",
	}, "pat", config.Config{
		Registry: config.Registry{
			Endpoints: []config.Endpoint{
				{
					ID:  "external",
					URL: "https://forgejo.example.com",
				},
				{
					ID:  "internal",
					URL: "http://forgejo-http.local:3000",
				},
			},
			SharedOrganization: "nguiland",
		},
	})
	if err != nil {
		t.Fatalf("mavenSecret() error = %v", err)
	}
	settings := string(secret.Data["settings.xml"])
	for _, expected := range []string{
		"forgejo-external",
		"forgejo-internal",
		sharedMavenServerIDPrefix + "-external",
		sharedMavenServerIDPrefix + "-internal",
		"https://forgejo.example.com/api/packages/platform/maven",
		"http://forgejo-http.local:3000/api/packages/nguiland/maven",
		"<activeProfile>forgejo-registry</activeProfile>",
	} {
		if !strings.Contains(settings, expected) {
			t.Errorf("Maven settings do not contain %q", expected)
		}
	}
}
