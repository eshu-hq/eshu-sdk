// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/collectorpack/engine"
)

var allCells = []string{
	CellSchemaValidation,
	CellPositiveEmission,
	CellNegativeSuppression,
	CellRedactionAndSecretSafety,
	CellDeterminism,
	CellPaginationAndBounds,
}

const (
	conformanceScopeID      = "collector-pack-conformance"
	conformanceGenerationID = "collector-pack-conformance-generation"
	mutantUnstableOrder     = "unstable-order"
)

var defaultNow = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// Cells returns the ordered cell list for shard. When shard is unset, all six
// cells are returned. When shard is set, cells are partitioned round-robin
// with no implicit baseline.
func Cells(shard Shard) []string {
	if !shard.IsSet() {
		return append([]string(nil), allCells...)
	}
	if shard.Index < 1 || shard.Index > shard.Total {
		return nil
	}
	out := make([]string, 0, (len(allCells)+shard.Total-1)/shard.Total)
	for i, cell := range allCells {
		if i%shard.Total == shard.Index-1 {
			out = append(out, cell)
		}
	}
	return out
}

// Run executes the Docker-free collector-pack/v1 six-cell conformance suite:
// schema validation, positive emission, negative suppression, redaction and
// secret safety, determinism, and pagination and bounds. Every HTTP exchange
// replays from a cassette; Run never opens a network connection.
func Run(ctx context.Context, opts Options) (Report, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	suiteStart := time.Now()
	report := Report{Suite: SuiteName}
	loaded, err := loadRun(opts)
	if err != nil {
		report.Add(CellResult{
			Name: CellSchemaValidation, Status: StatusFailed,
			DurationMs: time.Since(suiteStart).Milliseconds(), Error: err.Error(),
		})
		report.Finalize(suiteStart)
		return report, fmt.Errorf("collector-pack conformance failed: %w", err)
	}
	cells := Cells(opts.Shard)
	if len(cells) == 0 {
		report.Finalize(suiteStart)
		return report, errors.New("collector-pack shard selected zero cells")
	}
	for _, cell := range cells {
		if err := ctx.Err(); err != nil {
			report.Add(CellResult{Name: cell, Status: StatusFailed, Error: err.Error()})
			report.Finalize(suiteStart)
			return report, fmt.Errorf("collector-pack conformance cancelled: %w", err)
		}
		report.Add(runCell(ctx, cell, loaded, opts))
	}
	report.Finalize(suiteStart)
	if !report.Passed() {
		_, failed, _ := report.Counts()
		return report, fmt.Errorf("collector-pack conformance failed (%d check(s) failed)", failed)
	}
	return report, nil
}

func runCell(ctx context.Context, cell string, loaded *loadedRun, opts Options) CellResult {
	start := time.Now()
	var (
		detail string
		err    error
	)
	switch cell {
	case CellSchemaValidation:
		detail, err = checkSchemaValidation(loaded)
	case CellPositiveEmission:
		detail, err = checkPositiveEmission(ctx, loaded)
	case CellNegativeSuppression:
		detail, err = checkNegativeSuppression(ctx, loaded)
	case CellRedactionAndSecretSafety:
		detail, err = checkRedaction(ctx, loaded)
	case CellDeterminism:
		detail, err = checkDeterminism(ctx, loaded, opts.mutant)
	case CellPaginationAndBounds:
		detail, err = checkPaginationAndBounds(ctx, loaded)
	default:
		err = fmt.Errorf("unknown collector-pack cell %q", cell)
	}
	result := CellResult{Name: cell, DurationMs: time.Since(start).Milliseconds(), Detail: detail}
	if err != nil {
		result.Status = StatusFailed
		result.Error = err.Error()
		return result
	}
	result.Status = StatusPassed
	return result
}

// caseRun is the outcome of one engine run against one cassette.
type caseRun struct {
	result   engine.RunResult
	err      error
	doer     *cassetteDoer
	envNames []string
}

type runVariant struct {
	permute bool
	// env overrides the cassette env; nil means cassette env with canary
	// fallback for every declared auth variable.
	env   map[string]string
	clock func() time.Time
}

// executeCase runs pack against cassette c offline.
func executeCase(ctx context.Context, pack collectorpack.Pack, c Cassette, v runVariant) (caseRun, error) {
	base, err := url.Parse(c.BaseURL)
	if err != nil {
		return caseRun{}, fmt.Errorf("cassette base_url: %w", err)
	}
	now, err := parseTime(c.Now, defaultNow)
	if err != nil {
		return caseRun{}, err
	}
	windowStart, err := parseTime(c.WindowStart, time.Time{})
	if err != nil {
		return caseRun{}, err
	}
	windowEnd, err := parseTime(c.WindowEnd, time.Time{})
	if err != nil {
		return caseRun{}, err
	}
	env := v.env
	if env == nil {
		env = map[string]string{}
		for _, name := range authEnvNames(pack) {
			env[name] = canary(name)
		}
		for k, val := range c.Env {
			env[k] = val
		}
	}
	var (
		mu    sync.Mutex
		asked = map[string]struct{}{}
	)
	lookup := func(name string) (string, bool) {
		mu.Lock()
		asked[name] = struct{}{}
		mu.Unlock()
		val, ok := env[name]
		return val, ok
	}
	clock := v.clock
	if clock == nil {
		clock = func() time.Time { return now }
	}
	doer := newCassetteDoer(base, c.Exchanges, v.permute)
	opts := engine.RunOptions{
		Pack: pack, BaseURL: base, HTTPClient: doer, EnvLookup: lookup,
		Config: c.Config, ScopeID: conformanceScopeID, GenerationID: conformanceGenerationID,
		Now: now, WindowStart: windowStart, WindowEnd: windowEnd, ScopeCursor: c.ScopeCursor,
		Clock: clock, Sleep: func(context.Context, time.Duration) error { return nil },
	}
	if c.DeadlineSeconds > 0 {
		opts.Deadline = now.Add(time.Duration(c.DeadlineSeconds) * time.Second)
	}
	res, runErr := engine.Run(ctx, opts)
	return caseRun{result: res, err: runErr, doer: doer, envNames: sortedKeys(asked)}, nil
}

func parseTime(raw string, fallback time.Time) (time.Time, error) {
	if raw == "" {
		return fallback, nil
	}
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("cassette time %q: %w", raw, err)
	}
	return t, nil
}

// authEnvNames lists every environment variable the pack's auth block names.
func authEnvNames(p collectorpack.Pack) []string {
	set := map[string]struct{}{}
	for _, name := range []string{p.Auth.SecretEnv, p.Auth.UsernameEnv, p.Auth.PasswordEnv} {
		if name != "" {
			set[name] = struct{}{}
		}
	}
	for _, name := range p.Auth.Headers {
		set[name] = struct{}{}
	}
	if th := p.Auth.TenantHeader; th != nil && th.Env != "" {
		set[th.Env] = struct{}{}
	}
	return sortedKeys(set)
}

func canary(env string) string {
	return "ESHU_CANARY_SECRET_" + env + "_9f8a7b6c"
}

// runCaseFile loads a case's pack and cassette and executes it.
func (r *loadedRun) runCaseFile(ctx context.Context, tc Case, v runVariant) (collectorpack.Pack, caseRun, error) {
	pack, err := r.loadPack(tc.Pack)
	if err != nil {
		return collectorpack.Pack{}, caseRun{}, fmt.Errorf("case %s: %w", tc.ID, err)
	}
	c, err := r.loadCassette(tc.Cassette)
	if err != nil {
		return collectorpack.Pack{}, caseRun{}, fmt.Errorf("case %s: %w", tc.ID, err)
	}
	out, err := executeCase(ctx, pack, c, v)
	if err != nil {
		return collectorpack.Pack{}, caseRun{}, fmt.Errorf("case %s: %w", tc.ID, err)
	}
	if misses := out.doer.misses(); len(misses) > 0 {
		return pack, out, fmt.Errorf("case %s: cassette had no unique exchange for %v", tc.ID, misses)
	}
	if out.err != nil {
		return pack, out, fmt.Errorf("case %s: engine run: %w", tc.ID, out.err)
	}
	return pack, out, nil
}
