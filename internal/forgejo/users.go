package forgejo

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

type User struct {
	Login       string `json:"login"`
	Description string `json:"description"`
	IsAdmin     bool   `json:"is_admin"`
	Active      bool   `json:"active"`
	Restricted  bool   `json:"restricted"`
}

func (c *Client) EnsureUser(ctx context.Context, username, email, namespace string) error {
	var user User
	err := c.get(ctx, fmt.Sprintf(userPathFormat, escape(username)), &user)
	marker := fmt.Sprintf(namespaceManagedMarkerFormat, namespace)
	if err == nil {
		if user.Description != marker {
			return fmt.Errorf("Forgejo account %q already exists but is not marked as managed for namespace %q; refusing to adopt it", username, namespace)
		}
		if user.IsAdmin || !user.Active || user.Restricted {
			return fmt.Errorf("Managed Forgejo account %q must be active, unrestricted, and non-administrator", username)
		}
		return nil
	}
	if !isStatus(err, 404) {
		return fmt.Errorf("Could not inspect Forgejo account %q: %w", username, err)
	}
	password, err := randomPassword()
	if err != nil {
		return err
	}
	err = c.post(ctx, adminUsersPath, map[string]any{
		fieldUsername:          username,
		"email":                email,
		"password":             password,
		"must_change_password": false,
		fieldVisibility:        privateVisibility,
	}, nil)
	if err != nil {
		if isStatus(err, 409) {
			return fmt.Errorf("Forgejo account %q was concurrently created; retry reconciliation to verify its ownership marker", username)
		}
		return fmt.Errorf("Could not create Forgejo account %q: %w", username, err)
	}
	if err := c.patch(ctx, fmt.Sprintf(adminUserPathFormat, escape(username)), map[string]any{fieldDescription: marker}); err != nil {
		return fmt.Errorf("Could not mark Forgejo account %q as managed: %w", username, err)
	}
	return nil
}

func randomPassword() (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", fmt.Errorf("Could not generate initial bot password: %w", err)
	}
	return hex.EncodeToString(data), nil
}
