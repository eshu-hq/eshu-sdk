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

// DecodeRequest decodes exactly one JSON value from r into v. Unknown fields
// are rejected, and so is any value after the first: a host that writes two
// requests has a protocol bug the collector must not paper over. Errors read
// "decode SDK request: ..." so they match what the collectors printed before.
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
		return errors.New("decode SDK request: trailing JSON value")
	default:
		return fmt.Errorf("decode SDK request trailer: %w", err)
	}
}

// RequireProtocol returns nil when got, trimmed, is one of allowed, and an
// error naming the untrimmed value otherwise.
func RequireProtocol(got string, allowed ...string) error {
	if slices.Contains(allowed, strings.TrimSpace(got)) {
		return nil
	}
	return fmt.Errorf("protocol_version %q is unsupported", got)
}
