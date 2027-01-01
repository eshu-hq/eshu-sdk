// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
)

func writeSamplePackAndFixtures(t *testing.T) (packPath, fixturesPath string) {
	t.Helper()
	dir := t.TempDir()
	packBytes, err := os.ReadFile("../testdata/ec2_uses_profile.yaml")
	if err != nil {
		t.Fatal(err)
	}
	packPath = filepath.Join(dir, "ec2_uses_profile.yaml")
	if err := os.WriteFile(packPath, packBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := rulepack.Decode(packBytes)
	if err != nil {
		t.Fatal(err)
	}
	retractRes, err := evaluator.Evaluate(p, []evaluator.Fact{
		{ID: "i-1", Kind: "aws_ec2_instance", ScopeID: "acct", Attributes: map[string]any{"arn": "arn:i1", "iam_instance_profile_arn": "arn:p1"}},
		{ID: "p-1", Kind: "aws_iam_instance_profile", ScopeID: "acct", Attributes: map[string]any{"arn": "arn:p1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	retractKey := retractRes.Decisions[0].RetractionKey

	fixturesYAML := `schema_version: 1
positive:
  - id: pos-admit
    facts:
      - {id: i-1, kind: aws_ec2_instance, scope_id: acct, truth_level: partial, attributes: {arn: "arn:i1", iam_instance_profile_arn: "arn:p1"}}
      - {id: p-1, kind: aws_iam_instance_profile, scope_id: acct, attributes: {arn: "arn:p1"}}
    expect_intent_kinds: [edge, admission_decision]
    expect_truth_level: partial
    expect_clamped: true
negative:
  - id: neg-missing
    facts:
      - {id: i-1, kind: aws_ec2_instance, scope_id: acct, attributes: {arn: "arn:i1", iam_instance_profile_arn: "arn:missing"}}
    expect_state: missing_evidence
  - id: neg-stale
    facts:
      - {id: i-1, kind: aws_ec2_instance, scope_id: acct, attributes: {arn: "arn:i1", iam_instance_profile_arn: "arn:p1"}}
      - {id: p-1, kind: aws_iam_instance_profile, scope_id: acct, stale: true, attributes: {arn: "arn:p1"}}
    expect_state: stale
ambiguous:
  - id: ambig-dup-profile
    facts:
      - {id: i-1, kind: aws_ec2_instance, scope_id: acct, attributes: {arn: "arn:i1", iam_instance_profile_arn: "arn:p1"}}
      - {id: p-1, kind: aws_iam_instance_profile, scope_id: acct, attributes: {arn: "arn:p1"}}
      - {id: p-2, kind: aws_iam_instance_profile, scope_id: acct, attributes: {arn: "arn:p1"}}
    expect_reason: index_ambiguous
retraction:
  - id: retract-tombstone
    initial_facts:
      - {id: i-1, kind: aws_ec2_instance, scope_id: acct, attributes: {arn: "arn:i1", iam_instance_profile_arn: "arn:p1"}}
      - {id: i-2, kind: aws_ec2_instance, scope_id: acct, attributes: {arn: "arn:i2", iam_instance_profile_arn: "arn:p1"}}
      - {id: p-1, kind: aws_iam_instance_profile, scope_id: acct, attributes: {arn: "arn:p1"}}
    remaining_facts:
      - {id: i-1, kind: aws_ec2_instance, scope_id: acct, tombstone: true, attributes: {arn: "arn:i1", iam_instance_profile_arn: "arn:p1"}}
      - {id: i-2, kind: aws_ec2_instance, scope_id: acct, attributes: {arn: "arn:i2", iam_instance_profile_arn: "arn:p1"}}
      - {id: p-1, kind: aws_iam_instance_profile, scope_id: acct, attributes: {arn: "arn:p1"}}
    retract_left_id: i-1
    sibling_left_id: i-2
    expected_retraction_key: "` + retractKey + `"
`
	fixturesPath = filepath.Join(dir, "ec2_uses_profile.fixtures.yaml")
	if err := os.WriteFile(fixturesPath, []byte(fixturesYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	return packPath, fixturesPath
}

func TestRunAllSixCellsOfflineAndHook(t *testing.T) {
	t.Parallel()

	packPath, _ := writeSamplePackAndFixtures(t)
	hookCalls := 0
	report, err := Run(context.Background(), Options{
		PackPath: packPath,
		RetractionHook: func(_ context.Context, ev RetractionEvent) error {
			hookCalls++
			if ev.Pack.Metadata.Name != "ec2_uses_profile" || len(ev.RetractedKeys) != 1 || len(ev.SiblingKeys) != 1 {
				t.Errorf("unexpected RetractionEvent: %+v", ev)
			}
			if len(ev.RetractedTargetIDs) != 1 || len(ev.SiblingTargetIDs) != 1 {
				t.Errorf("expected target IDs in RetractionEvent: %+v", ev)
			}
			return nil
		},
	})
	if err != nil {
		t.Fatalf("Run() error = %v, report = %+v", err, report)
	}
	if !report.Passed() || report.Suite != SuiteName {
		t.Fatalf("report = %+v, want passed correlation-dsl", report)
	}
	passed, failed, skipped := report.Counts()
	if passed != 6 || failed != 0 || skipped != 0 {
		t.Fatalf("Counts() = (%d,%d,%d), want (6,0,0)", passed, failed, skipped)
	}
	if hookCalls != 1 {
		t.Fatalf("hookCalls = %d, want 1", hookCalls)
	}
}

func TestRunShardsCoverAllSixCellsWithoutOverlap(t *testing.T) {
	t.Parallel()

	packPath, fixturesPath := writeSamplePackAndFixtures(t)
	seen := []string{}
	for idx := 1; idx <= 3; idx++ {
		shard, err := ParseShard(string(rune('0'+idx)) + "/3")
		if err != nil {
			t.Fatal(err)
		}
		report, err := Run(context.Background(), Options{
			PackPath:     packPath,
			FixturesPath: fixturesPath,
			Shard:        shard,
		})
		if err != nil {
			t.Fatalf("shard %d/3 failed: %v", idx, err)
		}
		if len(report.Checks) != 2 {
			t.Fatalf("shard %d/3 ran %d cells, want 2", idx, len(report.Checks))
		}
		for _, c := range report.Checks {
			seen = append(seen, c.Name)
		}
	}
	slices.Sort(seen)
	want := Cells(Shard{})
	slices.Sort(want)
	if !slices.Equal(seen, want) {
		t.Fatalf("sharded cells = %v, want %v", seen, want)
	}
}

func TestParseShardValidation(t *testing.T) {
	t.Parallel()

	s, err := ParseShard("")
	if err != nil || s.IsSet() {
		t.Fatalf("ParseShard(\"\") = (%+v, %v), want unset/nil", s, err)
	}
	for _, bad := range []string{"1", "1/2/3", "a/2", "1/b", "0/2", "3/2", "1/0"} {
		if _, err := ParseShard(bad); err == nil {
			t.Errorf("ParseShard(%q) error = nil, want error", bad)
		}
	}
}

func TestRunCorpusDirAndInMemoryCorpusAndHookFailure(t *testing.T) {
	t.Parallel()

	packPath, fixturesPath := writeSamplePackAndFixtures(t)
	dir := filepath.Dir(packPath)

	// Rename fixtures to corpus.yaml with valid_packs and invalid_packs to exercise CorpusDir mode.
	raw, err := os.ReadFile(fixturesPath)
	if err != nil {
		t.Fatal(err)
	}
	invalidPackPath := filepath.Join(dir, "invalid_pack.yaml")
	if err := os.WriteFile(invalidPackPath, []byte("api_version: correlation-pack/v1\nmetadata:\n  name: bad\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	corpusYAML := "valid_packs:\n  - ec2_uses_profile.yaml\ninvalid_packs:\n  - invalid_pack.yaml\n" +
		strings.ReplaceAll(string(raw), "  - id:", "  - pack: ec2_uses_profile.yaml\n    id:")
	corpusPath := filepath.Join(dir, "corpus.yaml")
	if err := os.WriteFile(corpusPath, []byte(corpusYAML), 0o600); err != nil {
		t.Fatal(err)
	}

	report, err := Run(context.Background(), Options{CorpusDir: dir})
	if err != nil || !report.Passed() {
		t.Fatalf("CorpusDir Run() = (%+v, %v), want pass", report, err)
	}

	// In-memory Corpus mode + failing RetractionHook propagates failure in CellRetractionLifecycle.
	corpus, err := ReadCorpus(corpusPath)
	if err != nil {
		t.Fatal(err)
	}
	boom := errors.New("writer assertion failed")
	report, err = Run(context.Background(), Options{
		Corpus:     &corpus,
		CorpusRoot: dir,
		RetractionHook: func(_ context.Context, _ RetractionEvent) error {
			return boom
		},
	})
	if err == nil || report.Passed() {
		t.Fatalf("expected hook failure, got report=%+v err=%v", report, err)
	}
	assertFailedCell(t, report, CellRetractionLifecycle)

	// RequireAllIntentKinds fails CellPositiveAdmission when corpus only emits edge + admission_decision.
	report, err = Run(context.Background(), Options{
		Corpus:                &corpus,
		CorpusRoot:            dir,
		RequireAllIntentKinds: true,
	})
	if err == nil || report.Passed() {
		t.Fatalf("expected RequireAllIntentKinds failure, got report=%+v err=%v", report, err)
	}
	assertFailedCell(t, report, CellPositiveAdmission)
}

func assertFailedCell(t *testing.T, report Report, wantCell string) {
	t.Helper()
	for _, c := range report.Checks {
		if c.Name == wantCell {
			if c.Status != StatusFailed {
				t.Fatalf("cell %q status = %q, want %q", wantCell, c.Status, StatusFailed)
			}
			return
		}
	}
	t.Fatalf("cell %q not found in report checks: %+v", wantCell, report.Checks)
}

func TestRunDetectsMutantAndInvalidInputs(t *testing.T) {
	t.Parallel()

	packPath, fixturesPath := writeSamplePackAndFixtures(t)
	// Order-sensitive mutant must trip determinism cell.
	report, err := Run(context.Background(), Options{
		PackPath:     packPath,
		FixturesPath: fixturesPath,
		mutant:       mutantOrderSensitiveDigest,
	})
	if err == nil || report.Passed() {
		t.Fatalf("mutant should fail determinism, got report=%+v err=%v", report, err)
	}
	assertFailedCell(t, report, CellDeterminism)

	// FixturesPath without PackPath fails closed.
	if _, err := Run(context.Background(), Options{FixturesPath: fixturesPath}); err == nil {
		t.Fatal("FixturesPath without PackPath should fail")
	}

	// Empty options fail closed.
	if _, err := Run(context.Background(), Options{}); err == nil {
		t.Fatal("empty Options should fail")
	}

	// Cancelled context stops cleanly.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Run(ctx, Options{PackPath: packPath}); err == nil {
		t.Fatal("cancelled context should fail")
	}

	// Directory passed as FixturesPath works too.
	dir := filepath.Dir(packPath)
	raw, err := os.ReadFile(fixturesPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fixtures.yaml"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	report, err = Run(context.Background(), Options{
		PackPath:     packPath,
		FixturesPath: dir,
	})
	if err != nil || !report.Passed() {
		t.Fatalf("directory FixturesPath failed: report=%+v err=%v", report, err)
	}
}
