package models

// CaseMediaArchiveQueue is the queue archive messages are published to.
// One message asks the archive worker to copy one case_media row into
// its case folder on the archive storage.
const CaseMediaArchiveQueue = "kcloud-archive-queue"

// CaseMediaArchiveReason says why an archive message was published. It
// is informational (logs, metrics): the worker reads the row and does
// what its state requires whatever the reason.
type CaseMediaArchiveReason string

const (
	// CaseMediaArchiveReasonAdded: the row was added to the case.
	CaseMediaArchiveReasonAdded CaseMediaArchiveReason = "added"
	// CaseMediaArchiveReasonEditCompleted: the row's edit (redaction,
	// trim) completed and its file can be copied.
	CaseMediaArchiveReasonEditCompleted CaseMediaArchiveReason = "edit_completed"
	// CaseMediaArchiveReasonRetry: a person asked to retry, or to save
	// a case that predates the archive queue.
	CaseMediaArchiveReasonRetry CaseMediaArchiveReason = "retry"
	// CaseMediaArchiveReasonExport: an export found the row outside the
	// case folder.
	CaseMediaArchiveReasonExport CaseMediaArchiveReason = "export"
	// CaseMediaArchiveReasonSweep: the archive sweep re-sent a row that
	// stayed pending (a lost message, a backoff that ended, or a
	// recording that arrived from its camera).
	CaseMediaArchiveReasonSweep CaseMediaArchiveReason = "sweep"
)

// CaseMediaArchiveMessage is the payload of an archive message.
// Messages may be delivered more than once and in any order; the worker
// treats the row in the database as the truth and does nothing for a
// row that is already saved, missing or failed for good.
type CaseMediaArchiveMessage struct {
	CaseMediaId string                 `json:"caseMediaId"`
	TaskId      string                 `json:"taskId"`
	Reason      CaseMediaArchiveReason `json:"reason,omitempty"`
}
