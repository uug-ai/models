package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	PermissionCasesRead        Permission = "cases.read"
	PermissionCasesCreate      Permission = "cases.create"
	PermissionCasesUpdate      Permission = "cases.update"
	PermissionCasesShare       Permission = "cases.share"
	PermissionCasesExport      Permission = "cases.export"
	PermissionCasesRunWorkflow Permission = "cases.runWorkflow"
	PermissionCasesDelete      Permission = "cases.delete"
	// PermissionCasesManageMembership adds and removes case participants.
	PermissionCasesManageMembership Permission = "cases.manageMembership"
	// PermissionCasesModerateComments edits and removes other participants' comments.
	PermissionCasesModerateComments Permission = "cases.moderateComments"
	// PermissionCasesOversee finds and opens every case of the project,
	// private ones included, and changes who reports it: the way back to a
	// case whose participants have left. Owner only, and held through the
	// Owner role alone (ownerRolePermissions), not by Project admin.
	PermissionCasesOversee Permission = "cases.oversee"
)

var casePermissions = []Permission{
	PermissionCasesRead,
	PermissionCasesCreate,
	PermissionCasesUpdate,
	PermissionCasesShare,
	PermissionCasesExport,
	PermissionCasesRunWorkflow,
	PermissionCasesDelete,
	PermissionCasesManageMembership,
	PermissionCasesModerateComments,
	PermissionCasesOversee,
}

// CasePermissions returns the canonical case permission catalog.
func CasePermissions() []Permission {
	return append([]Permission(nil), casePermissions...)
}

// error codes
var CREATE_TASK_EMPTY = "CREATE_TASK_EMPTY"
var CREATE_TASK_ALREADY_EXISTS = "CREATE_TASK_ALREADY_EXISTS"
var CREATED_TASKS_SUCCESSFULLY = "CREATED_TASKS_SUCCESSFULLY"
var CREATE_TASK_FAILED = "CREATE_TASK_FAILED"
var FILTER_TASKS_FAILED = "FILTER_TASKS_FAILED"

type TaskWrapper struct {
	Task Task `json:"task" bson:"task"`
}

type TaskStatistics struct {
	Open     int64 `json:"open" bson:"open"`
	Rejected int64 `json:"rejected" bson:"rejected"`
	Approved int64 `json:"approved" bson:"approved"`
	Total    int64 `json:"total" bson:"total"`
}

type Task struct {
	Id             primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrganisationId string             `json:"organisationId" bson:"organisationId,omitempty"`

	// ProjectId optionally places the case/task in a project within its organisation.
	// A nil value places it in the organisation's default project (see ResolveProjectId).
	ProjectId *primitive.ObjectID `json:"projectId,omitempty" bson:"projectId,omitempty"`

	CreationDate      int64  `json:"creation_date" bson:"creation_date,omitempty"`
	CreationDateTime  string `json:"creation_datetime" bson:"creation_datetime,omitempty"`
	Date              int64  `json:"date" bson:"date,omitempty"`
	MediaTimestamp    int64  `json:"media_timestamp" bson:"media_timestamp,omitempty"`
	MediaDate         string `json:"media_date" bson:"media_date,omitempty"`
	MediaDateTime     string `json:"media_datetime" bson:"media_datetime,omitempty"`
	MediaEndTimestamp int64  `json:"media_end_timestamp" bson:"media_end_timestamp,omitempty"`
	MediaEndDateTime  string `json:"media_end_datetime" bson:"media_end_datetime,omitempty"`
	UserId            string `json:"user_id" bson:"user_id,omitempty"`
	Username          string `json:"username" bson:"username,omitempty"`
	ReporterId        string `json:"reporter_id" bson:"reporter_id,omitempty"`
	Title             string `json:"title" bson:"title,omitempty"`
	Notes             string `json:"notes" bson:"notes,omitempty"`
	NotesShort        string `json:"notes_short" bson:"notes_short,omitempty"`
	Status            string `json:"status" bson:"status,omitempty"` // open, approved, rejected
	SequenceId        string `json:"sequenceId" bson:"sequenceId,omitempty"`
	IsPrivate         bool   `json:"is_private" bson:"is_private"`

	// A task can be assigned to a single camera or multiple cameras (depending of the export)
	Camera      string   `json:"camera" bson:"camera"`             // this is legacy we know use the array object.
	Cameras     []string `json:"cameras" bson:"cameras"`           // these are camera ids
	CameraNames []string `json:"camera_names" bson:"camera_names"` // this is for the camera names (is computed on demand)

	// Users associated with this task
	Assignees        []string `json:"assignees" bson:"assignees,omitempty"`
	ReporterProfile  string   `json:"reporter_profile" bson:"reporter_profile,omitempty"`
	ReporterEmail    string   `json:"reporter_email" bson:"reporter_email,omitempty"`
	AssigneesProfile []string `json:"assignees_profile" bson:"assignees_profile,omitempty"`
	NotifyAssignees  bool     `json:"notify_assignees" bson:"notify_assignees"`
	AssigneesSentTo  []string `json:"assignees_sent_to" bson:"assignees_sent_to,omitempty"`

	// This is used for a single export, for a bulk export, we will use the first video as thumbnail and sprite.
	// Referencing to some media: video, thumbnail and sprite
	VideoUrl           string `json:"video_url" bson:"video_url,omitempty"`
	VideoFile          string `json:"videoFile" bson:"videoFile"`
	VideoProvider      string `json:"videoProvider" bson:"videoProvider"`
	ThumbnailUrl       string `json:"thumbnail_url" bson:"thumbnail_url,omitempty"`
	Thumbnail          string `json:"thumbnail" bson:"thumbnail,omitempty"` // base 64 encoded
	ThumbnailFile      string `json:"thumbnailFile" bson:"thumbnailFile"`
	ThumbnailProvider  string `json:"thumbnailProvider" bson:"thumbnailProvider"`
	SpriteUrl          string `json:"sprite_url" bson:"sprite_url,omitempty"`
	SpriteFile         string `json:"spriteFile" bson:"spriteFile"`
	SpriteProvider     string `json:"spriteProvider" bson:"spriteProvider"`
	SpriteInterval     int    `json:"spriteInterval" bson:"spriteInterval"`
	SpriteWidth        int    `json:"spriteWidth,omitempty" bson:"spriteWidth,omitempty"`
	SpriteHeight       int    `json:"spriteHeight,omitempty" bson:"spriteHeight,omitempty"`
	CompressedUrl      string `json:"compressed_url" bson:"compressed_url,omitempty"`
	CompressedFile     string `json:"compressedFile" bson:"compressedFile"`
	CompressedProvider string `json:"compressedProvider" bson:"compressedProvider"`

	// CompressedParts lists every zip of the latest export, in order. A large
	// export is split into several zips; a small one has a single entry.
	// CompressedFile / CompressedProvider keep pointing at the first part, so
	// readers that only know the single-zip fields still get a valid download.
	// Empty on exports made before parts existed: fall back to CompressedFile.
	CompressedParts []CompressedPart `json:"compressedParts,omitempty" bson:"compressedParts,omitempty"`

	// An export task, is containing multiple video in a compressed file format (.zip)
	ExportStatus     string       `json:"export_status" bson:"export_status,omitempty"`     // "", "idle", "start", "progress", "success", "error"
	ExportProgress   int          `json:"export_progress" bson:"export_progress,omitempty"` // "0% -> 100%"
	ExportFiles      []ExportFile `json:"export_files" bson:"export_files,omitempty"`       // legacy: read by v20130101 only
	ExportFilesCount int          `json:"export_files_count" bson:"export_files_count,omitempty"`
	DownloadedFiles  []string     `json:"downloaded_files" bson:"downloaded_files,omitempty"`
	ExportRequested  bool         `json:"export_requested" bson:"export_requested,omitempty"`
	ExportInProgress bool         `json:"export_in_progress" bson:"export_in_progress,omitempty"`
	ExportRevision   int64        `json:"export_revision" bson:"export_revision,omitempty"`

	// ExportSelectedCount is the number of files the last export selected
	// for the bundle (recordings and attachments), written by
	// hub-pipeline-export at the same moment as ExportFilesCount.
	// ExportFilesCount counts only the recordings Vault signed, so the
	// difference is what the export left out. Zero on exports made before
	// the field existed.
	ExportSelectedCount int `json:"export_selected_count" bson:"export_selected_count,omitempty"`

	// ExportError is the code of the last export failure, next to the
	// "failed (…)" text in ExportStatus, so clients can translate it. One
	// of the ExportError* constants. hub-pipeline-export writes it when a
	// run fails and clears it when a run is claimed. Empty when the last
	// run did not fail.
	ExportError ExportErrorCode `json:"export_error,omitempty" bson:"export_error,omitempty"`

	// ExportStep is the step a running export is on and how far that step
	// has got. hub-pipeline-export writes it in the same update as
	// ExportProgress; hub-api and the worker unset it when a run is
	// requested or claimed. Nil when no worker reported a step.
	ExportStep *TaskExportStep `json:"export_step,omitempty" bson:"export_step,omitempty"`

	// ExportSupersededZips lists zips an earlier export left behind when a
	// newer export replaced it. hub-pipeline-export adds them when it
	// records the new zips and deletes each one after a grace period, so a
	// download that started before the replacement can finish. Internal to
	// the worker: never sent to clients.
	ExportSupersededZips []TaskSupersededZip `json:"-" bson:"export_superseded_zips,omitempty"`

	// ExportPendingForwards lists the recordings the last export could not
	// include because they were still on an edge Vault, and how long the
	// export waits for them. hub-pipeline-export writes it when the export
	// completes, removes recordings as they arrive and queues a follow-up
	// export for them; hub-api resets it when an export is requested. Nil
	// when nothing is waited for.
	ExportPendingForwards *TaskPendingForwards `json:"export_pending_forwards,omitempty" bson:"export_pending_forwards,omitempty"`

	// ExportUpdatedAt is a heartbeat written by hub-pipeline-export
	// every time it transitions the export state (claim, status
	// updates, per-file download, release, complete) and by hub-api
	// when a new export run is requested. It lets the API detect
	// orphaned runs whose worker died without releasing the lock:
	// when (now - ExportUpdatedAt) exceeds the staleness threshold,
	// isExportActive treats the lock as released so the user can
	// retry instead of being blocked by a 409 forever.
	ExportUpdatedAt time.Time `json:"export_updated_at" bson:"export_updated_at,omitempty"`

	// ExportHeartbeatAgeSeconds is computed at API response time
	// (NOT persisted — bson:"-") and ships the server-side delta
	// between now and ExportUpdatedAt so the frontend can render a
	// "stuck" state without depending on the user's local clock
	// (which may be skewed minutes or hours from server time).
	// A nil value means the task has never had a heartbeat written
	// (legacy / pre-feature tasks); a zero value means the heartbeat
	// was just written. The FE only interprets this field in
	// combination with the in-flight signal — see isExportActive
	// and getExportUiState for the rule.
	ExportHeartbeatAgeSeconds *int64 `json:"export_heartbeat_age_seconds,omitempty" bson:"-"`

	// ExportSelectionDirty signals that the curated bundle composition
	// (include_in_export flags on case_media / attachments, or a newly
	// added media row) changed since the last successful export
	// completion. Bumped to true by curation toggles and media inserts
	// in hub-api; cleared by hub-pipeline-export in CompleteExport.
	// The FE uses this to disable the Regenerate action when no
	// changes are pending and to surface a "selection changed" hint
	// next to the export status badge.
	ExportSelectionDirty bool `json:"export_selection_dirty" bson:"export_selection_dirty,omitempty"`

	// ExportSnapshot is what the last export was requested with, when it
	// was started from a selection (the export modal): hub-api writes it
	// with the request, hub-pipeline-export bundles exactly that and
	// leaves it on the task. Nil for an export started without a
	// selection. Internal: never sent to clients, who get ExportChanges.
	ExportSnapshot *TaskExportSnapshot `json:"-" bson:"export_snapshot,omitempty"`

	// ExportChanges is computed by hub-api when it returns the case (NOT
	// persisted): what changed since the last export, measured against
	// ExportSnapshot. Set only while the export is marked out of date
	// (ExportSelectionDirty) and the last export has a snapshot; nil
	// otherwise, and the client falls back to ExportSelectionDirty alone.
	ExportChanges *TaskExportChanges `json:"export_changes,omitempty" bson:"-"`

	// Number of source case_media rows attached to this task. Mirrors
	// case_media documents where role == "source" and task_id matches.
	MediaCount int `json:"media_count" bson:"media_count,omitempty"`

	// Case archiving: copying every case_media row into the case folder on
	// the archive provider, separate from exports.
	//
	// ArchiveRequested is set whenever something enters the case (hub-api
	// when the case is created with media or media is added,
	// hub-pipeline-analysis when an edit completes). The archive loop in
	// hub-pipeline-export polls for it (indexed) and clears it only when
	// no row of the case is left to copy.
	//
	// ArchiveRequestedAt is when the task was last flagged after having
	// nothing to archive. Whoever sets ArchiveRequested sets it only when
	// the flag was false, so flagging an already flagged task keeps the
	// original time; the archive loop unsets it together with the flag.
	// It is the earliest a pending row can have started waiting (see
	// CaseArchiveSummary.OldestPendingAgeSeconds).
	//
	// ArchiveInProgress and ArchiveClaimedAt are the archive loop's claim,
	// separate from the export claim (ExportInProgress / ExportUpdatedAt)
	// so archiving never waits for or interrupts an export. A claim older
	// than 10 minutes may be taken over.
	//
	// Deprecated: ArchiveRequested, ArchiveRequestedAt, ArchiveInProgress
	// and ArchiveClaimedAt belonged to the polling archive loop. Archiving
	// is driven per row by the archive queue (CaseMedia.ArchivePending,
	// CaseMediaArchiveMessage); these fields are no longer written.
	//
	// ArchiveSummary is computed by hub-api from the case's rows when the
	// case is returned and never stored.
	ArchiveRequested   bool                `json:"archive_requested" bson:"archive_requested,omitempty"`
	ArchiveRequestedAt time.Time           `json:"archive_requested_at" bson:"archive_requested_at,omitempty"`
	ArchiveInProgress  bool                `json:"archive_in_progress" bson:"archive_in_progress,omitempty"`
	ArchiveClaimedAt   time.Time           `json:"archive_claimed_at" bson:"archive_claimed_at,omitempty"`
	ArchiveSummary     *CaseArchiveSummary `json:"archive_summary,omitempty" bson:"-"`

	// Retention / lifecycle.
	//
	// RetentionDays captures the *policy intent*: how many days the
	// case should be kept after its retention anchor (typically the
	// moment the case is closed, falling back to CreationDate when
	// the case is still open). Nil means "use the workspace/tenant
	// default policy"; 0 is a valid explicit "delete on next sweep".
	//
	// ExpiresAt is the *materialized* date at which the cleanup
	// worker is allowed to purge the case (and its attachments,
	// media, comments, …). It is recomputed from RetentionDays on
	// write, EXCEPT when ExpiresAtOverridden is true. Nil means
	// "never expires". An index on this field powers the cleanup
	// sweep; do not use a Mongo TTL index — deletion must cascade
	// through the API so downstream storage (Vault, search, audit)
	// stays consistent.
	//
	// ExpiresAtOverridden is set to true the moment a user manually
	// edits ExpiresAt. Once set, policy changes will NOT silently
	// re-materialize ExpiresAt, so a granted extension cannot be
	// undone by a tenant-wide policy tweak. Clearing the override
	// (e.g. "reset to policy") flips this back to false.
	//
	// LegalHold, when true, suppresses cleanup unconditionally
	// regardless of ExpiresAt. It is intentionally a separate flag
	// from the retention date so audits can distinguish "kept longer
	// because investigator extended" from "kept because under legal
	// hold". Managed by a dedicated permission.
	RetentionDays       *int   `json:"retention_days,omitempty"        bson:"retention_days,omitempty"`
	ExpiresAt           *int64 `json:"expires_at,omitempty"            bson:"expires_at,omitempty"`
	ExpiresAtOverridden bool   `json:"expires_at_overridden,omitempty" bson:"expires_at_overridden,omitempty"`
	LegalHold           bool   `json:"legal_hold,omitempty"            bson:"legal_hold,omitempty"`

	// Related collections
	Comments []Comment `json:"comments" bson:"comments,omitempty"`
	Labels   []string  `json:"labels" bson:"labels,omitempty"`
	// Access is what the caller may do on this case, computed when it is
	// returned and never stored (RBAC spec 4.13).
	Access *ItemAccess `json:"access,omitempty" bson:"-"`
}

// CompressedPart is one zip of a case export.
type CompressedPart struct {
	File     string `json:"file" bson:"file"`         // storage key of the zip
	Provider string `json:"provider" bson:"provider"` // storage provider holding it
	Size     int64  `json:"size" bson:"size"`         // zip size in bytes
	Files    int    `json:"files" bson:"files"`       // recordings and attachments in this part
	Url      string `json:"url,omitempty" bson:"-"`   // signed download URL, set on read and never stored
}

// TaskExportStep is the step of a running export and its counter. The
// counters add up over the whole run, so a split export does not start
// again at 0 for every zip.
type TaskExportStep struct {
	Name    string `json:"name" bson:"name"`       // downloading | archiving | uploading
	Done    int    `json:"done" bson:"done"`       // files (archiving: recordings) this step finished
	Total   int    `json:"total" bson:"total"`     // files the step will handle, without the ones left out
	Skipped int    `json:"skipped" bson:"skipped"` // files left out so far (not signed, download failed)
}

// TaskPendingForwards is the set of recordings an export waits for while
// their edge Vault forwards them.
type TaskPendingForwards struct {
	Media       []primitive.ObjectID `json:"-" bson:"media"`                                       // case_media ids still waiting, never sent to clients
	Count       int                  `json:"count" bson:"count"`                                   // len(Media), for the page
	RequestedAt time.Time            `json:"requested_at" bson:"requested_at"`                     // when the forwards were requested
	Until       time.Time            `json:"until" bson:"until"`                                   // waiting stops after this
	LastArrival time.Time            `json:"last_arrival,omitempty" bson:"last_arrival,omitempty"` // when a waited-for recording last arrived
}

// TaskSupersededZip is a zip of an earlier export that a newer export
// replaced, waiting to be deleted.
type TaskSupersededZip struct {
	File         string    `json:"file" bson:"file"`                   // storage key of the zip
	Provider     string    `json:"provider" bson:"provider"`           // storage provider holding it
	SupersededAt time.Time `json:"superseded_at" bson:"superseded_at"` // when the newer export was recorded
	Attempts     int       `json:"attempts" bson:"attempts"`           // failed delete attempts so far
}

// Steps of a running export, stored in TaskExportStep.Name.
const (
	ExportStepDownloading = "downloading"
	ExportStepArchiving   = "archiving"
	ExportStepUploading   = "uploading"
)

// ExportErrorCode is why an export run failed, stored in Task.ExportError.
// The worker writes only the code; clients map it to a message and an
// action.
type ExportErrorCode string

// Export failure codes, one per "failed (…)" status hub-pipeline-export
// writes. The comment gives today's ExportStatus text.
const (
	ExportErrorDirectoryCreation       ExportErrorCode = "directory_creation"         // failed (directory creation)
	ExportErrorLoadMedia               ExportErrorCode = "load_media"                 // failed (load media)
	ExportErrorNothingToExport         ExportErrorCode = "nothing_to_export"          // failed (nothing to export)
	ExportErrorVaultSignError          ExportErrorCode = "vault_sign_error"           // failed (vault error)
	ExportErrorVaultNoUrls             ExportErrorCode = "vault_no_urls"              // failed (no media urls)
	ExportErrorDownloadsTimedOut       ExportErrorCode = "downloads_timed_out"        // failed (downloads timed out)
	ExportErrorDownloadsFailed         ExportErrorCode = "downloads_failed"           // failed (all downloads failed)
	ExportErrorAttachmentsTimedOut     ExportErrorCode = "attachments_timed_out"      // failed (attachments timed out)
	ExportErrorAttachmentsFailed       ExportErrorCode = "attachments_failed"         // failed (all attachments failed)
	ExportErrorEmptyBundle             ExportErrorCode = "empty_bundle"               // failed (empty bundle)
	ExportErrorCompressing             ExportErrorCode = "compressing"                // failed (compressing)
	ExportErrorZipUploadTimedOut       ExportErrorCode = "zip_upload_timed_out"       // failed (upload timed out)
	ExportErrorZipUploadFailed         ExportErrorCode = "zip_upload_failed"          // failed (zip upload), failed (storage rejected upload)
	ExportErrorZipUploadConnectionLost ExportErrorCode = "zip_upload_connection_lost" // failed (storage connection lost)
	ExportErrorPanic                   ExportErrorCode = "panic"                      // failed (panic)
)

// ExportErrorCodes returns every export failure code.
func ExportErrorCodes() []ExportErrorCode {
	return []ExportErrorCode{
		ExportErrorDirectoryCreation,
		ExportErrorLoadMedia,
		ExportErrorNothingToExport,
		ExportErrorVaultSignError,
		ExportErrorVaultNoUrls,
		ExportErrorDownloadsTimedOut,
		ExportErrorDownloadsFailed,
		ExportErrorAttachmentsTimedOut,
		ExportErrorAttachmentsFailed,
		ExportErrorEmptyBundle,
		ExportErrorCompressing,
		ExportErrorZipUploadTimedOut,
		ExportErrorZipUploadFailed,
		ExportErrorZipUploadConnectionLost,
		ExportErrorPanic,
	}
}

// CaseArchiveSummary is how far a case's rows are saved to the case
// folder. hub-api computes it from the case_media rows when it returns a
// case; it is never stored. Every row of the case counts once:
//
//   - Saved: the row's file is in the case folder.
//   - Pending: not saved yet and still to be copied
//     (CaseMedia.ArchivePending), including rows waiting for their
//     camera to forward the recording and rows waiting for a retry.
//   - Failed: not saved, no longer pending, after
//     CaseMediaArchiveMaxAttempts attempts or with a final ArchiveError
//     (for example a recording its camera never forwarded); left for a
//     person to retry.
//   - Missing: the file was gone before it could be copied
//     (CaseMedia.Missing).
//   - NotRequested: not saved, not missing, not failed and not pending:
//     rows added before the archive queue. They are not backfilled; they
//     count here until a user asks to save them (the archive retry
//     endpoint), and they are never reported as stuck.
type CaseArchiveSummary struct {
	Saved   int `json:"saved" bson:"saved"`
	Pending int `json:"pending" bson:"pending"`
	Failed  int `json:"failed" bson:"failed"`
	Missing int `json:"missing" bson:"missing"`
	// NotRequested counts unsaved rows that were never queued; see above.
	// Such rows are never Pending and never count towards
	// OldestPendingAgeSeconds.
	NotRequested int `json:"not_requested" bson:"not_requested"`

	// OldestPendingAgeSeconds is how long the oldest pending row has
	// waited, computed by the server so the user's clock does not matter
	// (like Task.ExportHeartbeatAgeSeconds). A row's wait is measured from
	// its CaseMedia.ArchivePendingSince, so rows of an old case queued
	// later do not all look stuck.
	// Nil when nothing is pending.
	OldestPendingAgeSeconds *int64 `json:"oldest_pending_age_seconds,omitempty" bson:"oldest_pending_age_seconds,omitempty"`
}

// ExportFile is the legacy media descriptor embedded on Task.ExportFiles.
// Kept only for the v20130101 API surface; new code uses CaseMedia.
type ExportFile struct {
	Timestamp         int64  `json:"timestamp" bson:"timestamp"`
	Key               string `json:"key" bson:"key,omitempty"`
	CameraId          string `json:"camera_id" bson:"camera_id,omitempty"`
	Provider          string `json:"provider" bson:"provider,omitempty"`
	Source            string `json:"source" bson:"source,omitempty"`
	VideoUrl          string `json:"video_url,omitempty" bson:"video_url,omitempty"`
	SpriteFile        string `json:"spriteFile" bson:"spriteFile"`
	SpriteProvider    string `json:"spriteProvider" bson:"spriteProvider"`
	SpriteUrl         string `json:"sprite_url,omitempty" bson:"sprite_url,omitempty"`
	SpriteInterval    int    `json:"spriteInterval" bson:"spriteInterval"`
	SpriteWidth       int    `json:"spriteWidth,omitempty" bson:"spriteWidth,omitempty"`
	SpriteHeight      int    `json:"spriteHeight,omitempty" bson:"spriteHeight,omitempty"`
	ThumbnailFile     string `json:"thumbnailFile" bson:"thumbnailFile"`
	ThumbnailProvider string `json:"thumbnailProvider" bson:"thumbnailProvider"`
	ThumbnailUrl      string `json:"thumbnail_url,omitempty" bson:"thumbnail_url,omitempty"`
}

type MediaWrapper struct {
	Time         string   `json:"time" bson:"time"`
	Timestamp    int64    `json:"timestamp" bson:"timestamp"`
	Description  string   `json:"description" bson:"description"`
	Index        int      `json:"index" bson:"index"`
	InstanceName string   `json:"instanceName" bson:"instanceName"`
	Labels       []string `json:"labels" bson:"labels"`
	Properties   []string `json:"properties" bson:"properties"`
	MetaData     Media    `json:"metadata" bson:"metadata"`
	FileUrl      string   `json:"src" bson:"src"`
	ThumbnailUrl string   `json:"thumbnailUrl" bson:"thumbnailUrl"`
	SpriteUrl    string   `json:"spriteUrl" bson:"spriteUrl"`
	Type         string   `json:"type" bson:"type"`
	Vault        bool     `json:"vault" bson:"vault"`
	TaskCreated  bool     `json:"task_created" bson:"task_created"`
	Persisted    bool     `json:"persisted" bson:"persisted"`
}
