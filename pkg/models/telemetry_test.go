package models

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestTelemetryPeriodStart(t *testing.T) {
	brussels := time.FixedZone("CET", 3600)
	got := TelemetryPeriodStart(time.Date(2026, 12, 18, 13, 47, 12, 5, brussels))
	if want := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC); !got.Equal(want) || got.Location() != time.UTC {
		t.Errorf("TelemetryPeriodStart = %v, want %v in UTC", got, want)
	}
}

func TestTelemetryBSONFieldNames(t *testing.T) {
	project := primitive.NewObjectID()
	sample := Telemetry{
		Metric:         TelemetryMetricDevicesOnline,
		UserId:         "owner",
		OrganisationId: "org",
		ProjectId:      &project,
		Timestamp:      time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC),
		Value:          2,
		Total:          3,
		Members:        map[string][]string{TelemetryMembersOnline: {"a", "b"}, TelemetryMembersOffline: {"c"}},
	}
	raw, err := bson.Marshal(sample)
	if err != nil {
		t.Fatal(err)
	}
	var doc bson.M
	if err := bson.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"metric", "user_id", "organisationId", "projectId", "timestamp", "value", "total", "members", "updatedAt", "expiresAt"} {
		if _, ok := doc[field]; !ok {
			t.Errorf("bson field %q missing from %v", field, doc)
		}
	}
	if _, ok := doc["_id"]; ok {
		t.Error("a new sample must not carry an _id")
	}
	if _, ok := doc["timestamp"].(primitive.DateTime); !ok {
		t.Errorf("timestamp is %T, want a BSON date (TTL and range queries need one)", doc["timestamp"])
	}
}
