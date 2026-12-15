package models

import (
	"encoding/json"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// hub-api writes export_snapshot with its own struct; Task must read the
// same document back, keep it from clients and never store the computed
// changes.
func TestExportSnapshotIsStoredButNotServed(t *testing.T) {
	media, attachment := primitive.NewObjectID(), primitive.NewObjectID()
	written, err := bson.Marshal(bson.M{"export_snapshot": bson.M{
		"revision":    int64(4),
		"media":       []primitive.ObjectID{media},
		"attachments": []primitive.ObjectID{attachment},
	}})
	if err != nil {
		t.Fatalf("bson.Marshal() error = %v", err)
	}
	var task Task
	if err := bson.Unmarshal(written, &task); err != nil {
		t.Fatalf("bson.Unmarshal() error = %v", err)
	}
	snapshot := task.ExportSnapshot
	if snapshot == nil || snapshot.Revision != 4 || len(snapshot.Media) != 1 || snapshot.Media[0] != media ||
		len(snapshot.Attachments) != 1 || snapshot.Attachments[0] != attachment {
		t.Fatalf("export_snapshot was not read: %+v", snapshot)
	}

	task.ExportChanges = &TaskExportChanges{Revision: 4, AffectsExport: true, RecordingsAdded: 1}
	stored, err := bson.Marshal(task)
	if err != nil {
		t.Fatalf("bson.Marshal(task) error = %v", err)
	}
	var doc bson.M
	if err := bson.Unmarshal(stored, &doc); err != nil {
		t.Fatalf("bson.Unmarshal(doc) error = %v", err)
	}
	if _, ok := doc["export_changes"]; ok {
		t.Errorf("export_changes is stored: %v", doc["export_changes"])
	}
	if _, ok := doc["export_snapshot"]; !ok {
		t.Errorf("export_snapshot is not stored back")
	}

	served, err := json.Marshal(task)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if strings.Contains(string(served), "export_snapshot") || strings.Contains(string(served), media.Hex()) {
		t.Errorf("JSON serves the snapshot: %s", served)
	}
	if !strings.Contains(string(served), `"export_changes":{"revision":4,"affects_export":true,"recordings_added":1}`) {
		t.Errorf("JSON misses the changes: %s", served)
	}
}

func TestExportChangesAlwaysSendAffectsExport(t *testing.T) {
	served, err := json.Marshal(TaskExportChanges{Revision: 2})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(served) != `{"revision":2,"affects_export":false}` {
		t.Errorf("unchanged export = %s", served)
	}
	if got := (TaskExportChanges{RecordingsAdded: 1, VersionsChanged: 2, AttachmentsRemoved: 3}).Total(); got != 6 {
		t.Errorf("Total() = %d, want 6", got)
	}
}
