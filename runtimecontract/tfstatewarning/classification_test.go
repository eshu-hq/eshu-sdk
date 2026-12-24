// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package tfstatewarning

import "testing"

// Added for the SDK port (eshu-sdk#143): pins every supported
// warning_kind/reason pair and the ok=false fallthrough.

func TestClassify(t *testing.T) {
	t.Parallel()

	guardrail := Classification{Severity: SeverityInfo, Actionability: ActionabilityAcceptedGuardrail}
	blocking := Classification{Severity: SeverityBlocking, Actionability: ActionabilityBlockingEvidence}
	schema := Classification{Severity: SeverityWarning, Actionability: ActionabilityProviderSchemaSupport}
	review := Classification{Severity: SeverityWarning, Actionability: ActionabilitySourceNormalizationReview}

	cases := []struct {
		kind, reason string
		want         Classification
	}{
		{"unsupported_composite_attribute", "schema_unknown", schema},
		{"composite_attribute_skipped", "known_sensitive_key", guardrail},
		{"composite_attribute_skipped", "unknown_rule_set", guardrail},
		{"composite_attribute_skipped", "unknown_field_kind", guardrail},
		{"composite_attribute_skipped", "shape_mismatch", review},
		{"state_missing", "source_missing", blocking},
		{"state_missing", "s3_not_found", blocking},
		{"state_missing", "path_not_found", blocking},
		{"state_too_large", "size_limit", blocking},
		{"state_too_large", "terraform state exceeded configured size ceiling before snapshot identity could be read", blocking},
		{"state_in_vcs", "approved_local", guardrail},
		{"state_in_vcs", "terraform state file was discovered in git and explicitly approved for ingestion", guardrail},
		{"output_value_dropped", "sensitive_composite_output", guardrail},
		{"output_value_dropped", "known_sensitive_key", guardrail},
		{"tag_map_dropped", "null_tag_map", Classification{Severity: SeverityInfo, Actionability: ActionabilityAcceptedNormalization}},
		{"tag_map_dropped", "malformed_tag_map", review},
		{"tag_map_dropped", "unsupported_tag_map_shape", guardrail},
		{WarningKindProviderSchemaNotCovered, ReasonProviderNotInSchemaBundle, schema},
		{WarningKindProviderSchemaNotCovered, ReasonResourceTypeNotInSchemaBundle, schema},
		{"tag_value_dropped", "non_scalar_tag_value", guardrail},
		{" state_missing ", " source_missing ", blocking},
	}
	for _, tc := range cases {
		got, ok := Classify(tc.kind, tc.reason)
		if !ok || got != tc.want {
			t.Errorf("Classify(%q, %q) = %+v, %v; want %+v, true", tc.kind, tc.reason, got, ok, tc.want)
		}
	}

	for _, reason := range []string{
		"missing_variable_default", "ambiguous_variable_default", "missing_local_value",
		"ambiguous_local_value", "cyclic_local_value", "unsupported_reference",
		"unresolved_interpolation", "workspace_interpolation", "function_call",
		"workspace_key_prefix", "non_exact_value",
	} {
		got, ok := Classify("unresolved_backend_expression", reason)
		if !ok || got != blocking {
			t.Errorf("Classify(unresolved_backend_expression, %q) = %+v, %v; want blocking", reason, got, ok)
		}
	}

	for _, tc := range [][2]string{
		{"unknown_kind", "source_missing"},
		{"state_missing", "unknown_reason"},
		{"unsupported_composite_attribute", "other"},
		{WarningKindProviderSchemaNotCovered, "other"},
		{"", ""},
	} {
		if got, ok := Classify(tc[0], tc[1]); ok || got != (Classification{}) {
			t.Errorf("Classify(%q, %q) = %+v, %v; want zero, false", tc[0], tc[1], got, ok)
		}
	}
}
