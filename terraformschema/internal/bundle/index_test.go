// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package bundle

import (
	"strings"
	"testing"
)

const testSum = "0000000000000000000000000000000000000000000000000000000000000000"

func entry(source string, major int, version string) Entry {
	name, err := FileName(source, major)
	if err != nil {
		panic(err)
	}
	return Entry{File: name, Source: source, Major: major, Version: version, SHA256: testSum}
}

func TestFileNameRoundTrip(t *testing.T) {
	t.Parallel()
	cases := []struct {
		source string
		major  int
		want   string
	}{
		{"hashicorp/aws", 6, "hashicorp.aws.v6.json.gz"},
		{"hashicorp/google-beta", 8, "hashicorp.google-beta.v8.json.gz"},
		{"fastly/fastly", 10, "fastly.fastly.v10.json.gz"},
		{"hashicorp/time", 0, "hashicorp.time.v0.json.gz"},
	}
	for _, tc := range cases {
		got, err := FileName(tc.source, tc.major)
		if err != nil || got != tc.want {
			t.Fatalf("FileName(%q,%d) = %q,%v want %q", tc.source, tc.major, got, err, tc.want)
		}
		src, major, ok := ParseFileName(got)
		if !ok || src != tc.source || major != tc.major {
			t.Fatalf("ParseFileName(%q) = %q,%d,%t", got, src, major, ok)
		}
	}
	for _, bad := range []string{"aws", "Hashicorp/aws", "a/b/c", "-a/b", "a/b-", "a./b"} {
		if _, err := FileName(bad, 1); err == nil {
			t.Errorf("FileName(%q) accepted", bad)
		}
	}
	if _, err := FileName("a/b", -1); err == nil {
		t.Error("negative major accepted")
	}
	for _, bad := range []string{"aws-5.100.0.json.gz", "a.b.v01.json.gz", "a.b.v1.json", "a.b.c.v1.json.gz", "a.b.v1234567.json.gz"} {
		if _, _, ok := ParseFileName(bad); ok {
			t.Errorf("ParseFileName(%q) accepted", bad)
		}
	}
}

func TestEntryValidate(t *testing.T) {
	t.Parallel()
	good := entry("hashicorp/aws", 5, "5.100.0")
	if err := good.Validate(); err != nil {
		t.Fatalf("good entry: %v", err)
	}
	mutate := map[string]func(e *Entry){
		"file mismatch":  func(e *Entry) { e.File = "hashicorp.aws.v6.json.gz" },
		"bad source":     func(e *Entry) { e.Source = "registry.terraform.io/hashicorp/aws" },
		"major mismatch": func(e *Entry) { e.Version = "6.0.0" },
		"constraint":     func(e *Entry) { e.Version = "~> 5.0" },
		"bad sha":        func(e *Entry) { e.SHA256 = "ABC" },
		"negative count": func(e *Entry) { e.ResourceCount = -1 },
	}
	for name, fn := range mutate {
		e := good
		fn(&e)
		if err := e.Validate(); err == nil {
			t.Errorf("%s: Validate accepted %+v", name, e)
		}
	}
}

func TestUpsertPreservesSiblingsAndSortsNumerically(t *testing.T) {
	t.Parallel()
	entries := []Entry{
		entry("fastly/fastly", 9, "9.1.0"),
		entry("hashicorp/aws", 5, "5.100.0"),
		entry("hashicorp/google-beta", 8, "8.1.0"),
	}
	entries = Upsert(entries, entry("fastly/fastly", 10, "10.6.0"))
	entries = Upsert(entries, entry("hashicorp/aws", 6, "6.75.0"))
	entries = Upsert(entries, entry("hashicorp/google", 6, "6.50.0"))
	entries = Upsert(entries, entry("hashicorp/aws", 5, "5.101.0"))
	var got []string
	for _, e := range entries {
		got = append(got, e.File+"@"+e.Version)
	}
	want := []string{
		"fastly.fastly.v9.json.gz@9.1.0",
		"fastly.fastly.v10.json.gz@10.6.0",
		"hashicorp.aws.v5.json.gz@5.101.0",
		"hashicorp.aws.v6.json.gz@6.75.0",
		"hashicorp.google.v6.json.gz@6.50.0",
		"hashicorp.google-beta.v8.json.gz@8.1.0",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("upsert order\n got %v\nwant %v", got, want)
	}
}

func TestMarshalParseIndexRoundTrip(t *testing.T) {
	t.Parallel()
	entries := []Entry{entry("hashicorp/aws", 6, "6.75.0"), entry("hashicorp/aws", 5, "5.100.0")}
	data, err := MarshalIndex(entries)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(data), "\n"); lines != 4 {
		t.Fatalf("index has %d lines, want 4:\n%s", lines, data)
	}
	if !strings.HasPrefix(string(data), "[\n  {\"file\":\"hashicorp.aws.v5.json.gz\",\"source\":\"hashicorp/aws\",\"major\":5,") {
		t.Fatalf("unexpected index layout:\n%s", data)
	}
	parsed, err := ParseIndex(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 2 || parsed[0].Major != 5 || parsed[1].Major != 6 {
		t.Fatalf("parsed = %+v", parsed)
	}
	if _, err := MarshalIndex(nil); err == nil {
		t.Fatal("empty index must fail")
	}
	if _, err := MarshalIndex([]Entry{entries[0], entries[0]}); err == nil {
		t.Fatal("duplicate entries must fail")
	}
	bad := entries[0]
	bad.Version = "x"
	if _, err := MarshalIndex([]Entry{bad}); err == nil {
		t.Fatal("invalid entry must fail")
	}
}

func TestParseIndexRejectsBadManifests(t *testing.T) {
	t.Parallel()
	a5, _ := MarshalIndex([]Entry{entry("hashicorp/aws", 5, "5.1.0")})
	line := strings.TrimSpace(strings.Split(string(a5), "\n")[1])
	a6, _ := MarshalIndex([]Entry{entry("hashicorp/aws", 6, "6.1.0")})
	line6 := strings.TrimSpace(strings.Split(string(a6), "\n")[1])
	cases := map[string]string{
		"not json":      "[",
		"empty":         "[]",
		"unknown field": `[{"file":"x","extra":1}]`,
		"trailing":      "[" + line + "] []",
		"duplicate":     "[" + line + "," + line + "]",
		"unsorted":      "[" + line6 + "," + line + "]",
		"invalid entry": `[{"file":"hashicorp.aws.v5.json.gz","source":"hashicorp/aws","major":5,"version":"6.0.0","sha256":"` + testSum + `"}]`,
	}
	for name, data := range cases {
		if _, err := ParseIndex([]byte(data)); err == nil {
			t.Errorf("%s: ParseIndex accepted %s", name, data)
		}
	}
}

func TestChecksum(t *testing.T) {
	t.Parallel()
	if got := Checksum([]byte("abc")); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("Checksum = %s", got)
	}
}

func TestCanonicalProviderKey(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"registry.terraform.io/hashicorp/aws":   "hashicorp/aws",
		"registry.opentofu.org/DataDog/datadog": "datadog/datadog",
		"hashicorp/google-beta":                 "hashicorp/google-beta",
	} {
		got, err := CanonicalProviderKey(in)
		if err != nil || got != want {
			t.Errorf("CanonicalProviderKey(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"tf.example.com/acme/thing", "aws", ""} {
		if _, err := CanonicalProviderKey(bad); err == nil {
			t.Errorf("CanonicalProviderKey(%q) accepted", bad)
		}
	}
}
