// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

// Cell names in canonical execution order.
const (
	CellSchemaValidation         = "schema-validation"
	CellPositiveEmission         = "positive-emission"
	CellNegativeSuppression      = "negative-suppression"
	CellRedactionAndSecretSafety = "redaction-and-secret-safety"
	CellDeterminism              = "determinism"
	CellPaginationAndBounds      = "pagination-and-bounds"
)

// SuiteName is the canonical conformance suite identifier reported in Report.Suite.
const SuiteName = "collector-pack"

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

// Corpus is the YAML conformance manifest (corpus.yaml). Every path must be
// relative to the corpus directory; ReadCorpus and Run reject absolute paths.
type Corpus struct {
	SchemaVersion int      `yaml:"schema_version" json:"schema_version"`
	ValidPacks    []string `yaml:"valid_packs" json:"valid_packs"`
	InvalidPacks  []string `yaml:"invalid_packs" json:"invalid_packs"`
	Positive      []Case   `yaml:"positive" json:"positive"`
	Negative      []Case   `yaml:"negative" json:"negative"`
}

// Case runs one pack against one recorded cassette and asserts the outcome.
// ExpectFacts is exact: every emitted kind must appear with exactly the listed
// count, and a listed zero asserts the kind was suppressed.
type Case struct {
	ID               string                      `yaml:"id" json:"id"`
	Pack             string                      `yaml:"pack" json:"pack"`
	Cassette         string                      `yaml:"cassette" json:"cassette"`
	ExpectFacts      map[string]int              `yaml:"expect_facts" json:"expect_facts"`
	ExpectWarnings   []collectorpack.WarningKind `yaml:"expect_warnings" json:"expect_warnings,omitempty"`
	ExpectSuppressed int                         `yaml:"expect_suppressed" json:"expect_suppressed,omitempty"`
	ExpectNextCursor string                      `yaml:"expect_next_cursor" json:"expect_next_cursor,omitempty"`
	ExpectKeys       []string                    `yaml:"expect_keys" json:"expect_keys,omitempty"`
	ForbidKeys       []string                    `yaml:"forbid_keys" json:"forbid_keys,omitempty"`
}

// Options configures Run.
type Options struct {
	// CorpusDir points at a directory containing corpus.yaml when running a
	// multi-pack corpus without PackPath.
	CorpusDir string
	// PackPath points at one collector-pack/v1 YAML or JSON file to test
	// offline. Companion fixtures are loaded from FixturesPath or discovered
	// beside PackPath as <pack>.fixtures.yaml.
	PackPath string
	// FixturesPath points at a fixtures file, or a directory holding
	// fixtures.yaml, for PackPath. Requires PackPath.
	FixturesPath string
	// Shard optionally partitions the six cells round-robin.
	Shard Shard
	// Corpus optionally supplies an already-loaded corpus. Ignored when
	// PackPath is set.
	Corpus *Corpus
	// CorpusRoot resolves relative paths inside Corpus when Corpus is non-nil.
	CorpusRoot string

	mutant string
}
