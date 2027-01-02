// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

// runFanout executes ep once per fan-out value on a bounded worker pool.
// Values failing collectorpack.ValidPathID are skipped without any request
// and reported once as unsafe_path_id. Dispatch stops once elapsed time
// reaches deadline_ratio of the run's deadline. Items return in source-value
// order regardless of completion order.
func (r *runner) runFanout(parent context.Context, ep collectorpack.Endpoint) ([]any, error) {
	spec := ep.Fanout
	values, skipped, err := r.fanoutValues(ep)
	if err != nil {
		return nil, err
	}
	workers := spec.Concurrency
	if workers == 0 || workers > r.pack.Limits.MaxFanoutConcurrency {
		workers = r.pack.Limits.MaxFanoutConcurrency
	}
	ratio := collectorpack.DefaultDeadlineRatio
	if spec.DeadlineRatio != nil {
		ratio = *spec.DeadlineRatio
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	results := make([][]any, len(values))
	errs := make([]error, len(values))
	tasks := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range tasks {
				items, err := r.fetchEndpoint(ctx, ep, &binding{param: spec.Param, value: values[i]})
				if err != nil {
					errs[i] = err
					cancel()
					continue
				}
				results[i] = items
			}
		})
	}
	dispatched := r.dispatch(ctx, ep.ID, ratio, len(values), tasks)
	close(tasks)
	wg.Wait()
	r.count(func(s *Stats) {
		s.FanoutTasks += dispatched
		s.FanoutSkipped += skipped + len(values) - dispatched
	})
	if err := parent.Err(); err != nil {
		return nil, err
	}
	if err := firstError(errs); err != nil {
		return nil, err
	}
	var items []any
	for _, batch := range results {
		items = append(items, batch...)
	}
	return items, nil
}

func (r *runner) dispatch(ctx context.Context, endpointID string, ratio float64, n int, tasks chan<- int) int {
	for i := range n {
		if r.pastDeadline(ratio) {
			r.addWarning(Warning{
				EndpointID: endpointID, Kind: collectorpack.WarningDeadlineCutoff,
				Detail: fmt.Sprintf("%d fan-out tasks not dispatched", n-i),
			})
			return i
		}
		select {
		case tasks <- i:
		case <-ctx.Done():
			return i
		}
	}
	return n
}

func (r *runner) pastDeadline(ratio float64) bool {
	if r.opts.Deadline.IsZero() {
		return false
	}
	budget := float64(r.opts.Deadline.Sub(r.start)) * ratio
	return float64(r.clock().Sub(r.start)) >= budget
}

// firstError prefers the lowest-index failure that is not the cancellation
// it caused in sibling tasks.
func firstError(errs []error) error {
	for _, err := range errs {
		if err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
	}
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// fanoutValues returns the distinct, safe fan-out values in source order
// and how many source entries were skipped (absent, unsafe, or over the item
// cap). Duplicates collapse silently.
func (r *runner) fanoutValues(ep collectorpack.Endpoint) ([]string, int, error) {
	spec := ep.Fanout
	var source []any
	path := spec.ItemPath
	if spec.FromConfig != "" {
		list, ok := r.config[spec.FromConfig].([]any)
		if !ok {
			return nil, 0, fmt.Errorf("%w: fanout.from_config %s must be a list", ErrMissingConfig, spec.FromConfig)
		}
		source, path = list, ""
	} else {
		source = r.items[spec.FromEndpoint]
	}
	seen := map[string]bool{}
	var values []string
	skipped, unsafe, capped := 0, 0, 0
	for _, entry := range source {
		value, ok := lookupString(entry, path)
		switch {
		case !ok || value == "":
			skipped++
		case !collectorpack.ValidPathID(value):
			skipped++
			unsafe++
		case seen[value]:
		case len(values) >= collectorpack.HardMaxFanoutItems:
			skipped++
			capped++
		default:
			seen[value] = true
			values = append(values, value)
		}
	}
	if unsafe > 0 {
		r.addWarning(Warning{
			EndpointID: ep.ID, Kind: collectorpack.WarningUnsafePathID,
			Detail: fmt.Sprintf("%d fan-out values skipped: %v", unsafe, ErrUnsafePathID),
		})
	}
	if capped > 0 {
		r.addWarning(Warning{EndpointID: ep.ID, Kind: collectorpack.WarningPartialCoverage, Detail: "fan-out item cap reached"})
	}
	return values, skipped, nil
}
