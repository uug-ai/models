package api

import (
	"encoding/json"
	"strings"
	"testing"
)

// The case list merges overview results into the cases it holds, so
// export_selection_dirty must be sent when false too, or an old true would
// stay after the export is rebuilt.
func TestTaskOverviewAlwaysSendsExportSelectionDirty(t *testing.T) {
	for _, dirty := range []bool{false, true} {
		body, err := json.Marshal(TaskOverview{ExportSelectionDirty: dirty})
		if err != nil {
			t.Fatal(err)
		}
		want := `"export_selection_dirty":false`
		if dirty {
			want = `"export_selection_dirty":true`
		}
		if !strings.Contains(string(body), want) {
			t.Fatalf("TaskOverview{ExportSelectionDirty: %v} = %s, want it to contain %s", dirty, body, want)
		}
	}
}
