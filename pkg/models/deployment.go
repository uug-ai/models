package models

// Deployment-wide settings of RBAC 4.16 decision 11: who creates
// organisations, and the email domains the deployment verifies for its
// identity provider connections.

// OrganisationCreate says who may create organisations on the deployment
// (ORGANISATION_CREATE).
type OrganisationCreate string

const (
	// OrganisationCreateEveryone (the default): accounts create
	// organisations, through registration, onboarding or the app.
	OrganisationCreateEveryone OrganisationCreate = "everyone"
	// OrganisationCreateDeployment: only the deployment does, through the
	// admin API. Registration is refused; invitations and sign-in through a
	// connection still create accounts.
	OrganisationCreateDeployment OrganisationCreate = "deployment"
)

// Valid reports whether the setting is one of the two.
func (o OrganisationCreate) Valid() bool {
	return o == OrganisationCreateEveryone || o == OrganisationCreateDeployment
}

// VerifiedDomainSource says who verified a domain for the deployment's
// connections.
type VerifiedDomainSource string

const (
	// VerifiedDomainSourceDeployment: the deployer listed it
	// (IDENTITY_PROVIDER_TRUSTED_DOMAINS), which counts only while the
	// deployment creates every organisation.
	VerifiedDomainSourceDeployment VerifiedDomainSource = "deployment"
)

// VerifiedDomain is an email domain whose addresses Hub takes a
// connection's word for: example.com, *.example.com (its subdomains) or *
// (every address).
type VerifiedDomain struct {
	Domain string               `json:"domain"`
	Source VerifiedDomainSource `json:"source"`
}
