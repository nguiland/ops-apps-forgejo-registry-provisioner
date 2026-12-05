package controller

import (
	"slices"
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
	}, []string{"angular", "nestjs"})
	if err != nil {
		t.Fatalf("npmSecret() error = %v", err)
	}
	want := []string{
		"//forgejo.example.com/api/packages/platform/npm/:_authToken=pat",
		"//forgejo.example.com/api/packages/angular/npm/:_authToken=pat",
		"//forgejo.example.com/api/packages/nestjs/npm/:_authToken=pat",
		"//forgejo-http.local:3000/api/packages/platform/npm/:_authToken=pat",
		"//forgejo-http.local:3000/api/packages/angular/npm/:_authToken=pat",
		"//forgejo-http.local:3000/api/packages/nestjs/npm/:_authToken=pat",
	}
	got := splitNonEmpty(string(secret.Data[".npmrc"]))
	if !slices.Equal(got, want) {
		t.Errorf("npm auth entries = %#v, want %#v", got, want)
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
