// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
)

// decodeBody parses a response into the engine's closed value model:
// map[string]any, []any, string, bool, int64, float64, and nil. An empty
// body decodes to nil.
func decodeBody(format collectorpack.ResponseFormat, data []byte) (any, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	var raw any
	if format == collectorpack.FormatYAML {
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("%w: yaml body does not parse", ErrInvalidResponse)
		}
		return normalize(raw)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("%w: json body does not parse", ErrInvalidResponse)
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: json body has trailing data", ErrInvalidResponse)
	}
	return normalize(raw)
}

// normalize converts decoded JSON, YAML, or caller config into the closed
// value model so templates, transforms, and digests see one representation.
func normalize(v any) (any, error) {
	switch t := v.(type) {
	case nil, string, bool, int64, float64:
		return t, nil
	case json.Number:
		if i, err := t.Int64(); err == nil {
			return i, nil
		}
		f, err := t.Float64()
		if err != nil || math.IsInf(f, 0) {
			return nil, fmt.Errorf("%w: number out of range", ErrInvalidResponse)
		}
		return f, nil
	case int:
		return int64(t), nil
	case int32:
		return int64(t), nil
	case uint64:
		if t > math.MaxInt64 {
			return float64(t), nil
		}
		return int64(t), nil
	case float32:
		return float64(t), nil
	case time.Time:
		return t.UTC().Format(time.RFC3339Nano), nil
	case []string:
		out := make([]any, len(t))
		for i, s := range t {
			out[i] = s
		}
		return out, nil
	case []any:
		out := make([]any, len(t))
		for i, child := range t {
			n, err := normalize(child)
			if err != nil {
				return nil, err
			}
			out[i] = n
		}
		return out, nil
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, child := range t {
			n, err := normalize(child)
			if err != nil {
				return nil, err
			}
			out[k] = n
		}
		return out, nil
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, child := range t {
			n, err := normalize(child)
			if err != nil {
				return nil, err
			}
			out[fmt.Sprint(k)] = n
		}
		return out, nil
	}
	return nil, fmt.Errorf("%w: unsupported value type %T", ErrInvalidResponse, v)
}

// lookupPath walks a dotted path through maps and (by numeric segment)
// arrays. The empty path returns v itself.
func lookupPath(v any, path string) (any, bool) {
	if path == "" {
		return v, true
	}
	current := v
	for segment := range strings.SplitSeq(path, ".") {
		switch node := current.(type) {
		case map[string]any:
			next, ok := node[segment]
			if !ok {
				return nil, false
			}
			current = next
		case []any:
			i, err := strconv.Atoi(segment)
			if err != nil || i < 0 || i >= len(node) {
				return nil, false
			}
			current = node[i]
		default:
			return nil, false
		}
	}
	return current, true
}

func lookupString(v any, path string) (string, bool) {
	value, ok := lookupPath(v, path)
	if !ok {
		return "", false
	}
	return toString(value)
}

// toString renders a scalar canonically. Maps, arrays, and nil have no
// scalar form.
func toString(v any) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case bool:
		return strconv.FormatBool(t), true
	case int64:
		return strconv.FormatInt(t, 10), true
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64), true
	}
	return "", false
}

// extractItems selects the endpoint's raw items from one decoded page.
func extractItems(ep collectorpack.Endpoint, body any) ([]any, error) {
	node := body
	if ep.ItemsPath != "" {
		found, ok := lookupPath(body, ep.ItemsPath)
		if !ok {
			return nil, nil
		}
		node = found
	}
	if node == nil {
		return nil, nil
	}
	switch ep.ItemsMode {
	case collectorpack.ItemsSingle:
		return []any{node}, nil
	case collectorpack.ItemsMapEntries:
		m, ok := node.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: endpoint %s items are not an object", ErrInvalidResponse, ep.ID)
		}
		out := make([]any, 0, len(m))
		for _, key := range slices.Sorted(maps.Keys(m)) {
			out = append(out, map[string]any{"key": key, "value": m[key]})
		}
		return out, nil
	}
	list, ok := node.([]any)
	if !ok {
		return nil, fmt.Errorf("%w: endpoint %s items are not an array", ErrInvalidResponse, ep.ID)
	}
	return list, nil
}

// unwind flattens nested arrays. Each child becomes an object (non-object
// children are wrapped as {"value": child}) carrying the parent values named
// by carry_keys.
func unwind(steps []collectorpack.UnwindStep, items []any) []any {
	for _, step := range steps {
		var next []any
		for _, parent := range items {
			children, ok := lookupPath(parent, step.Path)
			list, isList := children.([]any)
			if !ok || !isList {
				continue
			}
			for _, child := range list {
				out := map[string]any{}
				if m, isMap := child.(map[string]any); isMap {
					maps.Copy(out, m)
				} else {
					out["value"] = child
				}
				for target, path := range step.CarryKeys {
					if value, found := lookupPath(parent, path); found {
						out[target] = value
					}
				}
				next = append(next, out)
			}
		}
		items = next
	}
	return items
}

// cloneValue deep-copies maps and arrays of the closed value model.
func cloneValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, child := range t {
			out[k] = cloneValue(child)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, child := range t {
			out[i] = cloneValue(child)
		}
		return out
	}
	return v
}
