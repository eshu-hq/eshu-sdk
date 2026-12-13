// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"fmt"
	"regexp"
)

// securityAlertSecretScanningKind is the metadata-only leaked-credential
// alert kind (factschema securityalert/v1.SecretScanningAlert,
// eshu-hq/eshu-sdk#110).
const securityAlertSecretScanningKind = "security_alert.secret_scanning_alert"

// securityAlertSchemaV1 matches the version-1 schema line of the
// security_alert facts. The detector-name carve-out never applies to another
// major version, to a prerelease, or to a malformed version string.
var securityAlertSchemaV1 = regexp.MustCompile(`^1\.[0-9]+\.[0-9]+$`)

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

// validateSecretScanningDetectorField admits the detector-name fields at the
// root of version-1 secret scanning alerts. It reports handled=true when it
// fully validated the field, so the caller skips the generic key heuristic
// for it. A value outside string-or-null fails here instead of falling back to
// the generic walk.
func validateSecretScanningDetectorField(value any, key, kind, schema string) (bool, error) {
	if kind != securityAlertSecretScanningKind || !securityAlertSchemaV1.MatchString(schema) {
		return false, nil
	}
	if _, ok := secretScanningDetectorFields[key]; !ok {
		return false, nil
	}
	return true, validateKubernetesLiveName(value)
}

// rejectSecretScanningRawValueKey fails closed on a raw-value-shaped key in a
// secret scanning alert payload. The error names the key path, never the
// value.
func rejectSecretScanningRawValueKey(kind, key, path string) error {
	if kind == securityAlertSecretScanningKind && secretScanningRawValueKeyPattern.MatchString(key) {
		return fmt.Errorf("key %q may carry a raw secret; secret scanning alerts are metadata only", path)
	}
	return nil
}
