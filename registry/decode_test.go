// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestDecodeIndexRoundTripAndStrictness(t *testing.T) {
	t.Parallel()

	raw, err := yaml.Marshal(validIndex())
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeIndex(raw)
	if err != nil {
		t.Fatalf("DecodeIndex() error = %v", err)
	}
	if report := Validate(decoded); !report.Valid {
		t.Fatalf("Validate(decoded) valid = false, issues = %+v", report.Issues)
	}

	// Uniformly indented valid YAML must decode cleanly (leading spaces preserved).
	indented := "  " + strings.ReplaceAll(strings.TrimSuffix(string(raw), "\n"), "\n", "\n  ") + "\n"
	if _, err := DecodeIndex([]byte(indented)); err != nil {
		t.Fatalf("DecodeIndex(uniformly indented) error = %v", err)
	}

	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"empty", []byte("   \n"), "empty"},
		{"null document", []byte("null\n"), "YAML mapping"},
		{"bare separator", []byte("---\n"), "YAML mapping"},
		{"oversized", bytes.Repeat([]byte("a"), MaxIndexBytes+1), "exceeds"},
		{"unknown field", append(append([]byte(nil), raw...), []byte("\nsurprise: true\n")...), "surprise"},
		{"second yaml document", append(append(append([]byte(nil), raw...), []byte("\n---\n")...), raw...), "second yaml document"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := DecodeIndex(tc.data)
			if !errors.Is(err, ErrDecode) {
				t.Fatalf("DecodeIndex() error = %v, want ErrDecode", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("DecodeIndex() error = %v, want %q", err, tc.want)
			}
		})
	}
}
