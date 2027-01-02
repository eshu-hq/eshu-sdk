// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

import (
	"errors"
	"testing"
)

func TestDecodeEachKind_MissingEachRequiredFieldDeadLetters(t *testing.T) {
	t.Parallel()

	for _, factKind := range allDecodedKinds {
		t.Run(factKind, func(t *testing.T) {
			t.Parallel()

			for _, field := range requiredFieldsForKind(t, factKind) {
				t.Run(field, func(t *testing.T) {
					t.Parallel()

					payload := fullPayloadForKind(t, factKind)
					delete(payload, field)

					err := decodeByKind(t, factKind, payload)
					if err == nil {
						t.Fatalf("decode %s missing %q: error = nil, want *DecodeError", factKind, field)
					}
					var decodeErr *DecodeError
					if !errors.As(err, &decodeErr) {
						t.Fatalf("decode %s missing %q: error = %T, want *DecodeError", factKind, field, err)
					}
					if decodeErr.Classification != ClassificationInputInvalid {
						t.Fatalf("decode %s missing %q: classification = %q, want %q", factKind, field, decodeErr.Classification, ClassificationInputInvalid)
					}
					if decodeErr.Field != field {
						t.Fatalf("decode %s missing %q: field = %q, want %q", factKind, field, decodeErr.Field, field)
					}
				})
			}
		})
	}
}

// TestDecodeEachKind_FullRequiredPayloadDecodes proves that an envelope carrying
// every required key (each present and non-empty) decodes without error for
// every kind — the positive counterpart to the missing-field test, so the
// dead-letter assertion cannot pass merely because decode always errors.
func TestDecodeEachKind_FullRequiredPayloadDecodes(t *testing.T) {
	t.Parallel()

	for _, factKind := range allDecodedKinds {
		t.Run(factKind, func(t *testing.T) {
			t.Parallel()

			if err := decodeByKind(t, factKind, fullPayloadForKind(t, factKind)); err != nil {
				t.Fatalf("decode %s full required payload: error = %v, want nil", factKind, err)
			}
		})
	}
}

// TestDecodeEachKind_PresentButEmptyRequiredFieldDecodes proves the
// absent-vs-empty distinction holds for every kind: a required key present with
// an empty string is a valid observed value and decodes, while only an absent or
// null key dead-letters (covered above). This guards the byte-identical contract
// — an incomplete-but-present fact must decode exactly as it did before typing.
func TestDecodeEachKind_PresentButEmptyRequiredFieldDecodes(t *testing.T) {
	t.Parallel()

	for _, factKind := range allDecodedKinds {
		t.Run(factKind, func(t *testing.T) {
			t.Parallel()

			typ := structTypeForKind(t, factKind)
			payload := fullPayloadForKind(t, factKind)
			for _, field := range requiredFieldsForKind(t, factKind) {
				payload[field] = requiredFieldValue(t, typ, field, false)
			}
			err := decodeByKind(t, factKind, payload)
			if isStrictNonEmptyRequiredKind(factKind) {
				// Net-new strict v1 contracts (no pre-typing raw-map consumers)
				// reject blank required fields as input_invalid.
				var decodeErr *DecodeError
				if !errors.As(err, &decodeErr) || decodeErr.Classification != ClassificationInputInvalid {
					t.Fatalf("decode %s all-empty required payload: error = %v, want *DecodeError with ClassificationInputInvalid", factKind, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("decode %s all-empty required payload: error = %v, want nil (present-but-empty is valid)", factKind, err)
			}
		})
	}
}

func isStrictNonEmptyRequiredKind(factKind string) bool {
	switch factKind {
	case FactKindCloudResource,
		FactKindCloudRelationship,
		FactKindCloudDNSRecord,
		FactKindCloudTagObservation,
		FactKindCloudWarning,
		FactKindCloudSecurityFinding,
		FactKindCloudResourceVulnerabilityPosture,
		FactKindCloudTrustedAdvisorCheck,
		FactKindCloudTrustedAdvisorResource,
		FactKindObservabilityContactPoint,
		FactKindObservabilityActiveAlert,
		FactKindObservabilityServiceGraphEdge,
		FactKindIncidentRoutingObservedPagerDutyEscalationPolicy,
		FactKindIncidentRoutingObservedPagerDutySchedule,
		FactKindIncidentRoutingObservedPagerDutyServiceDependency,
		FactKindIncidentRoutingObservedEscalationPolicy,
		FactKindIncidentRoutingObservedSchedule,
		FactKindIncidentRoutingObservedServiceDependency,
		FactKindIncidentAlert,
		FactKindAWSServiceAttempt,
		FactKindAWSCloudTrailActivitySummary,
		FactKindSecurityAlertCodeScanningAlert,
		FactKindSecurityAlertSecretScanningAlert,
		FactKindSecurityAlertScanningCoverage:
		return true
	default:
		return false
	}
}

// TestDecodeEachKind_UnsupportedMajorDeadLetters proves every kind's Decode
// function rejects an unsupported schema-version major as a classified error
// wrapping ErrUnsupportedSchemaMajor, not a best-effort decode.
