package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	registryv1alpha1 "github.com/nguiland/platform-apps-forgejo-registry-provisioner/api/v1alpha1"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/config"
	"github.com/nguiland/platform-apps-forgejo-registry-provisioner/internal/forgejo"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestEnsureForgejoIdentity_PlatformNamespaceUsesSharedOrganization_SkipSharedReaderMembership(t *testing.T) {
	var organizationReads, publisherMemberships, readerMemberships int
	packageOnlyUnits := func(permission string) map[string]string {
		return map[string]string{
			"repo.code":       "none",
			"repo.issues":     "none",
			"repo.ext_issues": "none",
			"repo.wiki":       "none",
			"repo.ext_wiki":   "none",
			"repo.pulls":      "none",
			"repo.releases":   "none",
			"repo.projects":   "none",
			"repo.packages":   permission,
			"repo.actions":    "none",
		}
	}
	publisherMarker := "managed-by=forgejo-registry-provisioner;namespace=platform;purpose=package-publishers"
	readerMarker := "managed-by=forgejo-registry-provisioner;purpose=shared-package-readers"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/api/v1/orgs/platform":
			organizationReads++
			_ = json.NewEncoder(w).Encode(map[string]string{"visibility": "private"})
		case req.Method == http.MethodGet && req.URL.Path == "/api/v1/users/platform-bot":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"login":       "platform-bot",
				"description": "managed-by=forgejo-registry-provisioner;namespace=platform",
				"is_admin":    false,
				"active":      true,
				"restricted":  false,
			})
		case req.Method == http.MethodGet && req.URL.Path == "/api/v1/orgs/platform/teams":
			_ = json.NewEncoder(w).Encode([]forgejo.Team{
				{
					ID:                      1,
					Name:                    "package-publishers",
					Description:             publisherMarker,
					Permission:              "write",
					UnitsMap:                packageOnlyUnits("write"),
					IncludesAllRepositories: false,
				},
				{
					ID:                      2,
					Name:                    "package-readers",
					Description:             readerMarker,
					Permission:              "read",
					UnitsMap:                packageOnlyUnits("read"),
					IncludesAllRepositories: false,
				},
			})
		case req.Method == http.MethodPut && req.URL.Path == "/api/v1/teams/1/members/platform-bot":
			publisherMemberships++
			w.WriteHeader(http.StatusNoContent)
		case req.Method == http.MethodPut && req.URL.Path == "/api/v1/teams/2/members/platform-bot":
			readerMemberships++
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected Forgejo request: %s %s", req.Method, req.URL.Path)
			http.NotFound(w, req)
		}
	}))
	defer server.Close()

	resource := &registryv1alpha1.ForgejoRegistryCredentials{
		ObjectMeta: metav1.ObjectMeta{
			Name:      registryResourceName,
			Namespace: "platform",
			UID:       types.UID("registry-uid"),
		},
		Spec: registryv1alpha1.ForgejoRegistryCredentialsSpec{
			CredentialsSecret: registryv1alpha1.SecretOutputSpec{Name: canonicalSecretName},
		},
	}
	controller := true
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      canonicalSecretName,
			Namespace: resource.Namespace,
			OwnerReferences: []metav1.OwnerReference{{
				APIVersion: registryv1alpha1.GroupVersion.String(),
				Kind:       "ForgejoRegistryCredentials",
				Name:       resource.Name,
				UID:        resource.UID,
				Controller: &controller,
			}},
		},
		Data: map[string][]byte{
			usernameKey: []byte("platform-bot"),
			passwordKey: []byte("existing-pat"),
		},
	}
	scheme := runtime.NewScheme()
	if err := corev1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := registryv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	kubeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(resource, secret).Build()
	reconciler := &RegistryReconciler{
		Client:    kubeClient,
		APIReader: kubeClient,
		Config: config.Config{
			Namespace: "forgejo-registry-provisioner",
			Registry: config.Registry{
				SharedOrganization: "platform",
				SharedReaderTeam:   "package-readers",
				PublisherTeam:      "package-publishers",
			},
		},
	}

	identity, err := newNamespaceIdentity("platform", "platform")
	if err != nil {
		t.Fatal(err)
	}
	pat, err := reconciler.ensureForgejoIdentity(context.Background(), forgejo.New(server.URL, "admin", "password"), resource, identity)
	if err != nil {
		t.Fatalf("ensureForgejoIdentity() error = %v", err)
	}
	if pat != "existing-pat" {
		t.Fatalf("ensureForgejoIdentity() PAT = %q, want existing-pat", pat)
	}
	if organizationReads != 1 {
		t.Errorf("shared organization was inspected %d times, want once without tenant-org reconciliation", organizationReads)
	}
	if publisherMemberships != 1 {
		t.Errorf("publisher team memberships = %d, want 1", publisherMemberships)
	}
	if readerMemberships != 0 {
		t.Errorf("shared reader team memberships = %d, want 0 for the platform bot", readerMemberships)
	}
}
