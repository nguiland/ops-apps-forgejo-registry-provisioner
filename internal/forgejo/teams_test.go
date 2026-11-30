package forgejo

import "testing"

func TestTeamHasPackagePermission_TeamHasOnlyPackageWritePermission_ReturnTrue(t *testing.T) {
	team := Team{
		Permission: "write",
		UnitsMap:   packageOnlyUnits("write"),
	}
	if !teamHasPackagePermission(team, "write") {
		t.Fatal("teamHasPackagePermission() = false, want true")
	}
}

func TestTeamHasPackagePermission_TeamHasCodeReadPermission_ReturnFalse(t *testing.T) {
	units := packageOnlyUnits("read")
	units["repo.code"] = "read"
	team := Team{
		Permission: "read",
		UnitsMap:   units,
	}
	if teamHasPackagePermission(team, "read") {
		t.Fatal("teamHasPackagePermission() = true, want false")
	}
}

func TestTeamHasPackagePermission_TeamHasAccessToAllRepositories_ReturnFalse(t *testing.T) {
	team := Team{
		Permission:              "read",
		UnitsMap:                packageOnlyUnits("read"),
		IncludesAllRepositories: true,
	}
	if teamHasPackagePermission(team, "read") {
		t.Fatal("teamHasPackagePermission() = true, want false")
	}
}
