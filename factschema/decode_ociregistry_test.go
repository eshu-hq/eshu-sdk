// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"encoding/json"
	"reflect"
	"testing"

	ociregistryv1 "github.com/eshu-hq/eshu-sdk/factschema/ociregistry/v1"
)

func TestOCIRegistryWarningRepositoryListTruncatedRoundTrip(t *testing.T) {
	t.Parallel()

	warningKey := ociregistryv1.WarningCodeRepositoryListTruncated
	severity := "warning"
	message := "repository list exceeded configured collection window"
	repositoryID := "oci-registry://ghcr.io/example-org"
	provider := "ghcr"
	registry := "ghcr.io"
	instanceID := "collector-oci-1"

	original := ociregistryv1.Warning{
		WarningCode:         ociregistryv1.WarningCodeRepositoryListTruncated,
		WarningKey:          &warningKey,
		Severity:            &severity,
		Message:             &message,
		RepositoryID:        &repositoryID,
		Provider:            &provider,
		Registry:            &registry,
		CollectorInstanceID: &instanceID,
		CorrelationAnchors:  []string{"oci-registry://ghcr.io/example-org"},
	}

	payload, err := EncodeOCIRegistryWarning(original)
	if err != nil {
		t.Fatalf("EncodeOCIRegistryWarning() error = %v, want nil", err)
	}
	if got := payload["warning_code"]; got != "repository_list_truncated" {
		t.Fatalf("payload[warning_code] = %#v, want %q", got, "repository_list_truncated")
	}

	decoded, err := DecodeOCIRegistryWarning(Envelope{
		FactKind:      FactKindOCIRegistryWarning,
		SchemaVersion: "1.0.0",
		Payload:       payload,
	})
	if err != nil {
		t.Fatalf("DecodeOCIRegistryWarning() error = %v, want nil", err)
	}
	if !reflect.DeepEqual(decoded, original) {
		t.Fatalf("DecodeOCIRegistryWarning() = %+v, want %+v", decoded, original)
	}
	if !ociregistryv1.IsKnownWarningCode(decoded.WarningCode) {
		t.Fatalf("IsKnownWarningCode(%q) = false, want true", decoded.WarningCode)
	}
}

func TestOCIRegistryWarningRepositoryListTruncatedFromLiteralJSON(t *testing.T) {
	t.Parallel()

	const document = `{
		"warning_code": "repository_list_truncated",
		"warning_key": "repository_list_truncated",
		"severity": "warning",
		"registry": "ghcr.io",
		"repository_id": "oci-registry://ghcr.io/example-org"
	}`
	var payload map[string]any
	if err := json.Unmarshal([]byte(document), &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	decoded, err := DecodeOCIRegistryWarning(Envelope{
		FactKind:      FactKindOCIRegistryWarning,
		SchemaVersion: "1.0.0",
		Payload:       payload,
	})
	if err != nil {
		t.Fatalf("DecodeOCIRegistryWarning() error = %v, want nil", err)
	}
	if decoded.WarningCode != ociregistryv1.WarningCodeRepositoryListTruncated {
		t.Fatalf("WarningCode = %q, want %q", decoded.WarningCode, ociregistryv1.WarningCodeRepositoryListTruncated)
	}
	if decoded.Registry == nil || *decoded.Registry != "ghcr.io" {
		t.Fatalf("Registry = %v, want ghcr.io", decoded.Registry)
	}
}
