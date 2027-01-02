// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

const testSchema = `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "required": ["name"],
  "additionalProperties": false,
  "minProperties": 1,
  "maxProperties": 4,
  "properties": {
    "name": {"$ref": "#/$defs/name", "description": "sibling of $ref"},
    "tags": {"type": "array", "minItems": 1, "maxItems": 2, "items": {"enum": ["a", "b"]}},
    "count": {"type": "integer", "minimum": 1, "maximum": 10},
    "ratio": {"type": "number", "exclusiveMinimum": 0, "maximum": 0.95},
    "extra": {
      "type": "object",
      "propertyNames": {"pattern": "^x_"},
      "additionalProperties": {"type": ["string", "null"]}
    }
  },
  "oneOf": [{"required": ["tags"]}, {"required": ["count"]}],
  "anyOf": [{"properties": {"name": {"const": "ok"}}}, {"required": ["extra"]}],
  "$defs": {"name": {"type": "string", "minLength": 2, "maxLength": 3, "pattern": "^[a-z]+$"}}
}`

func TestSchemaValidatorKeywords(t *testing.T) {
	v, err := compileSchema([]byte(testSchema))
	if err != nil {
		t.Fatalf("compileSchema: %v", err)
	}
	cases := map[string]struct {
		doc  string
		want string
	}{
		"valid":            {`{"name":"ok","count":3}`, ""},
		"valid extra":      {`{"name":"abc","tags":["a"],"extra":{"x_a":null}}`, ""},
		"wrong root type":  {`[]`, "does not match"},
		"missing required": {`{"count":1}`, `missing required "name"`},
		"unknown field":    {`{"name":"ok","count":1,"zzz":1}`, `unknown field "zzz"`},
		"too many props":   {`{"name":"ok","count":1,"tags":["a"],"extra":{},"q":1}`, "more than 4 properties"},
		"too few props":    {`{}`, "fewer than 1 properties"},
		"short string":     {`{"name":"o","count":1}`, "shorter than 2"},
		"long string":      {`{"name":"okay","count":1}`, "longer than 3"},
		"pattern":          {`{"name":"OK","count":1}`, "does not match ^[a-z]+$"},
		"enum":             {`{"name":"ok","tags":["c"]}`, "not in enum"},
		"min items":        {`{"name":"ok","tags":[]}`, "fewer than 1 items"},
		"max items":        {`{"name":"ok","tags":["a","b","a"]}`, "more than 2 items"},
		"minimum":          {`{"name":"ok","count":0}`, "below minimum"},
		"maximum":          {`{"name":"ok","count":11}`, "above maximum"},
		"exclusiveMinimum": {`{"name":"ok","count":1,"ratio":0}`, "not above exclusiveMinimum"},
		"exclusive below":  {`{"name":"ok","count":1,"ratio":-0.5}`, "not above exclusiveMinimum"},
		"above exclusive":  {`{"name":"ok","count":1,"ratio":0.001}`, ""},
		"at maximum":       {`{"name":"ok","count":1,"ratio":0.95}`, ""},
		"integer":          {`{"name":"ok","count":1.5}`, "does not match"},
		"oneOf none":       {`{"name":"ok"}`, "matched 0 oneOf"},
		"oneOf both":       {`{"name":"ok","count":1,"tags":["a"]}`, "matched 2 oneOf"},
		"anyOf none":       {`{"name":"abc","count":1}`, "matched no anyOf"},
		"propertyNames":    {`{"name":"ok","count":1,"extra":{"y":"v"}}`, "does not match ^x_"},
		"additional typed": {`{"name":"ok","count":1,"extra":{"x_a":1}}`, "does not match"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			value, err := decodeJSONNumber([]byte(tc.doc))
			if err != nil {
				t.Fatal(err)
			}
			errs := strings.Join(v.validate(value), "\n")
			if tc.want == "" && errs != "" {
				t.Fatalf("unexpected violations:\n%s", errs)
			}
			if !strings.Contains(errs, tc.want) {
				t.Fatalf("violations %q do not contain %q", errs, tc.want)
			}
		})
	}
}

func TestSchemaValidatorTypeNames(t *testing.T) {
	v, err := compileSchema([]byte(`{"type":"object","properties":{` +
		`"b":{"type":"boolean"},"n":{"type":"number"},"z":{"type":"null"},"s":{"type":"string"},"a":{"type":"array"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	ok, _ := decodeJSONNumber([]byte(`{"b":true,"n":1.5,"z":null,"s":"x","a":[]}`))
	if errs := v.validate(ok); len(errs) != 0 {
		t.Fatalf("violations: %v", errs)
	}
	bad, _ := decodeJSONNumber([]byte(`{"b":1,"n":"1","z":0,"s":true,"a":{}}`))
	if errs := v.validate(bad); len(errs) != 5 {
		t.Fatalf("violations = %v, want 5", errs)
	}
}

func TestCompileSchemaFailsClosed(t *testing.T) {
	cases := map[string]string{
		"not json":        `{`,
		"not object":      `[]`,
		"unknown keyword": `{"type":"string","format":"email"}`,
		"bad pattern":     `{"pattern":"("}`,
		"pattern type":    `{"pattern":1}`,
		"external ref":    `{"$ref":"https://example.com/s.json"}`,
		"dangling ref":    `{"$ref":"#/$defs/missing"}`,
		"non-object ref":  `{"$ref":"#/type/x","type":"string"}`,
		"nested unknown":  `{"items":[{"if":{}}]}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := compileSchema([]byte(raw)); err == nil {
				t.Fatal("compileSchema accepted an unsupported schema")
			}
		})
	}
}

func TestPublishedSchemaCompiles(t *testing.T) {
	if _, err := compileSchema(collectorpack.Schema()); err != nil {
		t.Fatalf("collector-pack.v1.schema.json: %v", err)
	}
}
