// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"bytes"
	"encoding/json"
	"sort"
	"strings"
)

const (
	schemaIDV1Alpha4        = "https://eshu.dev/schemas/collector-sdk/v1alpha4/frame.schema.json"
	requestSchemaIDV1Alpha4 = "https://eshu.dev/schemas/collector-sdk/v1alpha4/request.schema.json"
)

// JSONSchemaV1Alpha4 returns the collector-sdk/v1alpha4 stream frame JSON
// Schema: one NDJSON line from a streaming collector, which is a fact, status,
// or closing terminal frame with a strictly monotonic 1-based seq. The fact,
// status, and telemetry shapes are shared with the v1alpha1 result schema; the
// terminal shape mirrors collector/stream.Terminal. The artifacts returned by
// JSONSchema and JSONSchemaV1Alpha3 are unchanged.
func JSONSchemaV1Alpha4() ([]byte, error) {
	schema := map[string]any{
		"$schema":              schemaDraft2020,
		"$id":                  schemaIDV1Alpha4,
		"title":                "Eshu Collector SDK Stream Frame",
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"type", "seq"},
		"maxProperties":        3,
		"properties": map[string]any{
			"type": map[string]any{"enum": []string{"fact", "status", "terminal"}},
			"seq":  map[string]any{"type": "integer", "minimum": 1},
			"fact": ref("#/$defs/fact"), "status": ref("#/$defs/status"), "terminal": ref("#/$defs/terminal"),
		},
		"oneOf": []any{
			frameBranch("fact"),
			frameBranch("status"),
			frameBranch("terminal"),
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
			"terminal":        terminalSchemaV1Alpha4(),
		},
	}
	return marshalSchema(schema)
}

// RequestJSONSchemaV1Alpha4 returns the collector-sdk/v1alpha4 request JSON
// Schema: the request shape pinned to the v1alpha4 protocol on both the
// request and its contract, plus the optional trace_context. A v1alpha4
// request has no continuation member, because continuation cursors are
// v1alpha3-only. The artifacts returned by RequestJSONSchema and
// RequestJSONSchemaV1Alpha3 are unchanged.
func RequestJSONSchemaV1Alpha4() ([]byte, error) {
	schema := requestSchema()
	schema["$id"] = requestSchemaIDV1Alpha4
	delete(schema, "oneOf")
	properties := schema["properties"].(map[string]any)
	properties["protocol_version"] = map[string]any{"const": ProtocolVersionV1Alpha4}
	properties["trace_context"] = ref("#/$defs/trace_context")
	defs := schema["$defs"].(map[string]any)
	contract := defs["contract"].(map[string]any)
	contract["properties"].(map[string]any)["protocol_version"] = map[string]any{"const": ProtocolVersionV1Alpha4}
	defs["trace_context"] = traceContextSchema()
	return marshalSchema(schema)
}

// frameBranch constrains a frame to one discriminator value and requires its
// matching payload member. The top-level maxProperties bound of three (type,
// seq, and one payload) keeps every other payload member out.
func frameBranch(kind string) map[string]any {
	return map[string]any{
		"required":   []string{kind},
		"properties": map[string]any{"type": map[string]any{"const": kind}},
	}
}

// terminalSchemaV1Alpha4 describes the closing frame payload. It mirrors
// collector/stream.Terminal; the metadata bound and the result-state rules are
// enforced by stream.Terminal.Validate and the reading host.
func terminalSchemaV1Alpha4() map[string]any {
	return objectSchema(
		[]string{"protocol_version", "state", "claim", "generation", "fact_count", "status_count"},
		map[string]any{
			"protocol_version": map[string]any{"const": ProtocolVersionV1Alpha4},
			"state": map[string]any{
				"enum": []string{
					string(ResultComplete),
					string(ResultUnchanged),
					string(ResultPartial),
					string(ResultRetryable),
					string(ResultTerminal),
				},
			},
			"claim":        ref("#/$defs/claim"),
			"generation":   ref("#/$defs/generation"),
			"fact_count":   map[string]any{"type": "integer", "minimum": 0},
			"status_count": map[string]any{"type": "integer", "minimum": 0},
			"metadata":     map[string]any{"type": "object"},
			"telemetry":    ref("#/$defs/telemetry"),
		},
	)
}

// marshalSchema renders a schema as two-space indented JSON with object keys
// sorted, keeping arrays of scalars (required, enum, type lists) on one line.
// The single-line scalar arrays keep the committed v1alpha4 artifacts under the
// repository file-size cap without dropping any schema content.
func marshalSchema(schema map[string]any) ([]byte, error) {
	compact, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(compact))
	decoder.UseNumber()
	var generic any
	if err := decoder.Decode(&generic); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := writeSchemaValue(&out, generic, 0); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

func writeSchemaValue(out *bytes.Buffer, value any, depth int) error {
	switch typed := value.(type) {
	case map[string]any:
		if len(typed) == 0 {
			out.WriteString("{}")
			return nil
		}
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		out.WriteString("{\n")
		for i, key := range keys {
			out.WriteString(strings.Repeat("  ", depth+1))
			name, err := json.Marshal(key)
			if err != nil {
				return err
			}
			out.Write(name)
			out.WriteString(": ")
			if err := writeSchemaValue(out, typed[key], depth+1); err != nil {
				return err
			}
			if i < len(keys)-1 {
				out.WriteByte(',')
			}
			out.WriteByte('\n')
		}
		out.WriteString(strings.Repeat("  ", depth))
		out.WriteByte('}')
	case []any:
		if scalarArray(typed) {
			out.WriteByte('[')
			for i, item := range typed {
				raw, err := json.Marshal(item)
				if err != nil {
					return err
				}
				if i > 0 {
					out.WriteString(", ")
				}
				out.Write(raw)
			}
			out.WriteByte(']')
			return nil
		}
		out.WriteString("[\n")
		for i, item := range typed {
			out.WriteString(strings.Repeat("  ", depth+1))
			if err := writeSchemaValue(out, item, depth+1); err != nil {
				return err
			}
			if i < len(typed)-1 {
				out.WriteByte(',')
			}
			out.WriteByte('\n')
		}
		out.WriteString(strings.Repeat("  ", depth))
		out.WriteByte(']')
	default:
		raw, err := json.Marshal(typed)
		if err != nil {
			return err
		}
		out.Write(raw)
	}
	return nil
}

func scalarArray(items []any) bool {
	for _, item := range items {
		switch item.(type) {
		case map[string]any, []any:
			return false
		}
	}
	return true
}
