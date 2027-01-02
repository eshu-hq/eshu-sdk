// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collector/redact"
	"github.com/eshu-hq/eshu-sdk/collector/urlredact"
	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/factschema/identity"
)

const transformItem = `{"items":[{
	"id":"a","name":"  Hello, World!  ","team":"core/platform",
	"url":"https://user:pw@Example.com:8443/p/a?api_key=x&q=1#frag",
	"host":"example.com:8443","host6":"[::1]:8080","raw6":"::1","bare":"example.com:","portless":"example.com:ab","badurl":"http://%zz",
	"note":"Contact ops@example.com or +1 415-555-0100; Bearer abcdefghijklmnop",
	"labels":{"b":1,"a":2},"list":["z","y"],"mixed":["z",{"k":1}],"n":3,"ratio":1.5,"flag":true,
	"nested":{"x":[1,2]},"rows":[{"a":1,"b":2},"keep"]
}]}`

func op(o collectorpack.TransformOp) collectorpack.Transform { return collectorpack.Transform{Op: o} }

func path(p string, ops ...collectorpack.Transform) collectorpack.FieldSpec {
	return collectorpack.FieldSpec{Path: p, Transforms: ops}
}

func TestTransformsThroughRun(t *testing.T) {
	t.Parallel()
	rawURL := "https://user:pw@Example.com:8443/p/a?api_key=x&q=1#frag"
	cases := map[string]struct {
		spec collectorpack.FieldSpec
		want any
	}{
		"x_lower":        {path("name", op(collectorpack.OpLower)), "  hello, world!  "},
		"x_upper_trim":   {path("name", op(collectorpack.OpTrim), op(collectorpack.OpUpper)), "HELLO, WORLD!"},
		"x_prefix":       {path("team", collectorpack.Transform{Op: collectorpack.OpTrimPrefix, Arg: "core/"}), "platform"},
		"x_suffix":       {path("team", collectorpack.Transform{Op: collectorpack.OpTrimSuffix, Arg: "/platform"}), "core"},
		"x_split":        {path("team", collectorpack.Transform{Op: collectorpack.OpSplitFirst, Arg: "/"}), "core"},
		"x_scheme":       {path("url", op(collectorpack.OpStripScheme)), "user:pw@Example.com:8443/p/a?api_key=x&q=1#frag"},
		"x_no_scheme":    {path("team", op(collectorpack.OpStripScheme)), "core/platform"},
		"x_port":         {path("host", op(collectorpack.OpStripPort)), "example.com"},
		"x_port6":        {path("host6", op(collectorpack.OpStripPort)), "[::1]"},
		"x_raw6":         {path("raw6", op(collectorpack.OpStripPort)), "::1"},
		"x_bare":         {path("bare", op(collectorpack.OpStripPort)), "example.com:"},
		"x_portless":     {path("portless", op(collectorpack.OpStripPort)), "example.com:ab"},
		"x_slug":         {path("name", op(collectorpack.OpSlug)), "hello-world"},
		"x_stable":       {path("id", collectorpack.Transform{Op: collectorpack.OpStableID, Namespace: "ns"}), identity.StableID("ns", map[string]any{"value": "a"})},
		"x_sha":          {path("id", op(collectorpack.OpSHA256)), redact.Fingerprint("a")},
		"x_sanitized":    {path("url", op(collectorpack.OpSanitizeURL)), urlredact.SanitizeURL(rawURL)},
		"x_sorted_map":   {path("labels", op(collectorpack.OpSortedKeys)), []any{"a", "b"}},
		"x_sorted_list":  {path("list", op(collectorpack.OpSortedKeys)), []any{"y", "z"}},
		"x_drop":         {path("labels", collectorpack.Transform{Op: collectorpack.OpDropKeys, Keys: []string{"a"}}), map[string]any{"b": int64(1)}},
		"x_drop_rows":    {path("rows", collectorpack.Transform{Op: collectorpack.OpDropKeys, Keys: []string{"a"}}), []any{map[string]any{"b": int64(2)}, "keep"}},
		"x_str_num":      {path("n", op(collectorpack.OpToString)), "3"},
		"x_str_float":    {path("ratio", op(collectorpack.OpToString)), "1.5"},
		"x_str_bool":     {path("flag", op(collectorpack.OpToString)), "true"},
		"x_str_obj":      {path("nested", op(collectorpack.OpToString)), `{"x":[1,2]}`},
		"x_count_list":   {path("list", op(collectorpack.OpCount)), int64(2)},
		"x_count_map":    {path("labels", op(collectorpack.OpCount)), int64(2)},
		"x_literal":      {collectorpack.FieldSpec{Literal: 7}, int64(7)},
		"x_config":       {collectorpack.FieldSpec{Config: "region"}, "us-1"},
		"x_coalesce":     {collectorpack.FieldSpec{Coalesce: []collectorpack.FieldSpec{{Path: "missing"}, {Literal: ""}, {Path: "team"}}}, "core/platform"},
		"x_concat":       {collectorpack.FieldSpec{Concat: []collectorpack.FieldSpec{{Literal: "id-"}, {Path: "id"}, {Path: "n"}}}, "id-a3"},
		"x_default":      {collectorpack.FieldSpec{Path: "labels", Transforms: []collectorpack.Transform{op(collectorpack.OpLower)}, Default: "fallback"}, "fallback"},
		"x_stable_field": {collectorpack.FieldSpec{StableID: &collectorpack.StableIDRef{Namespace: "ns", Fields: map[string]collectorpack.FieldSpec{"id": {Path: "id"}}}}, identity.StableID("ns", map[string]any{"id": "a"})},
	}
	absent := map[string]collectorpack.FieldSpec{
		"y_missing":        {Path: "missing"},
		"y_mismatch":       path("labels", op(collectorpack.OpUpper)),
		"y_sorted_scalar":  path("id", op(collectorpack.OpSortedKeys)),
		"y_sorted_mixed":   path("mixed", op(collectorpack.OpSortedKeys)),
		"y_drop_scalar":    path("id", collectorpack.Transform{Op: collectorpack.OpDropKeys, Keys: []string{"a"}}),
		"y_count_scalar":   path("id", op(collectorpack.OpCount)),
		"y_concat_obj":     {Concat: []collectorpack.FieldSpec{{Literal: "x"}, {Path: "labels"}}},
		"y_coalesce_blank": {Coalesce: []collectorpack.FieldSpec{{Path: "missing"}, {Path: "missing_too"}}},
		"y_stable_missing": {StableID: &collectorpack.StableIDRef{Namespace: "ns", Fields: map[string]collectorpack.FieldSpec{"id": {Path: "missing"}}}},
		"y_config_missing": {Config: "absent"},
		"y_sanitize_bad":   path("badurl", op(collectorpack.OpSanitizeURL)),
		"y_query_bad":      path("badurl", op(collectorpack.OpStripURLQuery)),
	}
	p := basePack()
	for name, tc := range cases {
		p.Mappings[0].Fields[name] = tc.spec
	}
	for name, spec := range absent {
		p.Mappings[0].Fields[name] = spec
	}
	p.Mappings[0].Fields["x_query"] = path("url", op(collectorpack.OpStripURLQuery))
	p.Mappings[0].Fields["x_pii"] = path("note", op(collectorpack.OpScrubPII))
	opts := baseOpts(p, newDoer(map[string][]reply{"GET /base/items": {ok(transformItem)}}))
	opts.Config = map[string]any{"region": "us-1"}
	result := mustRun(t, opts)
	if len(result.Facts) != 1 {
		t.Fatalf("facts = %d", len(result.Facts))
	}
	payload := result.Facts[0].Payload
	for name, tc := range cases {
		if got := payload[name]; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s = %#v, want %#v", name, got, tc.want)
		}
	}
	for name := range absent {
		if got, present := payload[name]; present {
			t.Errorf("%s = %#v, want omitted", name, got)
		}
	}
	if q, _ := payload["x_query"].(string); q == "" || strings.ContainsAny(q, "?#") || strings.Contains(q, "pw") {
		t.Errorf("x_query = %q", q)
	}
	pii, _ := payload["x_pii"].(string)
	for _, leaked := range []string{"ops@example.com", "555-0100", "abcdefghijklmnop"} {
		if strings.Contains(pii, leaked) {
			t.Errorf("x_pii = %q leaks %q", pii, leaked)
		}
	}
}

func TestScrubPII(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"Authorization: Bearer abc.def-123":      "Authorization: [REDACTED_TOKEN]",
		"Token token=abc123":                     "[REDACTED_TOKEN]",
		"url?api_key=abc&password=hunter2":       "url?api_key=[REDACTED]",
		"signing whsec_abcdef123456":             "signing [REDACTED_SECRET]",
		"mail jane.doe+x@example.co.uk now":      "mail [REDACTED_EMAIL] now",
		"sha 0123456789abcdef0123456789abcdef!":  "sha [REDACTED_HEX]!",
		"call +44 20 7946 0958 today":            "call [REDACTED_PHONE] today",
		"call (415) 555-0100 today":              "call [REDACTED_PHONE] today",
		"service checkout returned 503 for 12ms": "service checkout returned 503 for 12ms",
	}
	for in, want := range cases {
		if got := scrubPII(in); got != want {
			t.Errorf("scrubPII(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIdentityModes(t *testing.T) {
	t.Parallel()
	body := `{"items":[{"id":"a","org":"o1"},{"id":"","org":"o1"},{"id":"b"}]}`
	cases := map[string]struct {
		spec collectorpack.IdentitySpec
		want []string
	}{
		"template separator": {
			collectorpack.IdentitySpec{Mode: collectorpack.IdentityTemplate, Separator: ":", Parts: []collectorpack.FieldSpec{{Path: "org"}, {Path: "id"}}},
			[]string{"o1:a"},
		},
		"sha256 default separator": {
			collectorpack.IdentitySpec{Mode: collectorpack.IdentitySHA256, Parts: []collectorpack.FieldSpec{{Path: "org"}, {Path: "id"}}},
			[]string{sha256Hex("o1\x00a")},
		},
		"stable id": {
			collectorpack.IdentitySpec{Mode: collectorpack.IdentityStableID, Namespace: "example.item", Fields: map[string]collectorpack.FieldSpec{"id": {Path: "id"}, "org": {Path: "org"}}},
			[]string{identity.StableID("example.item", map[string]any{"id": "", "org": "o1"}), identity.StableID("example.item", map[string]any{"id": "a", "org": "o1"})},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := basePack()
			p.Mappings[0].Identity = tc.spec
			p.Mappings[0].Fields["source_instance_id"] = collectorpack.FieldSpec{Coalesce: []collectorpack.FieldSpec{{Path: "id"}, {Literal: "blank"}}}
			result := mustRun(t, baseOpts(p, newDoer(map[string][]reply{"GET /base/items": {ok(body)}})))
			var keys []string
			for _, f := range result.Facts {
				keys = append(keys, f.StableFactKey)
			}
			want := append([]string(nil), tc.want...)
			if name == "stable id" && want[0] > want[1] {
				want[0], want[1] = want[1], want[0]
			}
			if !reflect.DeepEqual(keys, want) {
				t.Fatalf("keys = %v, want %v", keys, want)
			}
		})
	}
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestDropKeysRecursesWithoutMutatingInput(t *testing.T) {
	t.Parallel()
	input := map[string]any{
		"secret": "x", "keep": int64(1),
		"nested": map[string]any{"secret": "y", "ok": "z", "deeper": map[string]any{"secret": "w"}},
		"rows":   []any{map[string]any{"secret": "v", "id": "a"}, "scalar", []any{map[string]any{"secret": "u"}}},
	}
	before, _ := json.Marshal(input)
	got, ok := dropKeys(input, []string{"secret"})
	want := map[string]any{
		"keep":   int64(1),
		"nested": map[string]any{"ok": "z", "deeper": map[string]any{}},
		"rows":   []any{map[string]any{"id": "a"}, "scalar", []any{map[string]any{}}},
	}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("dropKeys() = %#v, %v\nwant %#v", got, ok, want)
	}
	if after, _ := json.Marshal(input); string(after) != string(before) {
		t.Fatalf("dropKeys mutated its input:\n%s\nwas\n%s", after, before)
	}
	if _, ok := dropKeys("scalar", []string{"secret"}); ok {
		t.Fatal("dropKeys accepted a scalar")
	}
}
