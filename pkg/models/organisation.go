package models

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Granting or revoking the Owner role and changing the primary owner are not
// permissions: only owners can do them (see RoleKeyOwner and
// Organisation.OwnerId).
const (
	PermissionOrganisationRead   Permission = "organisation.read"
	PermissionOrganisationUpdate Permission = "organisation.update"
)

var organisationPermissions = []Permission{
	PermissionOrganisationRead,
	PermissionOrganisationUpdate,
}

// OrganisationPermissions returns the canonical organisation permission catalog.
func OrganisationPermissions() []Permission {
	return append([]Permission(nil), organisationPermissions...)
}

const (
	PermissionMembersRead   Permission = "members.read"
	PermissionMembersInvite Permission = "members.invite"
	PermissionMembersUpdate Permission = "members.update"
	PermissionMembersRemove Permission = "members.remove"
)

var memberPermissions = []Permission{
	PermissionMembersRead,
	PermissionMembersInvite,
	PermissionMembersUpdate,
	PermissionMembersRemove,
}

// MemberPermissions returns the canonical organisation member permission catalog.
func MemberPermissions() []Permission {
	return append([]Permission(nil), memberPermissions...)
}

// Organisation represents an organization entity that users can belong to.
type Organisation struct {
	Id   primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name string             `json:"name" bson:"name,omitempty"`
	// Slug is a stable, URL-friendly handle for the organisation (e.g. "acme-corp").
	// It is unique and decoupled from the display Name so it can be used in URLs
	// and references without breaking when the name changes. It is also the
	// organisation's sign-in name (RBAC spec 4.16), taking over a legacy
	// users.domain where exactly one organisation uses it: the sign-in link,
	// and on multi-tenant deployments the subdomain and the Domain field,
	// resolve to the organisation by it.
	Slug        string `json:"slug" bson:"slug,omitempty"`
	Description string `json:"description" bson:"description,omitempty"`
	Domain      string `json:"domain" bson:"domain,omitempty"`
	// Kind says what the organisation is for: a business, or a person's own
	// home or property. Read it with EffectiveKind; a missing kind is business.
	Kind OrganisationKind `json:"kind,omitempty" bson:"kind,omitempty"`
	// OwnerId is the primary owner: the accountable contact for billing and
	// the contract. Ownership itself is the Owner role (RoleKeyOwner), which
	// several members can hold; the primary owner must always hold it.
	// Changing the primary owner moves this field to another current owner.
	OwnerId  primitive.ObjectID   `json:"ownerId" bson:"ownerId,omitempty"`
	Settings OrganisationSettings `json:"settings" bson:"settings"`
	IsActive bool                 `json:"isActive" bson:"isActive"`
	// IdentityProviderSignInRequired is the organisation's sign-in policy:
	// set, a member linked to one of its identity provider connections
	// works in it only in a session started through one of them; owners are
	// exempt (RBAC spec 4.16).
	IdentityProviderSignInRequired bool `json:"identityProviderSignInRequired,omitempty" bson:"identityProviderSignInRequired,omitempty"`
	// AuthorizationMode says which data decides access in this organisation:
	// legacy (unset), shadow or rbac. Read it with EffectiveAuthorizationMode.
	AuthorizationMode AuthorizationMode `json:"authorizationMode,omitempty" bson:"authorizationMode,omitempty"`
	// Deactivation is the lock on the organisation: set while it is waiting
	// for deletion, absent otherwise. It closes the organisation to every
	// member; their accounts and other organisations are not affected.
	Deactivation *Deactivation `json:"deactivation,omitempty" bson:"deactivation,omitempty"`
	// SubscriptionMode says whether the organisation uses legacy
	// subscriptions (unset) or plans and organisation subscriptions. Read it
	// with EffectiveSubscriptionMode.
	SubscriptionMode SubscriptionMode `json:"subscriptionMode,omitempty" bson:"subscriptionMode,omitempty"`

	// Company Details
	Company CompanyDetails `json:"company" bson:"company"`

	// Billing & Subscription
	//
	// Deprecated: the subscription is read from the subscriptions collection
	// (OrganisationEntitlement, GetActiveSubscriptionForOrganisation); this
	// embedded copy is removed once no legacy reader is left.
	Subscription   Subscription `json:"subscription" bson:"subscription"`
	BillingAddress Address      `json:"billingAddress" bson:"billingAddress"`
	// Billing is the organisation's Stripe customer and card summary. It is
	// a projection kept in sync with Stripe; it never holds secrets or full
	// card data.
	Billing *OrganisationBilling `json:"billing,omitempty" bson:"billing,omitempty"`

	Audit Audit `json:"audit" bson:"audit"`
}

// OrganisationBilling is the organisation's billing profile (Stripe billing
// migration spec). Index: unique partial {billing.stripeCustomerId: 1}.
type OrganisationBilling struct {
	// StripeCustomerId is the Stripe customer id (cus_...).
	StripeCustomerId string `json:"stripeCustomerId,omitempty" bson:"stripeCustomerId,omitempty"`
	// DefaultPaymentMethodId is the Stripe payment method id (pm_...), if
	// retained locally.
	DefaultPaymentMethodId string `json:"defaultPaymentMethodId,omitempty" bson:"defaultPaymentMethodId,omitempty"`
	// CardBrand and CardLastFour are a display-only card summary.
	CardBrand    string `json:"cardBrand,omitempty" bson:"cardBrand,omitempty"`
	CardLastFour string `json:"cardLastFour,omitempty" bson:"cardLastFour,omitempty"`
	// UpdatedAt is the latest local projection update.
	UpdatedAt time.Time `json:"updatedAt,omitempty" bson:"updatedAt,omitempty"`
}

// OrganisationKind says what an organisation is for. A business organisation
// has company details (shown on invoices) and financial and technical
// contacts; a personal organisation, for someone's own home or property, has
// neither and its owner is its contact. Access, projects, members and the
// subscription work the same for both.
type OrganisationKind string

const (
	// OrganisationKindBusiness: a company or other organisation. A missing kind
	// is business, which is how every organisation behaved before kinds existed.
	OrganisationKindBusiness OrganisationKind = "business"
	// OrganisationKindPersonal: a person's own organisation, without company
	// details.
	OrganisationKindPersonal OrganisationKind = "personal"
)

// IsValid reports whether the kind is one of the defined kinds. The empty kind
// is valid and means business.
func (k OrganisationKind) IsValid() bool {
	switch k {
	case "", OrganisationKindBusiness, OrganisationKindPersonal:
		return true
	}
	return false
}

// EffectiveKind is the organisation's kind as services apply it: a missing or
// unknown kind is business. ValidateKind rejects unknown values so writers
// never store one.
func (o Organisation) EffectiveKind() OrganisationKind {
	if o.Kind == OrganisationKindPersonal {
		return OrganisationKindPersonal
	}
	return OrganisationKindBusiness
}

// ValidateKind checks that the stored kind is a defined one.
func (o Organisation) ValidateKind() error {
	if !o.Kind.IsValid() {
		return fmt.Errorf("unknown organisation kind %q", o.Kind)
	}
	return nil
}

// SubscriptionMode says, per organisation, which subscription model applies.
// Every check of plans, organisation subscriptions and project keys runs only
// for organisations in plans mode; legacy organisations keep the user
// subscription, user keys and legacy plans.
type SubscriptionMode string

const (
	// SubscriptionModeLegacy: the legacy user subscription and plans apply.
	// A missing mode is legacy.
	SubscriptionModeLegacy SubscriptionMode = "legacy"
	// SubscriptionModePlans: the organisation's subscription, its plan
	// version and the entitlement apply. New organisations are created in
	// this mode once plans are enabled; existing ones move with the
	// migration.
	SubscriptionModePlans SubscriptionMode = "plans"
)

// IsValid reports whether the mode is one of the defined modes. The empty
// mode is valid and means legacy.
func (m SubscriptionMode) IsValid() bool {
	switch m {
	case "", SubscriptionModeLegacy, SubscriptionModePlans:
		return true
	}
	return false
}

// EffectiveSubscriptionMode is the organisation's mode as services apply it:
// a missing or unknown mode is legacy, which is how every organisation
// behaved before modes existed. ValidateSubscriptionMode rejects unknown
// values so writers never store one.
func (o Organisation) EffectiveSubscriptionMode() SubscriptionMode {
	if o.SubscriptionMode == SubscriptionModePlans {
		return SubscriptionModePlans
	}
	return SubscriptionModeLegacy
}

// ValidateSubscriptionMode checks that the stored mode is a defined one.
func (o Organisation) ValidateSubscriptionMode() error {
	if !o.SubscriptionMode.IsValid() {
		return fmt.Errorf("unknown subscription mode %q", o.SubscriptionMode)
	}
	return nil
}

// IsPrimaryOwner reports whether the user is the organisation's primary owner.
// Other members may also hold the Owner role.
func (o Organisation) IsPrimaryOwner(userId primitive.ObjectID) bool {
	return !o.OwnerId.IsZero() && o.OwnerId == userId
}

// CompanyDetails contains the legal and business information for an organisation.
type CompanyDetails struct {
	LegalName          string `json:"legalName" bson:"legalName,omitempty"`                   // Official registered company name
	TradingName        string `json:"tradingName" bson:"tradingName,omitempty"`               // Trading/DBA name if different
	RegistrationNumber string `json:"registrationNumber" bson:"registrationNumber,omitempty"` // Company registration number
	VATNumber          string `json:"vatNumber" bson:"vatNumber,omitempty"`                   // VAT/Tax ID number
	TaxId              string `json:"taxId" bson:"taxId,omitempty"`                           // Alternative tax identifier
	Industry           string `json:"industry" bson:"industry,omitempty"`                     // Industry/sector
	Website            string `json:"website" bson:"website,omitempty"`                       // Company website
	Phone              string `json:"phone" bson:"phone,omitempty"`                           // Main company phone
	Email              string `json:"email" bson:"email,omitempty"`                           // Main company email
	Logo               string `json:"logo" bson:"logo,omitempty"`                             // Company logo URL
}

// Address represents a physical address.
type Address struct {
	StreetNumber string `json:"streetNumber" bson:"streetNumber,omitempty"`
	Street       string `json:"street" bson:"street,omitempty"`
	Street2      string `json:"street2" bson:"street2,omitempty"` // Additional address line
	City         string `json:"city" bson:"city,omitempty"`
	PostalCode   string `json:"postalCode" bson:"postalCode,omitempty"`
	Region       string `json:"region" bson:"region,omitempty"`           // State/Province/Region
	Country      string `json:"country" bson:"country,omitempty"`         // ISO country code
	CountryName  string `json:"countryName" bson:"countryName,omitempty"` // Full country name
}

// Contact represents a contact person with their details.
type Contact struct {
	Name  string `json:"name" bson:"name,omitempty"`
	Email string `json:"email" bson:"email,omitempty"`
	Phone string `json:"phone" bson:"phone,omitempty"`
	Role  string `json:"role" bson:"role,omitempty"` // Job title/role
}

// OrganisationSettings contains configurable settings for an organisation.
type OrganisationSettings struct {
	ForceMFA         bool     `json:"forceMFA" bson:"forceMFA,omitempty"`
	AllowedDomains   []string `json:"allowedDomains" bson:"allowedDomains,omitempty"` // Email domains allowed for membership
	MaxMembers       int      `json:"maxMembers" bson:"maxMembers,omitempty"`
	AllowInvitations bool     `json:"allowInvitations" bson:"allowInvitations,omitempty"`

	// Regional defaults applied across the organisation for display, scheduling
	// and billing.
	Timezone string `json:"timezone" bson:"timezone,omitempty"` // IANA timezone, e.g. "Europe/Brussels"
	Locale   string `json:"locale" bson:"locale,omitempty"`     // BCP-47 locale tag, e.g. "en-US"
	Currency string `json:"currency" bson:"currency,omitempty"` // ISO 4217 currency code, e.g. "EUR"

	// Contacts for different purposes
	FinancialContact Contact `json:"financialContact" bson:"financialContact"` // Billing/finance contact
	TechnicalContact Contact `json:"technicalContact" bson:"technicalContact"` // Technical/support contact
	PrimaryContact   Contact `json:"primaryContact" bson:"primaryContact"`     // Main point of contact
}

// MembershipSource says how a membership was created.
type MembershipSource string

const (
	// MembershipSourceInvitation: the person accepted an invitation.
	MembershipSourceInvitation MembershipSource = "invitation"
	// MembershipSourceOnboarding: the person created the organisation.
	MembershipSourceOnboarding MembershipSource = "onboarding"
	// MembershipSourceMigration: the migration created it from legacy data.
	MembershipSourceMigration MembershipSource = "migration"
	// MembershipSourceIdentityProvider: a first sign-in through the
	// organisation's identity provider created it (RBAC spec 4.16).
	MembershipSourceIdentityProvider MembershipSource = "identityProvider"
)

// MembershipStatus enumerates the lifecycle states of an organisation membership.
type MembershipStatus string

const (
	MembershipStatusPending   MembershipStatus = "pending"   // Invited/awaiting acceptance
	MembershipStatusActive    MembershipStatus = "active"    // Full member
	MembershipStatusSuspended MembershipStatus = "suspended" // Temporarily disabled by an admin
	MembershipStatusRevoked   MembershipStatus = "revoked"   // Access permanently removed
)

// OrganisationUser represents a user's membership in an organisation.
// This is the join table between users and organisations, allowing users
// to belong to multiple organisations. Membership grants nothing by itself:
// access comes from RoleAssignment, and a membership that is not effectively
// active disables all of the member's assignments. There is no separate
// project membership; a member is in a project when they hold an assignment
// there.
type OrganisationUser struct {
	Id             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserId         primitive.ObjectID `json:"userId" bson:"userId,omitempty"`
	OrganisationId primitive.ObjectID `json:"organisationId" bson:"organisationId,omitempty"`
	Status         MembershipStatus   `json:"status" bson:"status,omitempty"`
	InvitedBy      primitive.ObjectID `json:"invitedBy" bson:"invitedBy,omitempty"`
	InvitedAt      time.Time          `json:"invitedAt" bson:"invitedAt,omitempty"`
	JoinedAt       time.Time          `json:"joinedAt" bson:"joinedAt,omitempty"`
	// Source says how the membership was created; absent on memberships
	// created before it was recorded.
	Source MembershipSource `json:"source,omitempty" bson:"source,omitempty"`
	// ExpiresAt optionally bounds the membership in time. It is an overlay on
	// Status: a membership is only effectively active when Status is
	// MembershipStatusActive AND ExpiresAt is unset or in the future.
	ExpiresAt time.Time `json:"expiresAt" bson:"expiresAt,omitempty"`
	// ClosedByConnectionId is the identity provider connection whose SCIM
	// delete closed (revoked) the membership. While it is set, only that
	// connection provisioning the person again, or an invitation from a
	// person in Hub, reopens it: another connection's sign-in, SCIM or
	// invitation does not (RBAC spec 4.16, decision 9).
	ClosedByConnectionId primitive.ObjectID `json:"closedByConnectionId,omitempty" bson:"closedByConnectionId,omitempty"`
	Audit                Audit              `json:"audit" bson:"audit"`
}

// ClosedByConnection returns the identity provider connection whose SCIM
// delete closed the membership, if one did.
func (u OrganisationUser) ClosedByConnection() (primitive.ObjectID, bool) {
	return u.ClosedByConnectionId, u.Status == MembershipStatusRevoked && !u.ClosedByConnectionId.IsZero()
}

// IsExpired reports whether the membership has a set expiry that is in the past.
func (u OrganisationUser) IsExpired() bool {
	return u.isExpiredAt(time.Now())
}

// IsEffectivelyActive reports whether the membership is currently in force:
// its status is active and it has not expired. This is the single source of
// truth consumers should use.
func (u OrganisationUser) IsEffectivelyActive() bool {
	return u.isEffectivelyActiveAt(time.Now())
}

func (u OrganisationUser) isExpiredAt(at time.Time) bool {
	return !u.ExpiresAt.IsZero() && u.ExpiresAt.Before(at)
}

func (u OrganisationUser) isEffectivelyActiveAt(at time.Time) bool {
	return u.Status == MembershipStatusActive && !u.isExpiredAt(at)
}

// InvitationStatus enumerates the lifecycle states of an organisation invitation.
type InvitationStatus string

const (
	InvitationStatusPending  InvitationStatus = "pending"  // Awaiting acceptance
	InvitationStatusAccepted InvitationStatus = "accepted" // Redeemed by the invitee
	InvitationStatusExpired  InvitationStatus = "expired"  // Passed ExpiresAt without acceptance
	InvitationStatusRevoked  InvitationStatus = "revoked"  // Cancelled by an admin
)

// OrganisationInvitation represents a pending invitation to join an organisation.
type OrganisationInvitation struct {
	Id             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrganisationId primitive.ObjectID `json:"organisationId" bson:"organisationId,omitempty"`
	Email          string             `json:"email" bson:"email,omitempty"`
	// Assignments are created together with the membership when the
	// invitation is accepted, each as a RoleAssignment for the invitee with
	// source invitation. They are checked against the inviter's own access
	// when the invitation is created. An invitation without assignments only
	// creates the membership.
	Assignments []InvitationAssignment `json:"assignments" bson:"assignments,omitempty"`
	// TeamIds are the teams the invitee joins when accepting. Only teams
	// whose members are managed in Hub (source manual) can be listed: an
	// identity provider team gets its members from the provider. Joining a
	// team grants its assignments, so the inviter must be able to grant
	// every assignment of each team, as when adding a member directly.
	TeamIds []primitive.ObjectID `json:"teamIds,omitempty" bson:"teamIds,omitempty"`
	// Token is returned once when the invitation is created and never stored;
	// TokenHash (see HashInvitationToken) is what lookups match on.
	Token     string             `json:"token,omitempty" bson:"-"`
	TokenHash string             `json:"-" bson:"tokenHash,omitempty"`
	InvitedBy primitive.ObjectID `json:"invitedBy" bson:"invitedBy,omitempty"`
	Status    InvitationStatus   `json:"status" bson:"status,omitempty"`
	ExpiresAt time.Time          `json:"expiresAt" bson:"expiresAt,omitempty"`
	Audit     Audit              `json:"audit" bson:"audit"`
}

// InvitationAssignment is a RoleAssignment to create when an invitation is
// accepted.
type InvitationAssignment struct {
	RoleId     primitive.ObjectID  `json:"roleId" bson:"roleId,omitempty"`
	Scope      RoleAssignmentScope `json:"scope" bson:"scope"`
	TimeWindow *TimeWindow         `json:"timeWindow,omitempty" bson:"timeWindow,omitempty"`
	ExpiresAt  time.Time           `json:"expiresAt" bson:"expiresAt,omitempty"`
}

// HashInvitationToken returns the stored form of an invitation token.
func HashInvitationToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// OrganisationUserDetails is a helper struct that includes full organisation and role details
type OrganisationUserDetails struct {
	UserId          primitive.ObjectID `json:"userId" bson:"userId,omitempty"`
	Membership      OrganisationUser   `json:"membership" bson:"membership,omitempty"`
	Organisation    Organisation       `json:"organisation" bson:"organisation,omitempty"`
	RoleAssignments []RoleAssignment   `json:"roleAssignments" bson:"roleAssignments,omitempty"` // User's role assignments in this organisation
	Roles           []Role             `json:"roles" bson:"roles,omitempty"`                     // Populated role details
}

// OrganisationMember is a helper struct that includes full user details for an organisation member
type OrganisationMember struct {
	OrganisationId  primitive.ObjectID `json:"organisationId" bson:"organisationId,omitempty"`
	Membership      OrganisationUser   `json:"membership" bson:"membership,omitempty"`
	User            User               `json:"user" bson:"user,omitempty"`
	RoleAssignments []RoleAssignment   `json:"roleAssignments" bson:"roleAssignments,omitempty"` // Member's role assignments
	Roles           []Role             `json:"roles" bson:"roles,omitempty"`                     // Populated role details
}

// Input / Output types for organisation repository operations.
//
// These mirror the repository-operation DTO convention used across the domain
// packages (see the workflow and videowall equivalents): each operation takes a
// single typed Input and returns a single typed Output, keeping the repository
// interface stable as fields are added.

// GetOrganisationsInput lists the organisations the caller can see (the ones
// they belong to or own).
type GetOrganisationsInput struct {
	User User `json:"user"`
}

type GetOrganisationsOutput struct {
	Organisations []Organisation `json:"organisations"`
}

// GetOrganisationInput fetches a single organisation by id, scoped to what the
// caller is allowed to access.
type GetOrganisationInput struct {
	User           User   `json:"user"`
	OrganisationId string `json:"organisationId"`
}

type GetOrganisationOutput struct {
	Organisation *Organisation `json:"organisation"`
}

// GetCurrentOrganisationInput resolves the caller's active organisation (the one
// whose canonical id equals the caller's organisation id).
type GetCurrentOrganisationInput struct {
	User User `json:"user"`
}

type GetCurrentOrganisationOutput struct {
	Organisation *Organisation `json:"organisation"`
}

// SetCurrentOrganisationInput selects the organisation used to scope subsequent
// requests for the caller.
type SetCurrentOrganisationInput struct {
	User           User   `json:"user"`
	OrganisationId string `json:"organisationId"`
}

type SetCurrentOrganisationOutput struct {
	Organisation *Organisation `json:"organisation"`
}

// CreateOrganisationInput creates a new organisation owned by the caller.
type CreateOrganisationInput struct {
	User         User         `json:"user"`
	Organisation Organisation `json:"organisation"`
}

type CreateOrganisationOutput struct {
	Organisation *Organisation `json:"organisation"`
}

// OrganisationUpdate is a partial-update (PATCH) payload for an organisation.
// Every field is a pointer so a nil value means "not provided" (leave the stored
// value untouched), which is distinct from an explicit zero value (e.g. clearing
// a string or setting IsActive to false). Identity, ownership and audit fields
// are intentionally absent because they are managed server-side.
type OrganisationUpdate struct {
	Name           *string               `json:"name,omitempty"`
	Slug           *string               `json:"slug,omitempty"`
	Description    *string               `json:"description,omitempty"`
	Domain         *string               `json:"domain,omitempty"`
	IsActive       *bool                 `json:"isActive,omitempty"`
	Settings       *OrganisationSettings `json:"settings,omitempty"`
	Company        *CompanyDetails       `json:"company,omitempty"`
	Subscription   *Subscription         `json:"subscription,omitempty"`
	BillingAddress *Address              `json:"billingAddress,omitempty"`
}

// UpdateOrganisationInput applies a partial update to an organisation the caller
// is allowed to modify. Only the fields set on the OrganisationUpdate payload
// are changed; ownership and audit stamps are managed server-side.
type UpdateOrganisationInput struct {
	User           User               `json:"user"`
	OrganisationId string             `json:"organisationId"`
	Organisation   OrganisationUpdate `json:"organisation"`
}

type UpdateOrganisationOutput struct {
	Organisation *Organisation `json:"organisation"`
}
