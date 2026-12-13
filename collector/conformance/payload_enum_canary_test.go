// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collector/conformance"
)

const (
	secretScanningAlertKind = "security_alert.secret_scanning_alert"
	// enumCanary is a synthetic credential-shaped string, not a real secret.
	enumCanary = "ghp_CANARY0000000000000000000000000000"
)

// secretScanningEnumSchema mirrors the closed validity and resolution enums of
// factschema security_alert.secret_scanning_alert schema version 1.
const secretScanningEnumSchema = `{
  "type": "object",
  "additionalProperties": true,
  "required": ["repository_id", "secret_type"],
  "properties": {
    "repository_id": {"type": "string"},
    "secret_type": {"type": "string"},
    "validity": {"type": ["string", "null"], "enum": ["active", "inactive", "unknown", null]},
    "resolution": {"type": ["string", "null"], "enum": ["false_positive", "wont_fix", "revoked", "used_in_tests", "pattern_deleted", "pattern_edited", null]}
  }
}`

// TestValidatePayloadSchemasEnumRejectionDoesNotEchoValue proves an
// out-of-enum value is rejected with an error that names the field but never
// repeats the rejected value. A collector that forwards a raw secret into a
// closed enum field must not have the secret copied into host logs, findings,
// or dead-letter records.
func TestValidatePayloadSchemasEnumRejectionDoesNotEchoValue(t *testing.T) {
	t.Parallel()

	schemas := map[string]json.RawMessage{secretScanningAlertKind: json.RawMessage(secretScanningEnumSchema)}
	for _, field := range []string{"validity", "resolution"} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()

			result := awsResourceResult(map[string]any{
				"repository_id": "repository:r_0123abcd",
				"secret_type":   "github_personal_access_token",
				field:           enumCanary,
			})
			result.Facts[0].Kind = secretScanningAlertKind
			err := conformance.ValidatePayloadSchemas(schemas, result)
			if err == nil {
				t.Fatalf("ValidatePayloadSchemas(%s=canary) error = nil, want enum rejection", field)
			}
			if !strings.Contains(err.Error(), field) {
				t.Fatalf("ValidatePayloadSchemas(%s=canary) error = %q, want the field name", field, err)
			}
			if strings.Contains(err.Error(), enumCanary) {
				t.Fatalf("ValidatePayloadSchemas(%s=canary) error leaked the rejected value: %q", field, err)
			}
		})
	}
}

// TestValidatePayloadSchemasDateTimeRejectionDoesNotEchoValue covers the same
// non-echo rule for string formats: time.Parse errors quote the input, so the
// validator must not wrap them into the returned error.
func TestValidatePayloadSchemasDateTimeRejectionDoesNotEchoValue(t *testing.T) {
	t.Parallel()

	const schema = `{
      "type": "object",
      "additionalProperties": true,
      "properties": {"created_at": {"type": ["string", "null"], "format": "date-time"}}
    }`
	result := awsResourceResult(map[string]any{"created_at": enumCanary})
	err := conformance.ValidatePayloadSchemas(map[string]json.RawMessage{awsResourceKind: json.RawMessage(schema)}, result)
	if err == nil {
		t.Fatal("ValidatePayloadSchemas(created_at=canary) error = nil, want date-time rejection")
	}
	if !strings.Contains(err.Error(), "created_at") {
		t.Fatalf("ValidatePayloadSchemas(created_at=canary) error = %q, want the field name", err)
	}
	if strings.Contains(err.Error(), enumCanary) {
		t.Fatalf("ValidatePayloadSchemas(created_at=canary) error leaked the rejected value: %q", err)
	}
}
