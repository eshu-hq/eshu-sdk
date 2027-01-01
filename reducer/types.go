// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import "time"

// ProtocolVersionV1Alpha1 is the gated reducer extension wire contract. It is
// a proposed protocol: hosts admit it only when explicitly configured, and
// manifests that declare componentType reducer stay fail-closed in hosts that
// have not opened that gate.
const ProtocolVersionV1Alpha1 = "reducer-sdk/v1alpha1"

// Hard ceilings for host-declared quotas. A request or manifest that asks for
// more fails closed, so a plugin can never be granted an unbounded claim.
const (
	// MaxFactsPerGenerationCeiling is the largest accepted
	// max_facts_per_generation quota.
	MaxFactsPerGenerationCeiling = 1 << 20
	// MaxIntentsPerClaimCeiling is the largest accepted max_intents_per_claim
	// quota.
	MaxIntentsPerClaimCeiling = 1 << 20
	// MaxBytesPerIntentCeiling is the largest accepted max_bytes_per_intent
	// quota (1 MiB).
	MaxBytesPerIntentCeiling = 1 << 20
)

// State describes the claim action a reducer requests on its terminal record.
type State string

const (
	// StateComplete tells the host to run core admission on the emitted intents
	// and complete the claim.
	StateComplete State = "complete"
	// StateRetryable tells the host to release the claim for a bounded retry.
	// The stream must carry zero intents.
	StateRetryable State = "retryable"
	// StateTerminal tells the host to terminal-fail the claim. The stream must
	// carry zero intents.
	StateTerminal State = "terminal"
)

// Valid reports whether the state is one of the three terminal states.
func (s State) Valid() bool {
	switch s {
	case StateComplete, StateRetryable, StateTerminal:
		return true
	default:
		return false
	}
}

// StatusClass describes a bounded status record.
type StatusClass string

const (
	// StatusProgress reports bounded in-flight progress.
	StatusProgress StatusClass = "progress"
	// StatusWarning reports a non-fatal partial or degraded outcome.
	StatusWarning StatusClass = "warning"
	// StatusFailure reports retryable or terminal failure metadata.
	StatusFailure StatusClass = "failure"
	// StatusComplete reports successful claim completion metadata.
	StatusComplete StatusClass = "complete"
)

// Scope identifies the scope the claimed work item belongs to.
type Scope struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// Claim is the bounded core-owned work item passed to a reducer plugin.
type Claim struct {
	ComponentID  string    `json:"component_id"`
	InstanceID   string    `json:"instance_id"`
	Domain       string    `json:"domain"`
	Scope        Scope     `json:"scope"`
	GenerationID string    `json:"generation_id"`
	WorkItemID   string    `json:"work_item_id"`
	FencingToken string    `json:"fencing_token"`
	Attempt      int       `json:"attempt"`
	Deadline     time.Time `json:"deadline"`
}

// Generation identifies the durable generation a terminal record closes.
type Generation struct {
	ID string `json:"id"`
}

// Quotas are the host-enforced bounds for one claim. Every field is required
// and positive; a breach commits zero intents and records a typed error.
type Quotas struct {
	// MaxFactsPerGeneration caps the input fact batch the host may send.
	MaxFactsPerGeneration int `json:"max_facts_per_generation"`
	// MaxIntentsPerClaim caps the intents a plugin may emit for one claim.
	MaxIntentsPerClaim int `json:"max_intents_per_claim"`
	// MaxBytesPerIntent caps the encoded JSON size of one intent object.
	MaxBytesPerIntent int `json:"max_bytes_per_intent"`
}

// Contract declares the input fact families and the graph surface a host
// grants a reducer plugin. An intent outside the declared surface fails closed.
type Contract struct {
	ProtocolVersion string            `json:"protocol_version"`
	Facts           []FactDeclaration `json:"facts"`
	// Labels lists the node labels the plugin may upsert, retract, or name as
	// an edge endpoint or finding subject.
	Labels []string `json:"labels,omitempty"`
	// EdgeTypes lists the relationship types the plugin may upsert or retract.
	EdgeTypes []string `json:"edge_types,omitempty"`
	// FindingKinds lists the finding kinds the plugin may propose.
	FindingKinds []string `json:"finding_kinds,omitempty"`
}

// FactDeclaration names one input fact kind and the schema versions the plugin
// accepts.
type FactDeclaration struct {
	Kind           string   `json:"kind"`
	SchemaVersions []string `json:"schema_versions"`
}

// Fact is one durable input fact the host hands a reducer plugin. It carries no
// datastore cursor, connection string, or credential.
type Fact struct {
	Kind          string         `json:"kind"`
	SchemaVersion string         `json:"schema_version"`
	StableKey     string         `json:"stable_key"`
	ObservedAt    time.Time      `json:"observed_at"`
	Tombstone     bool           `json:"tombstone,omitempty"`
	Payload       map[string]any `json:"payload"`
}

// Status reports bounded progress, warning, failure, or completion metadata.
type Status struct {
	Class             StatusClass `json:"class"`
	FailureClass      string      `json:"failure_class,omitempty"`
	RetryAfterSeconds int         `json:"retry_after_seconds,omitempty"`
	Partial           bool        `json:"partial,omitempty"`
	WarningCount      int         `json:"warning_count,omitempty"`
	IntentCount       int         `json:"intent_count,omitempty"`
	LatencyMS         int         `json:"latency_ms,omitempty"`
}
