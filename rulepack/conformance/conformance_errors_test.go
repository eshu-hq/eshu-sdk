// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestConformanceErrorAndBoundaryPaths(t *testing.T) {
	t.Parallel()

	t.Run("report finalize empty and skipped counts", func(t *testing.T) {
		t.Parallel()
		var r Report
		r.Finalize(time.Now())
		if r.Passed() || r.Status != StatusFailed {
			t.Fatalf("empty report finalized as %q, want failed", r.Status)
		}
		r.Add(CellResult{Name: "a", Status: StatusPassed})
		r.Add(CellResult{Name: "b", Status: StatusSkipped})
		r.Add(CellResult{Name: "c", Status: StatusFailed})
		p, f, s := r.Counts()
		if p != 1 || f != 1 || s != 1 {
			t.Fatalf("Counts() = (%d,%d,%d), want (1,1,1)", p, f, s)
		}
		if got := Cells(Shard{Index: 5, Total: 2}); got != nil {
			t.Fatalf("invalid shard Cells() = %v, want nil", got)
		}
	})

	t.Run("json pack input and explicit invalid_packs file", func(t *testing.T) {
		t.Parallel()
		packPath, fixturesPath := writeSamplePackAndFixtures(t)
		dir := filepath.Dir(packPath)

		yamlBytes, err := os.ReadFile(packPath)
		if err != nil {
			t.Fatal(err)
		}
		var generic any
		if err := yaml.Unmarshal(yamlBytes, &generic); err != nil {
			t.Fatal(err)
		}
		jsonBytes, err := json.Marshal(generic)
		if err != nil {
			t.Fatal(err)
		}
		jsonPack := filepath.Join(dir, "ec2_uses_profile.json")
		if err := os.WriteFile(jsonPack, jsonBytes, 0o600); err != nil {
			t.Fatal(err)
		}
		invalidPack := filepath.Join(dir, "invalid.yaml")
		if err := os.WriteFile(invalidPack, []byte("api_version: bad\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		rawFix, err := os.ReadFile(fixturesPath)
		if err != nil {
			t.Fatal(err)
		}
		withInvalid := "invalid_packs:\n  - invalid.yaml\n" + string(rawFix)
		fixFile := filepath.Join(dir, "with_invalid.yaml")
		if err := os.WriteFile(fixFile, []byte(withInvalid), 0o600); err != nil {
			t.Fatal(err)
		}

		report, err := Run(context.Background(), Options{PackPath: jsonPack, FixturesPath: fixFile})
		if err != nil || !report.Passed() {
			t.Fatalf("JSON pack with explicit invalid_packs failed: report=%+v err=%v", report, err)
		}
	})

	t.Run("negative and ambiguous and retraction failure branches", func(t *testing.T) {
		t.Parallel()
		packPath, fixturesPath := writeSamplePackAndFixtures(t)
		dir := filepath.Dir(packPath)
		corpus, err := ReadCorpus(fixturesPath)
		if err != nil {
			t.Fatal(err)
		}
		corpus.ValidPacks = []string{packPath}
		for i := range corpus.Positive {
			corpus.Positive[i].Pack = packPath
		}
		for i := range corpus.Negative {
			corpus.Negative[i].Pack = packPath
		}
		for i := range corpus.Ambiguous {
			corpus.Ambiguous[i].Pack = packPath
		}
		for i := range corpus.Retraction {
			corpus.Retraction[i].Pack = packPath
		}

		invalidPackPath := filepath.Join(dir, "invalid_pack.yaml")
		if err := os.WriteFile(invalidPackPath, []byte("api_version: correlation-pack/v1\nmetadata:\n  name: bad\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		corpus.InvalidPacks = []string{invalidPackPath}

		cases := map[string]struct {
			mut      func(*Corpus)
			wantCell string
		}{
			"zero invalid packs":     {func(c *Corpus) { c.InvalidPacks = nil }, CellSchemaValidation},
			"zero positive":          {func(c *Corpus) { c.Positive = nil }, CellPositiveAdmission},
			"zero negative":          {func(c *Corpus) { c.Negative = nil }, CellNegativeSuppression},
			"zero ambiguous":         {func(c *Corpus) { c.Ambiguous = nil }, CellAmbiguousAbstention},
			"zero retraction":        {func(c *Corpus) { c.Retraction = nil }, CellRetractionLifecycle},
			"wrong truth level":      {func(c *Corpus) { c.Positive[0].ExpectTruthLevel = "fallback" }, CellPositiveAdmission},
			"missing intent kind":    {func(c *Corpus) { c.Positive[0].ExpectIntentKinds = []string{"finding"} }, CellPositiveAdmission},
			"negative admits":        {func(c *Corpus) { c.Negative[0].Facts = c.Positive[0].Facts }, CellNegativeSuppression},
			"negative wrong state":   {func(c *Corpus) { c.Negative[0].ExpectState = "conflict" }, CellNegativeSuppression},
			"ambiguous wrong reason": {func(c *Corpus) { c.Ambiguous[0].ExpectReason = "tied_confidence" }, CellAmbiguousAbstention},
			"ambiguous emits write":  {func(c *Corpus) { c.Ambiguous[0].Facts = c.Positive[0].Facts }, CellAmbiguousAbstention},
			"retract missing expect": {func(c *Corpus) { c.Retraction[0].ExpectedRetractionKey = "" }, CellRetractionLifecycle},
			"retract wrong expect":   {func(c *Corpus) { c.Retraction[0].ExpectedRetractionKey = "wrong-key" }, CellRetractionLifecycle},
			"retract still admitted": {func(c *Corpus) { c.Retraction[0].RemainingFacts = c.Retraction[0].InitialFacts }, CellRetractionLifecycle},
		}
		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				c := corpus
				c.InvalidPacks = append([]string(nil), corpus.InvalidPacks...)
				c.Positive = append([]Case(nil), corpus.Positive...)
				c.Negative = append([]Case(nil), corpus.Negative...)
				c.Ambiguous = append([]Case(nil), corpus.Ambiguous...)
				c.Retraction = append([]RetractCase(nil), corpus.Retraction...)
				tc.mut(&c)
				report, err := Run(context.Background(), Options{Corpus: &c, CorpusRoot: dir})
				if err == nil || report.Passed() {
					t.Fatalf("%s: expected failure, got pass (%+v)", name, report)
				}
				assertFailedCell(t, report, tc.wantCell)
			})
		}
	})

	t.Run("unsupported corpus schema_version and missing companion fixtures", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		badCorpus := filepath.Join(dir, "corpus.yaml")
		if err := os.WriteFile(badCorpus, []byte("schema_version: 99\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadCorpus(badCorpus); err == nil {
			t.Fatal("ReadCorpus(schema_version: 99) error = nil, want error")
		}
		soloPack := filepath.Join(dir, "solo.yaml")
		if err := os.WriteFile(soloPack, []byte("api_version: correlation-pack/v1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Run(context.Background(), Options{PackPath: soloPack}); err == nil {
			t.Fatal("PackPath without companion fixtures should fail")
		}
		// Symlinks escaping the containing directory fail closed under os.OpenRoot.
		outsideDir := t.TempDir()
		outsideCorpus := filepath.Join(outsideDir, "outside.yaml")
		if err := os.WriteFile(outsideCorpus, []byte("schema_version: 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		escapingLink := filepath.Join(dir, "escaping.yaml")
		if err := os.Symlink(outsideCorpus, escapingLink); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadCorpus(escapingLink); err == nil {
			t.Fatal("ReadCorpus(escaping symlink) error = nil, want error")
		}
	})
}
