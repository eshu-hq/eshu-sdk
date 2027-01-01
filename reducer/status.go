// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"fmt"
	"strings"
)

// Validate checks the status class, the failure class on failure records, and
// that every counter is non-negative.
func (s Status) Validate() error {
	switch s.Class {
	case StatusProgress, StatusWarning, StatusFailure, StatusComplete:
	default:
		return fmt.Errorf("%w: unsupported status class %q", ErrInvalidStatus, s.Class)
	}
	if s.Class == StatusFailure && strings.TrimSpace(s.FailureClass) == "" {
		return fmt.Errorf("%w: failure_class is required for failure status", ErrInvalidStatus)
	}
	if s.FailureClass != "" && (len(s.FailureClass) > maxTextBytes || hasControl(s.FailureClass)) {
		return fmt.Errorf("%w: failure_class must be printable and at most %d bytes", ErrInvalidStatus, maxTextBytes)
	}
	if s.RetryAfterSeconds < 0 || s.WarningCount < 0 || s.IntentCount < 0 || s.LatencyMS < 0 {
		return fmt.Errorf("%w: counts and latency must be >= 0", ErrInvalidStatus)
	}
	return nil
}
