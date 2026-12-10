package api

import "testing"

func TestTaskAttachmentStorageRefused(t *testing.T) {
	if got := TaskAttachmentStorageRefused.String(); got != "Task_attachment_storage_refused" {
		t.Fatalf("String() = %q", got)
	}
	want := "The attachment storage refused the request. Contact your administrator."
	for _, lang := range []string{"en", "nl"} {
		if got := TaskAttachmentStorageRefused.Translate(lang); got != want {
			t.Fatalf("Translate(%q) = %q, want %q", lang, got, want)
		}
	}
}
