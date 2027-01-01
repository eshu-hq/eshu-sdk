// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"fmt"
	"time"
)

var allCells = []string{
	CellSchemaValidation,
	CellPositiveAdmission,
	CellNegativeSuppression,
	CellAmbiguousAbstention,
	CellDeterminism,
	CellRetractionLifecycle,
}

const (
	determinismSeed            = uint64(13748)
	determinismShuffleCount    = 8
	mutantOrderSensitiveDigest = "order-sensitive-digest"
)

// Cells returns the ordered cell list for shard. When shard is unset, all six
// cells are returned. When shard is set, cells are partitioned round-robin
// with no implicit baseline.
func Cells(shard Shard) []string {
	if !shard.IsSet() {
		out := make([]string, len(allCells))
		copy(out, allCells)
		return out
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

// Run executes the Docker-free correlation-pack/v1 six-cell conformance suite:
// schema validation, positive admission, negative suppression, ambiguous
// abstention, permutation determinism, and retraction lifecycle.
func Run(ctx context.Context, opts Options) (Report, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	suiteStart := time.Now()
	report := Report{Suite: SuiteName}

	if opts.FixturesPath != "" && opts.PackPath == "" {
		report.Add(CellResult{
			Name:       CellSchemaValidation,
			Status:     StatusFailed,
			DurationMs: time.Since(suiteStart).Milliseconds(),
			Error:      "fixtures path requires pack path",
		})
		report.Finalize(suiteStart)
		return report, fmt.Errorf("correlation-dsl conformance failed: fixtures path requires pack path")
	}

	loaded, err := loadRun(opts)
	if err != nil {
		report.Add(CellResult{
			Name:       CellSchemaValidation,
			Status:     StatusFailed,
			DurationMs: time.Since(suiteStart).Milliseconds(),
			Error:      err.Error(),
		})
		report.Finalize(suiteStart)
		return report, fmt.Errorf("correlation-dsl conformance failed: %w", err)
	}

	cells := Cells(opts.Shard)
	if len(cells) == 0 {
		report.Finalize(suiteStart)
		return report, fmt.Errorf("correlation-dsl shard selected zero cells")
	}
	for _, cell := range cells {
		if err := ctx.Err(); err != nil {
			report.Add(CellResult{
				Name:   cell,
				Status: StatusFailed,
				Error:  err.Error(),
			})
			report.Finalize(suiteStart)
			return report, fmt.Errorf("correlation-dsl conformance cancelled: %w", err)
		}
		report.Add(runCell(ctx, cell, loaded, opts))
	}

	report.Finalize(suiteStart)
	if !report.Passed() {
		_, failed, _ := report.Counts()
		return report, fmt.Errorf("correlation-dsl conformance failed (%d check(s) failed)", failed)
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
	case CellPositiveAdmission:
		detail, err = checkPositiveAdmission(loaded)
	case CellNegativeSuppression:
		detail, err = checkNegativeSuppression(loaded)
	case CellAmbiguousAbstention:
		detail, err = checkAmbiguousAbstention(loaded)
	case CellDeterminism:
		detail, err = checkDeterminism(loaded, opts.mutant)
	case CellRetractionLifecycle:
		detail, err = checkRetractionLifecycle(ctx, loaded, opts.RetractionHook)
	default:
		err = fmt.Errorf("unknown correlation-dsl cell %q", cell)
	}
	result := CellResult{
		Name:       cell,
		DurationMs: time.Since(start).Milliseconds(),
		Detail:     detail,
	}
	if err != nil {
		result.Status = StatusFailed
		result.Error = err.Error()
		return result
	}
	result.Status = StatusPassed
	return result
}
