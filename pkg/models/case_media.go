package models

import (
	"fmt"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// CaseMedia is a case-scoped media entry stored in the dedicated
// `case_media` MongoDB collection. Each entry is either a snapshot of a
// source media attached to the case (Role = "source") or a derivative
// produced by an edit pipeline (Role = "edit"). Edits are versioned per
// (TaskId, ParentId, Action, EditType) and may supersede a previous entry
// via SupersedesId so we keep a full history of edits within the case.
//
// The collection is intentionally separate from the `tasks` collection so
// that worker-driven status updates do not require positional array
// updates on the task document, and so the per-case media inventory can
// grow independently from the task list view.
type CaseMedia struct {
	Id             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	TaskId         primitive.ObjectID `json:"taskId" bson:"task_id"`
	OrganisationId string             `json:"organisationId" bson:"organisation_id"`

	// ProjectId optionally places the case media in a project within its organisation.
	// A nil value places it in the organisation's default project (see ResolveProjectId).
	ProjectId *primitive.ObjectID `json:"projectId,omitempty" bson:"projectId,omitempty"`

	// Role describes whether this entry represents a source attached to
	// the case or an edit derived from another entry. See CaseMediaRole.
	Role CaseMediaRole `json:"role" bson:"role"`

	// ParentId links an edit (Role = "edit") to the case_media entry it
	// was produced from. For composite edits the parent is still a single
	// source — the individual operations are described in Params.
	ParentId *primitive.ObjectID `json:"parentId,omitempty" bson:"parent_id,omitempty"`

	// Action describes what the edit does. Only meaningful when
	// Role = "edit". See CaseMediaAction.
	Action CaseMediaAction `json:"action,omitempty" bson:"action,omitempty"`

	// EditType is a sub-variant of Action (for example "regions",
	// "face_blur", "face_pixelate", "face_mask" when Action = "redaction"). Display
	// labels are derived from this in the UI. Canonical values are
	// declared as CaseMediaEditType constants below.
	EditType CaseMediaEditType `json:"editType,omitempty" bson:"edit_type,omitempty"`

	// Version is monotonically increasing within
	// (TaskId, ParentId, Action, EditType). The most recent completed
	// version is the one the export pipeline picks up.
	Version int `json:"version,omitempty" bson:"version,omitempty"`

	// SupersedesId points at the previous version this entry replaces,
	// preserving the full edit chain for auditing / rollback.
	SupersedesId *primitive.ObjectID `json:"supersedesId,omitempty" bson:"supersedes_id,omitempty"`

	// SelectedVersionId is only meaningful on Role = "source" rows and
	// records which version of the source the case should display and
	// export. When set it points at an Role = "edit" CaseMedia entry
	// that descends from this source (directly via ParentId or
	// transitively via SupersedesId). When empty, consumers fall back
	// to the default behaviour (use the latest completed edit if any,
	// otherwise the source itself). Persisted so the choice survives
	// across sessions and is honoured by the export pipeline.
	SelectedVersionId *primitive.ObjectID `json:"selectedVersionId,omitempty" bson:"selected_version_id,omitempty"`

	// Params carries kind-specific parameters used to produce the edit.
	// For Action = "composite" it is expected to contain an
	// "operations" array whose elements have an "op" discriminator
	// matching one of the single-op CaseMediaAction values.
	Params map[string]interface{} `json:"params,omitempty" bson:"params,omitempty"`

	// Redaction is the plan a Role = "edit" row with Action = "redaction"
	// and EditType = "regions" was rendered from: its regions, each with
	// its own style, time range and positions. It replaces the tracks
	// and per-frame boxes the face_* edit types keep in Params. The case
	// media list leaves it out; it is fetched per edit.
	Redaction *RedactionPlan `json:"redaction,omitempty" bson:"redaction,omitempty"`

	// RedactionDrafts are named plans saved without rendering them. Only
	// meaningful on Role = "source" rows: up to
	// MaxRedactionDraftsPerSource per source, shared by everyone who may
	// edit the case. The case media list leaves them out.
	RedactionDrafts []RedactionDraft `json:"redactionDrafts,omitempty" bson:"redaction_drafts,omitempty"`

	// OriginAttachmentId marks a Role=source row that was materialised
	// from a video CaseAttachment (see the case_attachments collection)
	// so a case's attached videos can flow through the same
	// workflow-run and redaction machinery as device recordings. It
	// back-links to the CaseAttachment.Id. Rows carrying it are kept
	// out of the normal media playlist and default to
	// IncludeInExport=false / IncludeInShare=false at insert time (the
	// owning attachment carries its own export/share curation). Only
	// meaningful on Role = "source".
	OriginAttachmentId *primitive.ObjectID `json:"originAttachmentId,omitempty" bson:"origin_attachment_id,omitempty"`

	// Source snapshot fields (populated on Role = "source"; mirrored from
	// Media at attach time so the case stays self-contained even after
	// the original media document is cleaned up).
	SourceMediaId     *primitive.ObjectID `json:"sourceMediaId,omitempty" bson:"source_media_id,omitempty"`
	Timestamp         int64               `json:"timestamp,omitempty" bson:"timestamp,omitempty"`
	EndTimestamp      int64               `json:"endTimestamp,omitempty" bson:"end_timestamp,omitempty"`
	CameraId          string              `json:"cameraId,omitempty" bson:"camera_id,omitempty"`
	StorageSolution   string              `json:"storageSolution,omitempty" bson:"storage_solution,omitempty"`
	VideoFile         string              `json:"videoFile,omitempty" bson:"video_file,omitempty"`
	VideoProvider     string              `json:"videoProvider,omitempty" bson:"video_provider,omitempty"`
	ThumbnailFile     string              `json:"thumbnailFile,omitempty" bson:"thumbnail_file,omitempty"`
	ThumbnailProvider string              `json:"thumbnailProvider,omitempty" bson:"thumbnail_provider,omitempty"`
	SpriteFile        string              `json:"spriteFile,omitempty" bson:"sprite_file,omitempty"`
	SpriteProvider    string              `json:"spriteProvider,omitempty" bson:"sprite_provider,omitempty"`
	SpriteInterval    int                 `json:"spriteInterval,omitempty" bson:"sprite_interval,omitempty"`
	SpriteWidth       int                 `json:"spriteWidth,omitempty" bson:"sprite_width,omitempty"`
	SpriteHeight      int                 `json:"spriteHeight,omitempty" bson:"sprite_height,omitempty"`

	// Media is a full snapshot of the source Media document captured at
	// attach time. It is only populated on Role = "source" and is what
	// the media-detail page and edit modal consume — the flat fields
	// above stay in place because they are queried directly by the
	// export pipeline and the case-level summarisers. The snapshot
	// makes the case self-contained: edits to or deletions of the
	// original media row do not affect what the case shows.
	Media *Media `json:"media,omitempty" bson:"media,omitempty"`

	// Analysis is a snapshot of the AnalysisWrapper associated with
	// the source media at attach time, including the per-operation
	// lifecycle fields (AsyncOperations / RequiredOperations /
	// ResolvedOperations) plus the analysis data (classify, counting,
	// faceRedaction, …) so the detail page and the face-redaction
	// edit modal can render without an extra lookup against the
	// `analysis` collection. Only populated on Role = "source".
	Analysis *AnalysisWrapper `json:"analysis,omitempty" bson:"analysis,omitempty"`

	// Produced artefact (populated on Role = "edit" once the worker
	// completes; for Role = "source" these mirror VideoFile/VideoProvider).
	File     string `json:"file,omitempty" bson:"file,omitempty"`
	Provider string `json:"provider,omitempty" bson:"provider,omitempty"`

	// Lifecycle (only meaningful on Role = "edit"). For sources this is
	// implicitly Completed at creation time.
	Status      CaseMediaStatus `json:"status,omitempty" bson:"status,omitempty"`
	StatusError string          `json:"statusError,omitempty" bson:"status_error,omitempty"`

	// Optional job linkage — back-pointers to the analysis / face
	// redaction documents that drove the edit, when applicable.
	AnalysisId      *primitive.ObjectID `json:"analysisId,omitempty" bson:"analysis_id,omitempty"`
	FaceRedactionId *primitive.ObjectID `json:"faceRedactionId,omitempty" bson:"face_redaction_id,omitempty"`

	// Case archiving. The archive loop in hub-pipeline-export copies
	// every row of a case into the case folder on the archive provider
	// and rewrites File/Provider (and the video, thumbnail and sprite
	// keys on sources) to the copy. These fields record copies that did
	// not work; a row that was copied carries none of them.
	//
	// ArchiveError is the reason the last copy of this row failed, for
	// admins and logs; users see a generic "not saved yet" state. Cleared
	// when the copy succeeds.
	//
	// ArchiveAttempts counts failed copies. The loop retries with backoff
	// and stops at CaseMediaArchiveMaxAttempts, after which the row is
	// left for a person to look at. Resetting it to 0 (with
	// ArchiveNextAttemptAt) queues the row again.
	//
	// ArchiveNextAttemptAt is the Unix time in seconds before which the
	// loop does not retry the row: the backoff after a failed copy
	// (1 minute, doubling, at most 1 hour). Zero means "copy on the next
	// pass".
	//
	// Missing is set when the row's file was already gone when the loop
	// tried to copy it (Vault answered 404). It is not retried; clients
	// show it as deleted before it could be saved to the case.
	//
	// ArchivePending is true while the row still has to be copied into
	// the case folder: set when the row is added, when an edit completes
	// and on a retry; cleared when the copy succeeds, when the row is
	// found missing and when it fails for good
	// (CaseMediaArchiveMaxAttempts). Rows without it on a case that
	// predates the archive queue are "not requested". The archive worker
	// and its sweep select rows on it (partial index on
	// archive_pending: true).
	//
	// ArchivePendingSince is the Unix time in seconds the row last became
	// pending (added, edit completed, retried). It does not move while
	// the row stays pending, so clients can tell how long it has waited
	// (CaseArchiveSummary.OldestPendingAgeSeconds).
	//
	// ArchiveSentAt is the Unix time in seconds an archive message was
	// last published for the row (CaseMediaArchiveMessage). The sweep
	// re-sends a pending row whose message is older than its re-send
	// interval, and claims the re-send by updating this field.
	//
	// ArchiveForwardRequestedAt is the Unix time in seconds the row's
	// recording was last requested from its edge Vault (the camera), for
	// a row whose recording is only on the camera. The recording is
	// archived once it has been forwarded to cloud storage.
	ArchiveError              string `json:"archiveError,omitempty" bson:"archive_error,omitempty"`
	ArchiveAttempts           int    `json:"archiveAttempts,omitempty" bson:"archive_attempts,omitempty"`
	ArchiveNextAttemptAt      int64  `json:"archiveNextAttemptAt,omitempty" bson:"archive_next_attempt_at,omitempty"`
	Missing                   bool   `json:"missing,omitempty" bson:"missing,omitempty"`
	ArchivePending            bool   `json:"archivePending,omitempty" bson:"archive_pending,omitempty"`
	ArchivePendingSince       int64  `json:"archivePendingSince,omitempty" bson:"archive_pending_since,omitempty"`
	ArchiveSentAt             int64  `json:"archiveSentAt,omitempty" bson:"archive_sent_at,omitempty"`
	ArchiveForwardRequestedAt int64  `json:"archiveForwardRequestedAt,omitempty" bson:"archive_forward_requested_at,omitempty"`

	// ArchivedFromFile and ArchivedFromProvider are where a Role = "edit"
	// row's file was before the archive loop copied it into the case
	// folder and rewrote File/Provider to the copy. That earlier copy is
	// no longer played; it stays as a fallback until the edit is deleted,
	// which deletes it too. Set once, by the first copy; empty on sources
	// (their earlier files are recordings, not the case's) and on edits
	// archived before the field.
	ArchivedFromFile     string `json:"archivedFromFile,omitempty" bson:"archived_from_file,omitempty"`
	ArchivedFromProvider string `json:"archivedFromProvider,omitempty" bson:"archived_from_provider,omitempty"`

	CreatedAt int64  `json:"createdAt,omitempty" bson:"created_at,omitempty"`
	CreatedBy string `json:"createdBy,omitempty" bson:"created_by,omitempty"`
	UpdatedAt int64  `json:"updatedAt,omitempty" bson:"updated_at,omitempty"`

	// IncludeInExport and IncludeInShare are per-row curation flags. A
	// case_media is included in an export bundle / share recipient view
	// when the corresponding flag is true. Both default to true at
	// insert time (set explicitly by the create path — the Go zero
	// value would otherwise be the opposite of what we want). Owners
	// toggle these via PATCH /case-media/:id; share/export consumers
	// filter on them at read time, and for shares the resolved set is
	// frozen into CaseShare.Selection at CreateShare time so later
	// toggles do not bleed into already-issued tokens. Only meaningful
	// on Role = "source" rows — edits inherit their inclusion state
	// from the source they resolve to.
	//
	// BSON tags deliberately omit `,omitempty` so a `false` value is
	// persisted faithfully instead of being dropped to the default.
	IncludeInExport bool `json:"includeInExport" bson:"include_in_export"`
	IncludeInShare  bool `json:"includeInShare"  bson:"include_in_share"`

	// Url is signed by the API at fetch time and not persisted.
	Url string `json:"url,omitempty" bson:"-"`
	// ThumbnailUrl is a signed playback URL for ThumbnailFile and is
	// populated by the API at fetch time. Not persisted.
	ThumbnailUrl string `json:"thumbnailUrl,omitempty" bson:"-"`
	// SpriteUrl is a signed playback URL for SpriteFile and is populated
	// by the API at fetch time. Not persisted.
	SpriteUrl string `json:"spriteUrl,omitempty" bson:"-"`
}

// CaseMediaRole distinguishes source attachments from edit derivatives
// inside the case_media collection.
type CaseMediaRole string

const (
	CaseMediaRoleSource CaseMediaRole = "source"
	CaseMediaRoleEdit   CaseMediaRole = "edit"
)

// CaseMediaArchiveMaxAttempts is how many failed copies of a row the
// archive loop makes before it stops retrying (CaseMedia.ArchiveAttempts).
// A row at this count that is not in the case folder counts as failed
// rather than pending.
const CaseMediaArchiveMaxAttempts = 10

// CaseMediaAction enumerates the supported edit actions. Only meaningful
// when CaseMedia.Role == "edit". The "composite" action is a sequence of
// single-action operations described in CaseMedia.Params["operations"].
type CaseMediaAction string

const (
	CaseMediaActionRedaction CaseMediaAction = "redaction"
	CaseMediaActionTrim      CaseMediaAction = "trim"
	CaseMediaActionComposite CaseMediaAction = "composite"
)

// CaseMediaStatus mirrors the worker-driven lifecycle of an edit entry.
//
//   - "queued":       hub-api accepted the request and enqueued the job.
//   - "processing":   a worker has picked the job up and is rendering.
//   - "completed":    the artefact is available at File/Provider.
//   - "failed":       the worker aborted; see StatusError.
type CaseMediaStatus string

const (
	CaseMediaStatusQueued     CaseMediaStatus = "queued"
	CaseMediaStatusProcessing CaseMediaStatus = "processing"
	CaseMediaStatusCompleted  CaseMediaStatus = "completed"
	CaseMediaStatusFailed     CaseMediaStatus = "failed"
)

// CaseMediaEditType enumerates the supported sub-variants of an edit
// action. Values are grouped by their parent Action: redaction variants
// are validated by hub-api when Action = redaction; trim / composite do
// not currently use sub-variants.
//
// A "regions" redaction carries a RedactionPlan in CaseMedia.Redaction,
// where every region has its own style. The face_* variants name one
// style for the whole video and keep their tracks in CaseMedia.Params.
type CaseMediaEditType string

const (
	CaseMediaEditTypeFaceBlur     CaseMediaEditType = "face_blur"
	CaseMediaEditTypeFacePixelate CaseMediaEditType = "face_pixelate"
	CaseMediaEditTypeFaceMask     CaseMediaEditType = "face_mask"
	CaseMediaEditTypeRegions      CaseMediaEditType = "regions"
)

// --- Contract notes ---------------------------------------------------------
//
// The flat snapshot fields on a Role=source row (VideoFile, VideoProvider,
// ThumbnailFile, ThumbnailProvider, SpriteFile, SpriteProvider,
// SpriteInterval, CameraId, Timestamp, EndTimestamp, StorageSolution)
// are the *contract surface*. They are queried directly by the export
// pipeline and by case-level summarisers without unmarshalling the
// embedded Media / Analysis blobs.
//
// The embedded Media / Analysis fields are the *display payload* —
// consumed only by the media-detail page and the face-redaction edit
// modal. They are written exactly once (at attach time) and MUST NOT be
// mutated piecemeal: replace the whole row if an upstream change has to
// be propagated.
//
// Validate is intentionally cheap (no I/O); callers are expected to run
// it before persisting.
func (cm *CaseMedia) Validate() error {
	if cm == nil {
		return fmt.Errorf("case_media: nil")
	}

	switch cm.Role {
	case CaseMediaRoleSource:
		// Attachment-origin sources are materialised from a
		// CaseAttachment (no backing Media document), so they identify
		// themselves via OriginAttachmentId instead of SourceMediaId.
		if cm.OriginAttachmentId == nil && (cm.SourceMediaId == nil || cm.SourceMediaId.IsZero()) {
			return fmt.Errorf("case_media: source row requires sourceMediaId")
		}
		if cm.VideoFile == "" {
			return fmt.Errorf("case_media: source row requires videoFile")
		}
		if cm.ParentId != nil {
			return fmt.Errorf("case_media: source row must not have parentId")
		}
		if cm.Action != "" || cm.EditType != "" {
			return fmt.Errorf("case_media: source row must not set action/editType")
		}
		if cm.Redaction != nil {
			return fmt.Errorf("case_media: source row must not set redaction")
		}
		// A draft may be empty or draw nothing; it only has to be well formed.
		if err := ValidateRedactionDrafts(cm.RedactionDrafts); err != nil {
			return fmt.Errorf("case_media: redactionDrafts: %w", err)
		}
		if cm.Status == "" {
			// Sources are inherently completed; reject implicit empty
			// state so list/filter callers can rely on a populated
			// status field.
			return fmt.Errorf("case_media: source row must set status (typically Completed)")
		}
	case CaseMediaRoleEdit:
		if cm.ParentId == nil || cm.ParentId.IsZero() {
			return fmt.Errorf("case_media: edit row requires parentId")
		}
		if cm.SelectedVersionId != nil {
			return fmt.Errorf("case_media: edit row must not set selectedVersionId")
		}
		if len(cm.RedactionDrafts) > 0 {
			return fmt.Errorf("case_media: edit row must not set redactionDrafts")
		}
		if cm.Redaction != nil && (cm.Action != CaseMediaActionRedaction || cm.EditType != CaseMediaEditTypeRegions) {
			return fmt.Errorf("case_media: redaction is only allowed on a redaction edit with editType %q", CaseMediaEditTypeRegions)
		}
		if cm.Action == "" {
			return fmt.Errorf("case_media: edit row requires action")
		}
		switch cm.Action {
		case CaseMediaActionRedaction:
			switch cm.EditType {
			case CaseMediaEditTypeFaceBlur, CaseMediaEditTypeFacePixelate, CaseMediaEditTypeFaceMask:
			case CaseMediaEditTypeRegions:
				// The plan is what gets rendered, so it has to draw something.
				if cm.Redaction == nil {
					return fmt.Errorf("case_media: redaction edit with editType %q requires redaction", cm.EditType)
				}
				if err := cm.Redaction.ValidateForRender(); err != nil {
					return fmt.Errorf("case_media: %w", err)
				}
			default:
				return fmt.Errorf("case_media: redaction edit requires editType regions or face_* (got %q)", cm.EditType)
			}
		case CaseMediaActionTrim, CaseMediaActionComposite:
			if cm.EditType != "" {
				return fmt.Errorf("case_media: action %q does not accept editType (got %q)", cm.Action, cm.EditType)
			}
		default:
			return fmt.Errorf("case_media: unknown action %q", cm.Action)
		}
		if cm.Version <= 0 {
			return fmt.Errorf("case_media: edit row requires version > 0")
		}
		if cm.Status == "" {
			return fmt.Errorf("case_media: edit row requires status")
		}
	default:
		return fmt.Errorf("case_media: unknown role %q", cm.Role)
	}
	return nil
}
