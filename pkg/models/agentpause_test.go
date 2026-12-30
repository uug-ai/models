package models

import (
	"encoding/json"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const pauseNow int64 = 1_798_626_600_000

func TestDeviceFactoryWithPause(t *testing.T) {
	running := FactoryAgent{Replicas: 1, Available: 1}
	paused := FactoryAgent{Paused: &FactoryAgentChange{At: 1, By: "user-1", Source: "hub"}}
	link := DeviceFactory{FactoryKey: "factory", Deployment: "agent-gate"}
	pausedLink := link
	pausedLink.PausedAt, pausedLink.PausedBy, pausedLink.PausedSource = pauseNow, "user-1", "hub"
	pausedLink.PauseReportedAt = 1
	resumedLink := link
	resumedLink.ResumedAt = pauseNow + 5_000

	otherFactory, otherDeployment := pausedLink, resumedLink
	otherFactory.FactoryId = primitive.NewObjectID()
	otherDeployment.Deployment = "agent-old"

	tests := []struct {
		name   string
		stored *DeviceFactory
		agent  FactoryAgent
		now    int64
		want   DeviceFactory
	}{
		{"moved from another Factory, running", &otherFactory, running, pauseNow + 5_000, link},
		{"moved from another Factory, paused", &otherFactory, paused, pauseNow, pausedLink},
		{"moved from another deployment", &otherDeployment, running, pauseNow + 5_000, link},
		{"a Factory that no longer says who", &pausedLink, FactoryAgent{}, pauseNow + 60_000, pausedLink},
		{"resumed and paused again between heartbeats", &pausedLink, FactoryAgent{Paused: &FactoryAgentChange{At: 90, Source: "factory"}}, pauseNow + 90_000, func() DeviceFactory {
			l := link
			l.PausedAt, l.PausedSource, l.PauseReportedAt = pauseNow+90_000, "factory", 90
			return l
		}()},
		{"new link of a running agent", nil, running, pauseNow, link},
		{"new link of a paused agent", nil, paused, pauseNow, pausedLink},
		{"stays running", &link, running, pauseNow, link},
		{"pause", &link, paused, pauseNow, pausedLink},
		{"stays paused, keeps the first time", &pausedLink, paused, pauseNow + 60_000, pausedLink},
		{"resume", &pausedLink, running, pauseNow + 5_000, resumedLink},
		{"stays resumed, keeps the time", &resumedLink, running, pauseNow + 65_000, resumedLink},
		{"scaled down outside Factory", &link, FactoryAgent{}, pauseNow, func() DeviceFactory { l := link; l.PausedAt = pauseNow; return l }()},
		{"paused again", &resumedLink, paused, pauseNow + 90_000, func() DeviceFactory {
			l := pausedLink
			l.PausedAt, l.ResumedAt = pauseNow+90_000, resumedLink.ResumedAt
			return l
		}()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := link.WithPause(tt.stored, pauseNow-1_000, tt.agent, tt.now); got != tt.want {
				t.Fatalf("WithPause() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// An Agent that reported all along was not paused, so it is not starting now.
func TestWithPauseOfAnAgentThatKeptReporting(t *testing.T) {
	stored := &DeviceFactory{PausedAt: pauseNow}
	lastSeen := pauseNow + AgentPauseStopMargin + 1
	if got := (DeviceFactory{}).WithPause(stored, lastSeen, FactoryAgent{Replicas: 1}, lastSeen+1); got != (DeviceFactory{}) {
		t.Fatalf("WithPause() = %+v", got)
	}
}

func TestPausedDeviceIsDisconnected(t *testing.T) {
	device := Device{AgentLastSeen: pauseNow, Factory: &DeviceFactory{PausedAt: pauseNow}}
	if got := device.ConnectionStatus(pauseNow+1_000, DeviceThresholds{}); got != DeviceConnectionDisconnected {
		t.Errorf("paused: %s", got)
	}
	device.AgentLastSeen = pauseNow + AgentPauseStopMargin + 1
	if got := device.ConnectionStatus(device.AgentLastSeen, DeviceThresholds{}); got != DeviceConnectionConnected {
		t.Errorf("a link that says paused of an agent that reports: %s", got)
	}
}

func TestDevicePaused(t *testing.T) {
	link := &DeviceFactory{PausedAt: pauseNow, PausedBy: "user-1", PausedSource: "hub"}
	tests := []struct {
		name     string
		factory  *DeviceFactory
		lastSeen int64
		want     bool
	}{
		{"no factory", nil, pauseNow, false},
		{"not paused", &DeviceFactory{ResumedAt: pauseNow}, pauseNow - 1, false},
		{"never reported", link, 0, true},
		{"last report before the pause", link, pauseNow - 1_000, true},
		{"pod still stopping", link, pauseNow + AgentPauseStopMargin, true},
		{"reports after the pause", link, pauseNow + AgentPauseStopMargin + 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Device{Factory: tt.factory, AgentLastSeen: tt.lastSeen}.Paused()
			if (got != nil) != tt.want {
				t.Fatalf("Paused() = %+v, want paused %v", got, tt.want)
			}
			if got != nil && *got != (DevicePaused{At: pauseNow, By: "user-1", Source: "hub"}) {
				t.Fatalf("Paused() = %+v", got)
			}
		})
	}
}

func TestDeviceStartingAndSilentSince(t *testing.T) {
	resumed := &DeviceFactory{ResumedAt: pauseNow}
	day := int64(24 * 60 * 60 * 1000)
	tests := []struct {
		name         string
		factory      *DeviceFactory
		lastSeen     int64
		now          int64
		wantStarting bool
		wantSilent   int64
	}{
		{"no factory", nil, pauseNow - day, pauseNow, false, pauseNow - day},
		{"never paused", &DeviceFactory{}, pauseNow - day, pauseNow, false, pauseNow - day},
		{"just resumed", resumed, pauseNow - day, pauseNow + 1_000, true, pauseNow},
		{"end of the start period", resumed, pauseNow - day, pauseNow + AgentStartPeriod, true, pauseNow},
		{"does not come back", resumed, pauseNow - day, pauseNow + AgentStartPeriod + 1, false, pauseNow},
		{"reports again", resumed, pauseNow + 20_000, pauseNow + 30_000, false, pauseNow + 20_000},
		{"paused again", &DeviceFactory{ResumedAt: pauseNow, PausedAt: pauseNow + 5}, pauseNow - day, pauseNow + 10, false, pauseNow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := Device{Factory: tt.factory, AgentLastSeen: tt.lastSeen}
			if got := device.Starting(tt.now); got != tt.wantStarting {
				t.Errorf("Starting() = %v, want %v", got, tt.wantStarting)
			}
			if got := tt.factory.SilentSince(tt.lastSeen); got != tt.wantSilent {
				t.Errorf("SilentSince() = %d, want %d", got, tt.wantSilent)
			}
		})
	}
}

// A heartbeat of a Factory that cannot pause has no paused field: it must not
// change the content hash, and an Agent without replicas is still paused.
func TestFactoryHeartbeatPaused(t *testing.T) {
	heartbeat := fullFactoryHeartbeat()
	before := heartbeat.ContentHash()
	data, err := json.Marshal(heartbeat)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "paused") {
		t.Fatalf("a running agent reports paused: %s", data)
	}

	heartbeat.Agents[1].Replicas = 0
	if !heartbeat.Agents[1].Reported().IsPaused() || heartbeat.Agents[0].Reported().IsPaused() {
		t.Fatal("IsPaused does not follow the replicas")
	}
	heartbeat.Agents[1].Paused = &FactoryAgentChange{At: 5, By: strings.Repeat("é", 200), Source: "hub"}
	if heartbeat.ContentHash() == before {
		t.Fatal("a pause does not change the content hash")
	}
	agent := heartbeat.Agents[1].Reported()
	if agent.Paused.By != strings.Repeat("é", 64) || agent.Paused.At != 5 || agent.Paused.Source != "hub" {
		t.Fatalf("Reported().Paused = %+v", agent.Paused)
	}

	factory := Factory{Agents: reportedAgents(heartbeat)}
	if got := factory.RuntimeMetadata(factoryReceivedAt, DeviceThresholds{}); got.AgentsPaused != 1 || got.AgentsRunning != 1 || got.AgentsTotal != 2 {
		t.Fatalf("RuntimeMetadata() = %+v", got)
	}
	agent.Resumed = &FactoryAgentChange{At: 6}
	redacted := agent.Redacted()
	if redacted.Paused != nil || redacted.Resumed != nil || !redacted.IsPaused() {
		t.Fatalf("Redacted() = %+v", redacted)
	}
}

func TestDeviceFactoryPauseFieldsAreOptional(t *testing.T) {
	data, err := bson.Marshal(DeviceFactory{FactoryKey: "factory"})
	if err != nil {
		t.Fatal(err)
	}
	var raw bson.M
	if err := bson.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"pausedAt", "pausedBy", "pausedSource", "pauseReportedAt", "resumedAt"} {
		if _, ok := raw[field]; ok {
			t.Errorf("a link of an agent that was never paused stores %s", field)
		}
	}
}
