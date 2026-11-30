package forgejo

const (
	apiBasePath   = "/api/v1"
	jsonMediaType = "application/json"

	organizationsPath                     = "/orgs"
	organizationPathFormat                = "/orgs/%s"
	organizationTeamsPathFormat           = "/orgs/%s/teams"
	organizationTeamsCollectionPathFormat = "/orgs/%s/teams"
	teamPathFormat                        = "/teams/%d"
	teamMembersPathFormat                 = "/teams/%d/members"
	teamMemberPathFormat                  = "/teams/%d/members/%s"
	userPathFormat                        = "/users/%s"
	userTokensPathFormat                  = "/users/%s/tokens"
	userTokenPathFormat                   = "/users/%s/tokens/%d"
	adminUsersPath                        = "/admin/users"
	adminUserPathFormat                   = "/admin/users/%s"

	fieldUsername                        = "username"
	fieldName                            = "name"
	fieldDescription                     = "description"
	fieldVisibility                      = "visibility"
	fieldPermission                      = "permission"
	fieldIncludesAllRepositories         = "includes_all_repositories"
	fieldCanCreateOrganizationRepository = "can_create_org_repo"
	fieldUnitsMap                        = "units_map"

	privateVisibility = "private"
	readPermission    = "read"
	writePermission   = "write"
	noPermission      = "none"
	packageUnit       = "repo.packages"

	managedByMarker              = "managed-by=forgejo-registry-provisioner"
	namespaceManagedMarkerFormat = managedByMarker + ";namespace=%s"
	publisherTeamMarkerFormat    = managedByMarker + ";namespace=%s;purpose=package-publishers"
	sharedPackageRegistryMarker  = managedByMarker + ";purpose=shared-package-registry"
	sharedPackageReadersMarker   = managedByMarker + ";purpose=shared-package-readers"
)
