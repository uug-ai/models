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
