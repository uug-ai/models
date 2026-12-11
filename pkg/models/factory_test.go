package models

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const factoryReceivedAt = int64(1796980320000) // 2026-12-11 09:12:00 UTC

func fullFactoryHeartbeat() FactoryHeartbeat {
	return FactoryHeartbeat{
		ReceivedAt:     factoryReceivedAt,
		CloudPublicKey: "FACTORYPUBLICKEY",
		Key:            "f9QeTn2kA7bXcL0pR4sV8wY1zD5gH3",
		Name:           "kerberos-factory@node-1",
		Version:        "v2.4.0",
		Release:        "51243b4",
		Engine:         "kubernetes",
		Configuration:  "configmap",
		Namespace:      "kerberos-factory",
		Hostname:       "kerberos-factory-6d9f",
		RemoteControl:  true,
		AgentImage:     "kerberos/agent:v3.16.0",
		StartedAt:      time.UnixMilli(factoryReceivedAt - 3_600_000).UTC(),
		Agents: []FactoryHeartbeatAgent{
			{
				Key: "kNw2office17", Deployment: "agent-office-camera17", Image: "kerberos/agent:v3.16.0",
				ConfigStore: "configmap", HubKey: "FACTORYPUBLICKEY", Replicas: 1, Available: 1,
				Phase: "Running", Node: "node-2",
			},
			{
				Key: "kNw2gate03", Deployment: "agent-gate-03", Image: "kerberos/agent:v3.16.0",
				ConfigStore: "configmap", HubKey: "OTHERPROJECTKEY", Replicas: 1, Available: 0,
				Phase: "CrashLoopBackOff", Restarts: 7, Node: "node-3", Proof: "U2FsdGVkX1-proof",
			},
		},
	}
}

func reportedAgents(h FactoryHeartbeat) []FactoryAgent {
	agents := make([]FactoryAgent, 0, len(h.Agents))
	for _, agent := range h.Agents {
		agents = append(agents, agent.Reported())
	}
	return agents
}

// The heartbeat body as the spec shows it decodes into FactoryHeartbeat.
func TestFactoryHeartbeatDecodesWireFormat(t *testing.T) {
	body := `{
		"key": "f9Qe", "name": "kerberos-factory@node-1", "version": "v2.4.0", "release": "51243b4",
		"engine": "kubernetes", "configuration": "configmap", "namespace": "kerberos-factory",
		"hostname": "kerberos-factory-6d", "remoteControl": true, "agentImage": "kerberos/agent:v3.14.11",
		"startedAt": "2026-12-11T09:12:00Z",
		"agents": [{"key": "kNw2", "deployment": "agent-office-camera17", "image": "kerberos/agent:v3.14.11",
			"configStore": "configmap", "hubKey": "ABCD", "proof": "U2FsdGVk", "replicas": 1, "available": 1,
			"phase": "Running", "restarts": 0, "node": "node-2"}]
	}`
	var heartbeat FactoryHeartbeat
	if err := json.Unmarshal([]byte(body), &heartbeat); err != nil {
		t.Fatal(err)
	}
	if heartbeat.Key != "f9Qe" || !heartbeat.RemoteControl || heartbeat.Configuration != "configmap" {
		t.Fatalf("heartbeat = %+v", heartbeat)
	}
	if got := heartbeat.StartedAt.UnixMilli(); got != factoryReceivedAt {
		t.Fatalf("startedAt = %d, want %d", got, factoryReceivedAt)
	}
	if len(heartbeat.Agents) != 1 || heartbeat.Agents[0].Proof != "U2FsdGVk" || heartbeat.Agents[0].HubKey != "ABCD" {
		t.Fatalf("agents = %+v", heartbeat.Agents)
	}
	if err := heartbeat.Validate(); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
}

// Every Factory path is owned by exactly one writer: the upsert filter, the
// heartbeat, user edits, or nobody (computed at read time).
func TestFactoryHeartbeatCoversReportedFields(t *testing.T) {
	set := fullFactoryHeartbeat().ProvisionSet(nil)
	notHeartbeat := map[string]bool{
		"_id": true, "key": true, "organisationId": true, "projectId": true, // upsert filter
		"metadata": true, // FactoryPatch
		"audit":    true, // ProvisionSet writes audit.createdAt only
	}
	for _, path := range bsonFieldPaths("", Factory{}) {
		_, written := set[path]
		if notHeartbeat[path] && written {
			t.Errorf("heartbeat writes %s", path)
		}
		if !notHeartbeat[path] && !written {
			t.Errorf("heartbeat does not write %s", path)
		}
	}
	if _, ok := set["audit.createdAt"]; !ok {
		t.Error("ProvisionSet does not write audit.createdAt")
	}
}

func TestFactoryHeartbeatAndPatchPathsAreDisjoint(t *testing.T) {
	text := "x"
	patch := FactoryPatch{Name: &text, Description: &text}
	userPaths := patch.ToSet()
	if len(userPaths) != 2 {
		t.Fatalf("ToSet() = %v", userPaths)
	}
	for path := range fullFactoryHeartbeat().ProvisionSet(nil) {
		for userPath := range userPaths {
			if path == userPath || strings.HasPrefix(path, userPath+".") || strings.HasPrefix(userPath, path+".") {
				t.Errorf("heartbeat path %s overlaps user path %s", path, userPath)
			}
		}
	}
}

// The factory heartbeat's device path overlaps neither device writer.
func TestDeviceFactoryLinkIsDisjointFromDeviceWriters(t *testing.T) {
	text := "x"
	flag := true
	when := time.Now()
	number := 1.0
	list := []string{"x"}
	patch := DevicePatch{
		Name: &text, Color: &text, Brand: &text, Model: &text, Description: &text,
		Hidden: &flag, LastMaintenance: &when, InstallationDate: &when,
		OnFloorPlans: &list, FieldOfView: &number, FeaturePermissions: &DeviceFeaturePermissions{},
		Location: &Location{Address: text}, SystemTags: &list,
	}
	paths := []string{}
	for _, set := range []map[string]interface{}{fullHeartbeat().ProvisionSet(), patch.ToSet(), patch.CameraToSet()} {
		for path := range set {
			paths = append(paths, path)
		}
	}
	link := fullFactoryHeartbeat().DeviceLink(primitive.NewObjectID(), FactoryAgent{Deployment: "agent-x"})
	for linkPath := range link.Set() {
		for _, path := range paths {
			if path == linkPath || strings.HasPrefix(path, linkPath+".") || strings.HasPrefix(linkPath, path+".") {
				t.Errorf("factory link path %s overlaps device path %s", linkPath, path)
			}
		}
	}
	found := false
	for _, path := range bsonFieldPaths("", Device{}) {
		found = found || path == DeviceFactoryPath
	}
	if !found {
		t.Fatalf("Device has no %q field", DeviceFactoryPath)
	}
}

func TestFactoryHeartbeatRefreshSetIsSubsetOfFullSet(t *testing.T) {
	heartbeat := fullFactoryHeartbeat()
	refresh := heartbeat.RefreshSet()
	if !reflect.DeepEqual(refresh, map[string]interface{}{"lastSeen": factoryReceivedAt}) {
		t.Fatalf("RefreshSet() = %v", refresh)
	}
	full := heartbeat.FullSet(reportedAgents(heartbeat))
	for path, value := range refresh {
		if !reflect.DeepEqual(full[path], value) {
			t.Errorf("FullSet[%s] = %v, RefreshSet has %v", path, full[path], value)
		}
	}
}

func TestFactoryHeartbeatFullSet(t *testing.T) {
	heartbeat := fullFactoryHeartbeat()
	set := heartbeat.FullSet(reportedAgents(heartbeat))
	if set["startedAt"] != factoryReceivedAt-3_600_000 {
		t.Fatalf("startedAt = %v", set["startedAt"])
	}
	if set["contentWrittenAt"] != factoryReceivedAt || set["contentHash"] != heartbeat.ContentHash() {
		t.Fatalf("content stamp = %v / %v", set["contentWrittenAt"], set["contentHash"])
	}
	if agents := set["agents"].([]FactoryAgent); len(agents) != 2 || agents[1].Phase != "CrashLoopBackOff" {
		t.Fatalf("agents = %+v", agents)
	}

	// A Factory without Agents clears the stored list rather than keeping it.
	heartbeat.Agents = nil
	if agents, ok := heartbeat.FullSet(nil)["agents"].([]FactoryAgent); !ok || agents == nil || len(agents) != 0 {
		t.Fatalf("agents for no Agents = %#v, want an empty list", heartbeat.FullSet(nil)["agents"])
	}

	// No reported start time keeps the stored one.
	heartbeat.StartedAt = time.Time{}
	if _, ok := heartbeat.FullSet(nil)["startedAt"]; ok {
		t.Fatal("FullSet writes startedAt without a start time")
	}
}

// The agent list is stored as a BSON array of sub-documents with the
// documented names, and the runtime-only flag is never stored.
func TestFactoryAgentsBSON(t *testing.T) {
	projectId := primitive.NewObjectID()
	agent := fullFactoryHeartbeat().Agents[1].Reported()
	agent.OrganisationId = "org"
	agent.ProjectId = &projectId
	agent.Link = FactoryAgentLinked
	agent.OtherProject = true
	data, err := bson.Marshal(Factory{Key: "f", Agents: []FactoryAgent{agent}})
	if err != nil {
		t.Fatal(err)
	}
	var raw bson.M
	if err := bson.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	stored := raw["agents"].(bson.A)[0].(bson.M)
	for _, name := range []string{"key", "deployment", "hubKey", "replicas", "available", "restarts", "projectId", "link"} {
		if _, ok := stored[name]; !ok {
			t.Errorf("stored agent misses %s: %v", name, stored)
		}
	}
	if _, ok := stored["otherProject"]; ok {
		t.Error("otherProject is stored")
	}
	if _, ok := raw["atRuntimeMetadata"]; ok {
		t.Error("atRuntimeMetadata is stored")
	}
}

func TestFactoryHeartbeatContentHash(t *testing.T) {
	heartbeat := fullFactoryHeartbeat()
	hash := heartbeat.ContentHash()

	// Proofs and the receive time change without the content changing.
	same := fullFactoryHeartbeat()
	same.ReceivedAt += 30_000
	same.Agents[1].Proof = "U2FsdGVkX1-recomputed"
	if got := same.ContentHash(); got != hash {
		t.Fatal("ContentHash changes with the proof or the receive time")
	}
	if heartbeat.Agents[1].Proof != "U2FsdGVkX1-proof" {
		t.Fatal("ContentHash modified the heartbeat's agents")
	}

	changed := fullFactoryHeartbeat()
	changed.Agents[1].Phase = "Running"
	if changed.ContentHash() == hash {
		t.Fatal("ContentHash ignores an agent's phase")
	}
	rekeyed := fullFactoryHeartbeat()
	rekeyed.CloudPublicKey = "ROTATED"
	if rekeyed.ContentHash() == hash {
		t.Fatal("ContentHash ignores the heartbeat's public key")
	}
}

func TestFactoryHeartbeatNeedsFullWrite(t *testing.T) {
	heartbeat := fullFactoryHeartbeat()
	stored := Factory{ContentHash: heartbeat.ContentHash(), ContentWrittenAt: factoryReceivedAt - 60_000}
	if heartbeat.NeedsFullWrite(stored) {
		t.Fatal("full write for unchanged content written a minute ago")
	}
	stored.ContentWrittenAt = factoryReceivedAt - FactoryFullWriteInterval
	if !heartbeat.NeedsFullWrite(stored) {
		t.Fatal("no full write after FactoryFullWriteInterval")
	}
	if !heartbeat.NeedsFullWrite(Factory{}) {
		t.Fatal("no full write for a new Factory")
	}
	stored = Factory{ContentHash: "other", ContentWrittenAt: factoryReceivedAt}
	if !heartbeat.NeedsFullWrite(stored) {
		t.Fatal("no full write for changed content")
	}
}

func TestFactoryHeartbeatValidate(t *testing.T) {
	if err := fullFactoryHeartbeat().Validate(); err != nil {
		t.Fatalf("Validate() = %v", err)
	}
	tests := []struct {
		name   string
		change func(*FactoryHeartbeat)
		want   error
	}{
		{"no key", func(h *FactoryHeartbeat) { h.Key = "" }, ErrFactoryKeyMissing},
		{"no deployment", func(h *FactoryHeartbeat) { h.Agents[0].Deployment = "" }, ErrFactoryAgentDeploymentMissing},
		{"deployment twice", func(h *FactoryHeartbeat) { h.Agents[1].Deployment = h.Agents[0].Deployment }, ErrFactoryAgentDuplicate},
		{"key twice", func(h *FactoryHeartbeat) { h.Agents[1].Key = h.Agents[0].Key }, ErrFactoryAgentDuplicate},
		{"too many", func(h *FactoryHeartbeat) {
			h.Agents = make([]FactoryHeartbeatAgent, FactoryMaxAgents+1)
		}, ErrFactoryTooManyAgents},
	}
	for _, test := range tests {
		heartbeat := fullFactoryHeartbeat()
		test.change(&heartbeat)
		if err := heartbeat.Validate(); !errors.Is(err, test.want) {
			t.Errorf("%s: Validate() = %v, want %v", test.name, err, test.want)
		}
	}

	// Agents without a key (not configured for Hub) may appear more than once.
	heartbeat := fullFactoryHeartbeat()
	heartbeat.Agents[0].Key = ""
	heartbeat.Agents[1].Key = ""
	if err := heartbeat.Validate(); err != nil {
		t.Fatalf("Validate() with keyless agents = %v", err)
	}
}

func TestFactoryAgentProof(t *testing.T) {
	heartbeat := fullFactoryHeartbeat()
	own, other := heartbeat.Agents[0], heartbeat.Agents[1]
	if own.NeedsProof(heartbeat.CloudPublicKey) {
		t.Error("an Agent on the Factory's own key needs a proof")
	}
	if !other.NeedsProof(heartbeat.CloudPublicKey) {
		t.Error("an Agent of another project needs no proof")
	}
	if (FactoryHeartbeatAgent{}).NeedsProof(heartbeat.CloudPublicKey) {
		t.Error("an Agent without a Hub key needs a proof")
	}

	now := factoryReceivedAt
	valid := FactoryAgentProof{Factory: heartbeat.Key, Agent: other.Key, Timestamp: now - 60_000}
	if err := valid.Check(heartbeat.Key, other, now); err != nil {
		t.Fatalf("Check(valid) = %v", err)
	}
	tests := []struct {
		name  string
		proof FactoryAgentProof
		want  error
	}{
		{"other factory", FactoryAgentProof{Factory: "someone-else", Agent: other.Key, Timestamp: now}, ErrFactoryProofMismatch},
		{"other agent", FactoryAgentProof{Factory: heartbeat.Key, Agent: own.Key, Timestamp: now}, ErrFactoryProofMismatch},
		{"empty", FactoryAgentProof{}, ErrFactoryProofMismatch},
		{"stale", FactoryAgentProof{Factory: heartbeat.Key, Agent: other.Key, Timestamp: now - FactoryProofMaxAge - 1}, ErrFactoryProofExpired},
		{"future", FactoryAgentProof{Factory: heartbeat.Key, Agent: other.Key, Timestamp: now + FactoryProofMaxAge + 1}, ErrFactoryProofExpired},
	}
	for _, test := range tests {
		if err := test.proof.Check(heartbeat.Key, other, now); !errors.Is(err, test.want) {
			t.Errorf("%s: Check() = %v, want %v", test.name, err, test.want)
		}
	}
}

// Redacted keeps the Kubernetes facts and drops everything that identifies
// the device or its project.
func TestFactoryAgentRedacted(t *testing.T) {
	projectId := primitive.NewObjectID()
	agent := fullFactoryHeartbeat().Agents[1].Reported()
	agent.OrganisationId = "org-b"
	agent.ProjectId = &projectId
	agent.Link = FactoryAgentLinked
	redacted := agent.Redacted()

	kept := map[string]bool{
		"Deployment": true, "Image": true, "ConfigStore": true, "Replicas": true, "Available": true,
		"Phase": true, "Restarts": true, "Node": true, "OtherProject": true,
	}
	value := reflect.ValueOf(redacted)
	original := reflect.ValueOf(agent)
	for i := 0; i < value.NumField(); i++ {
		name := value.Type().Field(i).Name
		field := value.Field(i)
		switch {
		case name == "OtherProject":
			if !field.Bool() {
				t.Error("Redacted does not set OtherProject")
			}
		case kept[name]:
			if !reflect.DeepEqual(field.Interface(), original.Field(i).Interface()) {
				t.Errorf("Redacted changes %s", name)
			}
		case !field.IsZero():
			t.Errorf("Redacted keeps %s = %v", name, field.Interface())
		}
	}
}

func TestFactoryConnectionStatusAndRuntime(t *testing.T) {
	heartbeat := fullFactoryHeartbeat()
	factory := Factory{
		Key: heartbeat.Key, Name: heartbeat.Name, RemoteControl: true,
		LastSeen: factoryReceivedAt, Agents: reportedAgents(heartbeat),
	}
	tests := []struct {
		name     string
		lastSeen int64
		now      int64
		want     DeviceConnectionStatus
	}{
		{"never seen", 0, factoryReceivedAt, DeviceConnectionDisconnected},
		{"fresh", factoryReceivedAt, factoryReceivedAt + 30_000, DeviceConnectionConnected},
		{"at the threshold", factoryReceivedAt, factoryReceivedAt + DefaultDeviceDisconnectedThreshold, DeviceConnectionConnected},
		{"gone", factoryReceivedAt, factoryReceivedAt + DefaultDeviceDisconnectedThreshold + 1, DeviceConnectionDisconnected},
	}
	for _, test := range tests {
		factory.LastSeen = test.lastSeen
		if got := factory.ConnectionStatus(test.now, DeviceThresholds{}); got != test.want {
			t.Errorf("%s: ConnectionStatus() = %s, want %s", test.name, got, test.want)
		}
	}
	// A custom threshold applies; the idle threshold never does.
	factory.LastSeen = factoryReceivedAt
	if got := factory.ConnectionStatus(factoryReceivedAt+60_000, DeviceThresholds{Disconnected: 30_000, Idle: 1}); got != DeviceConnectionDisconnected {
		t.Fatalf("custom threshold: %s", got)
	}

	runtime := factory.RuntimeMetadata(factoryReceivedAt+10_000, DeviceThresholds{})
	if runtime != (FactoryAtRuntimeMetadata{Status: DeviceConnectionConnected, AgentsTotal: 2, AgentsRunning: 1}) {
		t.Fatalf("RuntimeMetadata() = %+v", runtime)
	}

	device := factory.DeviceRuntime(factoryReceivedAt+10_000, DeviceThresholds{})
	if device != (DeviceFactoryAtRuntime{Key: heartbeat.Key, Name: heartbeat.Name, Status: DeviceConnectionConnected, RemoteControl: true}) {
		t.Fatalf("DeviceRuntime() = %+v", device)
	}
	factory.Metadata = &FactoryMetadata{Name: "Gate cluster"}
	if got := factory.DeviceRuntime(factoryReceivedAt, DeviceThresholds{}).Name; got != "Gate cluster" {
		t.Fatalf("DeviceRuntime().Name = %q, want the user-set name", got)
	}
}

func TestFactoryAgentRunning(t *testing.T) {
	for _, test := range []struct {
		agent FactoryAgent
		want  bool
	}{
		{FactoryAgent{Replicas: 1, Available: 1}, true},
		{FactoryAgent{Replicas: 1, Available: 0}, false},
		{FactoryAgent{Replicas: 0, Available: 0}, false}, // scaled down
		{FactoryAgent{Replicas: 2, Available: 1}, false},
	} {
		if got := test.agent.Running(); got != test.want {
			t.Errorf("%+v.Running() = %v, want %v", test.agent, got, test.want)
		}
	}
}

func TestFactoryAgentLinkValid(t *testing.T) {
	for _, link := range []FactoryAgentLink{FactoryAgentLinked, FactoryAgentNoDevice, FactoryAgentUnproven, FactoryAgentNoHub, FactoryAgentConflict} {
		if !link.Valid() {
			t.Errorf("%q is not valid", link)
		}
	}
	if FactoryAgentLink("other_project").Valid() || FactoryAgentLink("").Valid() {
		t.Error("unknown link is valid")
	}
}

func TestDeviceFactoryLink(t *testing.T) {
	factoryId := primitive.NewObjectID()
	heartbeat := fullFactoryHeartbeat()
	agent := heartbeat.Agents[0].Reported()
	link := heartbeat.DeviceLink(factoryId, agent)
	want := DeviceFactory{
		FactoryId: factoryId, FactoryKey: heartbeat.Key, Deployment: "agent-office-camera17",
		ConfigStore: "configmap", ListedAt: factoryReceivedAt,
	}
	if link != want {
		t.Fatalf("DeviceLink() = %+v, want %+v", link, want)
	}

	// The link round-trips through a stored device, and a device without one
	// stores nothing.
	data, err := bson.Marshal(Device{Key: agent.Key, Factory: &link})
	if err != nil {
		t.Fatal(err)
	}
	var device Device
	if err := bson.Unmarshal(data, &device); err != nil {
		t.Fatal(err)
	}
	if device.Factory == nil || *device.Factory != link {
		t.Fatalf("decoded link = %+v", device.Factory)
	}
	data, _ = bson.Marshal(Device{Key: agent.Key})
	var raw bson.M
	_ = bson.Unmarshal(data, &raw)
	if _, ok := raw[DeviceFactoryPath]; ok {
		t.Fatal("a device without a Factory stores a factory field")
	}
}

// Who holds the Factory permissions: Project admin holds all of them (it holds
// every project permission); Viewer and Editor hold none. Managing a Factory
// is owner-only to grant, reading it is not. The legacy tiers are pinned in
// TestBuiltInLegacyRolesMatchVerifiedSets: admins read, guests and editors
// see nothing.
func TestFactoryPermissionsBySystemRole(t *testing.T) {
	factory := []Permission{PermissionFactoriesRead, PermissionFactoriesManage, PermissionFactoriesPage}

	admin := ExpandPermissions(systemRoleFor(t, RoleKeyProjectAdmin).Permissions)
	for _, permission := range factory {
		if !slices.Contains(admin, permission) {
			t.Errorf("project admin lacks %s", permission)
		}
	}
	for _, key := range []RoleKey{RoleKeyViewer, RoleKeyEditor} {
		held := ExpandPermissions(systemRoleFor(t, key).Permissions)
		for _, permission := range factory {
			if slices.Contains(held, permission) {
				t.Errorf("%s holds %s", key, permission)
			}
		}
	}

	for permission, ownerOnly := range map[Permission]bool{
		PermissionFactoriesRead: false, PermissionFactoriesManage: true, PermissionFactoriesPage: false,
	} {
		definition, ok := LookupPermission(permission)
		if !ok || definition.Level != LevelProject || definition.OwnerOnly != ownerOnly || definition.PlanGated {
			t.Errorf("%s: %+v, want project level, owner-only %v, not plan gated", permission, definition, ownerOnly)
		}
	}
}
