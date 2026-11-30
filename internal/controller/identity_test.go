package controller

import "testing"

func TestNewNamespaceIdentity_NamespaceIsValid_DeriveForgejoNames(t *testing.T) {
	got, err := newNamespaceIdentity("maven-dev", "maven")
	if err != nil {
		t.Fatalf("newNamespaceIdentity() error = %v", err)
	}
	if got.Organization != "maven-dev" || got.Account != "maven-dev-bot" || got.Tenant != "maven" {
		t.Fatalf("unexpected identity: %#v", got)
	}
}

func TestNewNamespaceIdentity_AccountWouldExceedLimit_ReturnError(t *testing.T) {
	_, err := newNamespaceIdentity("a-very-long-namespace-name-that-is-over-limit", "tenant")
	if err == nil {
		t.Fatal("newNamespaceIdentity() error = nil, want username length error")
	}
}
