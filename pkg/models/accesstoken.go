package models

import (
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AccessTokenScope = Permission

// PermissionAccessTokensManage lets a member create, edit, rotate and delete
// their own access tokens in a project. A token never holds more than its
// creator: hub-api refuses scopes the creator does not hold and narrows a
// token to what its creator holds at each request. It is not itself
// grantable to a token, so tokens cannot mint tokens.
const PermissionAccessTokensManage Permission = "accessTokens.manage"

var accessTokenPermissions = []Permission{
	PermissionAccessTokensManage,
}

// AccessTokenPermissions returns the canonical access token permission catalog.
func AccessTokenPermissions() []Permission {
	return append([]Permission(nil), accessTokenPermissions...)
}

// ErrAccessTokenScopeNotGrantable is returned for a catalog permission that may
// not be granted to an access token.
var ErrAccessTokenScopeNotGrantable = errors.New("permission cannot be granted to an access token")

// accessTokenScopes is an explicit allow-list rather than the whole catalog or
// whole domain lists, so a permission added to the catalog is never grantable
// by accident. Access tokens are bound to one project, so organisation
// permissions are never grantable; a project permission joins this list only
// once hub-api enforces it on the routes a token can call.
var accessTokenScopes = []AccessTokenScope{
	PermissionMarkersRead,
	PermissionMarkersWrite,
	PermissionMediaRead,
	PermissionMediaUpdate,
	PermissionMediaExport,
	PermissionMediaShare,
	PermissionMediaRedact,
	PermissionMediaDelete,
	PermissionCasesRead,
	PermissionCasesCreate,
	PermissionCasesUpdate,
	PermissionCasesShare,
	PermissionCasesExport,
	PermissionCasesRunWorkflow,
	PermissionCasesDelete,
	PermissionWorkflowsRead,
	PermissionWorkflowsCreate,
	PermissionWorkflowsUpdate,
	PermissionWorkflowsDelete,
	PermissionWorkflowRunsCreate,
	PermissionWorkflowRunsRead,
	PermissionWorkflowRunsUpdate,
	PermissionDaysRead,
	PermissionChannelsRead,
	PermissionChannelsCreate,
	PermissionChannelsUpdate,
	PermissionChannelsDelete,
	PermissionSitesRead,
	PermissionSitesCreate,
	PermissionSitesUpdate,
	PermissionSitesDelete,
	PermissionGroupsRead,
	PermissionGroupsCreate,
	PermissionGroupsUpdate,
	PermissionGroupsDelete,
}

var accessTokenScopeSet = func() map[AccessTokenScope]struct{} {
	scopes := make(map[AccessTokenScope]struct{}, len(accessTokenScopes))
	for _, scope := range accessTokenScopes {
		scopes[scope] = struct{}{}
	}
	return scopes
}()

// AccessTokenScopes returns every canonical scope that may be granted to an
// access token.
func AccessTokenScopes() []AccessTokenScope {
	return append([]AccessTokenScope(nil), accessTokenScopes...)
}

// ValidateAccessTokenScopes verifies that every scope is canonical, appears at
// most once, and may be granted to an access token.
func ValidateAccessTokenScopes(scopes []AccessTokenScope) error {
	if err := ValidatePermissions(scopes); err != nil {
		return err
	}
	for _, scope := range scopes {
		if _, ok := accessTokenScopeSet[scope]; !ok {
			return fmt.Errorf("%w %q", ErrAccessTokenScopeNotGrantable, scope)
		}
	}
	return nil
}

type AccessToken struct {
	Id primitive.ObjectID `json:"id" bson:"_id,omitempty"`

	Name        string             `json:"name" bson:"name,omitempty"`                         // Name of the access token
	Description string             `json:"description,omitempty" bson:"description,omitempty"` // Description of the access token
	Expiration  int64              `json:"expiration,omitempty" bson:"expiration,omitempty"`   // Expiration timestamp of the access token in seconds since epoch
	Scopes      []AccessTokenScope `json:"scopes,omitempty" bson:"scopes,omitempty"`           // The permissions the access token holds (named scopes for compatibility)
	// Resources limits the token to devices of its project. Nil means every
	// device of the project, as for every token made before it existed.
	Resources *AccessTokenResources `json:"resources,omitempty" bson:"resources,omitempty"`
	Token     string                `json:"token,omitempty" bson:"token,omitempty"` // The actual access token value, should be kept secret (will be trimmed before saving)

	// RBAC information
	OrganisationId string              `json:"organisationId" bson:"organisationId,omitempty"` // OrganisationId is used to identify the organisation that owns the marker
	UserId         string              `json:"userId" bson:"userId,omitempty"`                 // UserId is used to identify the user that created the marker
	ProjectId      *primitive.ObjectID `json:"-" bson:"projectId,omitempty"`

	// Audit information
	Audit *Audit `json:"audit,omitempty" bson:"audit,omitempty"` // Audit information for tracking changes to the access token
}

// AccessTokenResources limits an access token to devices of its project:
// all of them, or those the selected sites, groups and devices select (the
// rule of a role assignment's scope, ExpandDeviceKeys). A token never reaches
// beyond its creator: the request's access is the creator's, narrowed to
// these resources (Access.Within).
type AccessTokenResources struct {
	Selection  Selection            `json:"selection" bson:"selection"`
	SiteIds    []primitive.ObjectID `json:"siteIds,omitempty" bson:"siteIds,omitempty"`       // Selection=selected only
	GroupIds   []primitive.ObjectID `json:"groupIds,omitempty" bson:"groupIds,omitempty"`     // Selection=selected only
	DeviceKeys []string             `json:"deviceKeys,omitempty" bson:"deviceKeys,omitempty"` // Selection=selected only
}

// ErrAccessTokenResourcesInvalid is returned for an incomplete or
// inconsistent resource selection.
var ErrAccessTokenResourcesInvalid = errors.New("invalid access token resources")

// Validate checks the selection: all without ids, or selected with at least
// one site, group or device and no empty or repeated id. Nil is valid and
// means every device of the project.
func (r *AccessTokenResources) Validate() error {
	if r == nil {
		return nil
	}
	if r.Selection == SelectionSelected && len(r.SiteIds)+len(r.GroupIds)+len(r.DeviceKeys) == 0 {
		return fmt.Errorf("%w: selected resources without a site, group or device", ErrAccessTokenResourcesInvalid)
	}
	scope := r.Scope(primitive.NewObjectID())
	if err := scope.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrAccessTokenResourcesInvalid, err)
	}
	return nil
}

// Limited reports whether the token reaches only selected devices.
func (r *AccessTokenResources) Limited() bool {
	return r != nil && r.Selection == SelectionSelected
}

// Scope returns the resources as a project assignment scope, for Access.Within
// and CanGrant-style checks. Nil gives every resource of the project.
func (r *AccessTokenResources) Scope(projectId primitive.ObjectID) RoleAssignmentScope {
	if r == nil {
		return RoleAssignmentScope{Level: LevelProject, ProjectId: projectId, Resources: SelectionAll}
	}
	return RoleAssignmentScope{Level: LevelProject, ProjectId: projectId, Resources: r.Selection,
		SiteIds: r.SiteIds, GroupIds: r.GroupIds, DeviceKeys: r.DeviceKeys}
}
