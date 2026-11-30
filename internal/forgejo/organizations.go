package forgejo

import (
	"context"
	"fmt"
	"strings"
)

type Organization struct {
	Username    string `json:"username"`
	Visibility  string `json:"visibility"`
	Description string `json:"description"`
}

func (c *Client) EnsurePrivateOrganization(ctx context.Context, name, namespace string) error {
	marker := fmt.Sprintf(namespaceManagedMarkerFormat, namespace)
	organization, err := c.ensurePrivateOrganization(ctx, name, marker)
	if err != nil {
		return err
	}
	if organization.Visibility != privateVisibility {
		return fmt.Errorf("Forgejo organization %q exists with visibility %q, expected private", name, organization.Visibility)
	}
	if organization.Description != marker {
		return fmt.Errorf("Forgejo organization %q already exists but is not marked as managed for namespace %q; refusing to adopt it", name, namespace)
	}
	return nil
}

func (c *Client) EnsurePrivateSharedOrganization(ctx context.Context, name string) error {
	marker := sharedPackageRegistryMarker
	organization, err := c.ensurePrivateOrganization(ctx, name, marker)
	if err != nil {
		return err
	}
	if organization.Visibility != privateVisibility {
		return fmt.Errorf("Configured shared organization %q must be private, got visibility %q", name, organization.Visibility)
	}
	return nil
}

func (c *Client) ensurePrivateOrganization(ctx context.Context, name, description string) (Organization, error) {
	var organization Organization
	err := c.get(ctx, fmt.Sprintf(organizationPathFormat, escape(name)), &organization)
	if err == nil {
		return organization, nil
	}
	if !isStatus(err, 404) {
		return Organization{}, fmt.Errorf("Could not inspect Forgejo organization %q: %w", name, err)
	}

	err = c.post(ctx, organizationsPath, map[string]any{
		fieldUsername:    name,
		fieldVisibility:  privateVisibility,
		fieldDescription: description,
	}, nil)
	if err != nil && !isStatus(err, 409) {
		return Organization{}, fmt.Errorf("Could not create private Forgejo organization %q: %w", name, err)
	}
	if isStatus(err, 409) {
		return Organization{}, fmt.Errorf("Forgejo organization %q was concurrently created; retry reconciliation to verify its configuration", name)
	}

	return Organization{
		Visibility:  privateVisibility,
		Description: description,
	}, nil
}

func (c *Client) VerifyNotOrganizationOwner(ctx context.Context, org, username string) error {
	ownerTeam, found, err := findOne(ctx, c, fmt.Sprintf(organizationTeamsPathFormat, escape(org)), "", func(team Team) bool {
		return strings.EqualFold(team.Name, "Owners")
	})
	if err != nil {
		return fmt.Errorf("Could not inspect teams in organization %q: %w", org, err)
	}
	if !found {
		return nil
	}
	_, isOwner, err := findOne(ctx, c, fmt.Sprintf(teamMembersPathFormat, ownerTeam.ID), "", func(member User) bool {
		return strings.EqualFold(member.Login, username)
	})
	if err != nil {
		return fmt.Errorf("Could not inspect Owners team in organization %q: %w", org, err)
	}
	if isOwner {
		return fmt.Errorf("Forgejo account %q is an owner of organization %q; namespace bots must be ordinary members", username, org)
	}
	return nil
}
