// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

// SchemaVersion is the stable JSON report schema emitted by the conformance
// harness. It is the same report schema the collector harness emits, so
// reports from both component types are consumed by the same tooling.
const SchemaVersion = "eshu.extension.conformance.v1"

// maxFindingsPerFixture bounds how many intent findings one fixture reports, so
// a reducer that emits thousands of bad intents cannot flood a report.
const maxFindingsPerFixture = 16

const (
	// ModeFixture validates local fixtures only.
	ModeFixture Mode = "fixture"
	// ModeCompose reserves a Compose-backed proof mode while preserving the
	// requested mode in reports.
	ModeCompose Mode = "compose"
)

const (
	// StatusPassed reports that no blocking conformance findings were emitted.
	StatusPassed Status = "passed"
	// StatusFailed reports that at least one blocking finding was emitted or the
	// request could not be evaluated.
	StatusFailed Status = "failed"
)

const (
	// FindingUnsupportedMode means the request named an unsupported mode.
	FindingUnsupportedMode FindingCode = "unsupported_mode"
	// FindingManifestInvalid means the manifest violated the proof-metadata
	// contract.
	FindingManifestInvalid FindingCode = "manifest_invalid"
	// FindingFixtureRequired means the request included no fixtures.
	FindingFixtureRequired FindingCode = "fixture_required"
	// FindingReducerRequired means no Reduce function was supplied, so
	// determinism and re-emission cannot be proven.
	FindingReducerRequired FindingCode = "reducer_required"
	// FindingFixtureContractFailed means a fixture request is invalid or does
	// not match the manifest-derived contract and quotas.
	FindingFixtureContractFailed FindingCode = "fixture_contract_failed"
	// FindingHandlerFailed means the reducer returned an error or panicked.
	FindingHandlerFailed FindingCode = "handler_failed"
	// FindingIntentInvalid means an emitted intent failed structural validation:
	// a missing or malformed key, an unknown truth layer, or a confidence
	// outside [0,1].
	FindingIntentInvalid FindingCode = "intent_invalid"
	// FindingUnsafeContent means an intent carried raw SQL or Cypher text, a
	// query-named key, or a credential-like key or value.
	FindingUnsafeContent FindingCode = "unsafe_content"
	// FindingUndeclaredSurface means an intent used a label, relationship type,
	// or finding kind the manifest does not declare.
	FindingUndeclaredSurface FindingCode = "undeclared_surface"
	// FindingQuotaExceeded means the reducer emitted more intents, or larger
	// intents, than the fixture quotas allow.
	FindingQuotaExceeded FindingCode = "quota_exceeded"
	// FindingDuplicateIdempotencyKey means two intents shared an idempotency key.
	FindingDuplicateIdempotencyKey FindingCode = "duplicate_idempotency_key"
	// FindingNondeterministicOutput means a reordered fact batch changed the
	// canonical intent set.
	FindingNondeterministicOutput FindingCode = "nondeterministic_output"
	// FindingReemissionMismatch means re-running the same request changed the
	// canonical intent set.
	FindingReemissionMismatch FindingCode = "reemission_mismatch"
	// FindingDeterminismUnverified means a fixture had fewer than two input
	// facts, so no reordering exists to prove order independence. It is
	// advisory and does not fail the run.
	FindingDeterminismUnverified FindingCode = "determinism_unverified"
)

// Mode selects the conformance proof mode.
type Mode string

// Status is the overall conformance result.
type Status string

// FindingCode identifies one stable conformance failure class.
type FindingCode string

// ReduceFunc is the reducer logic under test: a pure mapping from one request
// to the intents it would emit. It must not read the clock, random sources, or
// the network. The harness calls it with deep copies and never reuses one.
type ReduceFunc func(ctx context.Context, req reducer.Request) ([]reducer.Intent, error)

// Fixture is one named request the reducer is exercised against. Use two or
// more input facts so order independence can be proven.
type Fixture struct {
	Name    string
	Request reducer.Request
}

// Request describes one conformance run. It performs no file or network I/O.
type Request struct {
	// Manifest is the component package manifest under test.
	Manifest Manifest
	// Fixtures are the requests the reducer is run against.
	Fixtures []Fixture
	// Reduce is the reducer logic under test. It is an in-process function and
	// never part of any serialized document.
	Reduce ReduceFunc `json:"-" yaml:"-"`
	// Mode selects the proof mode; empty defaults to ModeFixture.
	Mode Mode
}

// Report is the stable conformance result returned to CLIs and automation.
type Report struct {
	SchemaVersion    string    `json:"schema_version"`
	Mode             Mode      `json:"mode"`
	Status           Status    `json:"status"`
	ComponentID      string    `json:"component_id,omitempty"`
	ComponentVersion string    `json:"component_version,omitempty"`
	Findings         []Finding `json:"findings,omitempty"`
	Summary          Summary   `json:"summary"`
}

// Finding describes one conformance failure or advisory.
type Finding struct {
	Code    FindingCode `json:"code"`
	Message string      `json:"message"`
	// FixtureIndex is the zero-based index of the offending fixture, or nil for
	// manifest- or request-level findings.
	FixtureIndex           *int `json:"fixture_index,omitempty"`
	BlocksPublication      bool `json:"blocks_publication"`
	BlocksHostedActivation bool `json:"blocks_hosted_activation"`
}

// Summary aggregates accepted fixture evidence.
type Summary struct {
	FixtureCount                int  `json:"fixture_count"`
	InputFactCount              int  `json:"input_fact_count"`
	IntentCount                 int  `json:"intent_count"`
	PermutationCount            int  `json:"permutation_count"`
	DeterminismChecked          bool `json:"determinism_checked"`
	IdempotentReemissionChecked bool `json:"idempotent_reemission_checked"`
}

// OK reports whether the run produced no blocking findings.
func (r Report) OK() bool { return r.Status == StatusPassed }

// Run executes one read-only reducer conformance check. It performs no I/O and
// always returns a populated Report; callers inspect Report.Status or
// Report.OK. Callers must keep Manifest, Fixtures, and the Reduce function's
// captured state unchanged until Run returns.
func Run(req Request) Report {
	mode := Mode(strings.TrimSpace(string(req.Mode)))
	if mode == "" {
		mode = ModeFixture
	}
	report := Report{
		SchemaVersion:    SchemaVersion,
		Mode:             mode,
		Status:           StatusFailed,
		ComponentID:      strings.TrimSpace(req.Manifest.Metadata.ID),
		ComponentVersion: strings.TrimSpace(req.Manifest.Metadata.Version),
	}
	if mode != ModeFixture && mode != ModeCompose {
		report.block(FindingUnsupportedMode, fmt.Sprintf("conformance mode %q is unsupported", req.Mode), -1)
		return report
	}
	if err := req.Manifest.Validate(); err != nil {
		report.block(FindingManifestInvalid, err.Error(), -1)
		return report
	}
	if len(req.Fixtures) == 0 {
		report.block(FindingFixtureRequired, "at least one reducer fixture is required", -1)
		return report
	}
	if req.Reduce == nil {
		report.block(FindingReducerRequired, "a Reduce function is required to prove determinism and idempotent re-emission", -1)
		return report
	}
	contract, limits := req.Manifest.Contract(), req.Manifest.Quotas()
	for index, fixture := range req.Fixtures {
		report.checkFixture(req.Reduce, contract, limits, index, fixture)
	}
	if report.hasBlocking() {
		return report
	}
	report.Status = StatusPassed
	return report
}

func (r *Report) checkFixture(reduce ReduceFunc, contract reducer.Contract, limits reducer.Quotas, index int, fixture Fixture) {
	r.Summary.FixtureCount++
	if err := checkFixtureRequest(fixture.Request, contract, limits); err != nil {
		r.block(FindingFixtureContractFailed, err.Error(), index)
		return
	}
	r.Summary.InputFactCount += len(fixture.Request.Facts)

	baseline, err := runReduce(reduce, fixture.Request)
	if err != nil {
		r.block(FindingHandlerFailed, err.Error(), index)
		return
	}
	if !r.admitAll(fixture.Request, baseline, index) {
		return
	}
	r.Summary.IntentCount += len(baseline)
	want, err := reducer.CanonicalOrder(baseline)
	if err != nil {
		r.block(FindingIntentInvalid, err.Error(), index)
		return
	}

	again, err := runReduce(reduce, fixture.Request)
	if err != nil {
		r.block(FindingHandlerFailed, err.Error(), index)
		return
	}
	if diff, err := compareOrders(want, again); err != nil || diff != "" {
		r.block(FindingReemissionMismatch, withErr("re-running the same request changed the intent set", diff, err), index)
		return
	}
	r.Summary.IdempotentReemissionChecked = true

	orders := permutations(len(fixture.Request.Facts))
	if len(orders) == 0 {
		r.advise(FindingDeterminismUnverified,
			"fixture has fewer than two input facts, so order independence was not exercised", index)
		return
	}
	for _, p := range orders {
		got, err := runReduce(reduce, reorder(fixture.Request, p.order))
		if err != nil {
			r.block(FindingHandlerFailed, fmt.Sprintf("permutation %q: %v", p.name, err), index)
			return
		}
		r.Summary.PermutationCount++
		if diff, err := compareOrders(want, got); err != nil || diff != "" {
			r.block(FindingNondeterministicOutput,
				withErr(fmt.Sprintf("permutation %q changed the intent set", p.name), diff, err), index)
			return
		}
	}
	r.Summary.DeterminismChecked = true
}

// checkFixtureRequest requires the fixture request to be valid, to carry the
// manifest-derived contract, and to grant no more than the manifest quotas.
func checkFixtureRequest(req reducer.Request, contract reducer.Contract, limits reducer.Quotas) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("fixture request: %w", err)
	}
	if !sameContract(req.Contract, contract) {
		return errors.New("fixture request contract differs from the manifest-declared contract")
	}
	q := req.Quotas
	if q.MaxFactsPerGeneration > limits.MaxFactsPerGeneration ||
		q.MaxIntentsPerClaim > limits.MaxIntentsPerClaim ||
		q.MaxBytesPerIntent > limits.MaxBytesPerIntent {
		return errors.New("fixture request quotas exceed the manifest-declared quotas")
	}
	return nil
}

// sameContract compares two contracts as sets, so declaration order does not
// matter.
func sameContract(a, b reducer.Contract) bool {
	if a.ProtocolVersion != b.ProtocolVersion || len(a.Facts) != len(b.Facts) {
		return false
	}
	for _, decl := range a.Facts {
		idx := slices.IndexFunc(b.Facts, func(o reducer.FactDeclaration) bool { return o.Kind == decl.Kind })
		if idx < 0 || !sameSet(decl.SchemaVersions, b.Facts[idx].SchemaVersions) {
			return false
		}
	}
	return sameSet(a.Labels, b.Labels) && sameSet(a.EdgeTypes, b.EdgeTypes) && sameSet(a.FindingKinds, b.FindingKinds)
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	as, bs := slices.Clone(a), slices.Clone(b)
	slices.Sort(as)
	slices.Sort(bs)
	return slices.Equal(as, bs)
}

// runReduce runs the reducer on a deep copy of req and converts a panic into an
// error that names the panic type but never echoes the panic value.
func runReduce(reduce ReduceFunc, req reducer.Request) (intents []reducer.Intent, err error) {
	clone, err := cloneRequest(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			intents, err = nil, fmt.Errorf("reducer panicked (%T)", recovered)
		}
	}()
	intents, err = reduce(context.Background(), clone)
	if err != nil {
		return nil, errors.New("reducer returned an error")
	}
	return intents, nil
}

// admitAll runs every intent through the same reducer.Guard a host uses and
// reports each failure under a stable code. It returns false when any intent
// was rejected.
func (r *Report) admitAll(req reducer.Request, intents []reducer.Intent, index int) bool {
	guard := reducer.NewGuard(req.Quotas, &req.Contract)
	failures := 0
	for i, in := range intents {
		err := guard.Admit(in)
		if err == nil {
			continue
		}
		failures++
		if failures <= maxFindingsPerFixture {
			r.block(classify(err), fmt.Sprintf("intent %d: %v", i, err), index)
		}
	}
	return failures == 0
}

func classify(err error) FindingCode {
	switch {
	case errors.Is(err, reducer.ErrDuplicateIdempotencyKey):
		return FindingDuplicateIdempotencyKey
	case errors.Is(err, reducer.ErrUndeclaredSurface):
		return FindingUndeclaredSurface
	case errors.Is(err, reducer.ErrQuotaExceeded):
		return FindingQuotaExceeded
	case errors.Is(err, reducer.ErrUnsafeContent):
		return FindingUnsafeContent
	default:
		return FindingIntentInvalid
	}
}

// compareOrders returns a short description of how got differs from want, or
// the empty string when the canonical intent sets are identical.
func compareOrders(want []string, got []reducer.Intent) (string, error) {
	gotOrder, err := reducer.CanonicalOrder(got)
	if err != nil {
		return "", err
	}
	if slices.Equal(want, gotOrder) {
		return "", nil
	}
	missing, extra := 0, 0
	for _, key := range want {
		if !slices.Contains(gotOrder, key) {
			missing++
		}
	}
	for _, key := range gotOrder {
		if !slices.Contains(want, key) {
			extra++
		}
	}
	return fmt.Sprintf("%d intents missing, %d unexpected, %d before vs %d after", missing, extra, len(want), len(gotOrder)), nil
}

func withErr(message, diff string, err error) string {
	if err != nil {
		return fmt.Sprintf("%s: %v", message, err)
	}
	return fmt.Sprintf("%s (%s)", message, diff)
}

func (r *Report) block(code FindingCode, message string, fixtureIndex int) {
	r.add(Finding{Code: code, Message: message, BlocksPublication: true, BlocksHostedActivation: true}, fixtureIndex)
}

func (r *Report) advise(code FindingCode, message string, fixtureIndex int) {
	r.add(Finding{Code: code, Message: message}, fixtureIndex)
}

func (r *Report) add(finding Finding, fixtureIndex int) {
	if fixtureIndex >= 0 {
		finding.FixtureIndex = &fixtureIndex
	}
	r.Findings = append(r.Findings, finding)
}

func (r Report) hasBlocking() bool {
	return slices.ContainsFunc(r.Findings, func(f Finding) bool {
		return f.BlocksPublication || f.BlocksHostedActivation
	})
}
