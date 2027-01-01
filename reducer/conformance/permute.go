// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

// permutation is one deterministic reordering of an input fact batch.
type permutation struct {
	name  string
	order []int
}

// permutations returns the deterministic reorderings the harness feeds a
// reducer for n input facts: reverse, rotate by one, rotate by half, odd
// indices first, and adjacent pairs swapped. Reorderings equal to the original
// order or to an earlier one are dropped, so n < 2 yields none. There is no
// randomness: a report is reproducible byte for byte.
func permutations(n int) []permutation {
	if n < 2 {
		return nil
	}
	build := func(name string, index func(i int) int) permutation {
		order := make([]int, n)
		for i := range order {
			order[i] = index(i)
		}
		return permutation{name: name, order: order}
	}
	candidates := []permutation{
		build("reverse", func(i int) int { return n - 1 - i }),
		build("rotate_one", func(i int) int { return (i + 1) % n }),
		build("rotate_half", func(i int) int { return (i + n/2) % n }),
		build("odd_first", func(i int) int {
			odds := n / 2
			if i < odds {
				return 2*i + 1
			}
			return 2 * (i - odds)
		}),
		build("swap_pairs", func(i int) int {
			if i%2 == 0 && i+1 < n {
				return i + 1
			}
			if i%2 == 1 {
				return i - 1
			}
			return i
		}),
	}
	identity := make([]int, n)
	for i := range identity {
		identity[i] = i
	}
	seen := [][]int{identity}
	var out []permutation
	for _, candidate := range candidates {
		if slices.ContainsFunc(seen, func(o []int) bool { return slices.Equal(o, candidate.order) }) {
			continue
		}
		seen = append(seen, candidate.order)
		out = append(out, candidate)
	}
	return out
}

// reorder returns a copy of req whose fact batch follows order.
func reorder(req reducer.Request, order []int) reducer.Request {
	out := req
	out.Facts = make([]reducer.Fact, len(order))
	for i, from := range order {
		out.Facts[i] = req.Facts[from]
	}
	return out
}

// cloneRequest deep-copies req through JSON, decoding numbers as json.Number
// exactly as stream.Run does, so the reducer under test sees the values a real
// plugin would and can never mutate the fixture between runs.
func cloneRequest(req reducer.Request) (reducer.Request, error) {
	raw, err := json.Marshal(req)
	if err != nil {
		return reducer.Request{}, fmt.Errorf("fixture request is not JSON serializable: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var out reducer.Request
	if err := decoder.Decode(&out); err != nil {
		return reducer.Request{}, fmt.Errorf("fixture request does not round-trip: %w", err)
	}
	return out, nil
}
