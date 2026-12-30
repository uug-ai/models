package models

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	// PermissionFactoriesRead lists the project's Factories and the Agents
	// they run. Rows of Agents the holder cannot read are redacted
	// (FactoryAgent.Redacted).
	PermissionFactoriesRead Permission = "factories.read"
	// PermissionFactoriesManage renames and removes a Factory and manages it
	// from Hub: its Agents' global settings and template, and creating,
	// deleting, restarting and upgrading Agents. Owner-only to grant. Editing
	// one Agent's configuration through its Factory is devices.configure.
	PermissionFactoriesManage Permission = "factories.manage"
)

var factoryPermissions = []Permission{
	PermissionFactoriesRead,
	PermissionFactoriesManage,
}

// FactoryPermissions returns the canonical Factory permission catalog.
func FactoryPermissions() []Permission {
	return append([]Permission(nil), factoryPermissions...)
}

// --------------------------------------------------------------------
// Data model for factory
//
// Factory is the service that runs Agents in a cluster, as it reports to
// Hub. It is not a device: it records nothing, has no media
// and does not count towards the devices limit, so it has its own
// collection, "factories". See specs/factories/factory-in-hub.md (monorepo).
//
// Ownership of fields:
//   - identity and tenancy (Key, OrganisationId, ProjectId): the filter of
//     the heartbeat's upsert; the Factory's key pair resolves to the project
//   - reported fields and Agents: written only by the heartbeat
//     (FactoryHeartbeat)
//   - Metadata: written only by user edits (FactoryPatch)
//
// FactoryHeartbeat and FactoryPatch build the $set documents for the two
// writers; their paths never overlap. The heartbeat also writes the
// Device.Factory link of each Agent it runs (FactoryHeartbeat.DeviceLink),
// which neither device writer touches.
//
// Indexes: {organisationId: 1, projectId: 1, key: 1} unique, and
// {"agents.projectId": 1, "agents.key": 1} to find the Factory of a device
// that its first heartbeat provisions.
type Factory struct {
	Id  primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Key string             `json:"key" bson:"key,omitempty"` // FACTORY_KEY, unique within its project

	// Tenancy: where the Factory's own key pair resolves to (a project key,
	// or a legacy user key to the owner's default project). Its Agents may
	// report to other projects (FactoryAgent.ProjectId).
	OrganisationId string             `json:"organisationId" bson:"organisationId,omitempty"`
	ProjectId      primitive.ObjectID `json:"projectId" bson:"projectId,omitempty"`

	// LastSeen is when the last heartbeat arrived, on the hub's clock
	// (milliseconds since epoch). The connection status is derived from it
	// (Factory.ConnectionStatus) and never stored.
	LastSeen int64 `json:"lastSeen" bson:"lastSeen,omitempty"`

	// Reported by the heartbeat.
	Name              string `json:"name" bson:"name,omitempty"`                           // FACTORY_NAME, default <namespace>@<hostname>
	Version           string `json:"version" bson:"version,omitempty"`                     // Release tag of the Factory
	Release           string `json:"release" bson:"release,omitempty"`                     // Build hash of the Factory
	Engine            string `json:"engine" bson:"engine,omitempty"`                       // FACTORY_ENGINE: "kubernetes", "docker" or "host"
	Configuration     string `json:"configuration" bson:"configuration,omitempty"`         // FACTORY_CONFIGURATION: "json", "configmap", "secret" or "mongodb"
	Namespace         string `json:"namespace" bson:"namespace,omitempty"`                 // Kubernetes namespace the Factory runs its Agents in
	Hostname          string `json:"hostname" bson:"hostname,omitempty"`                   // Host or pod name of the Factory
	RemoteControl     bool   `json:"remoteControl" bson:"remoteControl"`                   // FACTORY_HUB_CONTROL: whether it takes commands from Hub
	DefaultAgentImage string `json:"defaultAgentImage" bson:"defaultAgentImage,omitempty"` // Image for new Agents, e.g. "kerberos/agent:v3.16.0"
	StartedAt         int64  `json:"startedAt" bson:"startedAt,omitempty"`                 // Factory process start, milliseconds since epoch
	CloudPublicKey    string `json:"cloudPublicKey" bson:"cloudPublicKey,omitempty"`       // The public key of the last heartbeat

	// Agents are the Agents this Factory manages, as last reported, with the
	// project each one is proven to belong to. Rows of other projects are
	// shown to readers of the Factory only through FactoryAgent.Redacted.
	Agents []FactoryAgent `json:"agents" bson:"agents"`

	// ContentHash is the hash of the last fully written heartbeat
	// (FactoryHeartbeat.ContentHash) and ContentWrittenAt when it was written
	// (milliseconds since epoch). The receiver does a full write when the
	// hash changes or the last one is older than FactoryFullWriteInterval.
	ContentHash      string `json:"-" bson:"contentHash,omitempty"`
	ContentWrittenAt int64  `json:"-" bson:"contentWrittenAt,omitempty"`

	Metadata *FactoryMetadata `json:"metadata,omitempty" bson:"metadata,omitempty"`

	// AtRuntimeMetadata is computed when the Factory is read and never stored.
	AtRuntimeMetadata *FactoryAtRuntimeMetadata `json:"atRuntimeMetadata,omitempty" bson:"-"`

	Audit *Audit `json:"audit,omitempty" bson:"audit,omitempty"` // Provisioning sets CreatedAt (first heartbeat)
}

// FactoryMetadata is edited by users and written only through FactoryPatch.
type FactoryMetadata struct {
	Name        string `json:"name" bson:"name,omitempty"` // Display name in Hub; empty falls back to Factory.Name
	Description string `json:"description" bson:"description,omitempty"`
}

// FactoryAgentLink says whether a listed Agent is linked to its device.
type FactoryAgentLink string

const (
	// FactoryAgentLinked: the device's Factory link points at this Factory.
	FactoryAgentLinked FactoryAgentLink = "linked"
	// FactoryAgentNoDevice: the project is proven, but the Agent has not sent
	// its first heartbeat yet. Its device is linked when it is provisioned.
	FactoryAgentNoDevice FactoryAgentLink = "no_device"
	// FactoryAgentUnproven: the Agent reports to another project and the
	// heartbeat's proof for it is missing, wrong or stale.
	FactoryAgentUnproven FactoryAgentLink = "unproven"
	// FactoryAgentNoHub: the Agent does not report to Hub, or its key does
	// not resolve to a project.
	FactoryAgentNoHub FactoryAgentLink = "no_hub"
	// FactoryAgentConflict: the device is linked to another Factory that is
	// online and still lists it.
	FactoryAgentConflict FactoryAgentLink = "conflict"
)

func (l FactoryAgentLink) Valid() bool {
	switch l {
	case FactoryAgentLinked, FactoryAgentNoDevice, FactoryAgentUnproven, FactoryAgentNoHub, FactoryAgentConflict:
		return true
	}
	return false
}

// FactoryAgent is one Agent the Factory manages: the Kubernetes facts it
// reports, and the project hub-api resolved and proved for it.
type FactoryAgent struct {
	Key         string `json:"key" bson:"key,omitempty"`                 // The Agent's key (AGENT_KEY), its device key in Hub
	Deployment  string `json:"deployment" bson:"deployment,omitempty"`   // Kubernetes Deployment, e.g. "agent-office-camera17"
	Image       string `json:"image" bson:"image,omitempty"`             // Container image, e.g. "kerberos/agent:v3.16.0"
	ConfigStore string `json:"configStore" bson:"configStore,omitempty"` // Where the Agent's configuration lives: "configmap", "secret" or "mongodb"
	HubKey      string `json:"hubKey" bson:"hubKey,omitempty"`           // The Agent's effective Hub public key; empty when it does not report to Hub
	Replicas    int    `json:"replicas" bson:"replicas"`
	Available   int    `json:"available" bson:"available"`
	Phase       string `json:"phase" bson:"phase,omitempty"` // Pod phase, or the container's waiting reason (CrashLoopBackOff, ImagePullBackOff)
	Restarts    int    `json:"restarts" bson:"restarts"`
	Node        string `json:"node" bson:"node,omitempty"`

	// Paused is set for an Agent paused through its Factory (IsPaused), Resumed
	// for a running one that was resumed through it: the last time only.
	Paused  *FactoryAgentChange `json:"paused,omitempty" bson:"paused,omitempty"`
	Resumed *FactoryAgentChange `json:"resumed,omitempty" bson:"resumed,omitempty"`

	// Resolved by hub-api from HubKey and set only when the Agent is proven
	// to belong to that project: its own key is the Factory's, or the
	// heartbeat carries a valid proof made with that project's private key.
	OrganisationId string              `json:"organisationId,omitempty" bson:"organisationId,omitempty"`
	ProjectId      *primitive.ObjectID `json:"projectId,omitempty" bson:"projectId,omitempty"`
	Link           FactoryAgentLink    `json:"link,omitempty" bson:"link,omitempty"`

	// OtherProject marks a row returned by Redacted; never stored.
	OtherProject bool `json:"otherProject,omitempty" bson:"-"`
}

// Running reports whether every replica of the Agent is available.
func (a FactoryAgent) Running() bool {
	return a.Replicas > 0 && a.Available >= a.Replicas
}

// Redacted returns the row as a reader may see it when the Agent belongs to
// another project, or to a device the reader cannot read: the Kubernetes facts
// only. Its key, Hub key, organisation, project and link are dropped, and so is
// who paused or resumed it.
func (a FactoryAgent) Redacted() FactoryAgent {
	return FactoryAgent{
		Deployment:   a.Deployment,
		Image:        a.Image,
		ConfigStore:  a.ConfigStore,
		Replicas:     a.Replicas,
		Available:    a.Available,
		Phase:        a.Phase,
		Restarts:     a.Restarts,
		Node:         a.Node,
		OtherProject: true,
	}
}

// FactoryAtRuntimeMetadata is computed when a Factory is read.
type FactoryAtRuntimeMetadata struct {
	Status        DeviceConnectionStatus `json:"status"`        // connected or disconnected; a Factory is never idle
	AgentsTotal   int                    `json:"agentsTotal"`   // Agents the Factory manages
	AgentsRunning int                    `json:"agentsRunning"` // of which every replica is available
	AgentsPaused  int                    `json:"agentsPaused"`  // of which are paused, so not expected to run
}

// ConnectionStatus derives the Factory's status at now (milliseconds since
// epoch): disconnected when its last heartbeat is older than the
// disconnected threshold, the same rule and default as devices
// (DefaultDeviceDisconnectedThreshold). The idle threshold does not apply.
func (f Factory) ConnectionStatus(now int64, thresholds DeviceThresholds) DeviceConnectionStatus {
	disconnected := thresholds.Disconnected
	if disconnected <= 0 {
		disconnected = DefaultDeviceDisconnectedThreshold
	}
	if f.LastSeen <= 0 || now-f.LastSeen > disconnected {
		return DeviceConnectionDisconnected
	}
	return DeviceConnectionConnected
}

// RuntimeMetadata computes the Factory's AtRuntimeMetadata at now.
func (f Factory) RuntimeMetadata(now int64, thresholds DeviceThresholds) FactoryAtRuntimeMetadata {
	metadata := FactoryAtRuntimeMetadata{
		Status:      f.ConnectionStatus(now, thresholds),
		AgentsTotal: len(f.Agents),
	}
	for _, agent := range f.Agents {
		if agent.Running() {
			metadata.AgentsRunning++
		}
		if agent.IsPaused() {
			metadata.AgentsPaused++
		}
	}
	return metadata
}

// DisplayName is the name Hub shows: the user-set name, else the reported one.
func (f Factory) DisplayName() string {
	if f.Metadata != nil && f.Metadata.Name != "" {
		return f.Metadata.Name
	}
	return f.Name
}

// DeviceRuntime is the Factory as a device run by it sees it
// (DeviceAtRuntimeMetadata.Factory): enough to route configuration edits and
// show the Factory's name and status, also across projects.
func (f Factory) DeviceRuntime(now int64, thresholds DeviceThresholds) DeviceFactoryAtRuntime {
	return DeviceFactoryAtRuntime{
		Key:           f.Key,
		Name:          f.DisplayName(),
		Status:        f.ConnectionStatus(now, thresholds),
		RemoteControl: f.RemoteControl,
	}
}

// --------------------------------------------------------------------
// Patch and heartbeat

// FactoryPatch is the request body for a Factory update. It targets the
// user-owned paths only; nil fields are left untouched.
type FactoryPatch struct {
	Name        *string `json:"name,omitempty" bson:"-"`
	Description *string `json:"description,omitempty" bson:"-"`
}

// ToSet builds the $set for the user-owned paths.
func (p FactoryPatch) ToSet() map[string]interface{} {
	set := map[string]interface{}{}
	setIf(set, "metadata.name", p.Name)
	setIf(set, "metadata.description", p.Description)
	return set
}

// FactoryFullWriteInterval is the longest time (milliseconds) between two
// full writes of a Factory's heartbeat, even when its content did not change.
// Proofs are checked and device links refreshed on full writes.
const FactoryFullWriteInterval int64 = 5 * 60 * 1000

// FactoryProofMaxAge is how old (milliseconds) a proof's timestamp may be,
// on the hub's clock. Factories recompute proofs every
// FactoryFullWriteInterval, so this leaves one missed rhythm of slack.
const FactoryProofMaxAge int64 = 10 * 60 * 1000

// FactoryMaxAgents bounds the Agents one heartbeat may list.
const FactoryMaxAgents = 2000

// FactoryHeartbeat is the decrypted body a Factory posts to
// /factories/heartbeat, plus what the receiver adds (ReceivedAt,
// CloudPublicKey). The JSON names are the wire format.
type FactoryHeartbeat struct {
	// Set by the receiver, not by the Factory.
	ReceivedAt     int64  `json:"-" bson:"-"` // milliseconds since epoch, hub clock; Factory clocks are not trusted
	CloudPublicKey string `json:"-" bson:"-"` // the key the heartbeat was encrypted for

	Key           string                  `json:"key" bson:"-"`
	Name          string                  `json:"name" bson:"-"`
	Version       string                  `json:"version" bson:"-"`
	Release       string                  `json:"release" bson:"-"`
	Engine        string                  `json:"engine" bson:"-"`
	Configuration string                  `json:"configuration" bson:"-"`
	Namespace     string                  `json:"namespace" bson:"-"`
	Hostname      string                  `json:"hostname" bson:"-"`
	RemoteControl bool                    `json:"remoteControl" bson:"-"`
	AgentImage    string                  `json:"agentImage" bson:"-"` // stored as Factory.DefaultAgentImage
	StartedAt     time.Time               `json:"startedAt" bson:"-"`
	Agents        []FactoryHeartbeatAgent `json:"agents" bson:"-"`
}

// FactoryHeartbeatAgent is one Agent as the Factory reports it.
type FactoryHeartbeatAgent struct {
	Key         string `json:"key" bson:"-"`
	Deployment  string `json:"deployment" bson:"-"`
	Image       string `json:"image" bson:"-"`
	ConfigStore string `json:"configStore" bson:"-"`
	HubKey      string `json:"hubKey" bson:"-"`
	Replicas    int    `json:"replicas" bson:"-"`
	Available   int    `json:"available" bson:"-"`
	Phase       string `json:"phase" bson:"-"`
	Restarts    int    `json:"restarts" bson:"-"`
	Node        string `json:"node" bson:"-"`

	// Paused is set for an Agent paused through the Factory, which then has 0
	// replicas. Resumed is set for a running Agent that was resumed through it.
	// Factories that cannot pause leave both out.
	Paused  *FactoryAgentChange `json:"paused,omitempty" bson:"-"`
	Resumed *FactoryAgentChange `json:"resumed,omitempty" bson:"-"`

	// Proof is set when HubKey is not the Factory's own key: the JSON of a
	// FactoryAgentProof, AES-encrypted with that project's Hub private key
	// in the same format as an encrypted heartbeat.
	Proof string `json:"proof,omitempty" bson:"-"`
}

// FactoryAgentProof is the decrypted content of FactoryHeartbeatAgent.Proof.
type FactoryAgentProof struct {
	Factory   string `json:"factory" bson:"-"`   // the Factory's key
	Agent     string `json:"agent" bson:"-"`     // the Agent's key
	Timestamp int64  `json:"timestamp" bson:"-"` // milliseconds since epoch, Factory clock
}

var (
	ErrFactoryKeyMissing             = errors.New("factory key is missing")
	ErrFactoryTooManyAgents          = errors.New("factory lists too many agents")
	ErrFactoryAgentDeploymentMissing = errors.New("factory agent has no deployment")
	ErrFactoryAgentDuplicate         = errors.New("factory lists an agent twice")
	ErrFactoryProofMismatch          = errors.New("factory agent proof does not match")
	ErrFactoryProofExpired           = errors.New("factory agent proof is too old")
)

// Validate checks the heartbeat before anything is written: a Factory key,
// a bounded agent list, and no Deployment or Agent key listed twice.
func (h FactoryHeartbeat) Validate() error {
	if h.Key == "" {
		return ErrFactoryKeyMissing
	}
	if len(h.Agents) > FactoryMaxAgents {
		return fmt.Errorf("%w: %d, at most %d", ErrFactoryTooManyAgents, len(h.Agents), FactoryMaxAgents)
	}
	deployments := map[string]bool{}
	keys := map[string]bool{}
	for _, agent := range h.Agents {
		if agent.Deployment == "" {
			return ErrFactoryAgentDeploymentMissing
		}
		if deployments[agent.Deployment] {
			return fmt.Errorf("%w: deployment %q", ErrFactoryAgentDuplicate, agent.Deployment)
		}
		deployments[agent.Deployment] = true
		if agent.Key != "" {
			if keys[agent.Key] {
				return fmt.Errorf("%w: key %q", ErrFactoryAgentDuplicate, agent.Key)
			}
			keys[agent.Key] = true
		}
	}
	return nil
}

// NeedsProof reports whether the Agent must carry a proof: it reports to Hub
// with a key other than the Factory's own (factoryHubKey).
func (a FactoryHeartbeatAgent) NeedsProof(factoryHubKey string) bool {
	return a.HubKey != "" && a.HubKey != factoryHubKey
}

// Check verifies a decrypted proof for agent, sent by the Factory with key
// factoryKey, at now (milliseconds since epoch, hub clock). Decrypting the
// proof with the project's private key is the caller's job; a proof that does
// not decrypt is unproven too.
func (p FactoryAgentProof) Check(factoryKey string, agent FactoryHeartbeatAgent, now int64) error {
	if p.Factory == "" || p.Factory != factoryKey || p.Agent == "" || p.Agent != agent.Key {
		return ErrFactoryProofMismatch
	}
	if age := now - p.Timestamp; age > FactoryProofMaxAge || age < -FactoryProofMaxAge {
		return ErrFactoryProofExpired
	}
	return nil
}

// Reported returns the Agent's reported fields as a FactoryAgent, without
// the project resolution that the receiver adds.
func (a FactoryHeartbeatAgent) Reported() FactoryAgent {
	return FactoryAgent{
		Key:         a.Key,
		Deployment:  a.Deployment,
		Image:       a.Image,
		ConfigStore: a.ConfigStore,
		HubKey:      a.HubKey,
		Replicas:    a.Replicas,
		Available:   a.Available,
		Phase:       a.Phase,
		Restarts:    a.Restarts,
		Node:        a.Node,
		Paused:      a.Paused.bounded(),
		Resumed:     a.Resumed.bounded(),
	}
}

// ContentHash hashes what a full write stores, without ReceivedAt and the
// proofs (they change on every recomputation, not with the content). The
// receiver compares it with Factory.ContentHash to skip unchanged writes.
func (h FactoryHeartbeat) ContentHash() string {
	content := h
	content.Agents = make([]FactoryHeartbeatAgent, len(h.Agents))
	for i, agent := range h.Agents {
		agent.Proof = ""
		content.Agents[i] = agent
	}
	data, _ := json.Marshal(struct {
		CloudPublicKey string
		Heartbeat      FactoryHeartbeat
	}{h.CloudPublicKey, content})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// RefreshSet builds the $set for every beat: the liveness timestamp only.
func (h FactoryHeartbeat) RefreshSet() map[string]interface{} {
	return map[string]interface{}{
		"lastSeen": h.ReceivedAt,
	}
}

// FullSet builds the $set for every heartbeat-owned field: RefreshSet, the
// reported fields, and agents, the reported Agents with the receiver's
// project resolution (see FactoryHeartbeatAgent.Reported). A nil agents writes
// an empty list, so Agents the Factory no longer runs disappear.
func (h FactoryHeartbeat) FullSet(agents []FactoryAgent) map[string]interface{} {
	set := h.RefreshSet()
	set["name"] = h.Name
	set["version"] = h.Version
	set["release"] = h.Release
	set["engine"] = h.Engine
	set["configuration"] = h.Configuration
	set["namespace"] = h.Namespace
	set["hostname"] = h.Hostname
	set["remoteControl"] = h.RemoteControl
	set["defaultAgentImage"] = h.AgentImage
	set["cloudPublicKey"] = h.CloudPublicKey
	if !h.StartedAt.IsZero() {
		set["startedAt"] = h.StartedAt.UnixMilli()
	}
	if agents == nil {
		agents = []FactoryAgent{}
	}
	set["agents"] = agents
	set["contentHash"] = h.ContentHash()
	set["contentWrittenAt"] = h.ReceivedAt
	return set
}

// ProvisionSet builds the document fields of a Factory created by its first
// heartbeat: FullSet plus the creation time. Key, OrganisationId and
// ProjectId come from the upsert's filter.
func (h FactoryHeartbeat) ProvisionSet(agents []FactoryAgent) map[string]interface{} {
	set := h.FullSet(agents)
	set["audit.createdAt"] = time.UnixMilli(h.ReceivedAt).UTC()
	return set
}

// NeedsFullWrite reports whether the heartbeat must be written in full on
// top of stored: the content changed, or the last full write is older than
// FactoryFullWriteInterval.
func (h FactoryHeartbeat) NeedsFullWrite(stored Factory) bool {
	return stored.ContentHash != h.ContentHash() || h.ReceivedAt-stored.ContentWrittenAt >= FactoryFullWriteInterval
}

// DeviceFactoryPath is the device path the factory heartbeat owns.
const DeviceFactoryPath = "factory"

// DeviceLink builds the link the heartbeat writes on the device of a listed
// Agent: $set {DeviceFactoryPath: link}. Remove it with $unset of
// DeviceFactoryPath when the Agent is no longer listed or proven. The link has
// no pause times yet: add them with DeviceFactory.WithPause.
func (h FactoryHeartbeat) DeviceLink(factoryId primitive.ObjectID, agent FactoryAgent) DeviceFactory {
	return DeviceFactory{
		FactoryId:   factoryId,
		FactoryKey:  h.Key,
		Deployment:  agent.Deployment,
		ConfigStore: agent.ConfigStore,
		ListedAt:    h.ReceivedAt,
	}
}

// Set builds the device $set for the link.
func (l DeviceFactory) Set() map[string]interface{} {
	return map[string]interface{}{DeviceFactoryPath: l}
}
