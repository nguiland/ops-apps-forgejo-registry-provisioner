package controller

import (
	"encoding/json"
	"testing"

	registryv1alpha1 "github.com/nguiland/platform-apps-forgejo-registry-provisioner/api/v1alpha1"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/config"
)

func TestDockerSecret_MultipleEndpointsArePresent_GenerateAuthOnlyEntries(t *testing.T) {
	resource := &registryv1alpha1.ForgejoRegistryCredentials{}
	resource.Namespace = "platform"
	secret, err := dockerSecret(resource, namespaceIdentity{Account: "platform-bot"}, "pat", []config.Endpoint{
		{
			ID:  "external",
			URL: "https://forgejo.example.com",
		},
		{
			ID:  "internal",
			URL: "http://forgejo-http.local:3000",
		},
	})
	if err != nil {
		t.Fatalf("dockerSecret() error = %v", err)
	}
	var decoded map[string]map[string]map[string]string
	if err := json.Unmarshal(secret.Data[".dockerconfigjson"], &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded["auths"]) != 2 {
		t.Fatalf("auth entry count = %d, want 2", len(decoded["auths"]))
	}
	for _, auth := range decoded["auths"] {
		if auth["auth"] == "" || auth["username"] != "" || auth["password"] != "" {
			t.Fatalf("expected auth-only entry, got %#v", auth)
		}
	}
}
