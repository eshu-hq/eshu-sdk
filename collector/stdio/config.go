// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stdio

import (
	"encoding/json"
	"fmt"
	"strings"
)

// lookup walks keys through nested objects. found is false when a key is
// absent or an intermediate node is absent; a present non-object intermediate
// node, including an explicit null, is an error, so a mistyped parent fails
// closed instead of selecting a default.
func lookup(config map[string]any, keys []string) (value any, found bool, err error) {
	var current any = config
	for _, key := range keys {
		node, ok := current.(map[string]any)
		if !ok {
			// A present intermediate that is not an object, including an
			// explicit null, fails closed: only an absent key selects the
			// default (the not-found return below).
			return nil, true, fmt.Errorf("config %q must be an object", strings.Join(keys, "."))
		}
		current, ok = node[key]
		if !ok {
			return nil, false, nil
		}
	}
	return current, true, nil
}

// OptionalString reads a string at the nested key path. It returns the value
// and whether the key was present; present with another type is an error. An
// explicit null is present and fails closed.
func OptionalString(config map[string]any, keys ...string) (string, bool, error) {
	value, found, err := lookup(config, keys)
	if err != nil {
		return "", true, err
	}
	if !found {
		return "", false, nil
	}
	s, ok := value.(string)
	if !ok {
		return "", true, fmt.Errorf("config %q must be a string", strings.Join(keys, "."))
	}
	return s, true, nil
}

// OptionalBool reads a boolean at the nested key path with the semantics of
// OptionalString.
func OptionalBool(config map[string]any, keys ...string) (bool, bool, error) {
	value, found, err := lookup(config, keys)
	if err != nil {
		return false, true, err
	}
	if !found {
		return false, false, nil
	}
	b, ok := value.(bool)
	if !ok {
		return false, true, fmt.Errorf("config %q must be a boolean", strings.Join(keys, "."))
	}
	return b, true, nil
}

// OptionalNumber reads a positive integer at the nested key path. It accepts a
// float64 (encoding/json into any) or a json.Number (the command runner), and
// rejects zero, negatives, fractions, and values that overflow int.
func OptionalNumber(config map[string]any, keys ...string) (int, bool, error) {
	value, found, err := lookup(config, keys)
	if err != nil {
		return 0, true, err
	}
	if !found {
		return 0, false, nil
	}
	path := strings.Join(keys, ".")
	var number float64
	switch typed := value.(type) {
	case float64:
		number = typed
	case json.Number:
		parsed, parseErr := typed.Float64()
		if parseErr != nil {
			return 0, true, fmt.Errorf("config %q must be a number", path)
		}
		number = parsed
	default:
		return 0, true, fmt.Errorf("config %q must be a number", path)
	}
	// The int32 ceiling keeps the value inside int on every platform.
	if number != float64(int64(number)) || number <= 0 || number > 1<<31-1 {
		return 0, true, fmt.Errorf("config %q must be a positive integer", path)
	}
	return int(number), true, nil
}

// OptionalStringSlice reads a list of strings at the nested key path. It
// accepts a JSON array of strings, a []string, or one comma-separated string.
// Items are trimmed and blank items dropped. An absent key returns nil.
func OptionalStringSlice(config map[string]any, keys ...string) ([]string, error) {
	value, found, err := lookup(config, keys)
	if err != nil || !found {
		return nil, err
	}
	path := strings.Join(keys, ".")
	var items []string
	switch typed := value.(type) {
	case string:
		items = strings.Split(typed, ",")
	case []string:
		items = typed
	case []any:
		items = make([]string, 0, len(typed))
		for i, item := range typed {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("config %s[%d] must be a string", path, i)
			}
			items = append(items, s)
		}
	default:
		return nil, fmt.Errorf("config %q must be an array of strings", path)
	}
	var out []string
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out, nil
}

// LimitField binds one key of the "limits" block to the int it overrides.
type LimitField struct {
	// Key is the key under "limits", for example "maxRecordsPerClaim".
	Key string
	// Target receives the configured value when the key is present.
	Target *int
}

// OptionalLimits applies the optional "limits" block of config to fields. A
// missing block or key leaves the target at its default; a malformed value,
// an explicit null block, or a nil Target fails closed. The collector owns the limits type and its defaults; this
// owns only the walk.
func OptionalLimits(config map[string]any, fields ...LimitField) error {
	for _, field := range fields {
		if field.Target == nil {
			return fmt.Errorf("limit %q has no target", field.Key)
		}
		value, present, err := OptionalNumber(config, "limits", field.Key)
		if err != nil {
			return err
		}
		if present {
			*field.Target = value
		}
	}
	return nil
}
