// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package paging

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// CursorVersion is the current wire version encoded in Cursor payloads.
const CursorVersion = 2

// Cursor is the versioned continuation token minted between collector-sdk/v1alpha3
// result pages.
type Cursor struct {
	Version         int             `json:"version"`
	NextPage        int             `json:"next_page"`
	TotalFacts      int             `json:"total_facts"`
	GenerationID    string          `json:"generation_id"`
	ObservedAtNanos int64           `json:"observed_at_nanos,omitempty"`
	FreshnessHint   string          `json:"freshness_hint,omitempty"`
	TrustedDeletion bool            `json:"trusted_deletion,omitempty"`
	Digest          string          `json:"digest"`
	PageSizes       []int           `json:"page_sizes,omitempty"`
	Offset          int             `json:"offset,omitempty"`
	Ext             json.RawMessage `json:"ext,omitempty"`
}

// EncodeCursor validates cursor and encodes it as unpadded URL-safe base64 JSON.
// If cursor.Version is zero it defaults to CursorVersion; any other version
// fails closed with ErrInvalidCursor.
func EncodeCursor(cursor Cursor) (string, error) {
	if cursor.Version == 0 {
		cursor.Version = CursorVersion
	}
	if err := validateCursor(cursor); err != nil {
		return "", err
	}
	raw, err := json.Marshal(cursor)
	if err != nil {
		return "", fmt.Errorf("%w: encode cursor payload", ErrInvalidCursor)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// DecodeCursor strictly decodes and validates a base64 RawURL continuation
// cursor. Unknown fields, trailing JSON tokens, wrong versions, and invalid
// invariants fail closed with ErrInvalidCursor without echoing raw cursor bytes.
func DecodeCursor(raw string) (Cursor, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return Cursor{}, fmt.Errorf("%w: cursor is blank", ErrInvalidCursor)
	}
	decoded, err := base64.RawURLEncoding.DecodeString(trimmed)
	if err != nil {
		return Cursor{}, fmt.Errorf("%w: malformed base64 encoding", ErrInvalidCursor)
	}
	decoder := json.NewDecoder(bytes.NewReader(decoded))
	decoder.DisallowUnknownFields()
	var cursor Cursor
	if err := decoder.Decode(&cursor); err != nil {
		return Cursor{}, fmt.Errorf("%w: malformed cursor payload", ErrInvalidCursor)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return Cursor{}, fmt.Errorf("%w: unexpected trailing cursor data", ErrInvalidCursor)
	}
	if err := validateCursor(cursor); err != nil {
		return Cursor{}, err
	}
	return cursor, nil
}

func validateCursor(cursor Cursor) error {
	if cursor.Version != CursorVersion {
		return fmt.Errorf("%w: unsupported cursor version %d", ErrInvalidCursor, cursor.Version)
	}
	if cursor.NextPage < 1 {
		return fmt.Errorf("%w: next_page must be >= 1", ErrInvalidCursor)
	}
	if cursor.TotalFacts < 1 {
		return fmt.Errorf("%w: total_facts must be >= 1", ErrInvalidCursor)
	}
	if strings.TrimSpace(cursor.GenerationID) == "" {
		return fmt.Errorf("%w: generation_id is required", ErrInvalidCursor)
	}
	if strings.TrimSpace(cursor.Digest) == "" {
		return fmt.Errorf("%w: digest is required", ErrInvalidCursor)
	}
	if cursor.Offset < 0 || cursor.Offset > cursor.TotalFacts {
		return fmt.Errorf("%w: offset %d out of range [0, %d]", ErrInvalidCursor, cursor.Offset, cursor.TotalFacts)
	}
	if len(cursor.PageSizes) > 0 {
		sum := 0
		for i, size := range cursor.PageSizes {
			if size <= 0 {
				return fmt.Errorf("%w: page_sizes[%d] must be positive", ErrInvalidCursor, i)
			}
			if size > cursor.TotalFacts-sum {
				return fmt.Errorf("%w: page_sizes sum exceeds total_facts %d", ErrInvalidCursor, cursor.TotalFacts)
			}
			sum += size
		}
		if sum != cursor.TotalFacts {
			return fmt.Errorf("%w: page_sizes sum %d does not match total_facts %d", ErrInvalidCursor, sum, cursor.TotalFacts)
		}
		if cursor.NextPage >= len(cursor.PageSizes) {
			return fmt.Errorf("%w: next_page %d out of range for %d pages", ErrInvalidCursor, cursor.NextPage, len(cursor.PageSizes))
		}
	}
	return nil
}
