package models

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func systemRoleFor(t *testing.T, key RoleKey) Role {
	t.Helper()
	role, ok := BuiltInRole(key)
	if !ok || role.Kind != RoleKindSystem || role.Grants != SelectionSelected || len(role.Permissions) == 0 {
		t.Fatalf("%s = %+v, %v", key, role, ok)
	}
	return role
}

func TestSystemProjectRolesNest(t *testing.T) {
	chain := []RoleKey{RoleKeyViewer, RoleKeyEditor, RoleKeyProjectAdmin}
	for index := 1; index < len(chain); index++ {
		lower, higher := systemRoleFor(t, chain[index-1]), systemRoleFor(t, chain[index])
		held := ExpandPermissions(higher.Permissions)
		for _, permission := range ExpandPermissions(lower.Permissions) {
			if !slices.Contains(held, permission) {
				t.Errorf("%s holds %s but %s does not", lower.Key, permission, higher.Key)
			}
		}
	}
}

func TestProjectAdminHoldsEveryProjectPermission(t *testing.T) {
	admin := ExpandPermissions(systemRoleFor(t, RoleKeyProjectAdmin).Permissions)
	for _, definition := range PermissionDefinitions() {
		ownerRole := slices.Contains(ownerRolePermissions, definition.Permission)
		if definition.Level == LevelProject && !ownerRole && !slices.Contains(admin, definition.Permission) {
			t.Errorf("project admin lacks %s", definition.Permission)
		}
		if ownerRole && slices.Contains(admin, definition.Permission) {
			t.Errorf("project admin holds %s, which only the Owner role holds", definition.Permission)
		}
	}
	if !slices.Contains(admin, PermissionProjectManageAccess) {
		t.Error("project admin cannot grant access in the project")
	}
}

func TestViewerChangesNothing(t *testing.T) {
	for _, permission := range ExpandPermissions(systemRoleFor(t, RoleKeyViewer).Permissions) {
		action := string(permission)[strings.LastIndex(string(permission), ".")+1:]
		// Playing in HD is reading recordings at a higher quality.
		readOnly := action == "read" || action == "preview" || action == "stream" || action == "page" || permission == PermissionMediaPlayHD
		if !readOnly {
			t.Errorf("viewer holds %s", permission)
		}
	}
}

func TestEditorDeletesAndAdministersNothing(t *testing.T) {
	editor := ExpandPermissions(systemRoleFor(t, RoleKeyEditor).Permissions)
	for _, permission := range editor {
		if strings.HasSuffix(string(permission), ".delete") {
			t.Errorf("editor holds %s", permission)
		}
	}
	for _, permission := range []Permission{
		PermissionDevicesConfigure, PermissionDevicesManageRecording, PermissionDevicesReadLogs, PermissionDevicesManagePermissions,
		PermissionMediaForward, PermissionCasesManageMembership, PermissionCasesModerateComments,
		PermissionChannelsRead, PermissionProjectUpdate, PermissionProjectManageCredentials, PermissionProjectManageAccess,
		PermissionAlertsManagePrivacy, PermissionVideowallsUpdate,
	} {
		if slices.Contains(editor, permission) {
			t.Errorf("editor holds %s", permission)
		}
	}
	for _, permission := range []Permission{PermissionPTZZoom, PermissionPTZPanTilt, PermissionPTZControl, PermissionPTZPresets, PermissionMediaExport, PermissionIOTrigger, PermissionVideowallsCreate, PermissionVideowallsAssign} {
		if !slices.Contains(editor, permission) {
			t.Errorf("editor lacks %s", permission)
		}
	}
}

func TestSystemOrganisationRolesGrantNoProjectAccess(t *testing.T) {
	for _, key := range []RoleKey{RoleKeyOrganisationManager, RoleKeyBillingAdmin} {
		role := systemRoleFor(t, key)
		if role.AssignableAt != LevelOrganisation || !role.RequiresAllProjects() {
			t.Errorf("%s: assignable at %s, all projects %v", key, role.AssignableAt, role.RequiresAllProjects())
		}
		for _, permission := range role.Permissions {
			if definition, _ := LookupPermission(permission); definition.Level != LevelOrganisation {
				t.Errorf("%s holds project permission %s", key, permission)
			}
		}
		for _, ownerOnly := range []Permission{PermissionStorageUpdate, PermissionAuditRead, PermissionDevicesManageSystemTags} {
			if slices.Contains(role.Permissions, ownerOnly) {
				t.Errorf("%s holds owner-only %s", key, ownerOnly)
			}
		}
	}
	manager := systemRoleFor(t, RoleKeyOrganisationManager).Permissions
	for _, permission := range []Permission{PermissionMembersUpdate, PermissionRolesCreate, PermissionTeamsUpdate, PermissionProjectsManageAccess} {
		if !slices.Contains(manager, permission) {
			t.Errorf("organisation manager lacks %s", permission)
		}
	}
	if slices.Contains(manager, PermissionBillingManage) {
		t.Error("organisation manager manages billing")
	}
	if billing := systemRoleFor(t, RoleKeyBillingAdmin).Permissions; !slices.Contains(billing, PermissionBillingManage) || slices.Contains(billing, PermissionMembersUpdate) {
		t.Errorf("billing admin %v", billing)
	}
}

// Every system project role shows the pages its content lives on, and only
// those: a page without anything to show on it is a dead end.
func TestSystemRolesListTheirPages(t *testing.T) {
	pageNeeds := map[Permission]Permission{
		PermissionLivePage: PermissionLivePreview, PermissionMediaPage: PermissionMediaRead,
		PermissionCasesPage: PermissionCasesRead, PermissionDevicesPage: PermissionDevicesRead,
		PermissionSitesPage: PermissionSitesRead, PermissionAlertsPage: PermissionAlertsRead,
		PermissionWorkflowsPage: PermissionWorkflowsRead, PermissionChannelsPage: PermissionChannelsRead,
		PermissionSettingsPage: PermissionLabelsCreate,
	}
	for _, key := range []RoleKey{RoleKeyViewer, RoleKeyEditor, RoleKeyProjectAdmin} {
		held := ExpandPermissions(systemRoleFor(t, key).Permissions)
		for page, needs := range pageNeeds {
			if slices.Contains(held, page) != slices.Contains(held, needs) {
				t.Errorf("%s: page %s = %v but %s = %v", key, page, slices.Contains(held, page), needs, slices.Contains(held, needs))
			}
		}
	}
}

// The Marker overview opens for Editor and up, and for the legacy editor and
// admin tiers; exporting it is Project admin's and the legacy admin tier's.
// Every one of them keeps markers.read, which the recording pages use.
func TestMarkerOverviewAccess(t *testing.T) {
	for _, tc := range []struct {
		key          RoleKey
		page, export bool
	}{
		{RoleKeyViewer, false, false},
		{RoleKeyEditor, true, false},
		{RoleKeyProjectAdmin, true, true},
		{RoleKeyLegacyGuest, false, false},
		{RoleKeyLegacyEditor, true, false},
		{RoleKeyLegacyAdmin, true, true},
	} {
		role, ok := BuiltInRole(tc.key)
		if !ok {
			t.Fatalf("%s is not a built-in role", tc.key)
		}
		held := ExpandPermissions(role.Permissions)
		if !slices.Contains(held, PermissionMarkersRead) {
			t.Errorf("%s lost markers.read", tc.key)
		}
		if got := slices.Contains(held, PermissionMarkersPage); got != tc.page {
			t.Errorf("%s: markers.page = %v, want %v", tc.key, got, tc.page)
		}
		if got := slices.Contains(held, PermissionMarkersExport); got != tc.export {
			t.Errorf("%s: markers.export = %v, want %v", tc.key, got, tc.export)
		}
		if tc.page && !slices.Contains(held, PermissionAnalyticsPage) {
			t.Errorf("%s: markers.page without analytics.page, the page it sits under", tc.key)
		}
	}
	if _, err := ParsePermission(string(PermissionMarkersExport)); err != nil {
		t.Fatal(err)
	}
	if err := ValidateAccessTokenScopes([]Permission{PermissionMarkersExport}); !errors.Is(err, ErrAccessTokenScopeNotGrantable) {
		t.Errorf("markers.export became a token scope: %v", err)
	}
}

// Below Owner, members have the videowalls they created or are assigned to;
// no system role but Owner sees, changes or deletes every wall. The legacy
// admin tier keeps them.
func TestOnlyOwnersHoldEveryVideowall(t *testing.T) {
	every := []Permission{PermissionVideowallsRead, PermissionVideowallsUpdate, PermissionVideowallsDelete}
	for _, key := range []RoleKey{RoleKeyViewer, RoleKeyEditor, RoleKeyProjectAdmin} {
		held := ExpandPermissions(systemRoleFor(t, key).Permissions)
		for _, permission := range every {
			if slices.Contains(held, permission) {
				t.Errorf("%s holds %s", key, permission)
			}
		}
	}
	// The Owner role holds every permission without listing them.
	legacyAdmin, _ := BuiltInRole(RoleKeyLegacyAdmin)
	for _, permission := range every {
		if !slices.Contains(ExpandPermissions(legacyAdmin.Permissions), permission) {
			t.Errorf("legacy admin lost %s", permission)
		}
	}
}
