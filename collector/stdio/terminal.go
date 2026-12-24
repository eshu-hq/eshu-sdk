// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package stdio

import (
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector"
)

// DefaultTerminalCause is what TerminalCause returns when no status carries a
// failure class.
const DefaultTerminalCause = "claim-terminal"

// TerminalCause names why a terminal result failed, for the health line: the
// first non-blank Status.FailureClass cut at its first newline, or
// DefaultTerminalCause. A failure class is a bounded token, so the line stays
// free of provider text.
func TerminalCause(result collector.Result) string {
	for _, status := range result.Statuses {
		if strings.TrimSpace(status.FailureClass) != "" {
			return FirstLine(status.FailureClass)
		}
	}
	return DefaultTerminalCause
}

// FirstLine returns message up to, not including, its first newline.
func FirstLine(message string) string {
	if i := strings.IndexByte(message, '\n'); i >= 0 {
		return message[:i]
	}
	return message
}
