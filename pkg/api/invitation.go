package api

import (
	"time"

	"github.com/uug-ai/models/pkg/models"
)

// InvitationResponseStatus represents specific status codes for organisation
// invitation operations. (models.InvitationStatus is an invitation's own
// lifecycle state.)
type InvitationResponseStatus string

const (
	InvitationBindingFailed    InvitationResponseStatus = "invitation_binding_failed"
	InvitationValidationFailed InvitationResponseStatus = "invitation_validation_failed"
	InvitationFound            InvitationResponseStatus = "invitation_found"
	InvitationNotFound         InvitationResponseStatus = "invitation_not_found"
	InvitationGetAllSuccess    InvitationResponseStatus = "invitation_get_all_success"
	InvitationGetAllFailed     InvitationResponseStatus = "invitation_get_all_failed"
	InvitationCreateSuccess    InvitationResponseStatus = "invitation_create_success"
	InvitationCreateFailed     InvitationResponseStatus = "invitation_create_failed"
	InvitationResendSuccess    InvitationResponseStatus = "invitation_resend_success"
	InvitationResendFailed     InvitationResponseStatus = "invitation_resend_failed"
	InvitationRevokeSuccess    InvitationResponseStatus = "invitation_revoke_success"
	InvitationRevokeFailed     InvitationResponseStatus = "invitation_revoke_failed"
	InvitationAcceptSuccess    InvitationResponseStatus = "invitation_accept_success"
	InvitationAcceptFailed     InvitationResponseStatus = "invitation_accept_failed"
	// InvitationPending: the address already has an open invitation to the
	// organisation; resend or revoke that one.
	InvitationPending InvitationResponseStatus = "invitation_pending"
	// InvitationAlreadyMember: the address belongs to a member already; grant
	// them access with role assignments instead.
	InvitationAlreadyMember InvitationResponseStatus = "invitation_already_member"
	// InvitationClosed: the invitation was accepted, revoked or has expired.
	InvitationClosed InvitationResponseStatus = "invitation_closed"
	// InvitationEmailMismatch: the signed-in account's email is not the
	// invited address.
	InvitationEmailMismatch InvitationResponseStatus = "invitation_email_mismatch"
	// InvitationExceedsAccess: the inviter may not grant an assignment or add
	// the invitee to a team: the permission for it is missing, or the selected
	// resources go beyond their own scope in the project (spec 4.5).
	InvitationExceedsAccess InvitationResponseStatus = "invitation_exceeds_access"
	// InvitationOwnerOnly: an assignment's role, or a role assigned to a
	// listed team, holds an owner-only permission, so only an owner invites
	// with it (spec 4.5).
	InvitationOwnerOnly InvitationResponseStatus = "invitation_owner_only"
	// InvitationRoleNotFound: an assignment names a role that is not one of
	// the organisation's active roles.
	InvitationRoleNotFound InvitationResponseStatus = "invitation_role_not_found"
	// InvitationTeamNotFound: a listed team is not one of the organisation's.
	InvitationTeamNotFound InvitationResponseStatus = "invitation_team_not_found"
	// InvitationTeamManagedByProvider: a listed team gets its members from an
	// identity provider, so an invitation cannot add to it.
	InvitationTeamManagedByProvider InvitationResponseStatus = "invitation_team_managed_by_provider"
	// InvitationLegacyMode: the organisation has not been cut over to RBAC;
	// accounts are still created through the legacy account flow.
	InvitationLegacyMode    InvitationResponseStatus = "invitation_legacy_mode"
	InvitationSignUpSuccess InvitationResponseStatus = "invitation_sign_up_success"
	InvitationSignUpFailed  InvitationResponseStatus = "invitation_sign_up_failed"
	// InvitationSignUpDisabled: this deployment does not create accounts from
	// an invitation; the invitee needs an account first.
	InvitationSignUpDisabled InvitationResponseStatus = "invitation_sign_up_disabled"
	// InvitationAccountExists: the invited address already has an account;
	// sign in and accept instead.
	InvitationAccountExists InvitationResponseStatus = "invitation_account_exists"
	// InvitationUsernameExists: the chosen username is taken.
	InvitationUsernameExists InvitationResponseStatus = "invitation_username_exists"
	// InvitationLinkRequired: the account's address is set by someone else
	// (a sub-account), so it proves nothing; accept with the emailed link.
	InvitationLinkRequired InvitationResponseStatus = "invitation_link_required"
	// InvitationThroughConnection: an identity provider connection sent the
	// invitation, so no account is created from it with a password; the
	// invitee signs in through the connection, or to an existing account.
	InvitationThroughConnection InvitationResponseStatus = "invitation_through_connection"
)

// String returns the string representation of the invitation status.
func (s InvitationResponseStatus) String() string {
	return string(s)
}

// Translate returns the translated string representation of the invitation
// status in the specified language, falling back to English and then to the
// raw value.
func (s InvitationResponseStatus) Translate(lang string) string {
	translations := map[string]map[InvitationResponseStatus]string{
		"en": {
			InvitationBindingFailed:         "Invitation binding failed",
			InvitationValidationFailed:      "Invitation validation failed",
			InvitationFound:                 "Invitation found",
			InvitationNotFound:              "Invitation not found",
			InvitationGetAllSuccess:         "Invitations retrieved successfully",
			InvitationGetAllFailed:          "Failed to retrieve invitations",
			InvitationCreateSuccess:         "Invitation sent successfully",
			InvitationCreateFailed:          "Failed to send invitation",
			InvitationResendSuccess:         "Invitation sent again",
			InvitationResendFailed:          "Failed to send the invitation again",
			InvitationRevokeSuccess:         "Invitation revoked successfully",
			InvitationRevokeFailed:          "Failed to revoke invitation",
			InvitationAcceptSuccess:         "Invitation accepted",
			InvitationAcceptFailed:          "Failed to accept invitation",
			InvitationSignUpSuccess:         "Account created and invitation accepted",
			InvitationSignUpFailed:          "Failed to create the account",
			InvitationSignUpDisabled:        "Create an account first, then accept the invitation",
			InvitationAccountExists:         "This address already has an account; sign in to accept the invitation",
			InvitationUsernameExists:        "This username is already taken",
			InvitationLinkRequired:          "Open the link in the invitation email to accept it",
			InvitationThroughConnection:     "Accept this invitation by signing in through your identity provider, or with an existing account",
			InvitationPending:               "This address already has an open invitation",
			InvitationAlreadyMember:         "This address already belongs to a member of the organisation",
			InvitationClosed:                "This invitation is no longer valid",
			InvitationEmailMismatch:         "This invitation was sent to another email address",
			InvitationExceedsAccess:         "You cannot grant access you do not have",
			InvitationOwnerOnly:             "Only an owner can invite with this access",
			InvitationRoleNotFound:          "Role not found",
			InvitationTeamNotFound:          "Team not found",
			InvitationTeamManagedByProvider: "This team's members are managed by your identity provider",
			InvitationLegacyMode:            "Members of this organisation are still added through the legacy account flow",
		},
	}

	if langTranslations, exists := translations[lang]; exists {
		if translation, exists := langTranslations[s]; exists {
			return translation
		}
	}
	if enTranslations, exists := translations["en"]; exists {
		if translation, exists := enTranslations[s]; exists {
			return translation
		}
	}
	return s.String()
}

// ---------- Request / Response DTOs (invitation domain) ----------
//
// Invitations belong to the caller's current organisation. Inviting needs
// members.invite; each assignment needs what granting it directly needs
// (Access.CanGrant), and each team the invitee joins what adding the member
// directly needs (Access.CanChangeTeamMembers). Accepting creates the
// membership, every assignment (source invitation) and the team memberships
// together.
//
// The raw token is returned once, by CreateInvitation and ResendInvitation,
// in Invitation.Token, for the email link; only its hash is stored.

// InvitationFilter narrows an invitation listing.
type InvitationFilter struct {
	Status *models.InvitationStatus `json:"status,omitempty" bson:"status,omitempty"`
	// Email matches addresses containing it, ignoring case.
	Email *string `json:"email,omitempty" bson:"email,omitempty"`
}

// InvitationInviter is who sent an invitation: identity only.
type InvitationInviter struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

// InvitationTeam names a team the invitee joins.
type InvitationTeam struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

// InvitationDetails is an invitation with its inviter, the roles of its
// assignments and the teams the invitee joins.
type InvitationDetails struct {
	Invitation models.OrganisationInvitation `json:"invitation"`
	InvitedBy  InvitationInviter             `json:"invitedBy"`
	Roles      []models.Role                 `json:"roles"`
	Teams      []InvitationTeam              `json:"teams,omitempty"`
}

// GetInvitations lists the organisation's invitations.
// @Router /invitations [get]
type GetInvitationsRequest struct {
	Filter     *InvitationFilter `json:"filter,omitempty" bson:"filter,omitempty"`
	Pagination *CursorPagination `json:"pagination,omitempty" bson:"pagination,omitempty"`
}
type GetInvitationsResponse struct {
	Invitations []InvitationDetails `json:"invitations"`
	Pagination  *CursorPagination   `json:"pagination,omitempty"`
}
type GetInvitationsSuccessResponse struct {
	SuccessResponse
	Data GetInvitationsResponse `json:"data"`
}
type GetInvitationsErrorResponse struct {
	ErrorResponse
}

// CreateInvitation invites an address with the organisation and project
// assignments to grant and the teams to join on acceptance (teams managed in
// Hub only); with neither, accepting only creates the membership. The server normalises the email, sets the inviter, status,
// expiry (ExpiresAt, or the deployment default when unset) and audit, and
// sends the email.
// @Router /invitations [post]
type CreateInvitationRequest struct {
	Email       string                        `json:"email"`
	Assignments []models.InvitationAssignment `json:"assignments,omitempty"`
	TeamIds     []string                      `json:"teamIds,omitempty"`
	ExpiresAt   *time.Time                    `json:"expiresAt,omitempty"`
}
type CreateInvitationResponse struct {
	Invitation InvitationDetails `json:"invitation"`
}
type CreateInvitationSuccessResponse struct {
	SuccessResponse
	Data CreateInvitationResponse `json:"data"`
}
type CreateInvitationErrorResponse struct {
	ErrorResponse
}

// ResendInvitation replaces an open invitation's token, extends its expiry
// and sends the email again; the previous link stops working.
// @Router /invitations/{id}/resend [post]
type ResendInvitationRequest struct {
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}
type ResendInvitationResponse struct {
	Invitation InvitationDetails `json:"invitation"`
}
type ResendInvitationSuccessResponse struct {
	SuccessResponse
	Data ResendInvitationResponse `json:"data"`
}
type ResendInvitationErrorResponse struct {
	ErrorResponse
}

// RevokeInvitation closes an open invitation; its link stops working. Like
// removing access, it is bounded by the inviter rule: the caller must be able
// to grant every assignment it carries.
// @Router /invitations/{id} [delete]
type RevokeInvitationRequest struct{}
type RevokeInvitationResponse struct{}
type RevokeInvitationSuccessResponse struct {
	SuccessResponse
	Data RevokeInvitationResponse `json:"data"`
}
type RevokeInvitationErrorResponse struct {
	ErrorResponse
}

// GetInvitationByToken lets the invitee see what they are invited to before
// signing in or accepting. It needs only the token and returns nothing that
// is not in the email already.
// @Router /invitations/token/{token} [get]
type GetInvitationByTokenRequest struct{}
type GetInvitationByTokenResponse struct {
	OrganisationName string                  `json:"organisationName"`
	InvitedByName    string                  `json:"invitedByName"`
	Email            string                  `json:"email"`
	Status           models.InvitationStatus `json:"status"`
	ExpiresAt        time.Time               `json:"expiresAt"`
	// Connection is set when an identity provider connection's SCIM sent the
	// invitation (RBAC 4.16, decision 10): the person accepts it by signing
	// in through the connection (its start, with ?invitation=<token>), not
	// with a password.
	Connection *OrganisationSignInConnection `json:"connection,omitempty"`
	// ConnectionUnavailable is set when a connection's SCIM sent the
	// invitation but the connection cannot sign people in now: it is
	// disabled, or the organisation has no sign-in name. The person accepts
	// with an existing account, or once the connection is available again;
	// no account is created from the invitation with a password.
	ConnectionUnavailable bool `json:"connectionUnavailable,omitempty"`
}
type GetInvitationByTokenSuccessResponse struct {
	SuccessResponse
	Data GetInvitationByTokenResponse `json:"data"`
}
type GetInvitationByTokenErrorResponse struct {
	ErrorResponse
}

// AcceptInvitation redeems an open invitation for the signed-in user, whose
// email must be the invited address: it creates the membership, every
// assignment and the team memberships together and closes the invitation. A
// team deleted since the invitation was sent is skipped.
// @Router /invitations/accept [post]
type AcceptInvitationRequest struct {
	Token string `json:"token"`
}
type AcceptInvitationResponse struct {
	Membership      models.OrganisationUser `json:"membership"`
	RoleAssignments []models.RoleAssignment `json:"roleAssignments"`
	TeamIds         []string                `json:"teamIds,omitempty"` // Teams joined
}
type AcceptInvitationSuccessResponse struct {
	SuccessResponse
	Data AcceptInvitationResponse `json:"data"`
}
type AcceptInvitationErrorResponse struct {
	ErrorResponse
}

// GetPendingInvitations lists the open invitations to the signed-in
// account's own email address, in any organisation.
// @Router /invitations/pending [get]
type GetPendingInvitationsRequest struct{}
type GetPendingInvitationsResponse struct {
	Invitations []PendingInvitation `json:"invitations"`
}
type GetPendingInvitationsSuccessResponse struct {
	SuccessResponse
	Data GetPendingInvitationsResponse `json:"data"`
}
type GetPendingInvitationsErrorResponse struct {
	ErrorResponse
}

// AcceptPendingInvitation accepts one of the account's pending invitations
// without its link: the account's address is the invited one. It answers
// like AcceptInvitation.
// @Router /invitations/{id}/accept [post]
type AcceptPendingInvitationRequest struct{}

// SignUpWithInvitation creates an account for the invited address and
// accepts the invitation in one step. The link proves the address, so the
// account is active at once. It joins only the inviting organisation: no
// organisation of its own is created.
// @Router /invitations/sign-up [post]
type SignUpWithInvitationRequest struct {
	Token     string `json:"token"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
}
type SignUpWithInvitationResponse struct {
	Username         string `json:"username"`
	Email            string `json:"email"`
	OrganisationId   string `json:"organisationId"`
	OrganisationName string `json:"organisationName"`
}
type SignUpWithInvitationSuccessResponse struct {
	SuccessResponse
	Data SignUpWithInvitationResponse `json:"data"`
}
type SignUpWithInvitationErrorResponse struct {
	ErrorResponse
}
