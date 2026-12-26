// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package redact

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector/marker"
)

// Prefix identifies the persisted keyed redaction marker format.
const Prefix = marker.Prefix

// Key is deployment-scoped secret material used to produce redaction markers.
// It aliases marker.Key so callers share one Go type identity across packages.
type Key = marker.Key

// Value is a redaction result that replaces a sensitive scalar without
// retaining raw secret material. It aliases marker.Value directly.
type Value = marker.Value

// NewKey constructs a redaction key from deployment-scoped secret material.
// Blank key material is rejected.
func NewKey(material []byte) (Key, error) {
	return marker.NewKey(material)
}

// String turns sensitive string bytes into a deterministic keyed marker.
func String(raw string, reason string, source string, key Key) Value {
	return marker.String(raw, reason, source, key)
}

// Bytes turns sensitive bytes into a deterministic keyed marker.
func Bytes(raw []byte, reason string, source string, key Key) Value {
	return marker.Bytes(raw, reason, source, key)
}

// Scalar redacts a sensitive scalar into a deterministic non-secret marker.
//
// Supported scalar inputs are nil (including typed-nil pointers implementing
// encoding.TextMarshaler), strings, bytes, booleans, integers, unsigned
// integers, floats, json.Number, and values implementing encoding.TextMarshaler.
// Unsupported values still produce a marker from a fixed "unsupported" token
// and context without serializing the value, so accidental structs, slices, or
// maps never leak raw material.
func Scalar(raw any, reason string, source string, key Key) Value {
	encoded, ok := scalarBytes(raw)
	if !ok {
		encoded = []byte("unsupported")
	}
	return Bytes(encoded, reason, source, key)
}

// IsRedactedValue reports whether v is the JSON round-trip shape of a Value
// produced by String, Bytes, or Scalar: a map[string]any carrying string
// "marker" (prefixed with Prefix), "reason", and "source" fields.
//
// The check is deliberately shape-based rather than a string prefix match, so
// bare marker or fingerprint strings persisted directly into fingerprint keys
// return false.
func IsRedactedValue(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	mk, ok := m["marker"].(string)
	if !ok || !strings.HasPrefix(mk, Prefix) {
		return false
	}
	if _, ok := m["reason"].(string); !ok {
		return false
	}
	if _, ok := m["source"].(string); !ok {
		return false
	}
	return true
}

// Fingerprint returns "sha256:<hex>" of trimmed value, or "" when value is
// empty or whitespace-only.
func Fingerprint(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(trimmed))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// FingerprintJoined returns "sha256:<hex>" over raw values joined with "\x00"
// when at least one part is non-blank, or "" when no parts are supplied or
// every part is blank. Preserving raw part bytes across the NUL separator keeps
// positional boundaries distinct (for example ("a", "b") != ("ab", "")).
func FingerprintJoined(values ...string) string {
	hasNonBlank := false
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			hasNonBlank = true
			break
		}
	}
	if !hasNonBlank {
		return ""
	}
	sum := sha256.Sum256([]byte(strings.Join(values, "\x00")))
	return "sha256:" + hex.EncodeToString(sum[:])
}

type textMarshaler interface {
	MarshalText() ([]byte, error)
}

func scalarBytes(raw any) ([]byte, bool) {
	switch typed := raw.(type) {
	case nil:
		return []byte(""), true
	case string:
		return []byte(typed), true
	case []byte:
		return typed, true
	case bool:
		return []byte(strconv.FormatBool(typed)), true
	case int:
		return []byte(strconv.FormatInt(int64(typed), 10)), true
	case int8:
		return []byte(strconv.FormatInt(int64(typed), 10)), true
	case int16:
		return []byte(strconv.FormatInt(int64(typed), 10)), true
	case int32:
		return []byte(strconv.FormatInt(int64(typed), 10)), true
	case int64:
		return []byte(strconv.FormatInt(typed, 10)), true
	case uint:
		return []byte(strconv.FormatUint(uint64(typed), 10)), true
	case uint8:
		return []byte(strconv.FormatUint(uint64(typed), 10)), true
	case uint16:
		return []byte(strconv.FormatUint(uint64(typed), 10)), true
	case uint32:
		return []byte(strconv.FormatUint(uint64(typed), 10)), true
	case uint64:
		return []byte(strconv.FormatUint(typed, 10)), true
	case float32:
		if math.IsNaN(float64(typed)) {
			return []byte("NaN"), true
		}
		return []byte(strconv.FormatFloat(float64(typed), 'g', -1, 32)), true
	case float64:
		if math.IsNaN(typed) {
			return []byte("NaN"), true
		}
		return []byte(strconv.FormatFloat(typed, 'g', -1, 64)), true
	case json.Number:
		return []byte(typed.String()), true
	case textMarshaler:
		if rv := reflect.ValueOf(typed); rv.Kind() == reflect.Pointer && rv.IsNil() {
			return []byte(""), true
		}
		encoded, err := typed.MarshalText()
		return encoded, err == nil
	default:
		return nil, false
	}
}
