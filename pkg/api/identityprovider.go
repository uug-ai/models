package api

import (
	"time"

	"github.com/uug-ai/models/pkg/models"
)

// IdentityProviderStatus represents specific status codes for identity
// provider connection operations (RBAC spec 4.16).
type IdentityProviderStatus string

const (
	IdentityProviderBindingFailed    IdentityProviderStatus = "identity_provider_binding_failed"
	IdentityProviderValidationFailed IdentityProviderStatus = "identity_provider_validation_failed"
	IdentityProviderFound            IdentityProviderStatus = "identity_provider_found"
	IdentityProviderNotFound         IdentityProviderStatus = "identity_provider_not_found"
	IdentityProviderGetAllSuccess    IdentityProviderStatus = "identity_provider_get_all_success"
	IdentityProviderGetAllFailed     IdentityProviderStatus = "identity_provider_get_all_failed"
	IdentityProviderCreateSuccess    IdentityProviderStatus = "identity_provider_create_success"
	IdentityProviderCreateFailed     IdentityProviderStatus = "identity_provider_create_failed"
	IdentityProviderUpdateSuccess    IdentityProviderStatus = "identity_provider_update_success"
	IdentityProviderUpdateFailed     IdentityProviderStatus = "identity_provider_update_failed"
	IdentityProviderDeleteSuccess    IdentityProviderStatus = "identity_provider_delete_success"
	IdentityProviderDeleteFailed     IdentityProviderStatus = "identity_provider_delete_failed"
	// IdentityProviderNameExists: the organisation has a connection with
	// this name already (names compare ignoring case).
	IdentityProviderNameExists IdentityProviderStatus = "identity_provider_name_exists"
	// IdentityProviderSlugRequired: enabling a connection needs the
	// organisation's slug, its sign-in name.
	IdentityProviderSlugRequired IdentityProviderStatus = "identity_provider_slug_required"
	// IdentityProviderInUse: synced teams name the connection; unlink or
	// delete them first.
	IdentityProviderInUse IdentityProviderStatus = "identity_provider_in_use"
	// IdentityProviderScimTokenCreated: a SCIM token was generated (shown
	// once).
	IdentityProviderScimTokenCreated IdentityProviderStatus = "identity_provider_scim_token_created"
	// IdentityProviderScimTokenDeleted: the SCIM token was removed.
	IdentityProviderScimTokenDeleted IdentityProviderStatus = "identity_provider_scim_token_deleted"
	// IdentityProviderCheckSuccess: the issuer was checked; the response says
	// whether sign-in can start with it.
	IdentityProviderCheckSuccess IdentityProviderStatus = "identity_provider_check_success"
	// IdentityProviderCheckFailed: the check could not run.
	IdentityProviderCheckFailed IdentityProviderStatus = "identity_provider_check_failed"
	// IdentityProviderScimUsersFound: the people the connection's SCIM
	// provisioned were listed.
	IdentityProviderScimUsersFound IdentityProviderStatus = "identity_provider_scim_users_found"
	// IdentityProviderScimGroupsFound: the groups the connection's SCIM
	// provisioned were listed.
	IdentityProviderScimGroupsFound IdentityProviderStatus = "identity_provider_scim_groups_found"
	// IdentityProviderScimListFailed: what SCIM provisioned could not be
	// listed.
	IdentityProviderScimListFailed IdentityProviderStatus = "identity_provider_scim_list_failed"
	// IdentityProviderTestSignInStarted: a test sign-in is ready to start in
	// the owner's browser.
	IdentityProviderTestSignInStarted IdentityProviderStatus = "identity_provider_test_sign_in_started"
	// IdentityProviderTestSignInFound: the test sign-in was read; its status
	// says whether it finished.
	IdentityProviderTestSignInFound IdentityProviderStatus = "identity_provider_test_sign_in_found"
	// IdentityProviderTestSignInNotFound: no such test sign-in for the
	// caller and connection, or it expired.
	IdentityProviderTestSignInNotFound IdentityProviderStatus = "identity_provider_test_sign_in_not_found"
	// IdentityProviderTestSignInFailed: the test sign-in could not be
	// started or read.
	IdentityProviderTestSignInFailed IdentityProviderStatus = "identity_provider_test_sign_in_failed"
	// IdentityProviderPolicyUpdated: the organisation's sign-in policy was
	// saved.
	IdentityProviderPolicyUpdated IdentityProviderStatus = "identity_provider_policy_updated"
	// IdentityProviderPolicyNoConnection: requiring sign-in through the
	// identity provider needs an enabled connection.
	IdentityProviderPolicyNoConnection IdentityProviderStatus = "identity_provider_policy_no_connection"
	// IdentityProviderPolicyFound: the sign-in policy and whom it holds were
	// read.
	IdentityProviderPolicyFound IdentityProviderStatus = "identity_provider_policy_found"
)

// String returns the string representation of the identity provider status.
func (s IdentityProviderStatus) String() string {
	return string(s)
}

// Translate returns the translated string representation of the identity
// provider status in the specified language, falling back to English and
// then to the raw value.
func (s IdentityProviderStatus) Translate(lang string) string {
	translations := map[string]map[IdentityProviderStatus]string{
		"en": {
			IdentityProviderBindingFailed:      "Identity provider binding failed",
			IdentityProviderValidationFailed:   "Identity provider validation failed",
			IdentityProviderFound:              "Identity provider found",
			IdentityProviderNotFound:           "Identity provider not found",
			IdentityProviderGetAllSuccess:      "Identity providers retrieved successfully",
			IdentityProviderGetAllFailed:       "Failed to retrieve identity providers",
			IdentityProviderCreateSuccess:      "Identity provider connected successfully",
			IdentityProviderCreateFailed:       "Failed to connect the identity provider",
			IdentityProviderUpdateSuccess:      "Identity provider updated successfully",
			IdentityProviderUpdateFailed:       "Failed to update the identity provider",
			IdentityProviderDeleteSuccess:      "Identity provider removed successfully",
			IdentityProviderDeleteFailed:       "Failed to remove the identity provider",
			IdentityProviderNameExists:         "An identity provider with this name already exists",
			IdentityProviderSlugRequired:       "Set the organisation's slug before enabling sign-in",
			IdentityProviderInUse:              "Teams are synced from this identity provider",
			IdentityProviderScimTokenCreated:   "SCIM token generated",
			IdentityProviderScimTokenDeleted:   "SCIM token removed",
			IdentityProviderCheckSuccess:       "Identity provider checked",
			IdentityProviderCheckFailed:        "Failed to check the identity provider",
			IdentityProviderScimUsersFound:     "Provisioned people retrieved successfully",
			IdentityProviderScimGroupsFound:    "Provisioned groups retrieved successfully",
			IdentityProviderScimListFailed:     "Failed to retrieve what SCIM provisioned",
			IdentityProviderTestSignInStarted:  "Test sign-in ready to start",
			IdentityProviderTestSignInFound:    "Test sign-in retrieved",
			IdentityProviderTestSignInNotFound: "Test sign-in not found or expired",
			IdentityProviderTestSignInFailed:   "Failed to run the test sign-in",
			IdentityProviderPolicyUpdated:      "Sign-in policy saved",
			IdentityProviderPolicyNoConnection: "Requiring sign-in through the identity provider needs an enabled connection",
			IdentityProviderPolicyFound:        "Sign-in policy retrieved",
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

// ---------- Request / Response DTOs (identity provider connections) ----------
//
// An organisation's identity provider connections (RBAC spec 4.16), in the
// caller's current organisation. Only an owner manages them
// (organisation.manageIdentityProvider); session tokens only. The client
// secret is write-only: requests may set it, responses never return it. A
// connection is enabled only once the organisation has a slug
// (IdentityProviderSlugRequired).

// IdentityProviderConnectionDetails is a connection as returned: the stored
// connection without its secret, whether a secret is set, and the redirect
// URI to register at the provider (one per deployment).
type IdentityProviderConnectionDetails struct {
	Connection      models.IdentityProviderConnection `json:"connection"`
	HasClientSecret bool                              `json:"hasClientSecret"`
	RedirectUri     string                            `json:"redirectUri,omitempty"`
	// ScimBaseUri is the SCIM endpoint to give the provider.
	ScimBaseUri string `json:"scimBaseUri,omitempty"`
	// ScimWaiting counts the people SCIM recorded who have not joined
	// (active, with an address, not linked): those a provisioning change
	// reaches.
	ScimWaiting int `json:"scimWaiting"`
	// SyncedTeams counts the organisation's synced teams that name the
	// connection.
	SyncedTeams int `json:"syncedTeams"`
}

// CreateIdentityProviderScimToken generates the connection's SCIM token,
// replacing one it had. The token is in this response only.
// @Router /identity-providers/{id}/scim-token [post]
type CreateIdentityProviderScimTokenRequest struct{}
type CreateIdentityProviderScimTokenResponse struct {
	Token       string `json:"token"`
	ScimBaseUri string `json:"scimBaseUri"`
}
type CreateIdentityProviderScimTokenSuccessResponse struct {
	SuccessResponse
	Data CreateIdentityProviderScimTokenResponse `json:"data"`
}
type CreateIdentityProviderScimTokenErrorResponse struct {
	ErrorResponse
}

// DeleteIdentityProviderScimToken removes the connection's SCIM token: the
// provider can no longer provision.
// @Router /identity-providers/{id}/scim-token [delete]
type DeleteIdentityProviderScimTokenRequest struct{}
type DeleteIdentityProviderScimTokenResponse struct{}
type DeleteIdentityProviderScimTokenSuccessResponse struct {
	SuccessResponse
	Data DeleteIdentityProviderScimTokenResponse `json:"data"`
}
type DeleteIdentityProviderScimTokenErrorResponse struct {
	ErrorResponse
}

// GetIdentityProviderConnections lists the organisation's connections.
// @Router /identity-providers [get]
type GetIdentityProviderConnectionsRequest struct{}
type GetIdentityProviderConnectionsResponse struct {
	Connections []IdentityProviderConnectionDetails `json:"connections"`
	// VerifiedDomains are the email domains the deployment verifies for its
	// connections (decision 11). provisioning account is offered only while
	// there is one.
	VerifiedDomains []models.VerifiedDomain `json:"verifiedDomains"`
	// EmailProofAvailable says whether the deployment can email the link
	// that confirms a person's address at their first sign-in through a
	// connection. Without it, a person with no account can join only
	// through an invitation, a verified domain or provisioning account.
	EmailProofAvailable bool `json:"emailProofAvailable"`
	// SignInRequired is the organisation's sign-in policy
	// (Organisation.IdentityProviderSignInRequired).
	SignInRequired bool `json:"signInRequired"`
}
type GetIdentityProviderConnectionsSuccessResponse struct {
	SuccessResponse
	Data GetIdentityProviderConnectionsResponse `json:"data"`
}
type GetIdentityProviderConnectionsErrorResponse struct {
	ErrorResponse
}

// GetIdentityProviderConnection returns one connection.
// @Router /identity-providers/{id} [get]
type GetIdentityProviderConnectionRequest struct{}
type GetIdentityProviderConnectionResponse struct {
	Connection IdentityProviderConnectionDetails `json:"connection"`
}
type GetIdentityProviderConnectionSuccessResponse struct {
	SuccessResponse
	Data GetIdentityProviderConnectionResponse `json:"data"`
}
type GetIdentityProviderConnectionErrorResponse struct {
	ErrorResponse
}

// CreateIdentityProviderConnection connects an identity provider. The server
// sets the id, organisation, protocol (oidc) and audit.
// @Router /identity-providers [post]
type CreateIdentityProviderConnectionRequest struct {
	Name         string                        `json:"name"`
	Issuer       string                        `json:"issuer"`
	ClientId     string                        `json:"clientId"`
	ClientSecret string                        `json:"clientSecret"`
	Scopes       []string                      `json:"scopes,omitempty"`
	Claims       models.IdentityProviderClaims `json:"claims,omitempty"`
	JoinOnSignIn bool                          `json:"joinOnSignIn"`
	// Provisioning is invite when left out.
	Provisioning models.IdentityProviderProvisioning `json:"provisioning,omitempty"`
	Enabled      bool                                `json:"enabled"`
}
type CreateIdentityProviderConnectionResponse struct {
	Connection IdentityProviderConnectionDetails `json:"connection"`
}
type CreateIdentityProviderConnectionSuccessResponse struct {
	SuccessResponse
	Data CreateIdentityProviderConnectionResponse `json:"data"`
}
type CreateIdentityProviderConnectionErrorResponse struct {
	ErrorResponse
}

// IdentityProviderConnectionPatch changes a connection: only the fields that
// are set. The name never changes (synced teams name the connection by it).
// ClientSecret replaces the stored secret.
type IdentityProviderConnectionPatch struct {
	Issuer       *string                        `json:"issuer,omitempty"`
	ClientId     *string                        `json:"clientId,omitempty"`
	ClientSecret *string                        `json:"clientSecret,omitempty"`
	Scopes       *[]string                      `json:"scopes,omitempty"`
	Claims       *models.IdentityProviderClaims `json:"claims,omitempty"`
	JoinOnSignIn *bool                          `json:"joinOnSignIn,omitempty"`
	// Provisioning changes how SCIM brings people in; the connection's
	// waiting people follow, in the background (ScimWaiting says how many).
	Provisioning *models.IdentityProviderProvisioning `json:"provisioning,omitempty"`
	Enabled      *bool                                `json:"enabled,omitempty"`
}

// IsEmpty reports whether the patch changes nothing.
func (p IdentityProviderConnectionPatch) IsEmpty() bool {
	return p.Issuer == nil && p.ClientId == nil && p.ClientSecret == nil && p.Scopes == nil &&
		p.Claims == nil && p.JoinOnSignIn == nil && p.Provisioning == nil && p.Enabled == nil
}

// UpdateIdentityProviderConnection changes a connection.
// @Router /identity-providers/{id} [patch]
type UpdateIdentityProviderConnectionRequest struct {
	Connection IdentityProviderConnectionPatch `json:"connection"`
}
type UpdateIdentityProviderConnectionResponse struct {
	Connection IdentityProviderConnectionDetails `json:"connection"`
}
type UpdateIdentityProviderConnectionSuccessResponse struct {
	SuccessResponse
	Data UpdateIdentityProviderConnectionResponse `json:"data"`
}
type UpdateIdentityProviderConnectionErrorResponse struct {
	ErrorResponse
}

// DeleteIdentityProviderConnection removes a connection and its account
// links. Refused (IdentityProviderInUse) while synced teams name it.
// @Router /identity-providers/{id} [delete]
type DeleteIdentityProviderConnectionRequest struct{}
type DeleteIdentityProviderConnectionResponse struct{}
type DeleteIdentityProviderConnectionSuccessResponse struct {
	SuccessResponse
	Data DeleteIdentityProviderConnectionResponse `json:"data"`
}
type DeleteIdentityProviderConnectionErrorResponse struct {
	ErrorResponse
}

// IdentityProviderIssuerCheckKey names one step of an issuer check, in the
// order sign-in needs them.
type IdentityProviderIssuerCheckKey string

const (
	// IssuerCheckDiscovery: <issuer>/.well-known/openid-configuration
	// answers 200 with a discovery document.
	IssuerCheckDiscovery IdentityProviderIssuerCheckKey = "discovery"
	// IssuerCheckIssuer: the document's issuer is exactly the issuer given
	// (sign-in compares them exactly).
	IssuerCheckIssuer IdentityProviderIssuerCheckKey = "issuer"
	// IssuerCheckEndpoints: the document names the authorization and token
	// endpoints and the signing keys.
	IssuerCheckEndpoints IdentityProviderIssuerCheckKey = "endpoints"
	// IssuerCheckCodeFlow: the provider supports the authorization code flow
	// (and PKCE with S256 when it lists its methods), as Hub signs in.
	IssuerCheckCodeFlow IdentityProviderIssuerCheckKey = "codeFlow"
	// IssuerCheckKeys: the signing keys can be fetched and hold at least one
	// key.
	IssuerCheckKeys IdentityProviderIssuerCheckKey = "keys"
)

// IdentityProviderIssuerCheck is one step's outcome. A step after a failed
// one that needs it is not run and not listed.
type IdentityProviderIssuerCheck struct {
	Key    IdentityProviderIssuerCheckKey `json:"key"`
	Passed bool                           `json:"passed"`
	// Detail says what Hub found, for example the HTTP status or the
	// provider's own issuer.
	Detail string `json:"detail,omitempty"`
	// Hint says what to change, when Hub can tell.
	Hint string `json:"hint,omitempty"`
}

// CheckIdentityProviderIssuer checks a connection the way sign-in uses it,
// before or after it is saved, when the owner asks: it fetches the discovery
// document, compares its issuer and fetches the signing keys, then, with a
// client ID and secret, asks the token endpoint whether it accepts them.
// @Router /identity-providers/check [post]
type CheckIdentityProviderIssuerRequest struct {
	Issuer string `json:"issuer"`
	// ClientId and ClientSecret are the form's; with neither, only the
	// issuer is checked.
	ClientId     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	// ConnectionId names the saved connection being edited: an empty
	// ClientSecret then means its stored secret.
	ConnectionId string `json:"connectionId,omitempty"`
}
type CheckIdentityProviderIssuerResponse struct {
	Issuer string `json:"issuer"`
	// DiscoveryUrl is the address sign-in fetches first.
	DiscoveryUrl string `json:"discoveryUrl"`
	// Ok: every issuer step passed, so sign-in can reach the provider with
	// this issuer. The redirect URI is checked only by a sign-in.
	Ok     bool                          `json:"ok"`
	Checks []IdentityProviderIssuerCheck `json:"checks"`
	// AuthorizationEndpoint is where sign-in sends the browser, once found.
	AuthorizationEndpoint string `json:"authorizationEndpoint,omitempty"`
	// Credentials is what the token endpoint made of the client ID and
	// secret: nil when the request had none, or the issuer steps failed.
	Credentials *models.IdentityProviderCredentialsCheck `json:"credentials,omitempty"`
}
type CheckIdentityProviderIssuerSuccessResponse struct {
	SuccessResponse
	Data CheckIdentityProviderIssuerResponse `json:"data"`
}
type CheckIdentityProviderIssuerErrorResponse struct {
	ErrorResponse
}

// ---------- Request / Response DTOs (what a connection's SCIM provisioned) ----------
//
// Read-only views for the connection's owner (decision 8): the people and
// groups the provider sent and what became of each in Hub. Same rule as the
// other identity provider routes.

// IdentityProviderScimUserState says what became of a person the provider
// sent, worked out from their SCIM record, their membership and their
// invitation.
type IdentityProviderScimUserState string

const (
	// ScimUserJoined: linked, with an active membership.
	ScimUserJoined IdentityProviderScimUserState = "joined"
	// ScimUserInvited: not linked, active, with an open invitation.
	ScimUserInvited IdentityProviderScimUserState = "invited"
	// ScimUserAwaitingSignIn: not linked, active, and the connection's
	// provisioning is signIn: they join by signing in.
	ScimUserAwaitingSignIn IdentityProviderScimUserState = "awaitingSignIn"
	// ScimUserInvitationExpired: not linked, active, with an address, but
	// no open invitation (it lapsed, was revoked or was never sent).
	ScimUserInvitationExpired IdentityProviderScimUserState = "invitationExpired"
	// ScimUserNoEmail: not linked, active, without an address to invite.
	ScimUserNoEmail IdentityProviderScimUserState = "noEmail"
	// ScimUserMemberLimit: linked, active, without a membership: the
	// organisation's member limit was reached.
	ScimUserMemberLimit IdentityProviderScimUserState = "memberLimit"
	// ScimUserDeactivated: linked, inactive, membership suspended.
	ScimUserDeactivated IdentityProviderScimUserState = "deactivated"
	// ScimUserSuspendedInHub: linked, active, but a person in Hub
	// suspended the membership.
	ScimUserSuspendedInHub IdentityProviderScimUserState = "suspendedInHub"
	// ScimUserRemovedInHub: linked, active, but a person in Hub removed the
	// membership.
	ScimUserRemovedInHub IdentityProviderScimUserState = "removedInHub"
	// ScimUserInactive: not linked and inactive.
	ScimUserInactive IdentityProviderScimUserState = "inactive"
)

// IdentityProviderScimUserStates lists every state, in the order clients
// show them.
var IdentityProviderScimUserStates = []IdentityProviderScimUserState{
	ScimUserJoined, ScimUserInvited, ScimUserAwaitingSignIn, ScimUserInvitationExpired, ScimUserNoEmail,
	ScimUserMemberLimit, ScimUserDeactivated, ScimUserSuspendedInHub, ScimUserRemovedInHub, ScimUserInactive,
}

// IdentityProviderScimUserView is a person the provider sent, with what
// became of them.
type IdentityProviderScimUserView struct {
	Id          string                        `json:"id"`
	UserName    string                        `json:"userName"`
	Email       string                        `json:"email,omitempty"`
	DisplayName string                        `json:"displayName,omitempty"`
	ExternalId  string                        `json:"externalId,omitempty"`
	Active      bool                          `json:"active"`
	State       IdentityProviderScimUserState `json:"state"`
	// InvitationExpiresAt is the end of the person's invitation, open or
	// lapsed, when it is known.
	InvitationExpiresAt *time.Time `json:"invitationExpiresAt,omitempty"`
	UpdatedAt           *time.Time `json:"updatedAt,omitempty"`
}

// ListIdentityProviderScimUsers lists the people the connection's SCIM
// provisioned. Query: state (comma-separated states, empty for all), search
// (part of the user name, address or display name, ignoring case), limit
// and cursor.
// @Router /identity-providers/{id}/scim/users [get]
type ListIdentityProviderScimUsersRequest struct {
	State  string `json:"state,omitempty" form:"state"`
	Search string `json:"search,omitempty" form:"search"`
	Limit  int64  `json:"limit,omitempty" form:"limit"`
	Cursor string `json:"cursor,omitempty" form:"cursor"`
}
type ListIdentityProviderScimUsersResponse struct {
	Users []IdentityProviderScimUserView `json:"users"`
	// Counts holds how many of the connection's people are in each state,
	// whatever the state and search asked; states nobody is in are left
	// out.
	Counts     map[IdentityProviderScimUserState]int `json:"counts"`
	Pagination CursorPagination                      `json:"pagination"`
}
type ListIdentityProviderScimUsersSuccessResponse struct {
	SuccessResponse
	Data ListIdentityProviderScimUsersResponse `json:"data"`
}
type ListIdentityProviderScimUsersErrorResponse struct {
	ErrorResponse
}

// IdentityProviderScimGroupTeam is the synced team that follows a group.
type IdentityProviderScimGroupTeam struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

// IdentityProviderScimGroupView is a group the provider sent.
type IdentityProviderScimGroupView struct {
	Id          string `json:"id"`
	ExternalId  string `json:"externalId,omitempty"`
	DisplayName string `json:"displayName"`
	Members     int    `json:"members"`
	// JoinedMembers counts the members whose SCIM record is linked to an
	// account.
	JoinedMembers int `json:"joinedMembers"`
	// Team is the synced team naming the connection whose externalGroupId
	// is the group's key (models.IdentityProviderScimGroup.GroupKey).
	Team *IdentityProviderScimGroupTeam `json:"team,omitempty"`
}

// ListIdentityProviderScimGroups lists the groups the connection's SCIM
// provisioned. Query: search (part of the display name, ignoring case),
// limit and cursor.
// @Router /identity-providers/{id}/scim/groups [get]
type ListIdentityProviderScimGroupsRequest struct {
	Search string `json:"search,omitempty" form:"search"`
	Limit  int64  `json:"limit,omitempty" form:"limit"`
	Cursor string `json:"cursor,omitempty" form:"cursor"`
}
type ListIdentityProviderScimGroupsResponse struct {
	Groups     []IdentityProviderScimGroupView `json:"groups"`
	Pagination CursorPagination                `json:"pagination"`
}
type ListIdentityProviderScimGroupsSuccessResponse struct {
	SuccessResponse
	Data ListIdentityProviderScimGroupsResponse `json:"data"`
}
type ListIdentityProviderScimGroupsErrorResponse struct {
	ErrorResponse
}

// ---------- Request / Response DTOs (test sign-in) ----------
//
// A test sign-in runs a connection's real sign-in in the owner's browser,
// with its client and redirect URI, and reports each step instead of
// signing anyone in: nothing is linked, created or accepted. It works on a
// disabled connection too, so an owner can test before enabling it.

// IdentityProviderTestStepKey names one step of a test sign-in.
type IdentityProviderTestStepKey string

const (
	// TestStepAuthorization: the provider accepted the client id and the
	// redirect URI and sent the browser back with a code. A provider that
	// refuses them often shows its own error page instead of coming back.
	TestStepAuthorization IdentityProviderTestStepKey = "authorization"
	// TestStepExchange: the token endpoint exchanged the code, so the client
	// secret is accepted.
	TestStepExchange IdentityProviderTestStepKey = "exchange"
	// TestStepIdToken: the ID token is signed by the provider, for this
	// client, and carries the sign-in's nonce.
	TestStepIdToken IdentityProviderTestStepKey = "idToken"
	// TestStepSubject: the token carries the connection's subject claim.
	TestStepSubject IdentityProviderTestStepKey = "subject"
	// TestStepEmail: the token carries the email claim, not marked
	// unverified.
	TestStepEmail IdentityProviderTestStepKey = "email"
	// TestStepGroups: the token carries the groups claim, as ids.
	TestStepGroups IdentityProviderTestStepKey = "groups"
	// TestStepScim: the connection's SCIM lists the person under the
	// subject the sign-in returned (only with SCIM).
	TestStepScim IdentityProviderTestStepKey = "scim"
)

// IdentityProviderTestStepStatus is a step's outcome. A warning lets people
// sign in but leaves something out (groups, SCIM).
type IdentityProviderTestStepStatus string

const (
	TestStepPassed  IdentityProviderTestStepStatus = "passed"
	TestStepWarning IdentityProviderTestStepStatus = "warning"
	TestStepFailed  IdentityProviderTestStepStatus = "failed"
)

// IdentityProviderTestStep is one step's outcome. Steps after a failed one
// that needs it are not run and not listed.
type IdentityProviderTestStep struct {
	Key    IdentityProviderTestStepKey    `json:"key"`
	Status IdentityProviderTestStepStatus `json:"status"`
	// Reason says why, as a code for clients to translate: for example
	// invalid_client, claim_missing, not_verified, names, overage,
	// not_listed or other_external_id. Empty when the step passed plainly.
	Reason string `json:"reason,omitempty"`
	// Detail is what the provider or Hub said, as is: an OAuth error
	// description, or the external id SCIM has for the person.
	Detail string `json:"detail,omitempty"`
}

// IdentityProviderTestClaims is what the ID token said, as the connection
// reads it.
type IdentityProviderTestClaims struct {
	// Names lists the claims the token carries, sorted.
	Names        []string `json:"names"`
	SubjectClaim string   `json:"subjectClaim"`
	Subject      string   `json:"subject,omitempty"`
	EmailClaim   string   `json:"emailClaim"`
	Email        string   `json:"email,omitempty"`
	// EmailVerified is the token's email_verified, absent when it has none.
	EmailVerified *bool  `json:"emailVerified,omitempty"`
	GroupsClaim   string `json:"groupsClaim"`
	// Groups are the first groups the token lists (at most 20), and
	// GroupsCount how many it lists.
	Groups      []string `json:"groups,omitempty"`
	GroupsCount int      `json:"groupsCount"`
}

// IdentityProviderTestSignInState says whether the test finished.
type IdentityProviderTestSignInState string

const (
	// TestSignInWaiting: the browser has not come back from the provider.
	TestSignInWaiting IdentityProviderTestSignInState = "waiting"
	// TestSignInFinished: the browser came back; Steps say how far it got.
	TestSignInFinished IdentityProviderTestSignInState = "finished"
)

// IdentityProviderTestSignIn is a test sign-in as its owner reads it.
type IdentityProviderTestSignIn struct {
	State      IdentityProviderTestSignInState `json:"state"`
	FinishedAt *time.Time                      `json:"finishedAt,omitempty"`
	// Ok: every step passed or warned, so people can sign in through the
	// connection as it is configured.
	Ok     bool                        `json:"ok"`
	Steps  []IdentityProviderTestStep  `json:"steps"`
	Claims *IdentityProviderTestClaims `json:"claims,omitempty"`
}

// CreateIdentityProviderTestSignIn prepares a test sign-in through the
// connection for the calling owner. Open StartUrl in a browser window: it
// goes to the provider, comes back to Hub's callback and ends on the
// frontend's /login/organisation/test page. Then read the result with
// TestId. It expires with ExpiresAt.
// @Router /identity-providers/{id}/test-sign-in [post]
type CreateIdentityProviderTestSignInRequest struct{}
type CreateIdentityProviderTestSignInResponse struct {
	StartUrl  string    `json:"startUrl"`
	TestId    string    `json:"testId"`
	ExpiresAt time.Time `json:"expiresAt"`
}
type CreateIdentityProviderTestSignInSuccessResponse struct {
	SuccessResponse
	Data CreateIdentityProviderTestSignInResponse `json:"data"`
}
type CreateIdentityProviderTestSignInErrorResponse struct {
	ErrorResponse
}

// GetIdentityProviderTestSignIn reads a test sign-in the caller started.
// @Router /identity-providers/{id}/test-sign-in/{testId} [get]
type GetIdentityProviderTestSignInRequest struct{}
type GetIdentityProviderTestSignInResponse struct {
	Test IdentityProviderTestSignIn `json:"test"`
}
type GetIdentityProviderTestSignInSuccessResponse struct {
	SuccessResponse
	Data GetIdentityProviderTestSignInResponse `json:"data"`
}
type GetIdentityProviderTestSignInErrorResponse struct {
	ErrorResponse
}

// UpdateIdentityProviderPolicy sets the organisation's sign-in policy. With
// SignInRequired, a member linked to one of the organisation's connections
// works in the organisation only in a session started through one of them:
// their password or passkey session, and their access tokens, are refused
// there with error_code ORGANISATION_SIGN_IN_REQUIRED (other organisations
// and their own account are not affected). Owners are exempt, as the way in
// when the provider fails. Requiring it needs an enabled connection
// (identity_provider_policy_no_connection). Owner-only
// (organisation.manageIdentityProvider).
// @Router /identity-providers/policy [put]
type UpdateIdentityProviderPolicyRequest struct {
	SignInRequired bool `json:"signInRequired"`
}
type UpdateIdentityProviderPolicyResponse struct {
	SignInRequired bool `json:"signInRequired"`
}
type UpdateIdentityProviderPolicySuccessResponse struct {
	SuccessResponse
	Data UpdateIdentityProviderPolicyResponse `json:"data"`
}
type UpdateIdentityProviderPolicyErrorResponse struct {
	ErrorResponse
}

// GetIdentityProviderPolicy returns the organisation's sign-in policy and
// whom requiring it holds, so an owner sees the effect before turning it on.
// Owner-only (organisation.manageIdentityProvider).
// @Router /identity-providers/policy [get]
type GetIdentityProviderPolicyRequest struct{}
type GetIdentityProviderPolicyResponse struct {
	SignInRequired bool                         `json:"signInRequired"`
	Impact         IdentityProviderPolicyImpact `json:"impact"`
}
type GetIdentityProviderPolicySuccessResponse struct {
	SuccessResponse
	Data GetIdentityProviderPolicyResponse `json:"data"`
}
type GetIdentityProviderPolicyErrorResponse struct {
	ErrorResponse
}

// IdentityProviderPolicyImpact counts the organisation's active members by
// what the sign-in policy does to them.
type IdentityProviderPolicyImpact struct {
	// Held are the members, not owners, linked to an enabled connection:
	// with the policy they work in the organisation only in a session
	// started through one.
	Held int64 `json:"held"`
	// AccessTokens are the access tokens the held members created in the
	// organisation, which the policy refuses.
	AccessTokens int64 `json:"accessTokens"`
	// Owners are the owners linked to an enabled connection: exempt, they
	// keep every way in.
	Owners int64 `json:"owners"`
	// NotLinked are the members linked to no enabled connection: the policy
	// does not change how they sign in.
	NotLinked int64 `json:"notLinked"`
}
