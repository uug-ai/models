package models

import (
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestMembershipClosedByConnection(t *testing.T) {
	connection := primitive.NewObjectID()
	cases := []struct {
		name       string
		membership OrganisationUser
		closed     bool
	}{
		{"revoked by a connection", OrganisationUser{Status: MembershipStatusRevoked, ClosedByConnectionId: connection}, true},
		{"revoked without a connection", OrganisationUser{Status: MembershipStatusRevoked}, false},
		{"reopened, marker left behind", OrganisationUser{Status: MembershipStatusActive, ClosedByConnectionId: connection}, false},
		{"suspended", OrganisationUser{Status: MembershipStatusSuspended, ClosedByConnectionId: connection}, false},
	}
	for _, tc := range cases {
		id, closed := tc.membership.ClosedByConnection()
		if closed != tc.closed {
			t.Errorf("%s: closed = %v, want %v", tc.name, closed, tc.closed)
		}
		if closed && id != connection {
			t.Errorf("%s: connection = %s, want %s", tc.name, id.Hex(), connection.Hex())
		}
	}
}
