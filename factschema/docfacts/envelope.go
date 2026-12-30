// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package docfacts

import (
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/factschema/identity"
)

// Ref identifies the source-local record that produced one fact. Its
// fields line up one-to-one with the collector SDK's SourceRef
// (SourceURI maps to its URI, SourceRecordID to its RecordID) so a local
// SDKFactFromEnvelope adapter is a field-for-field projection.
type Ref struct {
	SourceSystem   string
	ScopeID        string
	GenerationID   string
	FactKey        string
	SourceURI      string
	SourceRecordID string
}

// ScopeGenerationKey returns the scope-generation boundary for this ref.
func (r Ref) ScopeGenerationKey() string {
	return fmt.Sprintf("%s:%s", r.ScopeID, r.GenerationID)
}

// Envelope is the collector-neutral representation of one emitted fact.
// The wire-facing fields (FactKind, SchemaVersion, StableFactKey,
// SourceConfidence, ObservedAt, IsTombstone, SourceRef, Payload) line up
// one-to-one with collector.Fact so each collector's local
// SDKFactFromEnvelope adapter stays a small field projection. The
// remaining fields (FactID, ScopeID, GenerationID, CollectorKind,
// FencingToken) are host-owned and never cross the wire.
type Envelope struct {
	FactID           string
	ScopeID          string
	GenerationID     string
	FactKind         string
	StableFactKey    string
	SchemaVersion    string
	CollectorKind    string
	FencingToken     int64
	SourceConfidence SourceConfidence
	ObservedAt       time.Time
	Payload          map[string]any
	IsTombstone      bool
	SourceRef        Ref
}

// ScopeGenerationKey returns the scope-generation boundary for this
// envelope.
func (e Envelope) ScopeGenerationKey() string {
	return fmt.Sprintf("%s:%s", e.ScopeID, e.GenerationID)
}

// Clone returns a replay-safe copy of the envelope with a deep-copied
// payload, so mutating the clone never mutates the original.
func (e Envelope) Clone() Envelope {
	cloned := e
	if e.Payload != nil {
		cloned.Payload = cloneMap(e.Payload)
	}
	return cloned
}

// StableID returns a deterministic identifier for one fact-adjacent
// payload, delegating directly to factschema/identity for byte-for-byte
// parity with Eshu core's facts.StableID.
func StableID(factType string, fields map[string]any) string {
	return identity.StableID(factType, fields)
}

func cloneMap(input map[string]any) map[string]any {
	if input == nil {
		return nil
	}
	cloned := make(map[string]any, len(input))
	for key, value := range input {
		cloned[key] = cloneValue(value)
	}
	return cloned
}

func cloneValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return cloneMap(typed)
	case []any:
		cloned := make([]any, len(typed))
		for i := range typed {
			cloned[i] = cloneValue(typed[i])
		}
		return cloned
	default:
		return typed
	}
}
