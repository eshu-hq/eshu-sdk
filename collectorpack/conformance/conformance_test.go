// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func loadTestCorpus(t *testing.T) Corpus {
	t.Helper()
	c, err := ReadCorpus(filepath.Join("testdata", "corpus.yaml"))
	if err != nil {
		t.Fatalf("ReadCorpus: %v", err)
	}
	return c
}

func runCorpus(t *testing.T, c Corpus) (Report, error) {
	t.Helper()
	return Run(context.Background(), Options{Corpus: &c, CorpusRoot: "testdata"})
}

func cellStatus(r Report) map[string]SuiteStatus {
	out := map[string]SuiteStatus{}
	for _, c := range r.Checks {
		out[c.Name] = c.Status
	}
	return out
}

func writeTemp(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunCorpusPassesAllSixCells(t *testing.T) {
	report, err := Run(context.Background(), Options{CorpusDir: "testdata"})
	if err != nil {
		t.Fatalf("Run: %v\n%+v", err, report)
	}
	if report.Suite != SuiteName || !report.Passed() {
		t.Fatalf("report = %+v", report)
	}
	var names []string
	for _, c := range report.Checks {
		if c.Status != StatusPassed || c.Detail == "" {
			t.Errorf("cell %s: status %s detail %q error %q", c.Name, c.Status, c.Detail, c.Error)
		}
		names = append(names, c.Name)
	}
	if !slices.Equal(names, allCells) {
		t.Fatalf("cells = %v, want %v", names, allCells)
	}
	if p, f, s := report.Counts(); p != 6 || f != 0 || s != 0 {
		t.Fatalf("counts = %d/%d/%d", p, f, s)
	}
}

func TestRunSinglePackMode(t *testing.T) {
	cases := map[string]Options{
		"discovered file":      {PackPath: "testdata/packs/pagerduty.yaml"},
		"discovered directory": {PackPath: "testdata/packs/loki.yaml"},
		"explicit directory":   {PackPath: "testdata/packs/loki.yaml", FixturesPath: "testdata/packs/loki.fixtures"},
		"explicit file":        {PackPath: "testdata/packs/pagerduty.yaml", FixturesPath: "testdata/packs/pagerduty.fixtures.yaml"},
	}
	for name, opts := range cases {
		t.Run(name, func(t *testing.T) {
			report, err := Run(context.Background(), opts)
			if err != nil {
				t.Fatalf("Run: %v\n%+v", err, report.Checks)
			}
			if len(report.Checks) != len(allCells) {
				t.Fatalf("checks = %d", len(report.Checks))
			}
		})
	}
}

func TestRunSinglePackUsesSyntheticInvalidPacks(t *testing.T) {
	report, err := Run(context.Background(), Options{PackPath: "testdata/packs/pagerduty.yaml", Shard: Shard{Index: 1, Total: 6}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := report.Checks[0].Detail; !strings.Contains(got, "rejected 6 invalid pack(s)") {
		t.Fatalf("detail = %q, want six synthetic invalid packs", got)
	}
}

func TestRunLoadErrors(t *testing.T) {
	dir := t.TempDir()
	lonePack := filepath.Join(dir, "lone.yaml")
	data, err := os.ReadFile("testdata/packs/loki.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lonePack, data, 0o600); err != nil {
		t.Fatal(err)
	}
	empty := Corpus{}
	cases := map[string]Options{
		"nothing":               {},
		"fixtures without pack": {FixturesPath: "testdata/packs/loki.fixtures"},
		"missing corpus dir":    {CorpusDir: filepath.Join(dir, "absent")},
		"missing pack":          {PackPath: filepath.Join(dir, "absent.yaml")},
		"pack without fixtures": {PackPath: lonePack},
		"missing fixtures":      {PackPath: lonePack, FixturesPath: filepath.Join(dir, "absent")},
		"bad fixtures":          {PackPath: lonePack, FixturesPath: writeTemp(t, "f.yaml", "schema_version: 9\n")},
		"zero valid packs":      {Corpus: &empty},
	}
	for name, opts := range cases {
		t.Run(name, func(t *testing.T) {
			report, err := Run(context.Background(), opts)
			if err == nil || report.Passed() {
				t.Fatalf("Run err = %v, report = %+v", err, report)
			}
			if len(report.Checks) != 1 || report.Checks[0].Status != StatusFailed {
				t.Fatalf("checks = %+v", report.Checks)
			}
		})
	}
}

func TestReadCorpusRejectsMalformedManifests(t *testing.T) {
	cases := map[string]string{
		"unknown field":   "schema_version: 1\nextra: true\n",
		"second document": "schema_version: 1\n---\nschema_version: 1\n",
		"bad version":     "schema_version: 2\n",
		"case without id": "positive:\n  - cassette: a.yaml\n",
		"no cassette":     "negative:\n  - id: x\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ReadCorpus(writeTemp(t, "corpus.yaml", body)); err == nil {
				t.Fatal("ReadCorpus accepted a malformed manifest")
			}
		})
	}
	if c, err := ReadCorpus(writeTemp(t, "corpus.yaml", "")); err != nil || c.SchemaVersion != 0 {
		t.Fatalf("empty corpus = %+v, %v", c, err)
	}
}

func TestCorpusRejectsAbsolutePaths(t *testing.T) {
	abs, err := filepath.Abs("testdata/packs/loki.yaml")
	if err != nil {
		t.Fatal(err)
	}
	manifests := map[string]string{
		"valid pack":    "valid_packs: [" + abs + "]\n",
		"invalid pack":  "valid_packs: [packs/loki.yaml]\ninvalid_packs: [" + abs + "]\n",
		"case pack":     "positive:\n  - id: x\n    pack: " + abs + "\n    cassette: c.yaml\n",
		"case cassette": "negative:\n  - id: x\n    pack: p.yaml\n    cassette: " + abs + "\n",
	}
	for name, body := range manifests {
		t.Run(name, func(t *testing.T) {
			_, err := ReadCorpus(writeTemp(t, "corpus.yaml", body))
			if err == nil || !strings.Contains(err.Error(), "must be relative") {
				t.Fatalf("ReadCorpus err = %v, want absolute path rejection", err)
			}
		})
	}
	// The in-memory Options.Corpus path enforces the same rule.
	c := Corpus{ValidPacks: []string{abs}}
	report, err := Run(context.Background(), Options{Corpus: &c, CorpusRoot: "testdata"})
	if err == nil || !strings.Contains(err.Error(), "must be relative") || report.Passed() {
		t.Fatalf("Run err = %v, passed = %v, want absolute path rejection", err, report.Passed())
	}
	// Relative paths that climb out of the corpus root stay allowed.
	if _, err := ReadCorpus(writeTemp(t, "corpus.yaml", "valid_packs: [../../packs/a.yaml]\n")); err != nil {
		t.Fatalf("ReadCorpus rejected a relative path: %v", err)
	}
}

func TestRunCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	report, err := Run(ctx, Options{CorpusDir: "testdata"})
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("err = %v", err)
	}
	if report.Passed() {
		t.Fatal("cancelled run passed")
	}
}

func TestRunNilContextAndShards(t *testing.T) {
	c := loadTestCorpus(t)
	seen := map[string]int{}
	var nilCtx context.Context
	for k := 1; k <= 4; k++ {
		report, err := Run(nilCtx, Options{Corpus: &c, CorpusRoot: "testdata", Shard: Shard{Index: k, Total: 4}})
		if err != nil {
			t.Fatalf("shard %d/4: %v", k, err)
		}
		for _, check := range report.Checks {
			seen[check.Name]++
		}
	}
	for _, cell := range allCells {
		if seen[cell] != 1 {
			t.Fatalf("cell %s ran %d times across shards", cell, seen[cell])
		}
	}
	if _, err := Run(context.Background(), Options{Corpus: &c, CorpusRoot: "testdata", Shard: Shard{Index: 5, Total: 4}}); err == nil {
		t.Fatal("out-of-range shard selected cells")
	}
}

func TestParseShard(t *testing.T) {
	if s, err := ParseShard(" 2/3 "); err != nil || s != (Shard{Index: 2, Total: 3}) {
		t.Fatalf("ParseShard = %+v, %v", s, err)
	}
	if s, err := ParseShard(""); err != nil || s.IsSet() {
		t.Fatalf("empty shard = %+v, %v", s, err)
	}
	for _, raw := range []string{"1", "a/2", "0/2", "3/2", "1/0", "1/2/3"} {
		if _, err := ParseShard(raw); err == nil {
			t.Errorf("ParseShard(%q) accepted", raw)
		}
	}
	if got := Cells(Shard{}); !slices.Equal(got, allCells) {
		t.Fatalf("Cells(unset) = %v", got)
	}
	if got := Cells(Shard{Index: 2, Total: 3}); !slices.Equal(got, []string{CellPositiveEmission, CellDeterminism}) {
		t.Fatalf("Cells(2/3) = %v", got)
	}
}

func TestReportFinalize(t *testing.T) {
	var r Report
	r.Finalize(time.Now())
	if r.Passed() {
		t.Fatal("empty report passed")
	}
	r.Add(CellResult{Name: "a", Status: StatusSkipped})
	r.Add(CellResult{Name: "b", Status: StatusPassed})
	r.Finalize(time.Now())
	if !r.Passed() {
		t.Fatal("skipped+passed report failed")
	}
	if p, f, s := r.Counts(); p != 1 || f != 0 || s != 1 {
		t.Fatalf("counts = %d/%d/%d", p, f, s)
	}
}

func TestUnknownCellFails(t *testing.T) {
	loaded, err := loadRun(Options{CorpusDir: "testdata"})
	if err != nil {
		t.Fatal(err)
	}
	if res := runCell(context.Background(), "bogus", loaded, Options{}); res.Status != StatusFailed {
		t.Fatalf("unknown cell = %+v", res)
	}
}
