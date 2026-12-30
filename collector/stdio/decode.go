// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stdio

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// errTrailingJSONValue marks a second JSON value after the request. It is a
// sentinel so DecodeReason can classify the failure through caller wrapping
// while the wrapped message stays "decode SDK request: trailing JSON value".
var errTrailingJSONValue = errors.New("trailing JSON value")

// DecodeRequest decodes exactly one JSON value from r into v. Unknown fields
// are rejected, and so is any value after the first: a host that writes two
// requests has a protocol bug the collector must not paper over. Errors read
// "decode SDK request:..." so they match what the collectors printed before.
func DecodeRequest(r io.Reader, v any) error {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("decode SDK request: %w", err)
	}
	var trailing any
	err := decoder.Decode(&trailing)
	switch {
	case errors.Is(err, io.EOF):
		return nil
	case err == nil:
		return fmt.Errorf("decode SDK request: %w", errTrailingJSONValue)
	default:
		return fmt.Errorf("decode SDK request trailer: %w", err)
	}
}

// DecodeReason maps a DecodeRequest failure onto a small closed set of
// caller-safe reason strings for health lines and status payloads. It never
// returns any part of err.Error(): encoding/json errors can echo attacker
// controlled field names, map keys, and values, so only the error's
// classification survives. The result is "" for a nil error, otherwise one
// of "malformed JSON", "field has the wrong type", "unknown field", or
// "trailing JSON value". Classification follows wrapped errors (fmt.Errorf
// %w and errors.Join) at any depth.
func DecodeReason(err error) string {
	if err == nil {
		return ""
	}
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return "malformed JSON"
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return "field has the wrong type"
	}
	if hasUnknownFieldCause(err) {
		return "unknown field"
	}
	if errors.Is(err, errTrailingJSONValue) {
		return "trailing JSON value"
	}
	return "malformed JSON"
}

// hasUnknownFieldCause reports whether any layer of err's full unwrap tree
// is encoding/json's unknown-field error. That error is an untyped value
// whose message starts with "json: unknown field" and quotes the field
// name, so it can only be recognized by prefix, and the matched text is
// never surfaced. The walk follows both Unwrap() error and
// Unwrap() []error (errors.Join) and is breadth-capped so a cyclic or
// pathological error tree terminates.
func hasUnknownFieldCause(err error) bool {
	const maxLayers = 256
	pending := []error{err}
	for layers := 0; len(pending) > 0 && layers < maxLayers; layers++ {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if current == nil {
			continue
		}
		if strings.HasPrefix(current.Error(), "json: unknown field") {
			return true
		}
		if multi, ok := current.(interface{ Unwrap() []error }); ok {
			pending = append(pending, multi.Unwrap()...)
		}
		if single, ok := current.(interface{ Unwrap() error }); ok {
			pending = append(pending, single.Unwrap())
		}
	}
	return false
}

// RequireProtocol returns nil when got, trimmed, is one of allowed, and an
// error naming the untrimmed value otherwise.
func RequireProtocol(got string, allowed ...string) error {
	if slices.Contains(allowed, strings.TrimSpace(got)) {
		return nil
	}
	return fmt.Errorf("protocol_version %q is unsupported", got)
}
