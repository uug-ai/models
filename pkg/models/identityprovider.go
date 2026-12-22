package models

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Identity provider connections (RBAC spec 4.16): an organisation connects
// its own identity provider. Its people sign in through it, become members
// on their first sign-in, and their provider groups decide which of the
// organisation's synced teams they are in. The identity provider decides who
// is in a team; Hub decides what the team may do.
//
// A connection is reached through its organisation, never through an email
// domain: the organisation's Slug is its sign-in name (the sign-in link, and
// on multi-tenant deployments the subdomain and the Domain field). Because a
// connection can then name any address, a person proves their email once
// before Hub links an account to the connection or creates one.

// PermissionOrganisationManageIdentityProvider manages the organisation's
// identity provider connections: who may join it and how. Owner-only and
// tenant-wide; never an access token scope.
const PermissionOrganisationManageIdentityProvider Permission = "organisation.manageIdentityProvider"

var identityProviderPermissions = []Permission{
	PermissionOrganisationManageIdentityProvider,
}

// IdentityProviderPermissions returns the canonical identity provider
// permission catalog.
func IdentityProviderPermissions() []Permission {
	return append([]Permission(nil), identityProviderPermissions...)
}

// ErrIdentityProviderInvalid wraps every validation error of a connection or
// an identity link.
var ErrIdentityProviderInvalid = errors.New("invalid identity provider connection")

// IdentityProviderProtocol is how Hub talks to the provider.
type IdentityProviderProtocol string

const (
	// IdentityProviderProtocolOIDC is OpenID Connect. SAML may follow on the
	// same connection.
	IdentityProviderProtocolOIDC IdentityProviderProtocol = "oidc"
)

// Default claim names of an OpenID Connect ID token.
const (
	DefaultSubjectClaim = "sub"
	DefaultEmailClaim   = "email"
	DefaultGroupsClaim  = "groups"
)

// IdentityProviderProvisioning is how a connection's SCIM brings in people
// who have not joined (RBAC spec 4.16, decision 10). Everything SCIM does to
// linked people is the same in every mode, and an active person SCIM lists
// counts as invited at their first sign-in in every mode.
type IdentityProviderProvisioning string

const (
	// ProvisioningInvite (the default) emails an invitation from the
	// connection; it leads through the provider.
	ProvisioningInvite IdentityProviderProvisioning = "invite"
	// ProvisioningSignIn sends nothing: the record waits for the person's
	// first sign-in through the connection, which creates or links the
	// account.
	ProvisioningSignIn IdentityProviderProvisioning = "signIn"
	// ProvisioningAccount creates the account, its link, the membership and
	// the synced teams at once, for an address on a verified domain
	// (decision 11); anyone else is invited.
	ProvisioningAccount IdentityProviderProvisioning = "account"
)

// Valid reports whether the mode is one of the three. Empty is not: a stored
// connection without one reads as invite (Mode).
func (p IdentityProviderProvisioning) Valid() bool {
	switch p {
	case ProvisioningInvite, ProvisioningSignIn, ProvisioningAccount:
		return true
	}
	return false
}

// IdentityProviderClaims names the claims Hub reads from the provider's
// token. An empty name means the default.
type IdentityProviderClaims struct {
	// Subject identifies the person at the provider; it never changes.
	Subject string `json:"subject,omitempty" bson:"subject,omitempty"`
	Email   string `json:"email,omitempty" bson:"email,omitempty"`
	// Groups lists the ids of the person's groups, never display names:
	// each is matched to a synced team's identityProvider.externalGroupId.
	Groups string `json:"groups,omitempty" bson:"groups,omitempty"`
}

// SubjectClaim, EmailClaim and GroupsClaim return the claim to read.
func (c IdentityProviderClaims) SubjectClaim() string {
	return orDefault(c.Subject, DefaultSubjectClaim)
}

func (c IdentityProviderClaims) EmailClaim() string {
	return orDefault(c.Email, DefaultEmailClaim)
}

func (c IdentityProviderClaims) GroupsClaim() string {
	return orDefault(c.Groups, DefaultGroupsClaim)
}

func orDefault(value, fallback string) string {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}

// IdentityProviderConnection is an organisation's identity provider (RBAC
// spec 4.16), stored in identity_provider_connections. Only an owner manages
// it (PermissionOrganisationManageIdentityProvider).
type IdentityProviderConnection struct {
	Id             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrganisationId primitive.ObjectID `json:"organisationId" bson:"organisationId"`
	// Name identifies the connection in its organisation, and is what a
	// synced team names in identityProvider.provider. It never changes once
	// created, so the teams keep pointing at it.
	Name     string                   `json:"name" bson:"name"`
	Protocol IdentityProviderProtocol `json:"protocol" bson:"protocol"`

	// OpenID Connect.
	Issuer   string `json:"issuer" bson:"issuer"`
	ClientId string `json:"clientId" bson:"clientId"`
	// ClientSecret is write-only: stored, never sent (json "-"). Responses
	// say whether one is set.
	ClientSecret string   `json:"-" bson:"clientSecret,omitempty"`
	Scopes       []string `json:"scopes,omitempty" bson:"scopes,omitempty"`

	Claims IdentityProviderClaims `json:"claims" bson:"claims"`
	// JoinOnSignIn lets a first sign-in create the account and the
	// membership. Off (the default), sign-in links existing accounts and
	// adds memberships only; new people need an invitation.
	JoinOnSignIn bool `json:"joinOnSignIn" bson:"joinOnSignIn"`
	// Provisioning is how SCIM brings in people who have not joined
	// (decision 10). Absent on connections stored before it: invite
	// (ProvisioningMode).
	Provisioning IdentityProviderProvisioning `json:"provisioning,omitempty" bson:"provisioning,omitempty"`
	Enabled      bool                         `json:"enabled" bson:"enabled"`
	// Scim is the connection's SCIM provisioning, nil while it has none.
	Scim *IdentityProviderScim `json:"scim,omitempty" bson:"scim,omitempty"`
	// Credentials is the last check of the client ID and secret at the
	// provider's token endpoint; nil until the first.
	Credentials *IdentityProviderCredentialsCheck `json:"credentials,omitempty" bson:"credentials,omitempty"`
	// LastTest is the last test sign-in an owner finished through the
	// connection, with the settings it has now. It is null until the first,
	// and again after the issuer, client, scopes or claims change: the json
	// has no omitempty, so clients tell "not tested" (null) from an API that
	// does not record it (absent).
	LastTest *IdentityProviderLastTest `json:"lastTest" bson:"lastTest,omitempty"`
	Audit    Audit                     `json:"audit" bson:"audit"`
}

// IdentityProviderLastTest is the outcome of a test sign-in
// (IdentityProviderConnection.LastTest).
type IdentityProviderLastTest struct {
	At time.Time `json:"at" bson:"at"`
	// Ok: no step failed. Warnings (no groups, SCIM has not sent the person)
	// still count as a sign-in that works.
	Ok bool `json:"ok" bson:"ok"`
	// By is the id of the owner who ran it.
	By string `json:"by,omitempty" bson:"by,omitempty"`
}

// IdentityProviderCredentialsResult is what the provider made of the
// connection's client ID and secret.
type IdentityProviderCredentialsResult string

const (
	// CredentialsAccepted: the provider authenticated the client.
	CredentialsAccepted IdentityProviderCredentialsResult = "accepted"
	// CredentialsRejected: the provider refused the client ID or secret
	// (invalid_client, unauthorized_client, or 401 without a code), for
	// example because the secret expired.
	CredentialsRejected IdentityProviderCredentialsResult = "rejected"
	// CredentialsUnknown: the provider could not be reached, or answered in
	// a way that says nothing about the client.
	CredentialsUnknown IdentityProviderCredentialsResult = "unknown"
)

// IdentityProviderCredentialsSource is what produced a credentials check.
type IdentityProviderCredentialsSource string

const (
	// CredentialsSourceProbe: an owner's connection check exchanged an
	// invalid code with the real client ID and secret; a provider answers
	// invalid_grant only once it has authenticated the client.
	CredentialsSourceProbe IdentityProviderCredentialsSource = "probe"
	// CredentialsSourceSignIn: a sign-in's code exchange (a person's, or an
	// owner's test).
	CredentialsSourceSignIn IdentityProviderCredentialsSource = "signIn"
)

// IdentityProviderCredentialsCheck is one check of a connection's client ID
// and secret.
type IdentityProviderCredentialsCheck struct {
	CheckedAt time.Time                         `json:"checkedAt" bson:"checkedAt"`
	Result    IdentityProviderCredentialsResult `json:"result" bson:"result"`
	Source    IdentityProviderCredentialsSource `json:"source" bson:"source"`
	// Reason is the provider's OAuth error code (invalid_client,
	// invalid_grant...), or provider_unreachable.
	Reason string `json:"reason,omitempty" bson:"reason,omitempty"`
	// Detail is the provider's own description, at most 300 characters.
	Detail string `json:"detail,omitempty" bson:"detail,omitempty"`
}

// IdentityProviderScim is a connection's SCIM provisioning (RBAC spec 4.16,
// decision 8): the provider calls Hub's SCIM API with a bearer token an
// owner generated. Only the token's hash is stored; the token is shown once.
type IdentityProviderScim struct {
	TokenHash string    `json:"-" bson:"tokenHash"`
	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
	CreatedBy string    `json:"createdBy,omitempty" bson:"createdBy,omitempty"`
	// LastUsedAt is when the provider last made an authenticated request
	// with the token, recorded at most about once a minute. It is null until
	// the first request: the json has no omitempty, so clients tell "never
	// used" (null) from an API that does not record it (absent).
	LastUsedAt *time.Time `json:"lastUsedAt" bson:"lastUsedAt,omitempty"`
	// SubjectMismatch is the last sign-in through the connection that SCIM
	// could not recognise: SCIM lists the person, but under an external id
	// other than the subject the sign-in returned. Until the provider sends
	// the subject claim's value as the external id, SCIM cannot reach these
	// people. Nil while there is none; a sign-in SCIM recognises, or a change
	// of the subject claim, clears it.
	SubjectMismatch *IdentityProviderScimSubjectMismatch `json:"subjectMismatch,omitempty" bson:"subjectMismatch,omitempty"`
}

// IdentityProviderScimSubjectMismatch describes a sign-in SCIM could not
// recognise (IdentityProviderScim.SubjectMismatch).
type IdentityProviderScimSubjectMismatch struct {
	At time.Time `json:"at" bson:"at"`
	// Email is the address SCIM recorded for the person.
	Email string `json:"email,omitempty" bson:"email,omitempty"`
	// SubjectClaim is the claim the sign-in read, and Subject its value.
	SubjectClaim string `json:"subjectClaim" bson:"subjectClaim"`
	Subject      string `json:"subject" bson:"subject"`
	// ExternalId is what SCIM sent for the person; empty when it sent none.
	ExternalId string `json:"externalId,omitempty" bson:"externalId,omitempty"`
}

// ProvisioningMode is the connection's provisioning: invite when none is
// stored.
func (c IdentityProviderConnection) ProvisioningMode() IdentityProviderProvisioning {
	if c.Provisioning == "" {
		return ProvisioningInvite
	}
	return c.Provisioning
}

// Validate checks the connection's own fields: a name, OpenID Connect with
// an https issuer (http only on a loopback host) and a client id, valid
// claim names, and a known provisioning mode (or none).
func (c IdentityProviderConnection) Validate() error {
	name := strings.TrimSpace(c.Name)
	if name == "" || len(name) > 64 || name != c.Name {
		return fmt.Errorf("%w: a name of 1 to 64 characters without surrounding spaces", ErrIdentityProviderInvalid)
	}
	if c.Protocol != IdentityProviderProtocolOIDC {
		return fmt.Errorf("%w: protocol %q", ErrIdentityProviderInvalid, c.Protocol)
	}
	if err := validateIssuer(c.Issuer); err != nil {
		return err
	}
	if strings.TrimSpace(c.ClientId) == "" {
		return fmt.Errorf("%w: client id", ErrIdentityProviderInvalid)
	}
	for _, claim := range []string{c.Claims.Subject, c.Claims.Email, c.Claims.Groups} {
		if claim != strings.TrimSpace(claim) || strings.ContainsAny(claim, " \t\n") {
			return fmt.Errorf("%w: claim name %q", ErrIdentityProviderInvalid, claim)
		}
	}
	if c.Provisioning != "" && !c.Provisioning.Valid() {
		return fmt.Errorf("%w: provisioning %q (invite, signIn or account)", ErrIdentityProviderInvalid, c.Provisioning)
	}
	return nil
}

// ValidateIdentityProviderIssuer checks an issuer as Validate does: an
// absolute URL without credentials, query or fragment, https (http only on a
// loopback host).
func ValidateIdentityProviderIssuer(issuer string) error {
	return validateIssuer(issuer)
}

func validateIssuer(issuer string) error {
	parsed, err := url.Parse(issuer)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("%w: issuer %q", ErrIdentityProviderInvalid, issuer)
	}
	host := parsed.Hostname()
	loopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && loopback) {
		return fmt.Errorf("%w: issuer %q must use https", ErrIdentityProviderInvalid, issuer)
	}
	return nil
}

// IdentityLink ties a Hub account to a person at an identity provider
// connection (RBAC spec 4.16), stored in identity_links: one per
// (connection, subject), at most one per (connection, user). Sign-in finds
// the account through it.
type IdentityLink struct {
	Id             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserId         primitive.ObjectID `json:"userId" bson:"userId"`
	OrganisationId primitive.ObjectID `json:"organisationId" bson:"organisationId"`
	ConnectionId   primitive.ObjectID `json:"connectionId" bson:"connectionId"`
	// Subject is the provider's stable id of the person (the subject claim).
	Subject string `json:"subject" bson:"subject"`
	// Email is the address the provider sent when the link was made, which
	// the person proved before the link was made.
	Email    string    `json:"email" bson:"email"`
	LinkedAt time.Time `json:"linkedAt" bson:"linkedAt"`
	// AccountCreated: the connection created the account (SCIM, or a first
	// sign-in), so its names follow what SCIM sends. An account that
	// existed before keeps its own.
	AccountCreated bool  `json:"accountCreated,omitempty" bson:"accountCreated,omitempty"`
	Audit          Audit `json:"audit" bson:"audit"`
}

// Validate checks that the link names an account, a connection of an
// organisation and a subject.
func (l IdentityLink) Validate() error {
	if l.UserId.IsZero() || l.OrganisationId.IsZero() || l.ConnectionId.IsZero() || strings.TrimSpace(l.Subject) == "" {
		return fmt.Errorf("%w: a link needs a user, an organisation, a connection and a subject", ErrIdentityProviderInvalid)
	}
	return nil
}
