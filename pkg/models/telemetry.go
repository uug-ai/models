package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TelemetryCollection is the MongoDB collection that holds Telemetry samples.
const TelemetryCollection = "telemetry"

// TelemetryPeriod is the length of one sample's period: a sample covers the
// hour (UTC) it was taken in, and later samples in that hour replace it.
const TelemetryPeriod = time.Hour

// Telemetry metric names. A metric decides what Value, Total and Members mean.
const (
	// TelemetryMetricDevicesOnline counts a device owner's cameras that are
	// online (any connection status but disconnected): Value is the online
	// cameras, Total all cameras, and Members lists their keys under
	// TelemetryMembersOnline and TelemetryMembersOffline, so a reader can
	// count only the cameras a restricted user may see. Recorded by
	// hub-monitor-device on every device scan.
	TelemetryMetricDevicesOnline = "devices.online"

	// TelemetryMetricDevicesRecording counts a device owner's cameras that
	// uploaded a recording in the hour before the sample: Value is those
	// cameras, Total all cameras, and Members lists their keys under
	// TelemetryMembersRecording and TelemetryMembersSilent. Recorded by
	// hub-monitor-device on every device scan, from devices.latestMediaTimestamp.
	TelemetryMetricDevicesRecording = "devices.recording"

	// TelemetryMetricRecordingsUploadCount counts the recordings an owner's
	// cameras uploaded in the hour: Value is the number of recordings. It is
	// counted per stored recording ($inc), not sampled, and has no Total or
	// Members. Recorded by hub-pipeline-sequence.
	TelemetryMetricRecordingsUploadCount = "recordings.uploadCount"

	// TelemetryMetricRecordingsUploadSize sums the size in bytes of the
	// recordings an owner's cameras uploaded in the hour, counted like
	// TelemetryMetricRecordingsUploadCount.
	TelemetryMetricRecordingsUploadSize = "recordings.uploadSize"

	// Case metrics are hourly snapshots per organisation and project of the
	// cases (tasks) by status: Value is the number of cases with that status
	// at the sample. Recorded by hub-monitor-device; no Total or Members.
	//
	// TelemetryMetricCasesOpen counts cases with status "open".
	TelemetryMetricCasesOpen = "cases.open"
	// TelemetryMetricCasesClosed counts cases with status "approved", shown
	// as closed.
	TelemetryMetricCasesClosed = "cases.closed"
	// TelemetryMetricCasesRejected counts cases with status "rejected".
	TelemetryMetricCasesRejected = "cases.rejected"
	// TelemetryMetricCasesCreated counts the cases created in the hour (by
	// creation_date), whatever their status now.
	TelemetryMetricCasesCreated = "cases.created"

	// TelemetryMetricDevicesAdded counts the devices added in the hour per
	// organisation and project, by audit.createdAt (set when the device is
	// provisioned by its first heartbeat). Recorded by hub-monitor-device;
	// Members, keyed TelemetryMembersAdded, lists the added device keys.
	TelemetryMetricDevicesAdded = "devices.added"
)

// TelemetryMembersAdded lists the device keys of TelemetryMetricDevicesAdded.
const TelemetryMembersAdded = "added"

// Telemetry member lists of TelemetryMetricDevicesOnline. Online and offline
// split all cameras; idle is the subset of online cameras whose agent reports
// but whose camera it cannot reach.
const (
	TelemetryMembersOnline  = "online"
	TelemetryMembersOffline = "offline"
	TelemetryMembersIdle    = "idle"
)

// Telemetry member lists of TelemetryMetricDevicesRecording. Recording and
// silent split all cameras.
const (
	TelemetryMembersRecording = "recording"
	TelemetryMembersSilent    = "silent"
)

// Telemetry is one sample of a metric over time: the value of one metric for
// one owner, organisation and project in one period (TelemetryPeriod,
// starting at Timestamp). A sample is identified by Metric, UserId,
// OrganisationId, ProjectId and Timestamp; writers upsert on those fields.
//
// A legacy owner without an organisation is sampled in its default project
// (OrganisationId = ProjectId = UserId). Samples expire at ExpiresAt through a
// TTL index.
type Telemetry struct {
	Id primitive.ObjectID `json:"id" bson:"_id,omitempty"`

	// Metric names what is measured, for example TelemetryMetricDevicesOnline.
	Metric string `json:"metric" bson:"metric"`

	// RBAC fields: the owner (legacy user id) and the canonical scope of the
	// measured resources.
	UserId         string              `json:"userId" bson:"user_id"`
	OrganisationId string              `json:"organisationId,omitempty" bson:"organisationId,omitempty"`
	ProjectId      *primitive.ObjectID `json:"projectId,omitempty" bson:"projectId,omitempty"`

	// Timestamp is the start of the sample's period (UTC).
	Timestamp time.Time `json:"timestamp" bson:"timestamp"`

	// Value is the measured value; Total what it is out of, when the metric
	// has one (for example all cameras).
	Value int64 `json:"value" bson:"value"`
	Total int64 `json:"total,omitempty" bson:"total,omitempty"`

	// Members lists, per state, the resources the value was counted from
	// (for example device keys), when the metric records them.
	Members map[string][]string `json:"members,omitempty" bson:"members,omitempty"`

	// UpdatedAt is when the sample was last written; ExpiresAt when it is
	// removed (TTL index).
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
	ExpiresAt time.Time `json:"expiresAt" bson:"expiresAt"`
}

// TelemetryPeriodStart returns the start of the period t falls in (UTC).
func TelemetryPeriodStart(t time.Time) time.Time {
	return t.UTC().Truncate(TelemetryPeriod)
}
