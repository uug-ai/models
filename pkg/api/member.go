package api

import "github.com/uug-ai/models/pkg/models"

// MemberStatus represents specific status codes for organisation membership
// operations.
type MemberStatus string

const (
	MemberBindingFailed    MemberStatus = "member_binding_failed"
	MemberValidationFailed MemberStatus = "member_validation_failed"
	MemberFound            MemberStatus = "member_found"
	MemberNotFound         MemberStatus = "member_not_found"
	MemberGetAllSuccess    MemberStatus = "member_get_all_success"
	MemberGetAllFailed     MemberStatus = "member_get_all_failed"
	MemberRemoveSuccess    MemberStatus = "member_remove_success"
	MemberRemoveFailed     MemberStatus = "member_remove_failed"
	// MemberSelf: callers never remove themselves; leaving an organisation is
	// a separate action.
	MemberSelf MemberStatus = "member_self"
	// MemberOwnerOnly: the member holds Owner or a role with an owner-only
	// permission, directly or through a team, so only an owner removes them
	// (spec 4.5).
	MemberOwnerOnly MemberStatus = "member_owner_only"
	// MemberLastOwner: removing the member would leave the organisation
	// without an effectively active owner.
	MemberLastOwner MemberStatus = "member_last_owner"
	// MemberPrimaryOwner: the member is the organisation's primary owner
	// (Organisation.OwnerId); name another primary owner first.
	MemberPrimaryOwner MemberStatus = "member_primary_owner"
	// MemberLegacyMode: the organisation has not been cut over to RBAC, so
	// its members are still the legacy accounts (spec 7.3).
	MemberLegacyMode MemberStatus = "member_legacy_mode"
	// MemberCasesToInvalid: casesTo, who takes over the cases of a member
	// being removed, is not another active member of the organisation.
	MemberCasesToInvalid MemberStatus = "member_cases_to_invalid"
	MemberSuspendSuccess MemberStatus = "member_suspend_success"
	MemberSuspendFailed  MemberStatus = "member_suspend_failed"
	MemberResumeSuccess  MemberStatus = "member_resume_success"
	MemberResumeFailed   MemberStatus = "member_resume_failed"
	// MemberNotActive: only an active membership is suspended (a pending,
	// suspended or revoked one is not).
	MemberNotActive MemberStatus = "member_not_active"
	// MemberNotSuspended: only a suspended membership is resumed.
	MemberNotSuspended MemberStatus = "member_not_suspended"
	// MemberSuspendedByProvider: the organisation's identity provider
	// deactivated the person (SCIM active false); reactivate them there.
	// Resume lifts only a suspension made in Hub.
	MemberSuspendedByProvider MemberStatus = "member_suspended_by_provider"
)

// String returns the string representation of the member status.
func (s MemberStatus) String() string {
	return string(s)
}

// Translate returns the translated string representation of the member
// status in the specified language, falling back to English and then to the
// raw value.
func (s MemberStatus) Translate(lang string) string {
	translations := map[string]map[MemberStatus]string{
		"en": {
			MemberBindingFailed:       "Member binding failed",
			MemberValidationFailed:    "Member validation failed",
			MemberFound:               "Member found",
			MemberNotFound:            "Member not found",
			MemberGetAllSuccess:       "Members retrieved successfully",
			MemberGetAllFailed:        "Failed to retrieve members",
			MemberRemoveSuccess:       "Member removed successfully",
			MemberRemoveFailed:        "Failed to remove member",
			MemberSelf:                "You cannot remove or suspend yourself",
			MemberOwnerOnly:           "Only an owner can remove or suspend this member",
			MemberLastOwner:           "An organisation needs at least one owner",
			MemberPrimaryOwner:        "The primary owner cannot be removed or suspended",
			MemberLegacyMode:          "Members of this organisation are still managed as legacy accounts",
			MemberCasesToInvalid:      "The cases can only go to another active member",
			MemberSuspendSuccess:      "Member suspended successfully",
			MemberSuspendFailed:       "Failed to suspend member",
			MemberResumeSuccess:       "Member resumed successfully",
			MemberResumeFailed:        "Failed to resume member",
			MemberNotActive:           "Only an active member can be suspended",
			MemberNotSuspended:        "Only a suspended member can be resumed",
			MemberSuspendedByProvider: "The identity provider deactivated this person; reactivate them there",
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

// ---------- Request / Response DTOs (member domain) ----------
//
// Members are the organisation_users memberships of the caller's current
// organisation; no request names it. They are only served for organisations
// in rbac mode (otherwise member_legacy_mode); legacy organisations keep
// their accounts on /user/accounts.
//
// Reading needs members.read; suspending and resuming need members.update;
// removing needs members.remove. What a member
// may do is read through the role assignment endpoints (principal user,
// includeTeams), and invitations through the invitation endpoints.

// MemberFilter narrows a member listing. Set fields combine.
type MemberFilter struct {
	// Search matches members whose username, email, first or last name
	// contains it, ignoring case.
	Search *string                  `json:"search,omitempty" bson:"search,omitempty"`
	Status *models.MembershipStatus `json:"status,omitempty" bson:"status,omitempty"`
	// TeamId limits the listing to the members of this team.
	TeamId *string `json:"teamId,omitempty" bson:"teamId,omitempty"`
}

// MemberSummary is one member with their membership and teams.
type MemberSummary struct {
	User       UserIdentity            `json:"user"`
	Membership models.OrganisationUser `json:"membership"`
	TeamIds    []string                `json:"teamIds"`
	// Owner is set when the member effectively holds the Owner role, and
	// PrimaryOwner when they are Organisation.OwnerId; both guard removal.
	Owner        bool `json:"owner"`
	PrimaryOwner bool `json:"primaryOwner"`
	// IdentityProviders are the organisation's identity provider
	// connections that know the member: linked to it, or listed by its SCIM.
	// Empty when none does.
	IdentityProviders []MemberIdentityProvider `json:"identityProviders"`
	// ClosedByName is the name of the connection whose SCIM removed the
	// member (Membership.ClosedByConnectionId), while that connection
	// exists.
	ClosedByName string `json:"closedByName,omitempty"`
}

// MemberIdentityProvider is how one of the organisation's identity provider
// connections knows a member.
type MemberIdentityProvider struct {
	ConnectionId string `json:"connectionId"`
	// Name is the connection's name.
	Name string `json:"name"`
	// Enabled: the connection signs people in. The sign-in policy holds
	// only members linked to an enabled connection.
	Enabled bool `json:"enabled"`
	// Linked: the member signs in through the connection.
	Linked bool `json:"linked"`
	// Provisioned: the connection's SCIM lists the member.
	Provisioned bool `json:"provisioned"`
	// Deactivated: the connection's SCIM lists the member as inactive. The
	// suspension this made is lifted at the provider, not in Hub
	// (member_suspended_by_provider).
	Deactivated bool `json:"deactivated"`
}

// GetMembers lists the organisation's members.
// @Router /members [get]
type GetMembersRequest struct {
	Filter     *MemberFilter     `json:"filter,omitempty" bson:"filter,omitempty"`
	Pagination *CursorPagination `json:"pagination,omitempty" bson:"pagination,omitempty"`
}
type GetMembersResponse struct {
	Members    []MemberSummary   `json:"members"`
	Pagination *CursorPagination `json:"pagination,omitempty"`
}
type GetMembersSuccessResponse struct {
	SuccessResponse
	Data GetMembersResponse `json:"data"`
}
type GetMembersErrorResponse struct {
	ErrorResponse
}

// GetMember returns one member.
// @Router /members/{userId} [get]
type GetMemberRequest struct{}
type GetMemberResponse struct {
	Member MemberSummary `json:"member"`
}
type GetMemberSuccessResponse struct {
	SuccessResponse
	Data GetMemberResponse `json:"data"`
}
type GetMemberErrorResponse struct {
	ErrorResponse
}

// RemoveMember removes a member from the organisation: their own role
// assignments are deleted and they leave the organisation's Hub-managed
// teams. The membership is deleted, except for a member an identity
// provider manages (the membership came from one, or the person is linked
// to one of the organisation's connections): theirs stays, revoked, so
// neither the provider's SCIM nor a sign-in through it brings them back.
// An invitation from a member in Hub does. The account itself is kept; without
// another organisation it starts at onboarding on its next sign-in. Nobody
// removes themselves, only owners remove an owner (or a member holding an
// owner-only permission), and the last and the primary owner stay.
//
// The cases the member reports, private ones included, are handed to
// CasesTo, another active member, or without it to the member doing the
// removal; the member also leaves the assignees of every case
// (case-visibility spec C4).
// @Router /members/{userId} [delete]
type RemoveMemberRequest struct {
	// CasesTo is the user id of the member who takes over the cases; the
	// query parameter casesTo.
	CasesTo string `json:"casesTo,omitempty" form:"casesTo"`
}
type RemoveMemberResponse struct {
	RemovedAssignments     int64 `json:"removedAssignments"`
	RemovedTeamMemberships int64 `json:"removedTeamMemberships"`
	// HandedOverCases is how many cases changed reporter, to CasesTo.
	HandedOverCases int64  `json:"handedOverCases"`
	CasesTo         string `json:"casesTo,omitempty"`
	// Revoked says the membership was kept, revoked, because an identity
	// provider manages the member; otherwise it was deleted.
	Revoked bool `json:"revoked"`
}
type RemoveMemberSuccessResponse struct {
	SuccessResponse
	Data RemoveMemberResponse `json:"data"`
}
type RemoveMemberErrorResponse struct {
	ErrorResponse
}

// GetMemberCases counts the cases a member takes part in, for the removal
// dialog: the cases they report move to another member, and they leave the
// assignees of the others.
// @Router /members/{userId}/cases [get]
type GetMemberCasesRequest struct{}
type GetMemberCasesResponse struct {
	// Reported is how many cases the member reports, Private how many of
	// those are private.
	Reported int64 `json:"reported"`
	Private  int64 `json:"private"`
	// Assigned is how many cases they are assigned to without reporting
	// them.
	Assigned int64 `json:"assigned"`
}
type GetMemberCasesSuccessResponse struct {
	SuccessResponse
	Data GetMemberCasesResponse `json:"data"`
}
type GetMemberCasesErrorResponse struct {
	ErrorResponse
}

// SuspendMember suspends an active member: the membership stays, granting
// nothing, until a member in Hub resumes it. Every session and access token
// of the member loses access to the organisation at its next request, and
// sign-in through the organisation's identity providers is refused. Neither
// the providers' SCIM nor their sign-ins lift it. The rules of removal
// apply: nobody suspends themselves, only owners suspend an owner (or a
// member holding an owner-only permission), and the last and the primary
// owner stay. Needs members.update.
// @Router /members/{userId}/suspend [post]
type SuspendMemberRequest struct{}
type SuspendMemberResponse struct {
	Membership models.OrganisationUser `json:"membership"`
}
type SuspendMemberSuccessResponse struct {
	SuccessResponse
	Data SuspendMemberResponse `json:"data"`
}
type SuspendMemberErrorResponse struct {
	ErrorResponse
}

// ResumeMember lifts a suspension made in Hub. A suspension the
// organisation's identity provider made (SCIM active false) is refused with
// member_suspended_by_provider: the provider lifts it. Needs members.update,
// with the rules of SuspendMember.
// @Router /members/{userId}/resume [post]
type ResumeMemberRequest struct{}
type ResumeMemberResponse struct {
	Membership models.OrganisationUser `json:"membership"`
}
type ResumeMemberSuccessResponse struct {
	SuccessResponse
	Data ResumeMemberResponse `json:"data"`
}
type ResumeMemberErrorResponse struct {
	ErrorResponse
}
