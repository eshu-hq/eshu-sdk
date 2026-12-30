// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package fields_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/runtimecontract/querycontract/fields"
)

func decode(t *testing.T, raw string) any {
	t.Helper()
	var out any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return out
}

func TestProject(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		paths    []string
		in, want string
	}{
		"rows keep control keys and side metadata": {
			paths: []string{"id", "meta.kind"},
			in:    `{"results":[{"id":1,"body":"b","meta":{"kind":"k","x":1}}],"count":1,"offset":0,"source":"graph","pagination":{"mode":"offset"}}`,
			want:  `{"results":[{"id":1,"meta":{"kind":"k"}}],"count":1,"offset":0,"source":"graph","pagination":{"mode":"offset"}}`,
		},
		"budget and clip markers survive": {
			paths: []string{"id"},
			in:    `{"results":[{"id":1,"body":"b","page_position":3,"source_cache_clipped":true,"docstring_clipped":true}]}`,
			want:  `{"results":[{"id":1,"page_position":3,"source_cache_clipped":true,"docstring_clipped":true}]}`,
		},
		"rank walk rows keep the cursor identity": {
			paths: []string{"name"},
			in:    `{"results":[{"entity_id":"e","name":"n","body":"b"}],"rank_walk":{"next_cursor":"c"}}`,
			want:  `{"results":[{"entity_id":"e","name":"n"}],"rank_walk":{"next_cursor":"c"}}`,
		},
		"nested arrays project each element": {
			paths: []string{"evidence.kind"},
			in:    `{"findings":[{"evidence":[{"kind":"a","x":1},{"kind":"b"}],"y":2}]}`,
			want:  `{"findings":[{"evidence":[{"kind":"a"},{"kind":"b"}]}]}`,
		},
		"single item selects top-level fields": {
			paths: []string{"story", "repo.name"},
			in:    `{"story":"s","repo":{"name":"n","id":"i"},"dependencies":[{"id":1}],"truncated":false}`,
			want:  `{"story":"s","repo":{"name":"n"},"truncated":false}`,
		},
		"hints are rows when they are the only collection": {
			paths: []string{"id"},
			in:    `{"hints":[{"id":1,"body":"b"}],"count":1}`,
			want:  `{"hints":[{"id":1}],"count":1}`,
		},
		"hints beside rows are preserved": {
			paths: []string{"id"},
			in:    `{"results":[{"id":1,"body":"b"}],"hints":[{"note":"n"}]}`,
			want:  `{"results":[{"id":1}],"hints":[{"note":"n"}]}`,
		},
		"bucketed rows are projected, never dropped": {
			paths: []string{"id"},
			in:    `{"candidate_buckets":{"unknown":[{"id":1,"body":"b"}],"suppressed":[{"id":2,"body":"b"}],"dead":[]},"repo_id":"r","truncated":true}`,
			want:  `{"candidate_buckets":{"unknown":[{"id":1}],"suppressed":[{"id":2}],"dead":[]},"repo_id":"r","truncated":true}`,
		},
		"a selection matching nothing leaves a rowless response unchanged": {
			paths: []string{"nope"},
			in:    `{"story":{"name":"n"},"nested":{"rows":[{"id":1}]},"truncated":false}`,
			want:  `{"story":{"name":"n"},"nested":{"rows":[{"id":1}]},"truncated":false}`,
		},
		"top-level array": {
			paths: []string{"id"},
			in:    `[{"id":1,"body":"b"}]`,
			want:  `[{"id":1}]`,
		},
		"top-level array with non-object elements preserves scalars": {
			paths: []string{"id"},
			in:    `[{"id":1,"body":"b"},"scalar"]`,
			want:  `[{"id":1},"scalar"]`,
		},
		"shorter path wins over longer path in either order": {
			paths: []string{"meta", "meta.kind", "other.x", "other"},
			in:    `[{"meta":{"kind":"k","v":2},"other":{"x":1,"y":2},"drop":3}]`,
			want:  `[{"meta":{"kind":"k","v":2},"other":{"x":1,"y":2}}]`,
		},
		"sub-selection on scalar is omitted": {
			paths: []string{"id", "count.sub"},
			in:    `[{"id":1,"count":5}]`,
			want:  `[{"id":1}]`,
		},
		"non-object collection list does not treat scalars as rows": {
			paths: []string{"tags"},
			in:    `{"tags":["a","b"],"extra":"x"}`,
			want:  `{"tags":["a","b"]}`,
		},
		"empty set returns input unchanged": {
			paths: nil,
			in:    `{"a":1}`,
			want:  `{"a":1}`,
		},
		"scalar root value returns unchanged": {
			paths: []string{"id"},
			in:    `"hello"`,
			want:  `"hello"`,
		},
		"changed_symbols rows project and keep budget markers": {
			paths: []string{"name"},
			in:    `{"changed_symbols":[{"name":"Run","file":"a.go","page_position":2,"source_cache_clipped":true,"docstring_clipped":true}],"count":1,"repo_id":"r1"}`,
			want:  `{"changed_symbols":[{"name":"Run","page_position":2,"source_cache_clipped":true,"docstring_clipped":true}],"count":1,"repo_id":"r1"}`,
		},
		"hubs rows project and preserve rank_walk entity_id": {
			paths: []string{"name"},
			in:    `{"hubs":[{"entity_id":"sym:1","name":"Handler","score":9}],"rank_walk":{"next_cursor":"c1"}}`,
			want:  `{"hubs":[{"entity_id":"sym:1","name":"Handler"}],"rank_walk":{"next_cursor":"c1"}}`,
		},
		"changed_symbols and hubs unknown field yields empty row objects": {
			paths: []string{"nonexistent"},
			in:    `{"changed_symbols":[{"name":"Run"}],"hubs":[{"name":"Hub"}],"repo_id":"r1"}`,
			want:  `{"changed_symbols":[{}],"hubs":[{}],"repo_id":"r1"}`,
		},
		"mixed standard findings and hubs both project": {
			paths: []string{"id"},
			in:    `{"findings":[{"id":"f1","detail":"x"}],"hubs":[{"id":"h1","score":5}],"count":2}`,
			want:  `{"findings":[{"id":"f1"}],"hubs":[{"id":"h1"}],"count":2}`,
		},
		"empty changed_symbols and hubs survive top-level-only selection": {
			paths: []string{"repo_id"},
			in:    `{"changed_symbols":[],"hubs":[],"repo_id":"r1","note":"drop"}`,
			want:  `{"changed_symbols":[],"hubs":[],"repo_id":"r1"}`,
		},
	} {
		set, err := fields.Parse(test.paths)
		if err != nil {
			t.Fatalf("%s: Parse() error = %v", name, err)
		}
		input := decode(t, test.in)
		got, _ := json.Marshal(set.Project(input))
		want, _ := json.Marshal(decode(t, test.want))
		if string(got) != string(want) {
			t.Errorf("%s: Project() = %s, want %s", name, got, want)
		}
		after, _ := json.Marshal(input)
		before, _ := json.Marshal(decode(t, test.in))
		if string(after) != string(before) {
			t.Errorf("%s: Project mutated its input: %s", name, after)
		}
	}
}

func TestParseRejectsMalformedPaths(t *testing.T) {
	t.Parallel()

	many := make([]string, fields.MaxFields+1)
	for i := range many {
		many[i] = "a"
	}
	for _, paths := range [][]string{{""}, {"a b"}, {"a..b"}, {".a"}, {"a."}, {"a.b.c.d.e"}, many, {strings.Repeat("a", 200)}} {
		if _, err := fields.Parse(paths); err == nil {
			t.Errorf("Parse(%.60q) error = nil, want rejection", paths)
		}
	}
	set, err := fields.Parse(nil)
	if err != nil || !set.Empty() {
		t.Fatalf("Parse(nil) = %v, %v, want an empty set", set, err)
	}
	if !fields.IsCollectionKey("results") || !fields.IsCollectionKey("changed_symbols") || !fields.IsCollectionKey("hubs") || fields.IsCollectionKey("not_a_collection") {
		t.Fatal("IsCollectionKey returned unexpected result")
	}
}

func TestFromRequest(t *testing.T) {
	t.Parallel()

	if set, err := fields.FromRequest(nil); err != nil || !set.Empty() {
		t.Fatalf("FromRequest(nil) = %v, %v, want empty", set, err)
	}
	if set, err := fields.FromRequest(httptest.NewRequest("GET", "/x", nil)); err != nil || !set.Empty() {
		t.Fatalf("FromRequest(no param) = %v, %v, want empty", set, err)
	}

	request := httptest.NewRequest("GET", "/x?fields=id,%20meta.kind&fields=name", nil)
	set, err := fields.FromRequest(request)
	if err != nil {
		t.Fatalf("FromRequest() error = %v", err)
	}
	got, _ := json.Marshal(set.Project(decode(t, `[{"id":1,"name":"n","meta":{"kind":"k","x":1},"z":1}]`)))
	if want := `[{"id":1,"meta":{"kind":"k"},"name":"n"}]`; string(got) != want {
		t.Fatalf("projected = %s, want %s", got, want)
	}
	if set, err := fields.FromRequest(httptest.NewRequest("GET", "/x?fields=", nil)); err != nil || !set.Empty() {
		t.Fatalf("blank fields = %v, %v, want empty", set, err)
	}
}
