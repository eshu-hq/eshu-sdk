// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package status

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

// updateGolden rewrites the committed golden fixtures under testdata/ from
// live RenderJSON/RenderText/key-path output. Run
// `go test ./internal/status -run TestRenderWire -update-golden` after an
// intentional change to the operator-facing status wire shape.
var updateGolden = flag.Bool("update-golden", false, "rewrite the status render-wire golden files from live output")

// The SDK repository caps every tracked file at 500 lines, so the
// 1292-line JSON golden is committed as three sequential part files;
// their concatenation is byte-identical to core's
// testdata/render_json_golden.json (sha256 pinned in docs/provenance.md
// review: parts join with no separator). -update-golden rewrites the
// parts in place.
var renderJSONGoldenParts = []string{
	"testdata/render_json_golden.part1.json",
	"testdata/render_json_golden.part2.json",
	"testdata/render_json_golden.part3.json",
}

// goldenPartLines is the per-part line bound used when re-splitting
// under -update-golden; it keeps every part under the 500-line cap.
const goldenPartLines = 450

// TestRenderWireJSON_ByteForByteGolden locks RenderJSON's output against a
// committed golden fixture byte-for-byte. It is the pre-#6775-nest lock: the
// package is about to be split into family sub-packages, and a moved json
// tag or a dropped section must fail this test loudly rather than shift a
// value silently past a value-only comparison.
func TestRenderWireJSON_ByteForByteGolden(t *testing.T) {
	t.Parallel()

	report := BuildReport(maxRawSnapshot(), DefaultOptions())
	got, err := RenderJSON(report)
	if err != nil {
		t.Fatalf("RenderJSON() error = %v", err)
	}

	assertGoldenJSONParts(t, got)

	// Sanity: the golden itself must be valid JSON so a byte mismatch below
	// is never hidden behind an unmarshal failure.
	var decoded any
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatalf("RenderJSON() output does not parse as JSON: %v\n%s", err, got)
	}
}

// assertGoldenBytes compares got against the committed golden file at path,
// rewriting the golden under -update-golden instead of failing.
func assertGoldenBytes(t *testing.T, path string, got []byte) {
	t.Helper()

	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir golden dir %q: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatalf("write golden %q: %v", path, err)
		}
		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden %q: %v (re-run with -update-golden to create it)", path, err)
	}
	if bytes.Equal(want, got) {
		return
	}
	t.Fatalf(
		"output diverges from golden %q (byte mismatch — regenerate with -update-golden if intentional):\nwant (%d bytes):\n%s\ngot (%d bytes):\n%s",
		path, len(want), want, len(got), got,
	)
}

// assertGoldenJSONParts compares got against the concatenated golden
// parts, re-splitting got across the parts under -update-golden.
func assertGoldenJSONParts(t *testing.T, got []byte) {
	t.Helper()

	if *updateGolden {
		lines := bytes.SplitAfter(got, []byte("\n"))
		for i, path := range renderJSONGoldenParts {
			start := i * goldenPartLines
			if start > len(lines) {
				start = len(lines)
			}
			end := start + goldenPartLines
			if i == len(renderJSONGoldenParts)-1 || end > len(lines) {
				end = len(lines)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatalf("mkdir golden dir %q: %v", filepath.Dir(path), err)
			}
			if err := os.WriteFile(path, bytes.Join(lines[start:end], nil), 0o644); err != nil {
				t.Fatalf("write golden part %q: %v", path, err)
			}
		}
		return
	}

	var want []byte
	for _, path := range renderJSONGoldenParts {
		part, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read golden part %q: %v (re-run with -update-golden to create it)", path, err)
		}
		want = append(want, part...)
	}
	if bytes.Equal(want, got) {
		return
	}
	t.Fatalf(
		"output diverges from golden parts %q (byte mismatch — regenerate with -update-golden if intentional):\nwant (%d bytes):\n%s\ngot (%d bytes):\n%s",
		renderJSONGoldenParts, len(want), want, len(got), got,
	)
}
