package api

import "github.com/uug-ai/models/pkg/models"

// GetDeploymentSettings is what the deployment allows, for the sign-in and
// registration pages: public, before anyone signs in.
// @Router /deployment/settings [get]
type GetDeploymentSettingsRequest struct{}
type GetDeploymentSettingsResponse struct {
	// OrganisationCreate: with deployment, registration and creating
	// organisations are refused.
	OrganisationCreate models.OrganisationCreate `json:"organisationCreate"`
}
type GetDeploymentSettingsSuccessResponse struct {
	SuccessResponse
	Data GetDeploymentSettingsResponse `json:"data"`
}
type GetDeploymentSettingsErrorResponse struct {
	ErrorResponse
}

// DeploymentStatus is the status of reading the deployment's settings.
type DeploymentStatus string

const (
	DeploymentSettingsFound DeploymentStatus = "deployment_settings_found"
)

func (s DeploymentStatus) String() string {
	return string(s)
}

// Translate returns the status in the language, English when it has none.
func (s DeploymentStatus) Translate(lang string) string {
	translations := map[string]map[DeploymentStatus]string{
		"en": {
			DeploymentSettingsFound: "Deployment settings found",
		},
	}
	if t, ok := translations[lang][s]; ok {
		return t
	}
	if t, ok := translations["en"][s]; ok {
		return t
	}
	return s.String()
}
