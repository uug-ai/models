package models

import "testing"

func TestRecordingStatePausedAt(t *testing.T) {
	paused := &RecordingState{State: StateNoRecording, Until: 1000}
	tests := []struct {
		name  string
		state *RecordingState
		now   int64
		want  bool
	}{
		{"not reported", nil, 10, false},
		{"active", &RecordingState{State: StateActive}, 10, false},
		{"paused", paused, 999, true},
		{"ended", paused, 1000, false},
		{"pause without an end", &RecordingState{State: StateNoRecording}, 10, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.state.PausedAt(test.now); got != test.want {
				t.Fatalf("PausedAt(%d) = %v, want %v", test.now, got, test.want)
			}
		})
	}
}
