// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"errors"
	"strings"
)

// NewContract builds a Contract declaring every non-blank kind in kinds with
// the given protocol version, schema version, and source confidence. Blank
// protocolVersion defaults to ProtocolVersionV1Alpha1; blank confidence
// defaults to SourceConfidenceReported; blank schemaVersion omits
// SchemaVersions so the contract never declares an invalid blank version;
// blank kinds are skipped.
func NewContract(protocolVersion, schemaVersion string, confidence SourceConfidence, kinds ...string) Contract {
	version := strings.TrimSpace(protocolVersion)
	if version == "" {
		version = ProtocolVersionV1Alpha1
	}
	schema := strings.TrimSpace(schemaVersion)
	conf := SourceConfidence(strings.TrimSpace(string(confidence)))
	if conf == "" {
		conf = SourceConfidenceReported
	}
	facts := make([]FactDeclaration, 0, len(kinds))
	for _, rawKind := range kinds {
		kind := strings.TrimSpace(rawKind)
		if kind == "" {
			continue
		}
		var versions []string
		if schema != "" {
			versions = []string{schema}
		}
		facts = append(facts, FactDeclaration{
			Kind:             kind,
			SchemaVersions:   versions,
			SourceConfidence: []SourceConfidence{conf},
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

// ValidateRequestClaim checks the full claim contract enforced by Validator
// (component_id, instance_id, collector_kind, source_system, scope.id,
// scope.kind, source_run_id, generation_id, work_item_id, fencing_token,
// config_handle, attempt >= 1, non-zero deadline, and bounded scope queries
// and CVE IDs). When expectedCollectorKind is non-blank, it also requires
// claim.CollectorKind to match that value.
func ValidateRequestClaim(claim Claim, expectedCollectorKind string) error {
	if err := validateClaim(claim); err != nil {
		return err
	}
	expected := strings.TrimSpace(expectedCollectorKind)
	if expected != "" && claim.CollectorKind != expected {
		return validationErrorf("claim.collector_kind", ErrInvalidClaim, "claim.collector_kind %q is not %q", claim.CollectorKind, expected)
	}
	return nil
}
