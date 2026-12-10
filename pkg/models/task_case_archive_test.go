package models

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func TestTaskArchiveAndExportErrorFieldsRoundTrip(t *testing.T) {
	claimedAt := time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)
	task := Task{
		ArchiveRequested:    true,
		ArchiveRequestedAt:  claimedAt.Add(-time.Minute),
		ArchiveInProgress:   true,
		ArchiveClaimedAt:    claimedAt,
		ExportError:         ExportErrorVaultNoUrls,
		ExportSelectedCount: 102,
	}

	raw, err := bson.Marshal(task)
	if err != nil {
		t.Fatalf("bson.Marshal() error = %v", err)
	}
	doc := bson.Raw(raw)
	for key, want := range map[string]interface{}{
		"archive_requested":     true,
		"archive_in_progress":   true,
		"export_error":          "vault_no_urls",
		"export_selected_count": int32(102),
	} {
		got, err := doc.LookupErr(key)
		if err != nil {
			t.Fatalf("%s not stored: %v", key, err)
		}
		var value interface{}
		if err := got.Unmarshal(&value); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if value != want {
			t.Errorf("%s = %#v, want %#v", key, value, want)
		}
	}
	for _, key := range []string{"archive_requested_at", "archive_claimed_at"} {
		if _, err := doc.LookupErr(key); err != nil {
			t.Errorf("%s not stored: %v", key, err)
		}
	}

	var stored Task
	if err := bson.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("bson.Unmarshal() error = %v", err)
	}
	if !stored.ArchiveRequested || !stored.ArchiveRequestedAt.Equal(task.ArchiveRequestedAt) || !stored.ArchiveInProgress || !stored.ArchiveClaimedAt.Equal(claimedAt) ||
		stored.ExportError != ExportErrorVaultNoUrls || stored.ExportSelectedCount != 102 {
		t.Errorf("fields did not round-trip: %+v", stored)
	}

	served, err := json.Marshal(task)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	for _, want := range []string{
		`"archive_requested":true`,
		`"archive_requested_at":"2026-12-10T09:29:00Z"`,
		`"archive_in_progress":true`,
		`"archive_claimed_at":"2026-12-10T09:30:00Z"`,
		`"export_error":"vault_no_urls"`,
		`"export_selected_count":102`,
	} {
		if !strings.Contains(string(served), want) {
			t.Errorf("JSON misses %s: %s", want, served)
		}
	}
}

func TestTaskWithoutArchiveStateStoresNothing(t *testing.T) {
	raw, err := bson.Marshal(Task{})
	if err != nil {
		t.Fatalf("bson.Marshal() error = %v", err)
	}
	for _, key := range []string{"archive_requested", "archive_requested_at", "archive_in_progress", "archive_claimed_at", "export_error", "export_selected_count", "archive_summary"} {
		if _, err := bson.Raw(raw).LookupErr(key); err == nil {
			t.Errorf("%s stored on an empty task", key)
		}
	}
	served, err := json.Marshal(Task{})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	for _, key := range []string{"export_error", "archive_summary"} {
		if strings.Contains(string(served), `"`+key+`"`) {
			t.Errorf("%s served on an empty task: %s", key, served)
		}
	}
}

func TestTaskArchiveSummaryIsServedButNeverStored(t *testing.T) {
	age := int64(960)
	task := Task{ArchiveSummary: &CaseArchiveSummary{Saved: 98, Pending: 2, Failed: 1, Missing: 1, OldestPendingAgeSeconds: &age}}

	raw, err := bson.Marshal(task)
	if err != nil {
		t.Fatalf("bson.Marshal() error = %v", err)
	}
	if _, err := bson.Raw(raw).LookupErr("archive_summary"); err == nil {
		t.Errorf("archive_summary stored on the task")
	}

	served, err := json.Marshal(task)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	want := `"archive_summary":{"saved":98,"pending":2,"failed":1,"missing":1,"not_requested":0,"oldest_pending_age_seconds":960}`
	if !strings.Contains(string(served), want) {
		t.Errorf("JSON misses %s: %s", want, served)
	}

	nothingPending, err := json.Marshal(CaseArchiveSummary{Saved: 3})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if got := string(nothingPending); got != `{"saved":3,"pending":0,"failed":0,"missing":0,"not_requested":0}` {
		t.Errorf("summary without pending rows = %s", got)
	}
}

func TestExportErrorCodes(t *testing.T) {
	want := []string{
		"directory_creation",
		"load_media",
		"nothing_to_export",
		"vault_sign_error",
		"vault_no_urls",
		"downloads_timed_out",
		"downloads_failed",
		"attachments_timed_out",
		"attachments_failed",
		"empty_bundle",
		"compressing",
		"zip_upload_timed_out",
		"zip_upload_failed",
		"zip_upload_connection_lost",
		"panic",
	}
	codes := ExportErrorCodes()
	if len(codes) != len(want) {
		t.Fatalf("ExportErrorCodes() has %d codes, want %d", len(codes), len(want))
	}
	for i, code := range codes {
		if string(code) != want[i] {
			t.Errorf("ExportErrorCodes()[%d] = %q, want %q", i, code, want[i])
		}
	}
}

func TestCaseMediaArchiveFieldsRoundTrip(t *testing.T) {
	row := CaseMedia{
		ArchiveError:         "vault: no download link",
		ArchiveAttempts:      3,
		ArchiveNextAttemptAt: 1765359000,
		Missing:              true,
	}

	raw, err := bson.Marshal(row)
	if err != nil {
		t.Fatalf("bson.Marshal() error = %v", err)
	}
	for _, key := range []string{"archive_error", "archive_attempts", "archive_next_attempt_at", "missing"} {
		if _, err := bson.Raw(raw).LookupErr(key); err != nil {
			t.Errorf("%s not stored: %v", key, err)
		}
	}
	var stored CaseMedia
	if err := bson.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("bson.Unmarshal() error = %v", err)
	}
	if stored.ArchiveError != row.ArchiveError || stored.ArchiveAttempts != 3 ||
		stored.ArchiveNextAttemptAt != row.ArchiveNextAttemptAt || !stored.Missing {
		t.Errorf("fields did not round-trip: %+v", stored)
	}

	served, err := json.Marshal(row)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	for _, want := range []string{
		`"archiveError":"vault: no download link"`,
		`"archiveAttempts":3`,
		`"archiveNextAttemptAt":1765359000`,
		`"missing":true`,
	} {
		if !strings.Contains(string(served), want) {
			t.Errorf("JSON misses %s: %s", want, served)
		}
	}
}

func TestCaseMediaWithoutArchiveStateStoresNothing(t *testing.T) {
	raw, err := bson.Marshal(CaseMedia{})
	if err != nil {
		t.Fatalf("bson.Marshal() error = %v", err)
	}
	for _, key := range []string{"archive_error", "archive_attempts", "archive_next_attempt_at", "missing"} {
		if _, err := bson.Raw(raw).LookupErr(key); err == nil {
			t.Errorf("%s stored on a row that was never archived", key)
		}
	}
	served, err := json.Marshal(CaseMedia{})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	for _, key := range []string{"archiveError", "archiveAttempts", "archiveNextAttemptAt", "missing"} {
		if strings.Contains(string(served), `"`+key+`"`) {
			t.Errorf("%s served on a row that was never archived: %s", key, served)
		}
	}
}
