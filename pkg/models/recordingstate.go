package models

// RecordingState is whether an agent is allowed to record, as reported in its
// heartbeat. A pause always has an end: the agent starts recording again by
// itself when Until passes, also without a connection to the hub.
type RecordingState struct {
	// State is StateActive or StateNoRecording.
	State StateEnum `json:"state" bson:"state" example:"no_recording"`
	// Until is when a pause ends (seconds since epoch, agent clock); 0 when active.
	Until int64 `json:"until,omitempty" bson:"until,omitempty" example:"1798401600"`
	// Since is when the pause was applied (seconds since epoch, agent clock); 0 when active.
	Since int64 `json:"since,omitempty" bson:"since,omitempty" example:"1798394401"`
	// RequestedBy is the id of the user who paused, as the agent received it.
	RequestedBy string `json:"requestedBy,omitempty" bson:"requestedBy,omitempty"`
	// Disabled is set when recording is turned off in the agent's configuration,
	// so a pause would change nothing.
	Disabled bool `json:"disabled,omitempty" bson:"disabled,omitempty"`
	// Changes lists the last changes, oldest first. A pause and a resume between
	// two heartbeats are only visible here.
	Changes []RecordingStateChange `json:"changes,omitempty" bson:"changes,omitempty"`
}

// RecordingStateChange is one pause, resume or expiry of a pause on an agent.
type RecordingStateChange struct {
	// IssuedAt identifies the request that led to the change (milliseconds since
	// epoch, clock of the client that sent it). When a pause ends by itself it is
	// the IssuedAt of that pause.
	IssuedAt int64 `json:"issuedAt" bson:"issuedAt" example:"1798394400123"`
	// State is the state the agent changed to.
	State StateEnum `json:"state" bson:"state" example:"no_recording"`
	// Until is when the pause ends (seconds since epoch); 0 when active.
	Until int64 `json:"until,omitempty" bson:"until,omitempty" example:"1798401600"`
	// At is when the agent applied the change (seconds since epoch, agent clock).
	At int64 `json:"at" bson:"at" example:"1798394401"`
	// By is the id of the user who asked for it; empty when a pause ended by itself.
	By string `json:"by,omitempty" bson:"by,omitempty"`
}

// PausedAt reports whether recording is paused at now (seconds since epoch).
// It is false for an agent that does not report a recording state, and once
// Until has passed even when no newer heartbeat has arrived yet.
func (s *RecordingState) PausedAt(now int64) bool {
	return s != nil && s.State == StateNoRecording && now < s.Until
}
