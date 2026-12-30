package models

const (
	// AgentPauseStopMargin is how long (milliseconds) after its pause an Agent
	// may still report: its pod gets time to stop.
	AgentPauseStopMargin int64 = 60 * 1000
	// AgentStartPeriod is how long (milliseconds) after it was resumed an Agent
	// that has not reported yet counts as starting, not as offline.
	AgentStartPeriod int64 = 3 * 60 * 1000

	// maxAgentChangeFieldLength bounds what a Factory reports as By and Source.
	maxAgentChangeFieldLength = 64
)

// FactoryAgentChange says when and by whom an Agent was paused or resumed, as
// its Factory recorded it. It only describes the change: whether an Agent is
// paused follows from its replicas (FactoryAgent.IsPaused). An Agent scaled
// outside Factory has none.
type FactoryAgentChange struct {
	At     int64  `json:"at" bson:"at,omitempty"`                   // seconds since epoch, Factory clock
	By     string `json:"by,omitempty" bson:"by,omitempty"`         // Hub user id as the Factory received it; empty from the Factory's own UI
	Source string `json:"source,omitempty" bson:"source,omitempty"` // "hub" or "factory"
}

func (p *FactoryAgentChange) bounded() *FactoryAgentChange {
	if p == nil {
		return nil
	}
	return &FactoryAgentChange{
		At:     p.At,
		By:     truncateRunes(p.By, maxAgentChangeFieldLength),
		Source: truncateRunes(p.Source, maxAgentChangeFieldLength),
	}
}

func truncateRunes(value string, limit int) string {
	if runes := []rune(value); len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

// DevicePaused is set on a device whose Agent is paused: its Factory runs no
// pod for it, on purpose, until someone resumes it. It is not a pause of
// recording (RecordingState), during which the Agent keeps running.
type DevicePaused struct {
	At     int64  `json:"at"`               // milliseconds since epoch, hub clock
	By     string `json:"by,omitempty"`     // Hub user id, reported by the Factory
	Source string `json:"source,omitempty"` // "hub" or "factory"; empty when scaled down outside Factory
}

// IsPaused reports whether the Factory runs no pod for the Agent.
func (a FactoryAgent) IsPaused() bool {
	return a.Replicas == 0
}

// WithPause returns the link with the times the Agent was paused and resumed.
// stored is the link the device has now, nil without one, and agentLastSeen
// the Agent's last heartbeat; agent is the row the link was built from, and
// now the hub's clock (both milliseconds since epoch). The heartbeat writes
// the whole link, so the times have to be carried over. Those of another
// Factory or deployment say nothing about this Agent and are dropped.
func (l DeviceFactory) WithPause(stored *DeviceFactory, agentLastSeen int64, agent FactoryAgent, now int64) DeviceFactory {
	l.PausedAt, l.PausedBy, l.PausedSource, l.PauseReportedAt, l.ResumedAt = 0, "", "", 0, 0
	if stored == nil || stored.FactoryId != l.FactoryId || stored.Deployment != l.Deployment {
		stored = &DeviceFactory{}
	}
	l.ResumedAt = stored.ResumedAt
	if !agent.IsPaused() {
		// An Agent that kept reporting ran all along: nothing to resume.
		if stored.Paused(agentLastSeen) != nil {
			l.ResumedAt = now
		}
		return l
	}
	pause := agent.Paused.bounded()
	// Resumed and paused again between two heartbeats is another pause.
	samePause := stored.PausedAt > 0 &&
		(pause == nil || stored.PauseReportedAt == 0 || pause.At == stored.PauseReportedAt)
	if samePause {
		l.PausedAt, l.PausedBy, l.PausedSource, l.PauseReportedAt =
			stored.PausedAt, stored.PausedBy, stored.PausedSource, stored.PauseReportedAt
	} else {
		l.PausedAt = now
	}
	if pause != nil {
		l.PausedBy, l.PausedSource, l.PauseReportedAt = pause.By, pause.Source, pause.At
	}
	return l
}

// Paused returns the pause of the device's Agent, nil when it is not paused.
// An Agent that still reports after AgentPauseStopMargin runs, whatever the
// link says: a stale link never hides a working camera. agentLastSeen is the
// Agent's last heartbeat (milliseconds since epoch, hub clock).
func (l *DeviceFactory) Paused(agentLastSeen int64) *DevicePaused {
	if l == nil || l.PausedAt <= 0 || agentLastSeen > l.PausedAt+AgentPauseStopMargin {
		return nil
	}
	return &DevicePaused{At: l.PausedAt, By: l.PausedBy, Source: l.PausedSource}
}

// Starting reports whether the Agent was resumed at most AgentStartPeriod ago
// and has not reported since.
func (l *DeviceFactory) Starting(agentLastSeen, now int64) bool {
	return l != nil && l.PausedAt <= 0 && l.ResumedAt > 0 &&
		agentLastSeen < l.ResumedAt && now-l.ResumedAt <= AgentStartPeriod
}

// SilentSince is the time to count an Agent's silence from: its last contact,
// or the moment it was resumed when that is later. The time it was paused is
// not silence.
func (l *DeviceFactory) SilentSince(lastContact int64) int64 {
	if l != nil && l.ResumedAt > lastContact {
		return l.ResumedAt
	}
	return lastContact
}

// Paused returns the pause of the device's Agent (DeviceFactory.Paused).
func (d Device) Paused() *DevicePaused {
	return d.Factory.Paused(d.AgentLastSeen)
}

// Starting reports whether the device's Agent is starting after a pause
// (DeviceFactory.Starting).
func (d Device) Starting(now int64) bool {
	return d.Factory.Starting(d.AgentLastSeen, now)
}
