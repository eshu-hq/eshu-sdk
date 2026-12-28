// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"errors"
	"strings"
)

// NewContract builds a Contract declaring every kind in kinds with the given
// protocol version, schema version, and source confidence. Blank
// protocolVersion defaults to ProtocolVersionV1Alpha1; blank confidence
// defaults to SourceConfidenceReported.
func NewContract(protocolVersion, schemaVersion string, confidence SourceConfidence, kinds ...string) Contract {
	version := strings.TrimSpace(protocolVersion)
	if version == "" {
		version = ProtocolVersionV1Alpha1
	}
	if confidence == "" {
		confidence = SourceConfidenceReported
	}
	facts := make([]FactDeclaration, 0, len(kinds))
	for _, kind := range kinds {
		facts = append(facts, FactDeclaration{
			Kind:             kind,
			SchemaVersions:   []string{schemaVersion},
			SourceConfidence: []SourceConfidence{confidence},
		})
	}
	return Contract{
		ProtocolVersion: version,
		Facts:           facts,
	}
}

// MergeContractPayload invokes encode and copies every key from the encoded
// payload into payload when that key is not already present. Callers use it to
// preserve collector-populated fields while filling canonical typed defaults.
func MergeContractPayload(payload map[string]any, encode func() (map[string]any, error)) error {
	if payload == nil {
		return errors.New("collector payload map must not be nil")
	}
	if encode == nil {
		return errors.New("collector payload encoder must not be nil")
	}
	encoded, err := encode()
	if err != nil {
		return err
	}
	for key, value := range encoded {
		if _, exists := payload[key]; !exists {
			payload[key] = value
		}
	}
	return nil
}

// ValidateRequestClaim checks the core claim identity fields required by
// out-of-tree stdio collectors (component_id, instance_id, collector_kind,
// source_system, scope.id, scope.kind, and generation_id). When
// expectedCollectorKind is non-blank, it also requires claim.CollectorKind to
// match that value.
func ValidateRequestClaim(claim Claim, expectedCollectorKind string) error {
	required := []struct {
		field string
		value string
	}{
		{"claim.component_id", claim.ComponentID},
		{"claim.instance_id", claim.InstanceID},
		{"claim.collector_kind", claim.CollectorKind},
		{"claim.source_system", claim.SourceSystem},
		{"claim.scope.id", claim.Scope.ID},
		{"claim.scope.kind", claim.Scope.Kind},
		{"claim.generation_id", claim.GenerationID},
	}
	for _, item := range required {
		if strings.TrimSpace(item.value) == "" {
			return validationErrorf(item.field, ErrInvalidClaim, "%s is required", item.field)
		}
	}
	expected := strings.TrimSpace(expectedCollectorKind)
	if expected != "" && claim.CollectorKind != expected {
		return validationErrorf("claim.collector_kind", ErrInvalidClaim, "claim.collector_kind %q is not %q", claim.CollectorKind, expected)
	}
	return nil
}
