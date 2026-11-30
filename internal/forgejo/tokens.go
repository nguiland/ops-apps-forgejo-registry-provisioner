package forgejo

import (
	"context"
	"fmt"
)

type AccessToken struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Token string `json:"sha1"`
}

// CreatePersonalAccessToken uses the administrator's Basic Auth credentials with
// Forgejo's Sudo header to manage a package token as the target account.
func (c *Client) CreatePersonalAccessToken(ctx context.Context, username, tokenName string) (string, error) {
	if err := c.removeExistingPersonalAccessTokens(ctx, username, tokenName); err != nil {
		return "", err
	}
	return c.createPersonalAccessToken(ctx, username, tokenName)
}

func (c *Client) removeExistingPersonalAccessTokens(ctx context.Context, username, tokenName string) error {
	path := fmt.Sprintf(userTokensPathFormat, escape(username))
	existing, err := listAll[AccessToken](ctx, c, path, username)
	if err != nil {
		return fmt.Errorf("Could not list access tokens for Forgejo account %q: %w", username, err)
	}
	for _, token := range existing {
		if token.Name == tokenName {
			if err := c.deleteAsUser(ctx, fmt.Sprintf(userTokenPathFormat, escape(username), token.ID), username); err != nil {
				return fmt.Errorf("Could not replace existing registry token for account %q: %w", username, err)
			}
		}
	}
	return nil
}

func (c *Client) createPersonalAccessToken(ctx context.Context, username, tokenName string) (string, error) {
	path := fmt.Sprintf(userTokensPathFormat, escape(username))
	var token AccessToken
	if err := c.postAsUser(ctx, path, username, map[string]any{
		fieldName: tokenName,
		"scopes":  []string{"write:package"},
	}, &token); err != nil {
		return "", fmt.Errorf("Could not create package token for Forgejo account %q: %w", username, err)
	}
	if token.Token == "" {
		return "", fmt.Errorf("Forgejo created token %q but did not return its plaintext value", tokenName)
	}
	return token.Token, nil
}
