// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"encoding/json"
	"fmt"
	"sort"
)

// CanonicalKey returns a deterministic sort key for one intent: its type and
// its JSON encoding, in which encoding/json emits map keys in sorted order. Two
// intents are equal exactly when their canonical keys are equal.
func CanonicalKey(in Intent) (string, error) {
	if in == nil {
		return "", fmt.Errorf("%w: intent is nil", ErrInvalidIntent)
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return "", fmt.Errorf("%w: intent must be JSON serializable", ErrInvalidIntent)
	}
	return string(in.IntentType()) + "\x00" + string(raw), nil
}

// CanonicalOrder returns the canonical keys of intents in sorted order. A
// reducer is order independent exactly when CanonicalOrder is identical for
// every permutation of its input facts, which is what the conformance harness
// proves.
func CanonicalOrder(intents []Intent) ([]string, error) {
	keys := make([]string, 0, len(intents))
	for _, in := range intents {
		key, err := CanonicalKey(in)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys, nil
}

// SortIntents returns a copy of intents in canonical order, so a plugin that
// must emit deterministic output can sort before emitting.
func SortIntents(intents []Intent) ([]Intent, error) {
	type keyed struct {
		key    string
		intent Intent
	}
	items := make([]keyed, 0, len(intents))
	for _, in := range intents {
		key, err := CanonicalKey(in)
		if err != nil {
			return nil, err
		}
		items = append(items, keyed{key: key, intent: in})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].key < items[j].key })
	out := make([]Intent, len(items))
	for i, item := range items {
		out[i] = item.intent
	}
	return out, nil
}
