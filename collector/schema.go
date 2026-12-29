// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import "encoding/json"

const (
	schemaDraft2020 = "https://json-schema.org/draft/2020-12/schema"
	schemaID        = "https://eshu.dev/schemas/collector-sdk/v1alpha1/result.schema.json"
	requestSchemaID = "https://eshu.dev/schemas/collector-sdk/v1alpha1/request.schema.json"
)

// JSONSchema returns the collector-sdk/v1alpha1 result JSON Schema.
func JSONSchema() ([]byte, error) {
	raw, err := json.MarshalIndent(resultSchema(), "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

// RequestJSONSchema returns the public collector request JSON Schema.
// It describes both known protocol versions without changing JSONSchema's
// existing result artifact or wire protocol version.
func RequestJSONSchema() ([]byte, error) {
	raw, err := json.MarshalIndent(requestSchema(), "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

func requestSchema() map[string]any {
	return map[string]any{
		"$schema":              schemaDraft2020,
		"$id":                  requestSchemaID,
		"title":                "Eshu Collector SDK Request",
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"protocol_version", "claim", "contract"},
		"oneOf": []any{
			map[string]any{"properties": map[string]any{
				"protocol_version": map[string]any{"const": ProtocolVersionV1Alpha1},
				"contract":         map[string]any{"properties": map[string]any{"protocol_version": map[string]any{"const": ProtocolVersionV1Alpha1}}},
			}},
			map[string]any{"properties": map[string]any{
				"protocol_version": map[string]any{"const": ProtocolVersionV1Alpha2},
				"contract":         map[string]any{"properties": map[string]any{"protocol_version": map[string]any{"const": ProtocolVersionV1Alpha2}}},
			}},
		},
		"properties": map[string]any{
			"protocol_version": map[string]any{"enum": []string{ProtocolVersionV1Alpha1, ProtocolVersionV1Alpha2}},
			"claim":            ref("#/$defs/claim"),
			"contract":         ref("#/$defs/contract"),
			"config":           map[string]any{"type": []string{"object", "null"}},
		},
		"$defs": map[string]any{
			"claim":       claimSchema(),
			"scope":       scopeSchema(),
			"scope_query": scopeQuerySchema(),
			"contract": objectSchema(
				[]string{"protocol_version"},
				map[string]any{
					"protocol_version": map[string]any{"enum": []string{ProtocolVersionV1Alpha1, ProtocolVersionV1Alpha2}},
					"facts":            map[string]any{"type": []string{"array", "null"}, "items": ref("#/$defs/fact_declaration")},
				},
			),
			"fact_declaration": objectSchema(
				[]string{},
				map[string]any{
					"kind":              map[string]any{"type": "string"},
					"schema_versions":   map[string]any{"type": []string{"array", "null"}, "items": map[string]any{"type": "string"}},
					"source_confidence": map[string]any{"type": []string{"array", "null"}, "items": map[string]any{"type": "string"}},
					"tombstone_allowed": map[string]any{"type": "boolean"},
				},
			),
		},
	}
}

func resultSchema() map[string]any {
	return map[string]any{
		"$schema":              schemaDraft2020,
		"$id":                  schemaID,
		"title":                "Eshu Collector SDK Result",
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"protocol_version", "state", "claim", "generation"},
		"properties": map[string]any{
			"protocol_version": map[string]any{"const": ProtocolVersionV1Alpha1},
			"state": map[string]any{
				"enum": []string{
					string(ResultComplete),
					string(ResultUnchanged),
					string(ResultPartial),
					string(ResultRetryable),
					string(ResultTerminal),
				},
			},
			"claim":      ref("#/$defs/claim"),
			"generation": ref("#/$defs/generation"),
			"facts":      arrayOf(ref("#/$defs/fact")),
			"statuses":   arrayOf(ref("#/$defs/status")),
			"telemetry":  ref("#/$defs/telemetry"),
		},
		"$defs": map[string]any{
			"claim":           claimSchema(),
			"scope":           scopeSchema(),
			"scope_query":     scopeQuerySchema(),
			"generation":      generationSchema(),
			"fact":            factSchema(),
			"source_ref":      sourceRefSchema(),
			"redaction":       redactionSchema(),
			"status":          statusSchema(),
			"telemetry":       telemetrySchema(),
			"counter_delta":   counterDeltaSchema(),
			"histogram_delta": histogramDeltaSchema(),
		},
	}
}

func claimSchema() map[string]any {
	return objectSchema(
		[]string{
			"component_id",
			"instance_id",
			"collector_kind",
			"source_system",
			"scope",
			"source_run_id",
			"generation_id",
			"work_item_id",
			"fencing_token",
			"attempt",
			"deadline",
			"config_handle",
		},
		map[string]any{
			"component_id":   nonEmptyString(),
			"instance_id":    nonEmptyString(),
			"collector_kind": nonEmptyString(),
			"source_system":  nonEmptyString(),
			"scope":          ref("#/$defs/scope"),
			"source_run_id":  nonEmptyString(),
			"generation_id":  nonEmptyString(),
			"work_item_id":   nonEmptyString(),
			"fencing_token":  nonEmptyString(),
			"attempt":        map[string]any{"type": "integer", "minimum": 1},
			"deadline":       map[string]any{"type": "string", "format": "date-time"},
			"config_handle":  nonEmptyString(),
			"scope_queries":  arrayOf(ref("#/$defs/scope_query")),
			"scope_cve_ids":  arrayOf(nonEmptyString()),
		},
	)
}

func scopeQuerySchema() map[string]any {
	return objectSchema(
		[]string{"package_name", "version"},
		map[string]any{
			"ecosystem":    map[string]any{"type": "string"},
			"package_name": nonEmptyString(),
			"version":      nonEmptyString(),
		},
	)
}

func scopeSchema() map[string]any {
	return objectSchema(
		[]string{"id", "kind"},
		map[string]any{
			"id":   nonEmptyString(),
			"kind": nonEmptyString(),
		},
	)
}

func generationSchema() map[string]any {
	return objectSchema(
		[]string{"id", "observed_at"},
		map[string]any{
			"id":             nonEmptyString(),
			"observed_at":    map[string]any{"type": "string", "format": "date-time"},
			"freshness_hint": map[string]any{"type": "string"},
		},
	)
}

func factSchema() map[string]any {
	return objectSchema(
		[]string{
			"kind",
			"schema_version",
			"stable_key",
			"source_confidence",
			"observed_at",
			"source_ref",
			"payload",
		},
		map[string]any{
			"kind":              nonEmptyString(),
			"schema_version":    map[string]any{"type": "string", "pattern": `^[0-9]+\.[0-9]+\.[0-9]+$`},
			"stable_key":        nonEmptyString(),
			"source_confidence": map[string]any{"enum": sourceConfidenceValues()},
			"observed_at":       map[string]any{"type": "string", "format": "date-time"},
			"tombstone":         map[string]any{"type": "boolean"},
			"source_ref":        ref("#/$defs/source_ref"),
			"payload":           map[string]any{"type": "object"},
			"redactions":        arrayOf(ref("#/$defs/redaction")),
		},
	)
}

func sourceRefSchema() map[string]any {
	return objectSchema(
		[]string{
			"source_system",
			"scope_id",
			"generation_id",
			"fact_key",
			"uri",
			"record_id",
		},
		map[string]any{
			"source_system": nonEmptyString(),
			"scope_id":      nonEmptyString(),
			"generation_id": nonEmptyString(),
			"fact_key":      nonEmptyString(),
			"uri":           nonEmptyString(),
			"record_id":     nonEmptyString(),
		},
	)
}

func redactionSchema() map[string]any {
	return objectSchema(
		[]string{"field", "reason"},
		map[string]any{
			"field":  nonEmptyString(),
			"reason": nonEmptyString(),
		},
	)
}

func statusSchema() map[string]any {
	return objectSchema(
		[]string{"class"},
		map[string]any{
			"class": map[string]any{
				"enum": []string{
					string(StatusProgress),
					string(StatusWarning),
					string(StatusFailure),
					string(StatusComplete),
				},
			},
			"failure_class":       map[string]any{"type": "string"},
			"retry_after_seconds": map[string]any{"type": "integer", "minimum": 0},
			"partial":             map[string]any{"type": "boolean"},
			"warning_count":       map[string]any{"type": "integer", "minimum": 0},
			"fact_count":          map[string]any{"type": "integer", "minimum": 0},
			"source_latency_ms":   map[string]any{"type": "integer", "minimum": 0},
		},
	)
}

func traceContextSchema() map[string]any {
	return objectSchema(
		[]string{},
		map[string]any{
			"traceparent": map[string]any{"type": "string"},
			"tracestate":  map[string]any{"type": "string", "maxLength": MaxTracestateLen},
		},
	)
}

func telemetrySchema() map[string]any {
	return objectSchema(
		[]string{},
		map[string]any{
			"counters":   arrayOf(ref("#/$defs/counter_delta")),
			"histograms": arrayOf(ref("#/$defs/histogram_delta")),
		},
	)
}

func counterDeltaSchema() map[string]any {
	return objectSchema(
		[]string{"name", "value"},
		map[string]any{
			"name":   nonEmptyString(),
			"unit":   map[string]any{"type": "string", "maxLength": MaxTelemetryUnitLen},
			"labels": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string", "maxLength": MaxTelemetryLabelValueLen}, "maxProperties": MaxTelemetryLabels},
			"value":  map[string]any{"type": "number", "minimum": 0},
		},
	)
}

func histogramDeltaSchema() map[string]any {
	return objectSchema(
		[]string{"name", "bounds", "bucket_counts", "count", "sum"},
		map[string]any{
			"name":          nonEmptyString(),
			"unit":          map[string]any{"type": "string", "maxLength": MaxTelemetryUnitLen},
			"labels":        map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string", "maxLength": MaxTelemetryLabelValueLen}, "maxProperties": MaxTelemetryLabels},
			"bounds":        map[string]any{"type": "array", "items": map[string]any{"type": "number"}, "maxItems": MaxTelemetryHistogramBuckets},
			"bucket_counts": map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 0}},
			"count":         map[string]any{"type": "integer", "minimum": 0},
			"sum":           map[string]any{"type": "number"},
		},
	)
}

func objectSchema(required []string, properties map[string]any) map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             required,
		"properties":           properties,
	}
}

func nonEmptyString() map[string]any {
	return map[string]any{"type": "string", "minLength": 1}
}

func ref(path string) map[string]any {
	return map[string]any{"$ref": path}
}

func arrayOf(item map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": item}
}

func sourceConfidenceValues() []string {
	return []string{
		string(SourceConfidenceObserved),
		string(SourceConfidenceReported),
		string(SourceConfidenceInferred),
		string(SourceConfidenceDerived),
	}
}
