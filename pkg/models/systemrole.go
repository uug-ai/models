package models

import "slices"

// System roles are the platform's designed roles (spec 4.1). Unlike the
// legacy roles they are not bound by legacy parity: migrated users receive
// legacy roles, and system roles are what new access is granted with. Each
// project role nests in the next: Viewer ⊂ Editor ⊂ Project admin. The
// organisation roles grant no project permissions, so they never widen what a
// holder can see. Project admin and Billing admin hold owner-only permissions
// (PermissionDefinition.OwnerOnly), so only owners grant them; an
// Organisation manager grants Viewer, Editor and custom roles without
// owner-only permissions in every project.

// viewerPermissions: see everything in the assignment's scope, change nothing.
// Videowalls are shared items, not infrastructure: a Viewer sees the walls
// assigned to them (the relationship rule), not every wall of the project.
// Playing recordings includes playing them in HD (media.playHD); the plan
// decides whether HD is available at all.
// No PTZ (moving a camera affects everyone watching it) and no export or share
// (data leaving the system).
var viewerPermissions = []Permission{
	PermissionDevicesRead, PermissionLiveStream,
	PermissionMediaRead, PermissionMediaPlayHD, PermissionDaysRead, PermissionMarkersRead, PermissionWorkflowRunsRead,
	PermissionSitesRead, PermissionGroupsRead, PermissionFloorPlansRead, PermissionIORead, PermissionLabelsRead,
	PermissionNotificationsRead, PermissionAnalyticsRead, PermissionCasesRead,
	PermissionDashboardPage, PermissionLatestEventsPage, PermissionLivePage, PermissionVideowallsPage,
	PermissionMediaPage, PermissionDaysPage, PermissionAnalyticsPage, PermissionWatchlistPage,
	PermissionCasesPage, PermissionIOPage, PermissionDevicesPage, PermissionSitesPage, PermissionFloorPlansPage, PermissionGroupsPage,
}

// editorPermissions adds day-to-day operation to Viewer: camera control,
// working with recordings and cases, and creating and updating the project's
// structure. No deletes (a creator still deletes what they created, a
// relationship rule), no device configuration, recording mode or logs, no
// forwarding, case moderation or membership, channels, project settings or
// access. The Marker overview (markers.page) starts at Editor; exporting
// markers (markers.export) stays with Project admin. An Editor creates
// videowalls, changes the ones they created (the creator rule) and shares them
// by assigning members; changing others' walls stays with owners.
var editorPermissions = append(append([]Permission{}, viewerPermissions...),
	PermissionPTZPresets, PermissionIOTrigger, PermissionDevicesUpdate,
	PermissionMediaUpdate, PermissionMediaExport, PermissionMediaShare, PermissionMediaRedact,
	PermissionMarkersWrite, PermissionNotificationsUpdate,
	PermissionCasesCreate, PermissionCasesUpdate, PermissionCasesShare, PermissionCasesExport, PermissionCasesRunWorkflow,
	PermissionWorkflowsRead, PermissionWorkflowRunsCreate,
	PermissionSitesCreate, PermissionSitesUpdate, PermissionGroupsCreate, PermissionGroupsUpdate,
	PermissionFloorPlansCreate, PermissionFloorPlansUpdate, PermissionVideowallsCreate, PermissionVideowallsAssign,
	PermissionLabelsCreate, PermissionLabelsUpdate,
	PermissionAlertsRead, PermissionAlertsCreate, PermissionAlertsUpdate,
	PermissionDetectionsRead,
	PermissionAlertsPage, PermissionWorkflowsPage, PermissionSettingsPage, PermissionMarkersPage,
)

// organisationManagerPermissions administer members, roles, teams and the
// organisation's settings, and grant access in every project without seeing
// its resources. Billing, storage, audit and device system tags stay with
// owners.
var organisationManagerPermissions = []Permission{
	PermissionOrganisationRead, PermissionOrganisationUpdate,
	PermissionMembersRead, PermissionMembersInvite, PermissionMembersUpdate, PermissionMembersRemove,
	PermissionRolesRead, PermissionRolesCreate, PermissionRolesUpdate, PermissionRolesDelete,
	PermissionTeamsRead, PermissionTeamsCreate, PermissionTeamsUpdate, PermissionTeamsDelete,
	PermissionProjectsManageAccess,
	PermissionOrganisationPage, PermissionMembersPage, PermissionRolesPage,
}

// billingAdminPermissions manage the subscription and nothing else.
var billingAdminPermissions = []Permission{
	PermissionOrganisationRead, PermissionBillingRead, PermissionBillingManage,
	PermissionOrganisationPage, PermissionSubscriptionPage,
}

// ownerRolePermissions are project permissions no system role holds: only
// the Owner role, which holds every permission, or a custom role granting
// them. Reading other members' private cases is one: Project admin manages a
// project, not what its members keep to themselves. Seeing, changing and
// deleting every videowall is another: a wall shows its cameras to whoever
// opens it, so below Owner members have the walls they created or are
// assigned to. Those three are not owner-only in the catalog, because the
// legacy admin tier still holds them (TestLegacyRolesHoldNoOwnerOnlyPermission).
var ownerRolePermissions = []Permission{
	PermissionCasesOversee,
	PermissionVideowallsRead, PermissionVideowallsUpdate, PermissionVideowallsDelete,
}

// allProjectPermissions returns every project permission of the catalog but
// ownerRolePermissions: Project admin's set, so it never goes stale as the
// catalog grows.
func allProjectPermissions() []Permission {
	var permissions []Permission
	for _, definition := range permissionDefinitions {
		if definition.Level == LevelProject && !slices.Contains(ownerRolePermissions, definition.Permission) {
			permissions = append(permissions, definition.Permission)
		}
	}
	return permissions
}

func systemRoles() []Role {
	return []Role{
		systemRole(RoleKeyOrganisationManager, LevelOrganisation, "Organisation manager",
			"Members, roles, teams and organisation settings, and who has access in every project, without seeing the projects' cameras or recordings.", organisationManagerPermissions),
		systemRole(RoleKeyBillingAdmin, LevelOrganisation, "Billing admin",
			"The subscription and billing.", billingAdminPermissions),
		systemRole(RoleKeyProjectAdmin, LevelProject, "Project admin",
			"Everything in this one project, including device configuration, settings and who has access to this project.", allProjectPermissions()),
		systemRole(RoleKeyEditor, LevelProject, "Editor",
			"Works with cameras, recordings and cases, and creates and updates sites, groups and other project content. No deletes, device configuration or access.", editorPermissions),
		systemRole(RoleKeyViewer, LevelProject, "Viewer",
			"Watches live and recorded video and reads everything in scope; changes nothing.", viewerPermissions),
	}
}

func systemRole(key RoleKey, level Level, name, description string, permissions []Permission) Role {
	return Role{
		Name:         name,
		Description:  description,
		Kind:         RoleKindSystem,
		Key:          key,
		AssignableAt: level,
		Grants:       SelectionSelected,
		Permissions:  canonicalPermissions(permissions),
		IsActive:     true,
	}
}
