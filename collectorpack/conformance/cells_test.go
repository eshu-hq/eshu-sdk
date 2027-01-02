// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

func TestCellsFailOnBrokenExpectations(t *testing.T) {
	root, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	// Corpus paths must be relative, so name the temp cassette from the root.
	missCassette, err := filepath.Rel(root, writeTemp(t, "miss.yaml", "base_url: https://loki.example.com\nexchanges: []\n"))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		cell   string
		mutate func(c *Corpus)
	}{
		{"wrong count", CellPositiveEmission, func(c *Corpus) {
			c.Positive[0].ExpectFacts["incident_routing.observed_pagerduty_service"] = 3
		}},
		{"unlisted kind", CellPositiveEmission, func(c *Corpus) {
			delete(c.Positive[0].ExpectFacts, "incident_routing.observed_pagerduty_integration")
		}},
		{"wrong cursor", CellPositiveEmission, func(c *Corpus) { c.Positive[0].ExpectNextCursor = "2030-01-01T00:00:00Z" }},
		{"missing key", CellPositiveEmission, func(c *Corpus) { c.Positive[1].ExpectKeys = []string{"absent"} }},
		{"forbidden key", CellPositiveEmission, func(c *Corpus) {
			c.Positive[1].ForbidKeys = []string{"loki-instance:loki-prod-example"}
		}},
		{"warnings", CellPositiveEmission, func(c *Corpus) { c.Positive[0].ExpectWarnings = nil }},
		{"suppressed minimum", CellPositiveEmission, func(c *Corpus) { c.Positive[0].ExpectSuppressed = 99 }},
		{"no positive cases", CellPositiveEmission, func(c *Corpus) { c.Positive = nil }},
		{"mapping never emitted", CellPositiveEmission, func(c *Corpus) { c.Positive = c.Positive[:1] }},
		{"positive emits nothing", CellPositiveEmission, func(c *Corpus) {
			c.Positive = append(c.Positive, c.Negative[0])
		}},
		{"no negative cases", CellNegativeSuppression, func(c *Corpus) { c.Negative = nil }},
		{"negative asserts nothing", CellNegativeSuppression, func(c *Corpus) {
			c.Negative[2].ExpectWarnings = nil
			c.Negative[2].ExpectFacts = map[string]int{"observability.source_instance": 1}
		}},
		{"negative wrong warning", CellNegativeSuppression, func(c *Corpus) {
			c.Negative[0].ExpectWarnings = []collectorpack.WarningKind{collectorpack.WarningUnsupported}
		}},
		{"valid pack listed invalid", CellSchemaValidation, func(c *Corpus) {
			c.InvalidPacks = append(c.InvalidPacks, "packs/loki.yaml")
		}},
		{"invalid pack listed valid", CellSchemaValidation, func(c *Corpus) {
			c.ValidPacks = append(c.ValidPacks, "invalid/unknown-kind.yaml")
		}},
		{"missing invalid pack", CellSchemaValidation, func(c *Corpus) {
			c.InvalidPacks = append(c.InvalidPacks, "invalid/absent.yaml")
		}},
		{"missing valid pack", CellSchemaValidation, func(c *Corpus) {
			c.ValidPacks = append(c.ValidPacks, "packs/absent.yaml")
		}},
		{"cassette miss", CellPaginationAndBounds, func(c *Corpus) { c.Negative[2].Cassette = missCassette }},
		{"missing cassette", CellRedactionAndSecretSafety, func(c *Corpus) { c.Negative[0].Cassette = "cassettes/absent.yaml" }},
		{"missing pack", CellDeterminism, func(c *Corpus) { c.Negative[0].Pack = "packs/absent.yaml" }},
		{"no cases", CellDeterminism, func(c *Corpus) { c.Positive, c.Negative = nil, nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := loadTestCorpus(t)
			tc.mutate(&c)
			report, err := runCorpus(t, c)
			if err == nil {
				t.Fatal("Run passed a broken corpus")
			}
			if got := cellStatus(report)[tc.cell]; got != StatusFailed {
				t.Fatalf("cell %s = %s; checks %+v", tc.cell, got, report.Checks)
			}
		})
	}
}

// TestPositiveEmissionTracksKindsPerPack proves a valid pack cannot borrow
// emission credit from another pack that declares the same fact kinds: every
// valid pack must emit its own mapping kinds from its own positive cases.
func TestPositiveEmissionTracksKindsPerPack(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "packs", "loki-twin.yaml"), mustRead(t, "testdata/packs/loki.yaml"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(t *testing.T, mutate func(c *Corpus)) CellResult {
		t.Helper()
		c := loadTestCorpus(t)
		c.ValidPacks = append(c.ValidPacks, "packs/loki-twin.yaml")
		mutate(&c)
		report, _ := Run(context.Background(), Options{Corpus: &c, CorpusRoot: root})
		for _, check := range report.Checks {
			if check.Name == CellPositiveEmission {
				return check
			}
		}
		t.Fatalf("no %s cell in %+v", CellPositiveEmission, report.Checks)
		return CellResult{}
	}
	t.Run("twin without its own positive case fails", func(t *testing.T) {
		got := run(t, func(*Corpus) {})
		if got.Status != StatusFailed || !strings.Contains(got.Error, "loki-twin.yaml") {
			t.Fatalf("positive-emission = %s %q, want failure naming loki-twin.yaml", got.Status, got.Error)
		}
	})
	t.Run("twin with its own positive case passes", func(t *testing.T) {
		got := run(t, func(c *Corpus) {
			twin := c.Positive[1]
			twin.ID, twin.Pack = "loki-twin-rules-and-volume", "packs/loki-twin.yaml"
			c.Positive = append(c.Positive, twin)
		})
		if got.Status != StatusPassed {
			t.Fatalf("positive-emission = %s %q, want passed", got.Status, got.Error)
		}
	})
}

func TestDeterminismCatchesUnstableOrder(t *testing.T) {
	c := loadTestCorpus(t)
	report, err := Run(context.Background(), Options{Corpus: &c, CorpusRoot: "testdata", mutant: mutantUnstableOrder})
	if err == nil {
		t.Fatal("unstable fact order passed determinism")
	}
	status := cellStatus(report)
	if status[CellDeterminism] != StatusFailed || status[CellPositiveEmission] != StatusPassed {
		t.Fatalf("checks = %+v", report.Checks)
	}
}

func TestRedactionFailsWhenPackOmitsDeclaredCredential(t *testing.T) {
	// A header-auth pack whose cassette env overrides the canary still passes;
	// a missing header injection must fail the cell.
	data, err := os.ReadFile("testdata/packs/pagerduty.yaml")
	if err != nil {
		t.Fatal(err)
	}
	pack, err := collectorpack.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	c, err := decodeCassette(mustRead(t, "testdata/cassettes/pagerduty-hidden.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"PAGERDUTY_API_TOKEN": canary("PAGERDUTY_API_TOKEN")}
	out, err := executeCase(context.Background(), pack, c, runVariant{env: env})
	if err != nil {
		t.Fatal(err)
	}
	if err := assertSecretSafe(pack, env, out); err != nil {
		t.Fatalf("clean run flagged: %v", err)
	}
	wrongEnv := map[string]string{"PAGERDUTY_API_TOKEN": canary("OTHER")}
	if err := assertSecretSafe(pack, wrongEnv, out); err == nil || !strings.Contains(err.Error(), "missing an injected credential") {
		t.Fatalf("missing header err = %v", err)
	}
	leaky := out
	leaky.result.NextCursor = canary("PAGERDUTY_API_TOKEN")
	if err := assertSecretSafe(pack, env, leaky); err == nil || !strings.Contains(err.Error(), "output contains") {
		t.Fatalf("leaked output err = %v", err)
	}
	undeclared := out
	undeclared.envNames = []string{"HOME"}
	if err := assertSecretSafe(pack, env, undeclared); err == nil || !strings.Contains(err.Error(), "undeclared") {
		t.Fatalf("undeclared env err = %v", err)
	}
	base, _ := url.Parse(c.BaseURL)
	urlLeak := out
	urlLeak.doer = newCassetteDoer(base, nil, false)
	req, _ := http.NewRequest(http.MethodGet, c.BaseURL+"/services?token="+canary("PAGERDUTY_API_TOKEN"), nil)
	_, _ = urlLeak.doer.Do(req)
	if err := assertSecretSafe(pack, env, urlLeak); err == nil || !strings.Contains(err.Error(), "URL or body") {
		t.Fatalf("URL leak err = %v", err)
	}
	for _, runErr := range []string{"boom " + canary("X"), "boom"} {
		failed := out
		failed.err = errString(runErr)
		if err := assertSecretSafe(pack, env, failed); err == nil {
			t.Fatalf("run error %q accepted", runErr)
		}
	}
}

type errString string

func (e errString) Error() string { return string(e) }

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
