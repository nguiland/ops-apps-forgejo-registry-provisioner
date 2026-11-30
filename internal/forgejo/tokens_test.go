package forgejo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreatePersonalAccessToken_ExistingPackageTokenIsReplaced_ReturnNewToken(t *testing.T) {
	var revokedOldBotToken bool
	server := httptest.NewServer(newPersonalAccessTokenHandler(t, &revokedOldBotToken))
	defer server.Close()

	client := New(server.URL, "admin", "admin-password")
	got, err := client.CreatePersonalAccessToken(context.Background(), "ns-bot", "package-registry")
	if err != nil {
		t.Fatalf("CreatePersonalAccessToken() error = %v", err)
	}
	if got != "namespace-package-token" {
		t.Fatalf("token = %q, want namespace-package-token", got)
	}
	if !revokedOldBotToken {
		t.Fatal("previous namespace token was not revoked")
	}
}

func newPersonalAccessTokenHandler(t *testing.T, revokedOldBotToken *bool) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/users/ns-bot/tokens", func(w http.ResponseWriter, r *http.Request) {
		assertBasicAuth(t, r, "admin", "admin-password")
		assertSudo(t, r, "ns-bot")
		writeJSON(t, w, []AccessToken{{
			ID:   20,
			Name: "package-registry",
		}})
	})
	mux.HandleFunc("DELETE /api/v1/users/ns-bot/tokens/20", func(w http.ResponseWriter, r *http.Request) {
		assertBasicAuth(t, r, "admin", "admin-password")
		assertSudo(t, r, "ns-bot")
		*revokedOldBotToken = true
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/v1/users/ns-bot/tokens", func(w http.ResponseWriter, r *http.Request) {
		assertBasicAuth(t, r, "admin", "admin-password")
		assertSudo(t, r, "ns-bot")
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode package token request: %v", err)
		}
		if body["name"] != "package-registry" {
			t.Errorf("package token name = %v", body["name"])
		}
		if scopes, ok := body["scopes"].([]any); !ok || len(scopes) != 1 || scopes[0] != "write:package" {
			t.Errorf("package token scopes = %v, want [write:package]", body["scopes"])
		}
		writeJSON(t, w, AccessToken{
			ID:    21,
			Name:  "package-registry",
			Token: "namespace-package-token",
		})
	})
	return mux
}

func assertBasicAuth(t *testing.T, r *http.Request, username, password string) {
	t.Helper()
	gotUsername, gotPassword, ok := r.BasicAuth()
	if !ok || gotUsername != username || gotPassword != password {
		t.Errorf("unexpected BasicAuth credentials: username=%q authenticated=%t", gotUsername, ok)
	}
}

func assertSudo(t *testing.T, r *http.Request, username string) {
	t.Helper()
	if got := r.Header.Get("Sudo"); got != username {
		t.Errorf("Sudo = %q, want %q", got, username)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("encode JSON response: %v", err)
	}
}
