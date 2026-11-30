package controller

import (
	"fmt"
	"net/mail"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
)

type namespaceIdentity struct {
	Tenant       string
	Organization string
	Account      string
}

func newNamespaceIdentity(namespace, tenant string) (namespaceIdentity, error) {
	organization := strings.ToLower(namespace)
	if problems := validation.IsDNS1123Label(organization); len(problems) > 0 {
		return namespaceIdentity{}, fmt.Errorf("Namespace %q cannot be used as a Forgejo organization: %s", namespace, strings.Join(problems, "; "))
	}
	if len(organization) > 40 {
		return namespaceIdentity{}, fmt.Errorf("Derived Forgejo organization %q exceeds the supported 40-character name limit", organization)
	}
	account := organization + "-bot"
	if len(account) > 40 {
		return namespaceIdentity{}, fmt.Errorf("Derived Forgejo account %q exceeds the supported 40-character username limit; namespace names are not truncated", account)
	}
	if _, err := mail.ParseAddress(account + forgejoEmailSuffix); err != nil {
		return namespaceIdentity{}, fmt.Errorf("Derived Forgejo account %q is invalid: %w", account, err)
	}
	return namespaceIdentity{
		Tenant:       tenant,
		Organization: organization,
		Account:      account,
	}, nil
}
