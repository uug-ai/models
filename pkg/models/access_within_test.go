package models

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// withinFixture: site A holds cam-a and cam-shared, site B cam-b and
// cam-shared; cam-loose is in no site.
func withinFixture() (organisationId, userId, project primitive.ObjectID, siteA, siteB primitive.ObjectID, source *fakeDeviceSource) {
	organisationId, userId = primitive.NewObjectID(), primitive.NewObjectID()
	project = DefaultProjectId(organisationId)
	siteA, siteB = primitive.NewObjectID(), primitive.NewObjectID()
	source = &fakeDeviceSource{sites: map[string]Site{
		siteA.Hex(): {Devices: []string{"cam-a", "cam-shared"}},
		siteB.Hex(): {Devices: []string{"cam-b", "cam-shared"}},
	}}
	return
}

func siteRef(key string, sites ...primitive.ObjectID) DeviceRef {
	return DeviceRef{Key: key, SiteIds: sites}
}

func TestAccessWithinNarrowsAMemberOnAllResources(t *testing.T) {
	organisationId, userId, project, siteA, siteB, source := withinFixture()
	viewer := &Role{Name: "Viewer", AssignableAt: LevelProject, Permissions: []Permission{PermissionDevicesRead, PermissionCasesRead}}
	access := accessWith(t, organisationId, userId, map[*Role]RoleAssignmentScope{
		viewer: {Level: LevelProject, ProjectId: project, Resources: SelectionAll},
	}).Within(RoleAssignmentScope{Level: LevelProject, ProjectId: project, Resources: SelectionSelected, SiteIds: []primitive.ObjectID{siteA}})

	checks := []struct {
		name      string
		got, want bool
	}{
		{"device in the token's site", access.Device(PermissionDevicesRead, project, siteRef("cam-a", siteA)), true},
		{"device outside the token's site", access.Device(PermissionDevicesRead, project, siteRef("cam-b", siteB)), false},
		{"device permission the creator lacks", access.Device(PermissionDevicesUpdate, project, siteRef("cam-a", siteA)), false},
		{"another project", access.Device(PermissionDevicesRead, primitive.NewObjectID(), siteRef("cam-a", siteA)), false},
		{"project permission about no device", access.Project(PermissionCasesRead, project), true},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %v, want %v", check.name, check.got, check.want)
		}
	}

	coverage, err := access.Devices(PermissionDevicesRead, project).Expand(context.Background(), source)
	if err != nil {
		t.Fatal(err)
	}
	if coverage.All || !slices.Equal(coverage.Keys, []string{"cam-a", "cam-shared"}) {
		t.Errorf("coverage %+v, want site A's devices", coverage)
	}
	if selection := access.Devices(PermissionDevicesRead, primitive.NewObjectID()); selection.All || selection.Within != nil || len(selection.SiteIds) > 0 {
		t.Errorf("another project's selection %+v, want none", selection)
	}

	compiled, err := access.CompileDeviceAccess(context.Background(), source, project)
	if err != nil {
		t.Fatal(err)
	}
	if !compiled.Allows(PermissionDevicesRead, "cam-shared", nil) || compiled.Allows(PermissionDevicesRead, "cam-b", nil) {
		t.Error("compiled access must cover site A only")
	}
	if got := compiled.Covered(PermissionDevicesRead); got.All || !slices.Equal(got.Keys, []string{"cam-a", "cam-shared"}) {
		t.Errorf("covered %+v", got)
	}
}

func TestAccessWithinIntersectsSelections(t *testing.T) {
	organisationId, userId, project, siteA, siteB, source := withinFixture()
	viewer := &Role{Name: "Viewer", AssignableAt: LevelProject, Permissions: []Permission{PermissionDevicesRead}}
	access := accessWith(t, organisationId, userId, map[*Role]RoleAssignmentScope{
		viewer: {Level: LevelProject, ProjectId: project, Resources: SelectionSelected, SiteIds: []primitive.ObjectID{siteA}},
	}).Within(RoleAssignmentScope{Level: LevelProject, ProjectId: project, Resources: SelectionSelected,
		SiteIds: []primitive.ObjectID{siteB}, DeviceKeys: []string{"cam-loose"}})

	if !access.Device(PermissionDevicesRead, project, siteRef("cam-shared", siteA, siteB)) {
		t.Error("a device in both selections is covered")
	}
	for _, device := range []DeviceRef{siteRef("cam-a", siteA), siteRef("cam-b", siteB), {Key: "cam-loose"}} {
		if access.Device(PermissionDevicesRead, project, device) {
			t.Errorf("%s is in only one of the selections", device.Key)
		}
	}

	selection := access.Devices(PermissionDevicesRead, project)
	if selection.Within == nil {
		t.Fatal("a partial selection keeps the token's as Within")
	}
	coverage, err := selection.Expand(context.Background(), source)
	if err != nil {
		t.Fatal(err)
	}
	if coverage.All || !slices.Equal(coverage.Keys, []string{"cam-shared"}) {
		t.Errorf("coverage %+v, want only cam-shared", coverage)
	}

	compiled, err := access.CompileDeviceAccess(context.Background(), source, project)
	if err != nil {
		t.Fatal(err)
	}
	if got := compiled.Covered(PermissionDevicesRead); !slices.Equal(got.Keys, []string{"cam-shared"}) {
		t.Errorf("covered %+v, want only cam-shared", got)
	}
}

func TestAccessWithinNarrowsAnOwner(t *testing.T) {
	organisationId, userId, project, siteA, siteB, source := withinFixture()
	mapped, err := MapLegacyAccess(LegacyUserAccess{OrganisationId: organisationId, UserId: userId, Role: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	owner := NewAccess(mapped.Membership, nil, mapped.Roles, mapped.Assignments, time.Now())
	scope := RoleAssignmentScope{Level: LevelProject, ProjectId: project, Resources: SelectionSelected, DeviceKeys: []string{"cam-a"}}
	access := owner.Within(scope)

	if access.IsOwner() || !access.Narrowed() || owner.Narrowed() {
		t.Error("a narrowed owner is not reported as an owner, and is reported as narrowed")
	}
	if !access.Device(PermissionPTZPresets, project, siteRef("cam-a", siteA)) || access.Device(PermissionDevicesRead, project, siteRef("cam-b", siteB)) {
		t.Error("an owner's token holds every device permission on its devices and none elsewhere")
	}
	if !access.Organisation(PermissionMembersRead, primitive.NilObjectID) {
		t.Error("organisation permissions are unchanged; the token's own permission list narrows them")
	}
	if selection := access.Devices(PermissionDevicesRead, project); selection.All || !slices.Equal(selection.DeviceKeys, []string{"cam-a"}) {
		t.Errorf("selection %+v, want the token's device", selection)
	}
	compiled, err := access.CompileDeviceAccess(context.Background(), source, project)
	if err != nil {
		t.Fatal(err)
	}
	if got := compiled.Permissions("cam-a", nil); !slices.Equal(got, deviceScoped(AllPermissions())) {
		t.Errorf("cam-a got %v", got)
	}
	if got := compiled.Permissions("cam-b", nil); len(got) > 0 {
		t.Errorf("cam-b got %v", got)
	}

	role := Role{Id: primitive.NewObjectID(), OrganisationId: organisationId, Name: "Viewer", Kind: RoleKindCustom, AssignableAt: LevelProject,
		Grants: SelectionSelected, Permissions: []Permission{PermissionDevicesRead}, IsActive: true}
	decision, err := access.CanGrant(context.Background(), source, role, RoleAssignmentScope{Level: LevelProject, ProjectId: project, Resources: SelectionAll})
	if err != nil || decision.Allowed || decision.Reason != GrantDenialNoAccessPermission {
		t.Errorf("CanGrant = %+v, %v; a token administers no access", decision, err)
	}
	if decision := access.CanRemoveMember(userId, primitive.NewObjectID(), nil); decision.Allowed {
		t.Error("CanRemoveMember must deny a token")
	}

	if !owner.Within(RoleAssignmentScope{Level: LevelProject, ProjectId: project, Resources: SelectionAll}).IsOwner() {
		t.Error("a scope over all resources narrows nothing")
	}
}

func TestAccessWithinInvalidScopeReachesNoDevice(t *testing.T) {
	organisationId, userId, project, siteA, _, source := withinFixture()
	viewer := &Role{Name: "Viewer", AssignableAt: LevelProject, Permissions: []Permission{PermissionDevicesRead}}
	access := accessWith(t, organisationId, userId, map[*Role]RoleAssignmentScope{
		viewer: {Level: LevelProject, ProjectId: project, Resources: SelectionAll},
	}).Within(RoleAssignmentScope{Level: LevelOrganisation, Projects: SelectionAll})

	if access.Device(PermissionDevicesRead, project, siteRef("cam-a", siteA)) {
		t.Error("an invalid scope must reach no device")
	}
	compiled, err := access.CompileDeviceAccess(context.Background(), source, project)
	if err != nil {
		t.Fatal(err)
	}
	if got := compiled.Covered(PermissionDevicesRead); got.All || len(got.Keys) > 0 {
		t.Errorf("covered %+v", got)
	}
}

func TestDeviceSelectionExpandFailsOnReadError(t *testing.T) {
	want := errors.New("down")
	selection := DeviceSelection{All: true, Within: &DeviceSelection{SiteIds: []primitive.ObjectID{primitive.NewObjectID()}}}
	if _, err := selection.Expand(context.Background(), &fakeDeviceSource{err: want}); !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
}

func TestAccessTokenResourcesValidate(t *testing.T) {
	site := primitive.NewObjectID()
	cases := []struct {
		name      string
		resources *AccessTokenResources
		valid     bool
		limited   bool
	}{
		{"none: the whole project", nil, true, false},
		{"all", &AccessTokenResources{Selection: SelectionAll}, true, false},
		{"selected site", &AccessTokenResources{Selection: SelectionSelected, SiteIds: []primitive.ObjectID{site}}, true, true},
		{"selected device", &AccessTokenResources{Selection: SelectionSelected, DeviceKeys: []string{"cam-a"}}, true, true},
		{"selected nothing", &AccessTokenResources{Selection: SelectionSelected}, false, true},
		{"all with ids", &AccessTokenResources{Selection: SelectionAll, SiteIds: []primitive.ObjectID{site}}, false, false},
		{"empty id", &AccessTokenResources{Selection: SelectionSelected, SiteIds: []primitive.ObjectID{primitive.NilObjectID}}, false, true},
		{"repeated device", &AccessTokenResources{Selection: SelectionSelected, DeviceKeys: []string{"cam-a", "cam-a"}}, false, true},
		{"unknown selection", &AccessTokenResources{Selection: "some"}, false, false},
	}
	for _, c := range cases {
		err := c.resources.Validate()
		if (err == nil) != c.valid {
			t.Errorf("%s: err = %v, valid %v", c.name, err, c.valid)
		}
		if err != nil && !errors.Is(err, ErrAccessTokenResourcesInvalid) {
			t.Errorf("%s: err = %v, want ErrAccessTokenResourcesInvalid", c.name, err)
		}
		if c.resources.Limited() != c.limited {
			t.Errorf("%s: limited = %v", c.name, c.resources.Limited())
		}
	}
	project := primitive.NewObjectID()
	if scope := (*AccessTokenResources)(nil).Scope(project); scope.Resources != SelectionAll || scope.ProjectId != project || scope.Validate() != nil {
		t.Errorf("nil scope %+v", scope)
	}
}
