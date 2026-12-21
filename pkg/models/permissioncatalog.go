package models

import (
	"errors"
	"fmt"
	"slices"
)

// Permission is a stable domain.action identifier granted through a role.
type Permission string

const PermissionApplication Permission = "application"

// Level says where a permission or role takes effect: the organisation
// itself, or inside projects.
type Level string

const (
	// LevelOrganisation permissions govern the tenant itself (members,
	// roles, billing, settings). They are only effective through an
	// organisation-level role assignment.
	LevelOrganisation Level = "organisation"
	// LevelProject permissions govern operational resources. They are
	// effective within the projects and resources a role assignment covers.
	LevelProject Level = "project"
)

// PermissionDefinition describes one permission in the canonical catalog.
type PermissionDefinition struct {
	Permission Permission `json:"permission"`
	Level      Level      `json:"level"`
	// Implies lists the permissions that holding this one also grants, e.g. a
	// graded capability implies its lower grades. Implied permissions always
	// share the same level.
	Implies []Permission `json:"implies,omitempty"`
	// TenantWide marks an organisation permission that affects the whole
	// organisation (billing, the role catalog, removing members). A role holding
	// one can only be assigned to cover all projects; see RoleAssignmentScope.
	TenantWide bool `json:"tenantWide,omitempty"`
	// OwnerOnly marks a permission only owners grant: a role holding one is
	// created, changed, deleted and assigned by owners only, and so are the
	// members of a team it is assigned to. These are the permissions the
	// legacy admin tier never had (billing, storage, device system tags,
	// deleting devices, their permission ceilings, recording mode and logs,
	// workflow authoring, channels), so delegated administrators hand
	// out at most what an admin holds. See Access.CanGrant.
	OwnerOnly bool `json:"ownerOnly,omitempty"`
	// PlanGated marks a permission that is only effective when the
	// organisation's plan allows it; ungated permissions are allowed on every
	// plan. It is set from planGatedDomains and planGatedPermissions, never
	// per group, so a new permission in a gated domain is gated too. A plan
	// caps, it never grants: see Entitlement.
	PlanGated bool `json:"planGated,omitempty"`
}

var (
	ErrPermissionUnknown   = errors.New("unknown permission")
	ErrPermissionDuplicate = errors.New("duplicate permission")
	ErrPermissionInvalid   = errors.New("invalid permission definition")
)

// permissionGroup registers one domain's permissions in the catalog. Every
// permission of a domain shares the group's level.
type permissionGroup struct {
	level       Level
	permissions []Permission
	implies     map[Permission][]Permission
	tenantWide  []Permission
	ownerOnly   []Permission
}

var permissionGroups = []permissionGroup{
	// Project-level resources.
	{level: LevelProject, permissions: markerPermissions},
	{level: LevelProject, permissions: mediaPermissions},
	{level: LevelProject, permissions: casePermissions, ownerOnly: []Permission{PermissionCasesOversee}},
	{level: LevelProject, permissions: workflowPermissions, ownerOnly: []Permission{PermissionWorkflowsCreate, PermissionWorkflowsUpdate, PermissionWorkflowsDelete}},
	{level: LevelProject, permissions: workflowRunPermissions, ownerOnly: []Permission{PermissionWorkflowRunsUpdate}},
	{level: LevelProject, permissions: dayPermissions},
	{level: LevelProject, permissions: channelPermissions, ownerOnly: channelPermissions},
	{level: LevelProject, permissions: devicePermissions, implies: devicePermissionImplications,
		ownerOnly: []Permission{PermissionDevicesDelete, PermissionDevicesManagePermissions, PermissionDevicesManageRecording, PermissionDevicesReadLogs}},
	{level: LevelProject, permissions: factoryPermissions, ownerOnly: []Permission{PermissionFactoriesManage}},
	{level: LevelProject, permissions: sitePermissions},
	{level: LevelProject, permissions: groupPermissions},
	{level: LevelProject, permissions: floorPlanPermissions},
	{level: LevelProject, permissions: ioPermissions},
	{level: LevelProject, permissions: videowallPermissions},
	{level: LevelProject, permissions: alertPermissions},
	{level: LevelProject, permissions: notificationPermissions},
	{level: LevelProject, permissions: labelPermissions},
	{level: LevelProject, permissions: analyticsPermissions},
	{level: LevelProject, permissions: detectionPermissions},
	{level: LevelProject, permissions: projectPermissions},
	{level: LevelProject, permissions: pagePermissions, ownerOnly: []Permission{PermissionChannelsPage}},
	{level: LevelProject, permissions: accessTokenPermissions, ownerOnly: accessTokenPermissions},

	// Organisation-level administration. Reading the organisation, members,
	// roles and teams, inviting, and managing projects can be limited to
	// selected projects; everything else is tenant-wide.
	{level: LevelOrganisation, permissions: organisationPermissions, tenantWide: []Permission{PermissionOrganisationUpdate}},
	{level: LevelOrganisation, permissions: memberPermissions, tenantWide: []Permission{PermissionMembersUpdate, PermissionMembersRemove}},
	{level: LevelOrganisation, permissions: rolePermissions, tenantWide: []Permission{PermissionRolesCreate, PermissionRolesUpdate, PermissionRolesDelete}},
	{level: LevelOrganisation, permissions: teamPermissions, tenantWide: []Permission{PermissionTeamsCreate, PermissionTeamsUpdate, PermissionTeamsDelete}},
	{level: LevelOrganisation, permissions: projectAdministrationPermissions, tenantWide: []Permission{PermissionProjectsCreate}},
	{level: LevelOrganisation, permissions: billingPermissions, tenantWide: billingPermissions, ownerOnly: billingPermissions},
	{level: LevelOrganisation, permissions: storagePermissions, tenantWide: storagePermissions, ownerOnly: storagePermissions},
	{level: LevelOrganisation, permissions: identityProviderPermissions, tenantWide: identityProviderPermissions, ownerOnly: identityProviderPermissions},
	{level: LevelOrganisation, permissions: auditPermissions, tenantWide: auditPermissions},
	{level: LevelOrganisation, permissions: deviceAdministrationPermissions, tenantWide: deviceAdministrationPermissions, ownerOnly: deviceAdministrationPermissions},
	{level: LevelOrganisation, permissions: organisationPagePermissions, tenantWide: []Permission{PermissionSubscriptionPage, PermissionAuditPage},
		ownerOnly: []Permission{PermissionSubscriptionPage}},
}

var permissionDefinitions = definePermissions(permissionGroups)

var allPermissions = func() []Permission {
	permissions := make([]Permission, len(permissionDefinitions))
	for index, definition := range permissionDefinitions {
		permissions[index] = definition.Permission
	}
	return permissions
}()

var permissionIndex = indexPermissions(permissionDefinitions)

// AllPermissions returns the canonical permission catalog in stable order.
func AllPermissions() []Permission {
	return append([]Permission(nil), allPermissions...)
}

// PermissionDefinitions returns every catalog definition in stable order.
func PermissionDefinitions() []PermissionDefinition {
	definitions := make([]PermissionDefinition, len(permissionDefinitions))
	for index, definition := range permissionDefinitions {
		definition.Implies = append([]Permission(nil), definition.Implies...)
		definitions[index] = definition
	}
	return definitions
}

// LookupPermission returns the catalog definition of a permission.
func LookupPermission(permission Permission) (PermissionDefinition, bool) {
	permission = CanonicalPagePermission(permission)
	index, ok := permissionIndex[permission]
	if !ok {
		return PermissionDefinition{}, false
	}
	definition := permissionDefinitions[index]
	definition.Implies = append([]Permission(nil), definition.Implies...)
	return definition, true
}

// ParsePermission validates and returns a canonical permission identifier.
func ParsePermission(value string) (Permission, error) {
	permission := CanonicalPagePermission(Permission(value))
	if _, ok := permissionIndex[permission]; !ok {
		return "", fmt.Errorf("%w %q", ErrPermissionUnknown, value)
	}
	return permission, nil
}

// ValidatePermissions verifies that every permission is canonical and appears
// at most once.
func ValidatePermissions(permissions []Permission) error {
	seen := make(map[Permission]struct{}, len(permissions))
	for _, permission := range permissions {
		if _, err := ParsePermission(string(permission)); err != nil {
			return err
		}
		if _, exists := seen[permission]; exists {
			return fmt.Errorf("%w %q", ErrPermissionDuplicate, permission)
		}
		seen[permission] = struct{}{}
	}
	return nil
}

// ExpandPermissions returns the given permissions together with everything
// they imply, in catalog order. Unknown permissions are dropped: they grant
// nothing.
func ExpandPermissions(permissions []Permission) []Permission {
	canonical := make([]Permission, len(permissions))
	for index, permission := range permissions {
		canonical[index] = CanonicalPagePermission(permission)
	}
	return expandPermissions(permissionDefinitions, permissionIndex, canonical)
}

func expandPermissions(definitions []PermissionDefinition, index map[Permission]int, permissions []Permission) []Permission {
	granted := make([]bool, len(definitions))
	pending := append([]Permission(nil), permissions...)
	for len(pending) > 0 {
		permission := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		position, ok := index[permission]
		if !ok || granted[position] {
			continue
		}
		granted[position] = true
		pending = append(pending, definitions[position].Implies...)
	}

	var expanded []Permission
	for position, definition := range definitions {
		if granted[position] {
			expanded = append(expanded, definition.Permission)
		}
	}
	return expanded
}

func definePermissions(groups []permissionGroup) []PermissionDefinition {
	var definitions []PermissionDefinition
	for _, group := range groups {
		for _, permission := range group.permissions {
			definitions = append(definitions, PermissionDefinition{
				Permission: permission,
				Level:      group.level,
				Implies:    append([]Permission(nil), group.implies[permission]...),
				TenantWide: slices.Contains(group.tenantWide, permission),
				OwnerOnly:  slices.Contains(group.ownerOnly, permission),
				PlanGated:  isPlanGated(permission, planGatedDomains, planGatedPermissions),
			})
		}
	}
	return definitions
}

func indexPermissions(definitions []PermissionDefinition) map[Permission]int {
	index := make(map[Permission]int, len(definitions))
	for position, definition := range definitions {
		index[definition.Permission] = position
	}
	return index
}

// validatePermissionGroups checks the catalog invariants: identifiers are
// non-empty and unique, levels are known, implications only reference the
// group's own permissions, stay within one level, and contain no cycles, and
// only the group's own organisation permissions are tenant-wide, only the
// group's own permissions are owner-only, and nothing that is not owner-only
// implies one that is (holding the lower grade would hand it out), and plan
// gating is valid (validatePlanGating).
func validatePermissionGroups(groups []permissionGroup) error {
	definitions := definePermissions(groups)
	if err := validatePlanGating(definitions); err != nil {
		return err
	}
	index := make(map[Permission]int, len(definitions))
	for position, definition := range definitions {
		if definition.Permission == "" {
			return fmt.Errorf("%w: empty permission", ErrPermissionInvalid)
		}
		if definition.Level != LevelOrganisation && definition.Level != LevelProject {
			return fmt.Errorf("%w: %q has unknown level %q", ErrPermissionInvalid, definition.Permission, definition.Level)
		}
		if _, exists := index[definition.Permission]; exists {
			return fmt.Errorf("%w %q", ErrPermissionDuplicate, definition.Permission)
		}
		index[definition.Permission] = position
	}

	for _, group := range groups {
		for permission := range group.implies {
			if !slices.Contains(group.permissions, permission) {
				return fmt.Errorf("%w: implication source %q is not a permission of its group", ErrPermissionInvalid, permission)
			}
		}
		for _, permission := range group.tenantWide {
			if !slices.Contains(group.permissions, permission) {
				return fmt.Errorf("%w: tenant-wide %q is not a permission of its group", ErrPermissionInvalid, permission)
			}
			if group.level != LevelOrganisation {
				return fmt.Errorf("%w: tenant-wide %q is not an organisation permission", ErrPermissionInvalid, permission)
			}
		}
		for _, permission := range group.ownerOnly {
			if !slices.Contains(group.permissions, permission) {
				return fmt.Errorf("%w: owner-only %q is not a permission of its group", ErrPermissionInvalid, permission)
			}
		}
	}

	for _, definition := range definitions {
		for _, implied := range definition.Implies {
			position, ok := index[implied]
			if !ok {
				return fmt.Errorf("%w: %q implies unknown %q", ErrPermissionInvalid, definition.Permission, implied)
			}
			if definitions[position].Level != definition.Level {
				return fmt.Errorf("%w: %q implies %q across levels", ErrPermissionInvalid, definition.Permission, implied)
			}
			if definitions[position].OwnerOnly && !definition.OwnerOnly {
				return fmt.Errorf("%w: %q implies owner-only %q", ErrPermissionInvalid, definition.Permission, implied)
			}
		}
	}

	const (
		unvisited = iota
		visiting
		done
	)
	state := make([]int, len(definitions))
	var visit func(position int) error
	visit = func(position int) error {
		switch state[position] {
		case visiting:
			return fmt.Errorf("%w: implication cycle through %q", ErrPermissionInvalid, definitions[position].Permission)
		case done:
			return nil
		}
		state[position] = visiting
		for _, implied := range definitions[position].Implies {
			if err := visit(index[implied]); err != nil {
				return err
			}
		}
		state[position] = done
		return nil
	}
	for position := range definitions {
		if err := visit(position); err != nil {
			return err
		}
	}
	return nil
}
