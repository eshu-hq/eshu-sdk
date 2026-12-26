// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package fingerprint

import (
	"encoding/json"
	"reflect"
	"sort"
	"testing"
	"time"
)

func TestSketchRoundTripAndBands(t *testing.T) {
	t.Parallel()

	tokens := []string{
		"I0", "op\x01:=", "L0", "op\x01+", "I1",
		"kw\x01for", "I2", "op\x01:=", "kw\x01range", "I3",
		"kw\x01if", "I2", "op\x01<", "L1", "kw\x01continue",
		"kw\x01return", "I0", "op\x01+", "I1",
	}
	sketch := MinHash(tokens)
	if len(sketch) != SketchRegs {
		t.Fatalf("MinHash length = %d, want %d", len(sketch), SketchRegs)
	}
	enc := EncodeSketch(sketch)
	dec, err := DecodeSketch(enc)
	if err != nil {
		t.Fatalf("DecodeSketch() error = %v", err)
	}
	if !reflect.DeepEqual(dec, sketch) {
		t.Fatalf("DecodeSketch round-trip mismatch")
	}

	gotBands := BandHashes(sketch)
	if len(gotBands) != LSHBands {
		t.Fatalf("BandHashes length = %d, want %d", len(gotBands), LSHBands)
	}
	for i, b := range gotBands {
		if len(b) != 16 {
			t.Fatalf("band[%d] = %q, want 16-char hex", i, b)
		}
	}

	for _, bad := range []string{"", "bogus", "0102"} {
		if _, err := DecodeSketch(bad); err == nil {
			t.Fatalf("DecodeSketch(%q) succeeded, want error", bad)
		}
	}
}

// TestBandHashesRejectsShortSketch proves a well-formed but short sketch
// (valid register multiple, wrong register count, e.g. hand-crafted entity
// metadata) cannot panic the band derivation the #6837 reducer reuses.
func TestBandHashesRejectsShortSketch(t *testing.T) {
	t.Parallel()

	for _, sketch := range [][]uint64{nil, {}, {1}, make([]uint64, SketchRegs-1), make([]uint64, SketchRegs+1)} {
		if got := BandHashes(sketch); len(got) != 0 {
			t.Fatalf("BandHashes(%d registers) = %d bands, want none", len(sketch), len(got))
		}
	}
}

func TestShinglesRoundTripAndErrors(t *testing.T) {
	t.Parallel()

	tokens := []string{"I0", "op\x01+", "L0", "op\x01*", "I1", "op\x01-", "L1", "I0", "op\x01+", "L0", "op\x01*", "I1"}
	ids := ShingleIDs(tokens)
	if len(ids) == 0 {
		t.Fatal("ShingleIDs returned empty set")
	}
	if !sort.SliceIsSorted(ids, func(i, j int) bool { return ids[i] < ids[j] }) {
		t.Fatal("ShingleIDs must return sorted identities")
	}
	for i := 1; i < len(ids); i++ {
		if ids[i] == ids[i-1] {
			t.Fatalf("duplicate shingle identity %x", ids[i])
		}
	}

	enc := EncodeShingles(ids)
	dec, err := DecodeShingles(enc)
	if err != nil {
		t.Fatalf("DecodeShingles() error = %v", err)
	}
	if !reflect.DeepEqual(dec, ids) {
		t.Fatalf("DecodeShingles round-trip mismatch")
	}

	for _, bad := range []string{"", "zz", "010203"} {
		if _, err := DecodeShingles(bad); err == nil {
			t.Fatalf("DecodeShingles(%q) succeeded, want error", bad)
		}
	}
}

func TestRenamedShinglesShortAndFull(t *testing.T) {
	t.Parallel()

	short := RenamedShingles([]string{"a", "b"})
	if !reflect.DeepEqual(short, []string{"a\x02b"}) {
		t.Fatalf("RenamedShingles(short) = %q, want single joined shingle", short)
	}
	full := RenamedShingles([]string{"t0", "t1", "t2", "t3", "t4", "t5"})
	want := []string{
		"t0\x02t1\x02t2\x02t3\x02t4",
		"t1\x02t2\x02t3\x02t4\x02t5",
	}
	if !reflect.DeepEqual(full, want) {
		t.Fatalf("RenamedShingles(full) = %q, want %q", full, want)
	}
}

func TestHashTokensAndStatsRoundTrip(t *testing.T) {
	t.Parallel()

	h1 := HashTokens([]string{"a", "b"})
	h2 := HashTokens([]string{"a", "b"})
	h3 := HashTokens([]string{"ab"})
	if h1 != h2 {
		t.Fatal("HashTokens must be deterministic")
	}
	if h1 == h3 {
		t.Fatal("HashTokens must separate tokens with NUL")
	}

	var nilStats *Stats
	nilStats.Record("", time.Millisecond)
	if got := nilStats.Map(); got != nil {
		t.Fatalf("nil Stats.Map() = %v, want nil", got)
	}
	if got := StatsFromMap(nil); got != (Stats{}) {
		t.Fatalf("StatsFromMap(nil) = %+v, want zero", got)
	}

	s := &Stats{}
	s.Record("", 2*time.Millisecond)
	s.Record(ReasonBelowFloor, 3*time.Millisecond)
	s.Record(ReasonHasError, 10*time.Millisecond)
	s.Record(ReasonNoBody, 10*time.Millisecond)
	want := Stats{
		Fingerprinted:   1,
		BelowFloor:      1,
		HasErrorSkipped: 1,
		NoBody:          1,
		MicrosTotal:     5000,
	}
	if *s != want {
		t.Fatalf("Stats = %+v, want %+v", *s, want)
	}
	if got := StatsFromMap(s.Map()); got != want {
		t.Fatalf("StatsFromMap(s.Map()) = %+v, want %+v", got, want)
	}

	// JSON round-trip widens numbers to float64.
	raw, err := json.Marshal(s.Map())
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if got := StatsFromMap(decoded); got != want {
		t.Fatalf("StatsFromMap(json) = %+v, want %+v", got, want)
	}

	// Also cover int32, int64, and unknown field types.
	mixed := map[string]any{
		"fingerprinted": int32(2),
		"below_floor":   int64(3),
		"has_error":     "bad",
		"no_body":       int(4),
		"micros_total":  int32(99),
	}
	if got := StatsFromMap(mixed); got != (Stats{Fingerprinted: 2, BelowFloor: 3, NoBody: 4, MicrosTotal: 99}) {
		t.Fatalf("StatsFromMap(mixed) = %+v", got)
	}
	if got := StatsFromMap(map[string]any{"micros_total": int(7)}); got.MicrosTotal != 7 {
		t.Fatalf("StatsFromMap(int micros) = %+v", got)
	}
	if got := StatsFromMap(map[string]any{"micros_total": "bad"}); got.MicrosTotal != 0 {
		t.Fatalf("StatsFromMap(bad micros) = %+v", got)
	}
}
