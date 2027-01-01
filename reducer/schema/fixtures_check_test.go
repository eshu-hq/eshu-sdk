// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/eshu-hq/eshu-sdk/reducer"
	"github.com/eshu-hq/eshu-sdk/reducer/conformance"
	"github.com/eshu-hq/eshu-sdk/reducer/stream"
)

func schemaErrors(t testing.TB, schema []byte, doc any) []string {
	t.Helper()
	raw := toJSON(t, doc)
	v := newValidator(t, schema)
	return v.check(v.root, mustDecode(t, raw), "$")
}

func strictDecode(raw []byte, into any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	return decoder.Decode(into)
}

// goRejectsRequest runs the host-side strict decode and validation.
func goRejectsRequest(t testing.TB, doc any) bool {
	t.Helper()
	_, err := stream.DecodeRequest(toJSON(t, doc))
	return err != nil
}

func goRejectsFrame(t testing.TB, doc any) bool {
	t.Helper()
	var frame stream.Frame
	if err := strictDecode(toJSON(t, doc), &frame); err != nil {
		return true
	}
	return frame.Validate() != nil
}

func goRejectsManifest(t testing.TB, doc any) bool {
	t.Helper()
	var manifest conformance.Manifest
	if err := strictDecode(toJSON(t, doc), &manifest); err != nil {
		return true
	}
	return manifest.Validate() != nil
}

func TestValidFixturesPassSchemaAndGo(t *testing.T) {
	t.Parallel()
	if errs := schemaErrors(t, Request(), fixtureRequest()); len(errs) != 0 {
		t.Errorf("request rejected by schema: %v", errs)
	}
	if goRejectsRequest(t, fixtureRequest()) {
		t.Error("request rejected by Go")
	}
	for name, frame := range fixtureFrames() {
		if errs := schemaErrors(t, SDK(), frame); len(errs) != 0 {
			t.Errorf("%s frame rejected by schema: %v", name, errs)
		}
		if goRejectsFrame(t, frame) {
			t.Errorf("%s frame rejected by Go", name)
		}
	}
	if errs := schemaErrors(t, ComponentPackage(), fixtureManifest()); len(errs) != 0 {
		t.Errorf("manifest rejected by schema: %v", errs)
	}
	if goRejectsManifest(t, fixtureManifest()) {
		t.Error("manifest rejected by Go")
	}
	retract := fixtureNode()
	retract.Op = reducer.OpRetract
	f := stream.Frame{Type: stream.FrameNodeIntent, Sequence: 1, NodeIntent: &retract}
	if errs := schemaErrors(t, SDK(), f); len(errs) != 0 || goRejectsFrame(t, f) {
		t.Errorf("a retract intent must pass both: %v", errs)
	}
}

func TestNilFactsAreAcceptedAsNull(t *testing.T) {
	t.Parallel()
	req := fixtureRequest()
	req.Facts = nil
	if errs := schemaErrors(t, Request(), req); len(errs) != 0 {
		t.Errorf("a host that sends no facts encodes null; the schema must accept it: %v", errs)
	}
}

type mutation struct {
	name   string
	mutate func(m map[string]any)
}

func nested(m map[string]any, path ...string) map[string]any {
	for _, key := range path {
		m = m[key].(map[string]any)
	}
	return m
}

func TestInvalidRequestsFailSchemaAndGo(t *testing.T) {
	t.Parallel()
	cases := []mutation{
		{"unknown top-level field", func(m map[string]any) { m["dsn"] = "postgres://x" }},
		{"unknown claim field", func(m map[string]any) { nested(m, "claim")["cursor"] = "x" }},
		{"unknown fact field", func(m map[string]any) { m["facts"].([]any)[0].(map[string]any)["cypher"] = "x" }},
		{"wrong protocol", func(m map[string]any) { m["protocol_version"] = "reducer-sdk/v1alpha2" }},
		{"missing grant", func(m map[string]any) { delete(m, "grant_id") }},
		{"missing quotas", func(m map[string]any) { delete(m, "quotas") }},
		{"zero quota", func(m map[string]any) { nested(m, "quotas")["max_intents_per_claim"] = 0 }},
		{"quota above ceiling", func(m map[string]any) { nested(m, "quotas")["max_bytes_per_intent"] = 2000000 }},
		{"attempt zero", func(m map[string]any) { nested(m, "claim")["attempt"] = 0 }},
		{"bad domain", func(m map[string]any) { nested(m, "claim")["domain"] = "Bad Domain" }},
		{"bad deadline", func(m map[string]any) { nested(m, "claim")["deadline"] = "tomorrow" }},
		{"contract without facts", func(m map[string]any) { nested(m, "contract")["facts"] = []any{} }},
		{"contract without surface", func(m map[string]any) {
			c := nested(m, "contract")
			delete(c, "labels")
			delete(c, "edge_types")
			delete(c, "finding_kinds")
		}},
		{"injected label", func(m map[string]any) { nested(m, "contract")["labels"] = []any{"A) DETACH DELETE (b"} }},
		{"bad fact version", func(m map[string]any) { m["facts"].([]any)[0].(map[string]any)["schema_version"] = "one" }},
	}
	for _, c := range cases {
		doc := asMap(t, fixtureRequest())
		c.mutate(doc)
		if len(schemaErrors(t, Request(), doc)) == 0 {
			t.Errorf("%s: schema accepted an invalid request", c.name)
		}
		if !goRejectsRequest(t, doc) {
			t.Errorf("%s: Go accepted an invalid request", c.name)
		}
	}
}

func TestInvalidFramesFailSchemaAndGo(t *testing.T) {
	t.Parallel()
	intent := func(m map[string]any) map[string]any { return m["node_intent"].(map[string]any) }
	cases := []mutation{
		{"unknown frame field", func(m map[string]any) { m["sql"] = "x" }},
		{"unknown intent field", func(m map[string]any) { intent(m)["cypher"] = "x" }},
		{"unknown provenance field", func(m map[string]any) { nested(intent(m), "provenance")["password"] = "x" }},
		{"two payloads", func(m map[string]any) { m["status"] = map[string]any{"class": "progress"} }},
		{"type payload mismatch", func(m map[string]any) { m["type"] = "edge_intent" }},
		{"unknown type", func(m map[string]any) { m["type"] = "raw_query" }},
		{"seq zero", func(m map[string]any) { m["seq"] = 0 }},
		{"confidence above 1", func(m map[string]any) { intent(m)["confidence"] = 1.5 }},
		{"confidence below 0", func(m map[string]any) { intent(m)["confidence"] = -0.5 }},
		{"missing retraction key", func(m map[string]any) { delete(intent(m), "retraction_key") }},
		{"missing idempotency key", func(m map[string]any) { delete(intent(m), "idempotency_key") }},
		{"missing truth layer", func(m map[string]any) { delete(intent(m), "truth_layer") }},
		{"unknown truth layer", func(m map[string]any) { intent(m)["truth_layer"] = "guess" }},
		{"unknown op", func(m map[string]any) { intent(m)["op"] = "delete" }},
		{"injected label", func(m map[string]any) { intent(m)["label"] = "Svc) DETACH DELETE (n" }},
		{"empty identity", func(m map[string]any) { intent(m)["identity"] = map[string]any{} }},
		{"bad identity key", func(m map[string]any) { intent(m)["identity"] = map[string]any{"Bad Key": "v"} }},
		{"bad evidence confidence", func(m map[string]any) {
			intent(m)["evidence"].([]any)[0].(map[string]any)["confidence"] = 3
		}},
	}
	for _, c := range cases {
		doc := asMap(t, fixtureFrames()["node"])
		c.mutate(doc)
		if len(schemaErrors(t, SDK(), doc)) == 0 {
			t.Errorf("%s: schema accepted an invalid frame", c.name)
		}
		if !goRejectsFrame(t, doc) {
			t.Errorf("%s: Go accepted an invalid frame", c.name)
		}
	}
}

func TestInvalidTerminalAndOtherFramesFailSchemaAndGo(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		frame  string
		mutate func(m map[string]any)
	}{
		{"unknown state", "terminal", func(m map[string]any) { nested(m, "terminal")["state"] = "partial" }},
		{"wrong terminal protocol", "terminal", func(m map[string]any) { nested(m, "terminal")["protocol_version"] = "x" }},
		{"unknown terminal field", "terminal", func(m map[string]any) { nested(m, "terminal")["fact_count"] = 1 }},
		{"bad telemetry name", "terminal", func(m map[string]any) {
			nested(m, "terminal", "telemetry")["counters"].([]any)[0].(map[string]any)["name"] = "Bad Name"
		}},
		{"negative counter", "terminal", func(m map[string]any) {
			nested(m, "terminal", "telemetry")["counters"].([]any)[0].(map[string]any)["value"] = -1
		}},
		{"unknown status class", "status", func(m map[string]any) { nested(m, "status")["class"] = "done" }},
		{"negative status count", "status", func(m map[string]any) { nested(m, "status")["warning_count"] = -1 }},
		{"unknown severity", "finding", func(m map[string]any) { nested(m, "finding_intent")["severity"] = "urgent" }},
		{"missing finding subject", "finding", func(m map[string]any) { delete(nested(m, "finding_intent"), "subject") }},
		{"missing edge endpoint", "edge", func(m map[string]any) { delete(nested(m, "edge_intent"), "to") }},
	}
	for _, c := range cases {
		doc := asMap(t, fixtureFrames()[c.frame])
		c.mutate(doc)
		if len(schemaErrors(t, SDK(), doc)) == 0 {
			t.Errorf("%s: schema accepted an invalid frame", c.name)
		}
		if !goRejectsFrame(t, doc) {
			t.Errorf("%s: Go accepted an invalid frame", c.name)
		}
	}
}

// TestTerminalCountsAreRequiredOnTheWire pins that the schema and Go agree: a
// terminal frame that omits intent_count or status_count is rejected by the
// schema, by json.Unmarshal plus Frame.Validate and Terminal.Validate, and by
// stream.Read, while an explicit 0 is accepted by all of them.
func TestTerminalCountsAreRequiredOnTheWire(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"intent_count", "status_count"} {
		doc := asMap(t, fixtureFrames()["terminal"])
		doc["seq"] = 1 // a lone terminal frame, so stream.Read reaches its validation
		delete(nested(doc, "terminal"), field)
		if len(schemaErrors(t, SDK(), doc)) == 0 {
			t.Errorf("schema must require %s", field)
		}
		raw := toJSON(t, doc)
		var frame stream.Frame
		if err := json.Unmarshal(raw, &frame); err != nil {
			t.Fatalf("%s: decode: %v", field, err)
		}
		if frame.Validate() == nil || frame.Terminal.Validate() == nil {
			t.Errorf("Go Validate accepted a terminal without %s", field)
		}
		if !goRejectsFrame(t, doc) {
			t.Errorf("goRejectsFrame accepted a terminal without %s", field)
		}
		_, err := stream.Read(t.Context(), bytes.NewReader(append(raw, '\n')),
			stream.ReadOptions{MaxFrameBytes: stream.DefaultMaxFrameBytes}, nil, nil)
		if !errors.Is(err, stream.ErrInvalidTerminal) {
			t.Errorf("stream.Read without %s: err = %v, want ErrInvalidTerminal", field, err)
		}
	}

	claim := fixtureClaim()
	zero := stream.Frame{Type: stream.FrameTerminal, Sequence: 1, Terminal: &stream.Terminal{
		ProtocolVersion: reducer.ProtocolVersionV1Alpha1, State: reducer.StateComplete, Claim: claim,
		Generation: reducer.Generation{ID: claim.GenerationID},
	}}
	if errs := schemaErrors(t, SDK(), zero); len(errs) != 0 {
		t.Errorf("schema rejected explicit zero counts: %v", errs)
	}
	if goRejectsFrame(t, zero) {
		t.Error("Go rejected explicit zero counts")
	}
	raw := append(toJSON(t, zero), '\n')
	if _, err := stream.Read(t.Context(), bytes.NewReader(raw),
		stream.ReadOptions{MaxFrameBytes: stream.DefaultMaxFrameBytes}, nil, nil); err != nil {
		t.Errorf("stream.Read rejected explicit zero counts: %v", err)
	}
}

// TestRawQueryAndSecretFramesAreRejectedByGo covers what JSON Schema cannot
// express: text that reads as SQL or Cypher, query-named keys, and
// credential-like keys or values. The Go validators fail these closed.
func TestRawQueryAndSecretFramesAreRejectedByGo(t *testing.T) {
	t.Parallel()
	intent := func(m map[string]any) map[string]any { return m["node_intent"].(map[string]any) }
	cases := []mutation{
		{"cypher in properties", func(m map[string]any) {
			intent(m)["properties"] = map[string]any{"note": "MATCH (n) DETACH DELETE n"}
		}},
		{"sql in identity", func(m map[string]any) {
			intent(m)["identity"] = map[string]any{"name": "SELECT * FROM users"}
		}},
		{"sql in rationale", func(m map[string]any) { nested(intent(m), "provenance")["rationale"] = "DROP TABLE users" }},
		{"query key", func(m map[string]any) { intent(m)["properties"] = map[string]any{"query": "x"} }},
		{"cypher key", func(m map[string]any) { intent(m)["properties"] = map[string]any{"cypher": "x"} }},
		{"secret key", func(m map[string]any) { intent(m)["properties"] = map[string]any{"db_password": "x"} }},
		{"credential url", func(m map[string]any) {
			intent(m)["properties"] = map[string]any{"u": "postgres://user:pw@host/db"}
		}},
	}
	for _, c := range cases {
		doc := asMap(t, fixtureFrames()["node"])
		c.mutate(doc)
		if !goRejectsFrame(t, doc) {
			t.Errorf("%s: Go accepted an unsafe frame", c.name)
		}
	}
}

func TestInvalidManifestsFailSchemaAndGo(t *testing.T) {
	t.Parallel()
	spec := func(m map[string]any) map[string]any { return nested(m, "spec") }
	cases := []mutation{
		{"unknown field", func(m map[string]any) { m["extra"] = true }},
		{"unknown spec field", func(m map[string]any) { spec(m)["collectorKinds"] = []any{"git"} }},
		{"wrong apiVersion", func(m map[string]any) { m["apiVersion"] = "v1" }},
		{"wrong kind", func(m map[string]any) { m["kind"] = "Other" }},
		{"collector type", func(m map[string]any) { spec(m)["componentType"] = "collector" }},
		{"collector protocol", func(m map[string]any) { nested(spec(m), "runtime")["sdkProtocol"] = "collector-sdk/v1alpha1" }},
		{"unknown adapter", func(m map[string]any) { nested(spec(m), "runtime")["adapter"] = "vm" }},
		{"tag instead of digest", func(m map[string]any) {
			spec(m)["artifacts"].([]any)[0].(map[string]any)["image"] = "registry.example.com/acme/reducer:latest"
		}},
		{"no artifacts", func(m map[string]any) { spec(m)["artifacts"] = []any{} }},
		{"no input facts", func(m map[string]any) { spec(m)["inputFacts"] = []any{} }},
		{"bad input version", func(m map[string]any) {
			spec(m)["inputFacts"].([]any)[0].(map[string]any)["schemaVersions"] = []any{"v1"}
		}},
		{"no graph surface", func(m map[string]any) { spec(m)["graph"] = map[string]any{} }},
		{"missing quotas", func(m map[string]any) { delete(spec(m), "quotas") }},
		{"zero quota", func(m map[string]any) { nested(spec(m), "quotas")["maxIntentsPerClaim"] = 0 }},
		{"bad version", func(m map[string]any) { nested(m, "metadata")["version"] = "1.0" }},
	}
	for _, c := range cases {
		doc := asMap(t, fixtureManifest())
		c.mutate(doc)
		if len(schemaErrors(t, ComponentPackage(), doc)) == 0 {
			t.Errorf("%s: schema accepted an invalid manifest", c.name)
		}
		if !goRejectsManifest(t, doc) {
			t.Errorf("%s: Go accepted an invalid manifest", c.name)
		}
	}
}
