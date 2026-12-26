// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package lineending

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestNormalizeLineEndingsRewritesOnlyANewlineFreeSourceTable(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "empty", source: "", want: ""},
		{name: "no carriage return", source: "a\nb\nc\n", want: "a\nb\nc\n"},
		{name: "no terminator at all", source: "alpha", want: "alpha"},
		{name: "crlf only", source: "a\r\nb\r\nc\r\n", want: "a\r\nb\r\nc\r\n"},
		{name: "bare cr only", source: "a\rb\rc\r", want: "a\nb\nc\n"},
		{name: "consecutive bare cr", source: "a\r\r\rb", want: "a\n\n\nb"},
		{name: "lone cr is the whole source", source: "\r", want: "\n"},
		{name: "mixed crlf then cr keeps the cr", source: "a\r\nb\rc\n", want: "a\r\nb\rc\n"},
		{name: "mixed cr then crlf keeps the cr", source: "a\rb\r\nc\n", want: "a\rb\r\nc\n"},
		{name: "trailing cr at eof after a newline", source: "a\nb\r", want: "a\nb\r"},
		{name: "cr cr lf keeps both", source: "a\r\r\nb", want: "a\r\r\nb"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NormalizeLineEndings([]byte(testCase.source))
			if string(got) != testCase.want {
				t.Fatalf("NormalizeLineEndings(%q) = %q, want %q", testCase.source, got, testCase.want)
			}
			if len(got) != len(testCase.source) {
				t.Fatalf("NormalizeLineEndings(%q) length = %d, want %d (the rewrite must preserve byte offsets)",
					testCase.source, len(got), len(testCase.source))
			}
		})
	}
}

func TestNormalizeLineEndingsLeavesLFAndCRLFByteIdentical(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		source string
	}{
		{name: "lf", source: "package main\n\nfunc main() {}\n"},
		{name: "crlf", source: "package main\r\n\r\nfunc main() {}\r\n"},
		{name: "lf no trailing newline", source: "alpha"},
		{name: "crlf ending at eof", source: "alpha\r\n"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			source := []byte(testCase.source)
			got := NormalizeLineEndings(source)
			if !bytes.Equal(got, source) {
				t.Fatalf("NormalizeLineEndings(%q) = %q, want the input unchanged", testCase.source, got)
			}
			if len(source) > 0 && unsafe.SliceData(got) != unsafe.SliceData(source) {
				t.Fatalf("NormalizeLineEndings(%q) copied the buffer; an LF/CRLF source must be returned as the same slice",
					testCase.source)
			}
		})
	}
}

func TestNormalizeLineEndingsDoesNotMutateInput(t *testing.T) {
	t.Parallel()

	source := []byte("alpha\rbeta\rgamma\r")
	original := append([]byte(nil), source...)
	got := NormalizeLineEndings(source)
	if !bytes.Equal(source, original) {
		t.Fatalf("NormalizeLineEndings mutated its input: got %q, want %q", source, original)
	}
	if string(got) != "alpha\nbeta\ngamma\n" {
		t.Fatalf("NormalizeLineEndings(%q) = %q, want %q", original, got, "alpha\nbeta\ngamma\n")
	}
}

func TestNormalizeLineEndingsPreservesCarriageReturnDataInLFAuthoredSource(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		source string
	}{
		{name: "cr inside a go raw string", source: "package p\n\nconst Route = `/foo\rbar`\n"},
		{name: "cr inside an interpreted string", source: "package p\n\nvar s = \"a\rb\"\n"},
		{name: "cr inside a crlf authored file", source: "package p\r\n\r\nconst Route = `/foo\rbar`\r\n"},
		{name: "cr before the first newline", source: "alpha\rbeta\ngamma\n"},
		{name: "cr after the last newline", source: "alpha\nbeta\rgamma"},
		{name: "consecutive data crs", source: "alpha\n\r\r\rbeta\n"},
		{name: "cr cr lf", source: "a\r\r\nb"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			source := []byte(testCase.source)
			got := NormalizeLineEndings(source)
			if string(got) != testCase.source {
				t.Fatalf("NormalizeLineEndings(%q) = %q, want the input unchanged", testCase.source, got)
			}
			if unsafe.SliceData(got) != unsafe.SliceData(source) {
				t.Fatalf("NormalizeLineEndings(%q) copied the buffer; a source that already contains '\\n' must be returned as the same slice",
					testCase.source)
			}
		})
	}
}

func TestNormalizeLineEndingsRewritesOnlyANewlineFreeSource(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		source string
		want   string
	}{
		{name: "classic mac file", source: "alpha\rbeta\rgamma\r", want: "alpha\nbeta\ngamma\n"},
		{name: "classic mac blank lines", source: "alpha\r\r\rbeta\r", want: "alpha\n\n\nbeta\n"},
		{name: "lone cr is the whole source", source: "\r", want: "\n"},
		{name: "no trailing terminator", source: "alpha\rbeta", want: "alpha\nbeta"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NormalizeLineEndings([]byte(testCase.source))
			if string(got) != testCase.want {
				t.Fatalf("NormalizeLineEndings(%q) = %q, want %q", testCase.source, got, testCase.want)
			}
			if len(got) != len(testCase.source) {
				t.Fatalf("NormalizeLineEndings(%q) length = %d, want %d (the rewrite must preserve byte offsets)",
					testCase.source, len(got), len(testCase.source))
			}
		})
	}
}
