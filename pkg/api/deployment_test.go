package api

import "testing"

func TestDeploymentStatusTranslate(t *testing.T) {
	if got := DeploymentSettingsFound.Translate("nl"); got != "Deployment settings found" {
		t.Errorf("got %q", got)
	}
	var _ EntityStatus = DeploymentSettingsFound
}
