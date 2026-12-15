package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// TaskExportSnapshot is the selection an export was requested with.
// Revision is the task's ExportRevision for that request: the snapshot
// only describes the export of that revision.
type TaskExportSnapshot struct {
	Revision int64 `json:"revision" bson:"revision"`
	// Media are the case_media rows to bundle, with the version already
	// resolved: a source row, or the edit of it that was picked.
	Media []primitive.ObjectID `json:"media" bson:"media"`
	// Attachments are the case attachments to bundle.
	Attachments []primitive.ObjectID `json:"attachments" bson:"attachments"`
}

// TaskExportChangeKind is the kind of one change since the last export.
type TaskExportChangeKind string

const (
	// TaskExportRecordingAdded: a recording is selected for export now
	// but was not in the last export (added to the case, or ticked in).
	TaskExportRecordingAdded TaskExportChangeKind = "recording_added"
	// TaskExportRecordingRemoved: a recording was in the last export and
	// is not selected now (ticked out, or no longer in the case).
	TaskExportRecordingRemoved TaskExportChangeKind = "recording_removed"
	// TaskExportVersionChanged: a recording is in both, but the export
	// would now take another version of it.
	TaskExportVersionChanged TaskExportChangeKind = "version_changed"
	// TaskExportAttachmentAdded: an attachment is selected now but was
	// not in the last export.
	TaskExportAttachmentAdded TaskExportChangeKind = "attachment_added"
	// TaskExportAttachmentRemoved: an attachment was in the last export
	// and is not selected now (ticked out, or deleted).
	TaskExportAttachmentRemoved TaskExportChangeKind = "attachment_removed"
)

// TaskExportChanges says what changed in a case since its last export:
// the selection for export now (include_in_export flags, picked
// versions, attachments) against the export's snapshot. Counts are
// measured against the last export, not against the whole case.
type TaskExportChanges struct {
	// Revision is the export revision the changes are measured against.
	Revision int64 `json:"revision"`
	// AffectsExport is true when a new export would differ from the last
	// one: any count is above zero. False when the case changed in ways
	// that leave the zip as it was (a recording ticked out and back in, a
	// version picked that resolves to the one already exported, an
	// attachment removed that was never exported).
	AffectsExport bool `json:"affects_export"`

	RecordingsAdded    int `json:"recordings_added,omitempty"`
	RecordingsRemoved  int `json:"recordings_removed,omitempty"`
	VersionsChanged    int `json:"versions_changed,omitempty"`
	AttachmentsAdded   int `json:"attachments_added,omitempty"`
	AttachmentsRemoved int `json:"attachments_removed,omitempty"`

	// Items names the changes, in the order of the counts above. Only on
	// a single case (the case list sends the counts alone), and at most
	// TaskExportChangesMaxItems: the counts are the totals.
	Items []TaskExportChange `json:"items,omitempty"`
}

// TaskExportChangesMaxItems caps TaskExportChanges.Items.
const TaskExportChangesMaxItems = 100

// TaskExportChange is one change since the last export.
type TaskExportChange struct {
	Kind TaskExportChangeKind `json:"kind"`
	// Id is the recording's source case_media id, or the attachment id.
	Id string `json:"id"`

	// A recording: its camera and time span, from its source row. Empty
	// when the recording is no longer in the case (Gone).
	CameraId     string `json:"camera_id,omitempty"`
	Timestamp    int64  `json:"timestamp,omitempty"`
	EndTimestamp int64  `json:"end_timestamp,omitempty"`

	// An attachment: its name. Empty when it was deleted (Gone).
	Name string `json:"name,omitempty"`

	// Gone is true for a recording or attachment that is no longer in the
	// case, so it cannot be named.
	Gone bool `json:"gone,omitempty"`

	// A version change: the version the last export took and the one it
	// would take now. 0 is the original recording, n the n-th edit.
	ExportedVersion int `json:"exported_version,omitempty"`
	Version         int `json:"version,omitempty"`
}

// Total is the number of changes, of every kind.
func (c TaskExportChanges) Total() int {
	return c.RecordingsAdded + c.RecordingsRemoved + c.VersionsChanged + c.AttachmentsAdded + c.AttachmentsRemoved
}
