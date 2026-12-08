package models

import (
	"encoding/json"
	"testing"
)

func TestOrganisationCreateValid(t *testing.T) {
	for _, valid := range []OrganisationCreate{OrganisationCreateEveryone, OrganisationCreateDeployment} {
		if !valid.Valid() {
			t.Errorf("%q is not valid", valid)
		}
	}
	for _, invalid := range []OrganisationCreate{"", "admin", "Deployment"} {
		if invalid.Valid() {
			t.Errorf("%q is valid", invalid)
		}
	}
}

func TestVerifiedDomainJSON(t *testing.T) {
	raw, err := json.Marshal(VerifiedDomain{Domain: "*.example.com", Source: VerifiedDomainSourceDeployment})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"domain":"*.example.com","source":"deployment"}` {
		t.Errorf("got %s", raw)
	}
}
