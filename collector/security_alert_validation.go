// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"encoding/json"
	"errors"
	"regexp"
	"time"
)

// securityAlertSecretScanningKind is the metadata-only leaked-credential
// alert kind (factschema securityalert/v1.SecretScanningAlert,
// eshu-hq/eshu-sdk#110).
const securityAlertSecretScanningKind = "security_alert.secret_scanning_alert"

// securityAlertSchemaV1 matches the release versions of the version-1 schema
// line of the security_alert facts. The detector-name carve-out never applies
// to another major version, to a prerelease, or to a malformed version string.
var securityAlertSchemaV1 = regexp.MustCompile(`^1\.[0-9]+\.[0-9]+$`)

// securityAlertSchemaV1Line matches every version on the 1.x line, including
// prereleases and build metadata. The closed root-key allowlist binds this
// wider set, so a prerelease version cannot reopen the payload.
var securityAlertSchemaV1Line = regexp.MustCompile(`^1\.[0-9]+\.[0-9]+([-+].*)?$`)

// secretScanningRootKeys is the closed root-key allowlist for version-1
// secret scanning alerts. It equals the JSON keys of factschema
// securityalert/v1.SecretScanningAlert and the properties of
// factschema/schema/security_alert.secret_scanning_alert.v1.schema.json;
// TestSecretScanningRootAllowlistMatchesFactschema fails when they drift.
//
// The kind is admission-first: a new field lands here and in the factschema
// decoder, and reaches the host, before any collector emits it.
var secretScanningRootKeys = map[string]struct{}{
	"collection_coverage_state":     {},
	"collection_incomplete_reasons": {},
	"collection_pages_fetched":      {},
	"collection_state_filter":       {},
	"collection_truncated":          {},
	"collector_instance_id":         {},
	"commit_sha":                    {},
	"correlation_anchors":           {},
	"created_at":                    {},
	"end_column":                    {},
	"end_line":                      {},
	"file_path":                     {},
	"location_type":                 {},
	"multi_repo":                    {},
	"provider":                      {},
	"provider_alert_id":             {},
	"provider_alert_number":         {},
	"provider_repository_id":        {},
	"provider_state":                {},
	"publicly_leaked":               {},
	"push_protection_bypassed":      {},
	"repository_id":                 {},
	"repository_name":               {},
	"resolution":                    {},
	"resolved_at":                   {},
	"secret_type":                   {},
	"secret_type_display_name":      {},
	"source_freshness":              {},
	"source_url":                    {},
	"start_column":                  {},
	"start_line":                    {},
	"updated_at":                    {},
	"validity":                      {},
}

// secretScanningDetectorFields are the root keys of version-1 secret scanning
// alerts whose names contain "secret" but whose values name the detector (for
// example "github_personal_access_token"), never the leaked value. The match
// is exact on (kind, root key) and on a string-or-null value; these names are
// absent from redactionSafePayloadKeys, so every other kind and every nested
// position still rejects them through the generic heuristic.
var secretScanningDetectorFields = map[string]struct{}{
	"secret_type":              {},
	"secret_type_display_name": {},
}

// secretScanningRawValueKeyPattern matches keys that could carry a raw secret
// or a snippet of matched content but slip past sensitiveQueryPattern
// ("match", "snippet", "value", ...). A secret scanning alert rejects them at
// any depth and for any schema version, so a collector that forwards the
// provider's raw fields fails closed before host commit.
var secretScanningRawValueKeyPattern = regexp.MustCompile(`(?i)(snippet|match|raw|plaintext|value|resolution_comment)`)

// errSecretScanningNotFlat reports a nested object or nested array under a
// declared secret scanning root key. The alert shape is flat scalars plus one
// array of strings, so any container could only smuggle provider content.
var errSecretScanningNotFlat = errors.New("must be a scalar, null, or an array of strings; secret scanning alerts are flat metadata")

// admitSecretScanningRootField applies the version-1 secret scanning root
// rules to one root key. It runs before the generic key heuristic, so the
// context-free redactionSafePayloadKeys allowlist (token_count,
// token_policy_join_keys, ...) can never exempt an undeclared key on this
// kind.
//
// It returns skipGeneric=true when it fully validated the field (the
// detector-name carve-out), so the caller skips the generic key heuristic for
// it. Errors name the key path only, never the value.
func admitSecretScanningRootField(value any, key, path, kind, schema string) (skipGeneric bool, err error) {
	if kind != securityAlertSecretScanningKind || !securityAlertSchemaV1Line.MatchString(schema) {
		return false, nil
	}
	if _, ok := secretScanningRootKeys[key]; !ok {
		return false, validationErrorf(path, ErrInvalidPayload, "key %q is not declared by %s schema version 1; secret scanning alerts admit only declared metadata fields", path, kind)
	}
	if err := validateSecretScanningFlatValue(value); err != nil {
		return false, wrapPayloadFieldError(path, err)
	}
	if _, ok := secretScanningDetectorFields[key]; ok && securityAlertSchemaV1.MatchString(schema) {
		if err := validateStringOrNull(value); err != nil {
			return false, wrapPayloadFieldError(path, err)
		}
		return true, nil
	}
	return false, nil
}

// validateSecretScanningFlatValue admits scalars, null, and arrays of strings.
// A type whose JSON shape is not known natively (a pointer, a struct, a custom
// marshaler) returns errCanonicalPayloadRequired so the canonical wire form
// decides. A typed-nil map marshals to null, so it defers to the wire form
// rather than disagreeing with it.
func validateSecretScanningFlatValue(value any) error {
	switch typed := value.(type) {
	case nil, string, bool, json.Number, time.Time, []string,
		float64, float32, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return nil
	case map[string]any:
		if typed == nil {
			return errCanonicalPayloadRequired
		}
		return errSecretScanningNotFlat
	case map[string]string:
		if typed == nil {
			return errCanonicalPayloadRequired
		}
		return errSecretScanningNotFlat
	case []any:
		for _, element := range typed {
			if _, ok := element.(string); ok {
				continue
			}
			if element == nil || isKnownNonString(element) {
				return errSecretScanningNotFlat
			}
			return errCanonicalPayloadRequired
		}
		return nil
	}
	return errCanonicalPayloadRequired
}

// rejectSecretScanningRawValueKey fails closed on a raw-value-shaped key in a
// secret scanning alert payload. The error names the key path, never the
// value.
func rejectSecretScanningRawValueKey(kind, key, path string) error {
	if kind == securityAlertSecretScanningKind && secretScanningRawValueKeyPattern.MatchString(key) {
		return validationErrorf(path, ErrSensitivePayloadKey, "key %q may carry a raw secret; secret scanning alerts are metadata only", path)
	}
	return nil
}
