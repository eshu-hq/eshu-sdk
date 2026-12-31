// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	collector "github.com/eshu-hq/eshu-sdk/collector"
)

// CanonicalObservedAt is the deterministic RFC 3339 timestamp substituted for
// envelope observed_at fields outside fact payloads during producer-fixture
// canonicalization.
const CanonicalObservedAt = "2000-01-01T00:00:00Z"

// ProducerFixturePinSchemaVersion is the schema identifier emitted by
// ProducerFixtureArtifact.Pin for committed digest-pin metadata files.
const ProducerFixturePinSchemaVersion = "eshu.collector.producer_fixture_pin.v1"

// ProducerFixtureOptions configures validation, canonicalization, and
// share-safety checks when recording or verifying a producer fixture.
type ProducerFixtureOptions struct {
	// PayloadSchemas maps emitted fact kinds to their JSON Schema bytes (for
	// example from factschema/fixturepack.Schemas). When non-nil, every emitted
	// fact kind must have an entry here unless listed in AllowUnschematizedKinds.
	PayloadSchemas map[string]json.RawMessage
	// AllowUnschematizedKinds explicitly lists provenance-only fact kinds that
	// have no JSON Schema when PayloadSchemas is non-nil.
	AllowUnschematizedKinds []string
	// AllowEmptyFacts permits recording a Result with zero facts. By default
	// empty results fail closed so a broken Collect implementation cannot pass
	// vacuously.
	AllowEmptyFacts bool
	// Contract optionally validates the Result against a collector SDK Contract.
	Contract *collector.Contract
	// Manifest optionally validates the Result with conformance.Run using
	// ModeFixture, failing closed if the resulting Report is not OK.
	Manifest *Manifest
	// CoreFacts supplies optional trusted core fact authorization context when
	// Manifest is set.
	CoreFacts *CoreFactContext
	// ReservedFactKinds supplies optional host-owned fact kinds when Manifest is
	// set.
	ReservedFactKinds []string
	// HostRewrites maps exact prefixes or host strings (such as an httptest.Server
	// URL) to deterministic placeholder replacements applied across string values
	// before redaction and loopback checks.
	HostRewrites map[string]string
	// AllowedURLHosts lists additional HTTP(S) URL hosts permitted beyond the
	// reserved placeholder domains (example.test, example.com, example.org,
	// example.net and their subdomains). Setting either AllowedURLHosts or
	// EnforcePlaceholderHosts activates the HTTP(S) host allowlist check.
	AllowedURLHosts []string
	// EnforcePlaceholderHosts requires every HTTP(S) URL in the canonicalized
	// fixture to use a reserved placeholder domain or an entry in AllowedURLHosts.
	EnforcePlaceholderHosts bool
}

// ProducerFixtureArtifact holds the canonicalized producer fixture bytes and
// deterministic summary metadata returned by RecordProducerFixture and
// VerifyProducerFixture.
type ProducerFixtureArtifact struct {
	// CanonicalJSON is the deterministic, share-safe JSON representation of the
	// collector Result with sorted object keys, two-space indentation,
	// HTML escaping disabled, preserved numeric literals, normalized envelope
	// timestamps and generation IDs, sorted facts/tombstones/statuses, and a
	// single trailing newline.
	CanonicalJSON []byte
	// SHA256 is the lowercase 64-character hex SHA-256 digest of CanonicalJSON.
	SHA256 string
	// FactCount is the number of facts in the recorded Result.
	FactCount int
	// FactKinds is the sorted list of unique emitted fact kinds.
	FactKinds []string
}

// ProducerFixturePin is an optional metadata record collectors can commit
// alongside or instead of full fixture bytes to pin a producer fixture's
// canonical digest and emitted fact-kind inventory.
type ProducerFixturePin struct {
	SchemaVersion string   `json:"schema_version"`
	FixturePath   string   `json:"fixture_path,omitempty"`
	SHA256        string   `json:"sha256"`
	FactCount     int      `json:"fact_count"`
	FactKinds     []string `json:"fact_kinds"`
}

// Pin builds a committed-pin metadata record from this recorded artifact.
func (a ProducerFixtureArtifact) Pin(fixturePath string) ProducerFixturePin {
	kinds := make([]string, len(a.FactKinds))
	copy(kinds, a.FactKinds)
	return ProducerFixturePin{
		SchemaVersion: ProducerFixturePinSchemaVersion,
		FixturePath:   strings.TrimSpace(fixturePath),
		SHA256:        a.SHA256,
		FactCount:     a.FactCount,
		FactKinds:     kinds,
	}
}

// VerifyProducerFixtureOptions configures VerifyProducerFixture.
type VerifyProducerFixtureOptions struct {
	ProducerFixtureOptions
	// Result verifies a single pre-collected SDK Result. Mutually exclusive with
	// Collect.
	Result *collector.Result
	// Collect invokes the collector twice and fails closed if the canonicalized
	// bytes differ across runs, catching clock, ephemeral-port, and map-order
	// leaks. Mutually exclusive with Result.
	Collect func() (collector.Result, error)
	// CommittedJSON optionally compares the recorded CanonicalJSON byte-for-byte
	// against committed fixture bytes, failing with a first-line diff on drift.
	CommittedJSON []byte
	// CommittedSHA256 optionally compares the recorded SHA256 against a
	// committed 64-character lowercase hex digest.
	CommittedSHA256 string
}

// RecordProducerFixture validates, canonicalizes, and share-safety checks one
// collector.Result into a deterministic ProducerFixtureArtifact without
// performing any file or network I/O.
func RecordProducerFixture(result collector.Result, opts ProducerFixtureOptions) (ProducerFixtureArtifact, error) {
	if err := validateProducerFixtureInputs(result, opts); err != nil {
		return ProducerFixtureArtifact{}, err
	}

	decoded, canonicalJSON, err := canonicalizeProducerResult(result, opts.HostRewrites)
	if err != nil {
		return ProducerFixtureArtifact{}, err
	}

	if err := validateProducerFixtureShareSafety(decoded, opts); err != nil {
		return ProducerFixtureArtifact{}, err
	}

	sum := sha256.Sum256(canonicalJSON)
	return ProducerFixtureArtifact{
		CanonicalJSON: canonicalJSON,
		SHA256:        hex.EncodeToString(sum[:]),
		FactCount:     len(result.Facts),
		FactKinds:     sortedUniqueFactKinds(result.Facts),
	}, nil
}

// VerifyProducerFixture records a producer fixture from either a single Result
// or two consecutive Collect runs (proving byte-for-byte determinism), and
// optionally verifies it against CommittedJSON and CommittedSHA256. It performs
// no file or network I/O.
func VerifyProducerFixture(opts VerifyProducerFixtureOptions) (ProducerFixtureArtifact, error) {
	if opts.Result == nil && opts.Collect == nil {
		return ProducerFixtureArtifact{}, errors.New("verify producer fixture: either Result or Collect is required")
	}
	if opts.Result != nil && opts.Collect != nil {
		return ProducerFixtureArtifact{}, errors.New("verify producer fixture: Result and Collect are mutually exclusive")
	}

	var artifact ProducerFixtureArtifact
	if opts.Result != nil {
		var err error
		artifact, err = RecordProducerFixture(*opts.Result, opts.ProducerFixtureOptions)
		if err != nil {
			return ProducerFixtureArtifact{}, err
		}
	} else {
		firstResult, err := opts.Collect()
		if err != nil {
			return ProducerFixtureArtifact{}, fmt.Errorf("verify producer fixture: collect run 1: %w", err)
		}
		firstArtifact, err := RecordProducerFixture(firstResult, opts.ProducerFixtureOptions)
		if err != nil {
			return ProducerFixtureArtifact{}, fmt.Errorf("verify producer fixture: run 1: %w", err)
		}

		secondResult, err := opts.Collect()
		if err != nil {
			return ProducerFixtureArtifact{}, fmt.Errorf("verify producer fixture: collect run 2: %w", err)
		}
		secondArtifact, err := RecordProducerFixture(secondResult, opts.ProducerFixtureOptions)
		if err != nil {
			return ProducerFixtureArtifact{}, fmt.Errorf("verify producer fixture: run 2: %w", err)
		}

		if !bytes.Equal(firstArtifact.CanonicalJSON, secondArtifact.CanonicalJSON) {
			return ProducerFixtureArtifact{}, fmt.Errorf(
				"verify producer fixture: non-deterministic output across repeated Collect runs (%s)",
				firstLineDiff(firstArtifact.CanonicalJSON, secondArtifact.CanonicalJSON),
			)
		}
		artifact = firstArtifact
	}

	if opts.CommittedJSON != nil && !bytes.Equal(artifact.CanonicalJSON, opts.CommittedJSON) {
		return ProducerFixtureArtifact{}, fmt.Errorf(
			"verify producer fixture: recorded fixture differs from committed JSON (%s)",
			firstLineDiff(opts.CommittedJSON, artifact.CanonicalJSON),
		)
	}

	if wantSHA := strings.TrimSpace(opts.CommittedSHA256); wantSHA != "" && artifact.SHA256 != wantSHA {
		return ProducerFixtureArtifact{}, fmt.Errorf(
			"verify producer fixture: sha256 mismatch: got %s, want %s",
			artifact.SHA256,
			wantSHA,
		)
	}

	return artifact, nil
}

func validateProducerFixtureInputs(result collector.Result, opts ProducerFixtureOptions) error {
	if len(result.Facts) == 0 && !opts.AllowEmptyFacts {
		return errors.New("producer fixture must emit at least one fact (set AllowEmptyFacts to permit empty results)")
	}

	if opts.Manifest != nil {
		report := Run(Request{
			CoreFacts:         opts.CoreFacts,
			Manifest:          *opts.Manifest,
			Fixtures:          []collector.Result{result},
			Mode:              ModeFixture,
			ReservedFactKinds: opts.ReservedFactKinds,
			PayloadSchemas:    opts.PayloadSchemas,
		})
		if !report.OK() {
			return fmt.Errorf("producer fixture conformance failed: %s", formatReportFindings(report))
		}
	}

	if opts.Contract != nil {
		if _, err := collector.NewValidator(*opts.Contract).ValidateResult(result); err != nil {
			return fmt.Errorf("producer fixture contract validation failed: %w", err)
		}
	}

	if opts.PayloadSchemas != nil {
		if err := requireSchematizedFactKinds(result, opts.PayloadSchemas, opts.AllowUnschematizedKinds); err != nil {
			return err
		}
		if opts.Manifest == nil {
			if err := ValidatePayloadSchemas(opts.PayloadSchemas, result); err != nil {
				return fmt.Errorf("producer fixture payload schema validation failed: %w", err)
			}
		}
	}

	return nil
}

func requireSchematizedFactKinds(result collector.Result, schemas map[string]json.RawMessage, allowUnschematized []string) error {
	allowed := make(map[string]struct{}, len(allowUnschematized))
	for _, kind := range allowUnschematized {
		trimmed := strings.TrimSpace(kind)
		if trimmed != "" {
			allowed[trimmed] = struct{}{}
		}
	}
	for _, fact := range result.Facts {
		if _, hasSchema := schemas[fact.Kind]; hasSchema {
			continue
		}
		if _, isAllowed := allowed[fact.Kind]; isAllowed {
			continue
		}
		return fmt.Errorf(
			"producer fixture emitted fact kind %q with no entry in PayloadSchemas and not listed in AllowUnschematizedKinds",
			fact.Kind,
		)
	}
	return nil
}

func sortedUniqueFactKinds(facts []collector.Fact) []string {
	if len(facts) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(facts))
	for _, fact := range facts {
		seen[fact.Kind] = struct{}{}
	}
	kinds := make([]string, 0, len(seen))
	for kind := range seen {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	return kinds
}

func formatReportFindings(report Report) string {
	if len(report.Findings) == 0 {
		return string(report.Status)
	}
	parts := make([]string, 0, len(report.Findings))
	for _, finding := range report.Findings {
		parts = append(parts, fmt.Sprintf("%s: %s", finding.Code, finding.Message))
	}
	return strings.Join(parts, "; ")
}

func firstLineDiff(want, got []byte) string {
	wantLines := strings.Split(string(want), "\n")
	gotLines := strings.Split(string(got), "\n")
	for i := 0; i < len(wantLines) && i < len(gotLines); i++ {
		if wantLines[i] != gotLines[i] {
			return fmt.Sprintf(
				"line %d:\n  want: %s\n  got:  %s",
				i+1,
				strings.TrimSpace(wantLines[i]),
				strings.TrimSpace(gotLines[i]),
			)
		}
	}
	return fmt.Sprintf("lengths differ: want %d lines, got %d lines", len(wantLines), len(gotLines))
}
