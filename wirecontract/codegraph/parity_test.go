// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/eshu-hq/eshu-sdk/wirecontract"
)

type detectChangesEnvelope struct {
	Data  DetectChangesData           `json:"data"`
	Truth *wirecontract.TruthEnvelope `json:"truth"`
	Error *wirecontract.ErrorEnvelope `json:"error"`
}

type repoMapEnvelope struct {
	Data  RepoMapData                 `json:"data"`
	Truth *wirecontract.TruthEnvelope `json:"truth"`
	Error *wirecontract.ErrorEnvelope `json:"error"`
}

// TestPR13400LocalPayloadGoldensRoundTripByteIdentical verifies self-consistent
// strict decode (DisallowUnknownFields) and byte-identical remarshal against
// hand-transcribed PR #13400 local payload fixtures under testdata/. Automated
// cross-repo core-pin parity is tracked in eshu-sdk#164 / eshu-mcp#159 once
// wirecontract/v0.3.0 is published and imported by Eshu core.
func TestPR13400LocalPayloadGoldensRoundTripByteIdentical(t *testing.T) {
	t.Parallel()

	t.Run("detect_changes", func(t *testing.T) {
		t.Parallel()

		want := mustReadGolden(t, "detect_changes_local_pr13400.json")
		var env detectChangesEnvelope
		dec := json.NewDecoder(bytes.NewReader(want))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&env); err != nil {
			t.Fatalf("strict decode detect_changes golden: %v", err)
		}
		if err := ValidateDetectChangesTruth(env.Truth, env.Data.Store); err != nil {
			t.Fatalf("ValidateDetectChangesTruth(golden) = %v, want nil", err)
		}
		if err := ValidateDetectChangesData(env.Data); err != nil {
			t.Fatalf("ValidateDetectChangesData(golden) = %v, want nil", err)
		}
		got := mustMarshalIndentNoEscape(t, env)
		if !bytes.Equal(got, want) {
			t.Fatalf("remarshaled detect_changes golden mismatch:\ngot:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("get_repo_map", func(t *testing.T) {
		t.Parallel()

		want := mustReadGolden(t, "get_repo_map_local_pr13400.json")
		var env repoMapEnvelope
		dec := json.NewDecoder(bytes.NewReader(want))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&env); err != nil {
			t.Fatalf("strict decode get_repo_map golden: %v", err)
		}
		if err := ValidateRepoMapTruth(env.Truth, env.Data.Store); err != nil {
			t.Fatalf("ValidateRepoMapTruth(golden) = %v, want nil", err)
		}
		if err := ValidateRepoMapData(env.Data); err != nil {
			t.Fatalf("ValidateRepoMapData(golden) = %v, want nil", err)
		}
		got := mustMarshalIndentNoEscape(t, env)
		if !bytes.Equal(got, want) {
			t.Fatalf("remarshaled get_repo_map golden mismatch:\ngot:\n%s\nwant:\n%s", got, want)
		}
	})
}

func mustReadGolden(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("ReadFile(testdata/%s): %v", name, err)
	}
	return raw
}

func mustMarshalIndentNoEscape(t *testing.T, v any) []byte {
	t.Helper()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		t.Fatalf("Encode(%T): %v", v, err)
	}
	return buf.Bytes()
}
