// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
)

// Cell names in canonical execution order.
const (
	CellSchemaValidation    = "schema-validation"
	CellPositiveAdmission   = "positive-admission"
	CellNegativeSuppression = "negative-suppression"
	CellAmbiguousAbstention = "ambiguous-abstention"
	CellDeterminism         = "determinism"
	CellRetractionLifecycle = "retraction-lifecycle"
)

// SuiteName is the canonical conformance suite identifier reported in Report.Suite.
const SuiteName = "correlation-dsl"

// SuiteStatus represents the outcome of one conformance cell or suite.
type SuiteStatus string

const (
	// StatusPassed marks a cell or suite that satisfied every assertion.
	StatusPassed SuiteStatus = "passed"
	// StatusFailed marks a cell or suite that violated one or more assertions.
	StatusFailed SuiteStatus = "failed"
	// StatusSkipped marks a cell that did not run because of configuration.
	StatusSkipped SuiteStatus = "skipped"
)

// CellResult records the outcome of one conformance cell.
type CellResult struct {
	Name       string      `json:"name"`
	Status     SuiteStatus `json:"status"`
	DurationMs int64       `json:"duration_ms"`
	Detail     string      `json:"detail,omitempty"`
	Error      string      `json:"error,omitempty"`
}

// Report aggregates every cell executed by Run.
type Report struct {
	Suite      string       `json:"suite"`
	Status     SuiteStatus  `json:"status"`
	DurationMs int64        `json:"duration_ms"`
	Checks     []CellResult `json:"checks"`
}

// Add appends one cell result to the report.
func (r *Report) Add(c CellResult) {
	r.Checks = append(r.Checks, c)
}

// Finalize computes the overall suite status and elapsed duration from start.
func (r *Report) Finalize(start time.Time) {
	r.DurationMs = time.Since(start).Milliseconds()
	if len(r.Checks) == 0 {
		r.Status = StatusFailed
		return
	}
	for _, c := range r.Checks {
		if c.Status == StatusFailed {
			r.Status = StatusFailed
			return
		}
	}
	r.Status = StatusPassed
}

// Passed reports whether the finalized suite passed with zero failed cells.
func (r Report) Passed() bool {
	return r.Status == StatusPassed
}

// Counts returns passed, failed, and skipped cell totals.
func (r Report) Counts() (passed, failed, skipped int) {
	for _, c := range r.Checks {
		switch c.Status {
		case StatusPassed:
			passed++
		case StatusFailed:
			failed++
		case StatusSkipped:
			skipped++
		}
	}
	return passed, failed, skipped
}

// Shard selects a 1-based slice of the six-cell matrix.
type Shard struct {
	Index int
	Total int
}

// IsSet reports whether a shard filter is active.
func (s Shard) IsSet() bool {
	return s.Total > 0
}

// ParseShard parses a strict "k/n" shard specification where 1 <= k <= n.
func ParseShard(raw string) (Shard, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Shard{}, nil
	}
	parts := strings.Split(raw, "/")
	if len(parts) != 2 {
		return Shard{}, fmt.Errorf("invalid shard %q: expected k/n (for example 1/3)", raw)
	}
	k, errK := strconv.Atoi(strings.TrimSpace(parts[0]))
	n, errN := strconv.Atoi(strings.TrimSpace(parts[1]))
	if errK != nil || errN != nil {
		return Shard{}, fmt.Errorf("invalid shard %q: k and n must be integers", raw)
	}
	if n < 1 || k < 1 || k > n {
		return Shard{}, fmt.Errorf("invalid shard %q: require 1 <= k <= n and n >= 1", raw)
	}
	return Shard{Index: k, Total: n}, nil
}

// Corpus holds a YAML-decodable conformance fixture manifest.
type Corpus struct {
	SchemaVersion int           `yaml:"schema_version" json:"schema_version"`
	ValidPacks    []string      `yaml:"valid_packs" json:"valid_packs"`
	InvalidPacks  []string      `yaml:"invalid_packs" json:"invalid_packs"`
	Positive      []Case        `yaml:"positive" json:"positive"`
	Negative      []Case        `yaml:"negative" json:"negative"`
	Ambiguous     []Case        `yaml:"ambiguous" json:"ambiguous"`
	Retraction    []RetractCase `yaml:"retraction" json:"retraction"`
}

// Case defines one positive, negative, or ambiguous conformance test case.
type Case struct {
	ID                string        `yaml:"id" json:"id"`
	Pack              string        `yaml:"pack" json:"pack"`
	Facts             []FactFixture `yaml:"facts" json:"facts"`
	ExpectIntentKinds []string      `yaml:"expect_intent_kinds" json:"expect_intent_kinds,omitempty"`
	ExpectTruthLevel  string        `yaml:"expect_truth_level" json:"expect_truth_level,omitempty"`
	ExpectClamped     bool          `yaml:"expect_clamped" json:"expect_clamped,omitempty"`
	ExpectState       string        `yaml:"expect_state" json:"expect_state,omitempty"`
	ExpectReason      string        `yaml:"expect_reason" json:"expect_reason,omitempty"`
}

// RetractCase defines one retraction lifecycle conformance test case.
type RetractCase struct {
	ID                    string        `yaml:"id" json:"id"`
	Pack                  string        `yaml:"pack" json:"pack"`
	InitialFacts          []FactFixture `yaml:"initial_facts" json:"initial_facts"`
	RemainingFacts        []FactFixture `yaml:"remaining_facts" json:"remaining_facts"`
	RetractLeftID         string        `yaml:"retract_left_id" json:"retract_left_id"`
	SiblingLeftID         string        `yaml:"sibling_left_id" json:"sibling_left_id"`
	ExpectedRetractionKey string        `yaml:"expected_retraction_key" json:"expected_retraction_key,omitempty"`
	ExpectedRetractedKeys []string      `yaml:"expected_retracted_keys" json:"expected_retracted_keys,omitempty"`
}

// FactFixture is the YAML/JSON representation of one evaluator.Fact in a corpus.
type FactFixture struct {
	ID             string         `yaml:"id" json:"id"`
	Kind           string         `yaml:"kind" json:"kind"`
	ScopeID        string         `yaml:"scope_id" json:"scope_id"`
	Attributes     map[string]any `yaml:"attributes" json:"attributes,omitempty"`
	Stale          bool           `yaml:"stale" json:"stale,omitempty"`
	TruthLevel     string         `yaml:"truth_level" json:"truth_level,omitempty"`
	SourceOrderKey string         `yaml:"source_order_key" json:"source_order_key,omitempty"`
	Tombstone      bool           `yaml:"tombstone" json:"tombstone,omitempty"`
}

// RetractionEvent carries the evaluated retraction lifecycle snapshots for one
// case so callers (such as Eshu core's Cypher-writer verification) can assert
// storage-layer invariants without duplicating the six-cell runner.
type RetractionEvent struct {
	Pack               rulepack.Pack
	Case               RetractCase
	Initial            evaluator.Result
	Remaining          evaluator.Result
	Replay             evaluator.Result
	RetractedKeys      []string
	SiblingKeys        []string
	RetractedTargetIDs []string
	SiblingTargetIDs   []string
}

// RetractionHook is an optional callback executed after each pure retraction
// lifecycle case succeeds.
type RetractionHook func(ctx context.Context, ev RetractionEvent) error

// Options configures Run.
type Options struct {
	// CorpusDir points at a directory containing corpus.yaml when running a
	// multi-pack corpus without PackPath.
	CorpusDir string
	// PackPath points at one correlation-pack/v1 YAML or JSON file to validate
	// offline. Companion fixtures are loaded from FixturesPath or discovered
	// beside PackPath.
	PackPath string
	// FixturesPath points at a fixtures file or directory for PackPath.
	// Requires PackPath.
	FixturesPath string
	// Shard optionally partitions the six cells round-robin.
	Shard Shard
	// Corpus optionally supplies an already-loaded corpus in memory (used when
	// a caller augments a corpus before running). Ignored when PackPath is set.
	Corpus *Corpus
	// CorpusRoot resolves relative paths inside Corpus when Corpus is non-nil.
	CorpusRoot string
	// RequireAllIntentKinds, when true, requires positive-admission to observe
	// all five intent kinds (node, edge, node_properties, finding,
	// admission_decision) and at least one truth-ceiling clamp.
	RequireAllIntentKinds bool
	// RetractionHook, when non-nil, is invoked after pure retraction checks on
	// every retraction case.
	RetractionHook RetractionHook

	mutant string
}
