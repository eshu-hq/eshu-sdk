// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package rowvalue

import (
	"fmt"
	"slices"
)

// StringVal safely extracts a string from a map value. A missing key or a nil
// yields "". A present value of some other type is rendered with %v rather
// than discarded, because a driver returning a number where a string was
// expected still carries the value the caller asked for.
func StringVal(row map[string]any, key string) string {
	v, ok := row[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return fmt.Sprintf("%v", v)
	}
	return s
}

// BoolVal safely extracts a bool from a map value. A missing key, a nil, or a
// non-bool value yields false.
func BoolVal(row map[string]any, key string) bool {
	v, ok := row[key]
	if !ok || v == nil {
		return false
	}
	b, ok := v.(bool)
	if !ok {
		return false
	}
	return b
}

// IntVal safely extracts an int from a map value. It accepts the three numeric
// shapes a graph driver actually returns -- int64 over Bolt, int from an
// in-process fake, float64 after a JSON round trip -- and yields 0 for a
// missing key, a nil, or any other type.
func IntVal(row map[string]any, key string) int {
	v, ok := row[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case int64:
		return int(n)
	case int:
		return n
	case float64:
		return int(n)
	default:
		return 0
	}
}

// StringSliceVal safely extracts a []string from a map value. It accepts an
// already-typed []string and the []any a driver hands back for a list column,
// skipping any element of that list which is not a string. A missing key, a
// nil, or any other type yields nil.
func StringSliceVal(row map[string]any, key string) []string {
	v, ok := row[key]
	if !ok || v == nil {
		return nil
	}
	switch s := v.(type) {
	case []string:
		return slices.Clone(s)
	case []any:
		result := make([]string, 0, len(s))
		for _, item := range s {
			if str, ok := item.(string); ok {
				result = append(result, str)
			}
		}
		return result
	default:
		return nil
	}
}

// FloatVal reads key from row as a float64, coercing the numeric types a graph
// or SQL driver may hand back. A missing key, a nil value, or a non-numeric
// value yields 0 rather than an error: callers use it for scoring and
// thresholds where absence and zero are the same decision.
func FloatVal(row map[string]any, key string) float64 {
	v, ok := row[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		return 0
	}
}
