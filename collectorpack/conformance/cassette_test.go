// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestCassetteDoerMatching(t *testing.T) {
	base, _ := url.Parse("https://api.example.com")
	d := newCassetteDoer(base, []Exchange{
		{Path: "/a", Query: "x=1&x=2", Body: `{"ok":true}`, Headers: map[string]string{"Content-Type": "application/json"}},
		{Method: http.MethodPost, Path: "/q", BodyContains: `"after":"c2"`, Status: http.StatusAccepted, Body: "{}"},
		{Path: "/dup"},
		{Path: "/dup"},
	}, false)
	do := func(method, target, body string) (*http.Response, error) {
		var r io.Reader
		if body != "" {
			r = strings.NewReader(body)
		}
		req, err := http.NewRequest(method, target, r)
		if err != nil {
			t.Fatal(err)
		}
		return d.Do(req)
	}
	resp, err := do(http.MethodGet, "https://api.example.com/a?x=2&x=1", "")
	if err != nil || resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("repeated query params = %+v, %v", resp, err)
	}
	if resp, err := do(http.MethodPost, "https://api.example.com/q", `{"after":"c2"}`); err != nil || resp.StatusCode != http.StatusAccepted {
		t.Fatalf("body match = %+v, %v", resp, err)
	}
	for _, miss := range [][3]string{
		{http.MethodGet, "https://api.example.com/a?x=1", ""},
		{http.MethodPost, "https://api.example.com/q", `{"after":"c3"}`},
		{http.MethodGet, "https://api.example.com/dup", ""},
		{http.MethodGet, "https://other.example.com/a?x=1&x=2", ""},
		{http.MethodGet, "https://api.example.com/a?x=%zz", ""},
	} {
		if _, err := do(miss[0], miss[1], miss[2]); !errors.Is(err, errNoExchange) {
			t.Errorf("%v: err = %v, want errNoExchange", miss, err)
		}
	}
	if got := d.misses(); len(got) != 3 {
		t.Fatalf("misses = %v, want 3 distinct method/path pairs", got)
	}
	if got := len(d.requests()); got != 7 {
		t.Fatalf("recorded %d requests, want 7", got)
	}
}

func TestPermuteBody(t *testing.T) {
	cases := map[string]string{
		`{"a":1,"b":{"c":[{"d":1,"e":"x"}],"f":null},"g":true}`: `{"g":true,"b":{"f":null,"c":[{"e":"x","d":1}]},"a":1}`,
		"a: 1\nb:\n  c: 2\n  d: [x, y]\n":                       "b:\n    d: [x, y]\n    c: 2\na: 1\n",
		"":                                                      "",
		"not: [valid":                                           "not: [valid",
		"{broken json":                                          "{broken json",
	}
	for in, want := range cases {
		if got := permuteBody(in); got != want {
			t.Errorf("permuteBody(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDecodeCassetteStrict(t *testing.T) {
	for name, body := range map[string]string{
		"unknown field": "base_url: https://x.example.com\nbogus: 1\n",
		"no base url":   "exchanges: []\n",
		"second doc":    "base_url: https://x.example.com\n---\nbase_url: https://y.example.com\n",
	} {
		if _, err := decodeCassette([]byte(body)); err == nil {
			t.Errorf("%s: decodeCassette accepted", name)
		}
	}
}
