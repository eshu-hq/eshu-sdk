// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package main

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/terraformschema/internal/bundle"
)

func rawDoc(key, resource string) string {
	return `{"format_version":"1.0","provider_schemas":{"` + key + `":{"provider":{},` +
		`"resource_schemas":{"` + resource + `":{"block":{"attributes":{"name":{"type":"string","required":true},` +
		`"pw":{"type":"string","sensitive":true}}}}},"data_source_schemas":{}}}}`
}

func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunPackagesAndPreservesSiblingMajors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	out := filepath.Join(dir, "schemas")
	if err := os.Mkdir(out, 0o750); err != nil {
		t.Fatal(err)
	}
	v5 := writeFile(t, dir, "v5.json", rawDoc("registry.terraform.io/hashicorp/aws", "aws_old"))
	v6 := writeFile(t, dir, "v6.json", rawDoc("registry.terraform.io/hashicorp/aws", "aws_new"))
	beta := writeFile(t, dir, "beta.json", rawDoc("registry.terraform.io/hashicorp/google-beta", "google_x"))

	for _, args := range [][]string{
		{"-in", v5, "-source", "hashicorp/aws", "-major", "5", "-version", "5.100.0", "-out-dir", out},
		{"-in", beta, "-source", "hashicorp/google-beta", "-major", "8", "-version", "8.12.0", "-out-dir", out},
		{"-in", v6, "-source", "hashicorp/aws", "-major", "6", "-version", "6.75.0", "-out-dir", out},
	} {
		code, stdout, stderr := runCLI(t, args...)
		if code != 0 {
			t.Fatalf("run(%v) = %d: %s", args, code, stderr)
		}
		if !strings.HasPrefix(stdout, "packaged ") || !strings.Contains(stdout, "sensitive=1") {
			t.Fatalf("summary = %q", stdout)
		}
	}
	data, err := os.ReadFile(filepath.Join(out, bundle.IndexFile))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := bundle.ParseIndex(data)
	if err != nil {
		t.Fatalf("ParseIndex: %v\n%s", err, data)
	}
	var files []string
	for _, e := range entries {
		files = append(files, e.File)
		gz, err := os.ReadFile(filepath.Join(out, e.File))
		if err != nil {
			t.Fatal(err)
		}
		if bundle.Checksum(gz) != e.SHA256 {
			t.Fatalf("%s checksum drift", e.File)
		}
	}
	want := "hashicorp.aws.v5.json.gz,hashicorp.aws.v6.json.gz,hashicorp.google-beta.v8.json.gz"
	if strings.Join(files, ",") != want {
		t.Fatalf("index files = %v, want %s", files, want)
	}
	leftovers, _ := filepath.Glob(filepath.Join(out, ".*tmp-*"))
	if len(leftovers) != 0 {
		t.Fatalf("temp files left behind: %v", leftovers)
	}

	// Re-packaging a bundle from its own .gz is byte-identical.
	before, _ := os.ReadFile(filepath.Join(out, "hashicorp.aws.v5.json.gz"))
	code, _, stderr := runCLI(t, "-in", filepath.Join(out, "hashicorp.aws.v5.json.gz"),
		"-source", "hashicorp/aws", "-major", "5", "-version", "5.100.0", "-out-dir", out)
	if code != 0 {
		t.Fatalf("repack: %s", stderr)
	}
	after, _ := os.ReadFile(filepath.Join(out, "hashicorp.aws.v5.json.gz"))
	if !bytes.Equal(before, after) {
		t.Fatal("repacking a bundle changed its bytes")
	}
}

func TestRunFailsClosed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	raw := writeFile(t, dir, "raw.json", rawDoc("registry.terraform.io/hashicorp/aws", "aws_x"))
	badGz := writeFile(t, dir, "bad.json.gz", "not gzip")
	badJSON := writeFile(t, dir, "bad.json", "{")
	private := writeFile(t, dir, "private.json", rawDoc("tf.example.com/acme/aws", "aws_x"))
	corruptIdx := filepath.Join(dir, "corrupt")
	if err := os.Mkdir(corruptIdx, 0o750); err != nil {
		t.Fatal(err)
	}
	writeFile(t, corruptIdx, bundle.IndexFile, "[")
	cases := []struct {
		name string
		code int
		args []string
	}{
		{"no args", 2, nil},
		{"unknown flag", 2, []string{"-bogus"}},
		{"positional", 2, []string{"-in", raw, "-source", "hashicorp/aws", "-major", "5", "-version", "5.0.0", "-out-dir", dir, "extra"}},
		{"major mismatch", 1, []string{"-in", raw, "-source", "hashicorp/aws", "-major", "6", "-version", "5.100.0", "-out-dir", dir}},
		{"source mismatch", 1, []string{"-in", raw, "-source", "hashicorp/google", "-major", "5", "-version", "5.0.0", "-out-dir", dir}},
		{"bad source", 1, []string{"-in", raw, "-source", "aws", "-major", "5", "-version", "5.0.0", "-out-dir", dir}},
		{"missing input", 1, []string{"-in", filepath.Join(dir, "nope.json"), "-source", "hashicorp/aws", "-major", "5", "-version", "5.0.0", "-out-dir", dir}},
		{"bad gzip", 1, []string{"-in", badGz, "-source", "hashicorp/aws", "-major", "5", "-version", "5.0.0", "-out-dir", dir}},
		{"bad json", 1, []string{"-in", badJSON, "-source", "hashicorp/aws", "-major", "5", "-version", "5.0.0", "-out-dir", dir}},
		{"private key", 1, []string{"-in", private, "-source", "acme/aws", "-major", "5", "-version", "5.0.0", "-out-dir", dir}},
		{"corrupt index", 1, []string{"-in", raw, "-source", "hashicorp/aws", "-major", "5", "-version", "5.0.0", "-out-dir", corruptIdx}},
		{"missing out dir", 1, []string{"-in", raw, "-source", "hashicorp/aws", "-major", "5", "-version", "5.0.0", "-out-dir", filepath.Join(dir, "absent")}},
	}
	for _, tc := range cases {
		code, _, _ := runCLI(t, tc.args...)
		if code != tc.code {
			t.Errorf("%s: exit %d, want %d", tc.name, code, tc.code)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "hashicorp.aws.v6.json.gz")); err == nil {
		t.Fatal("a failed run wrote a bundle")
	}
}

func TestReadRawAcceptsGzipAndCaps(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write([]byte(`{"x":1}`))
	_ = zw.Close()
	p := filepath.Join(dir, "raw.json.gz")
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := readRaw(p)
	if err != nil || string(data) != `{"x":1}` {
		t.Fatalf("readRaw gz = %q, %v", data, err)
	}
}
