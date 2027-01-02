// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import "regexp"

// piiRule is one closed scrub_pii pattern. The set is fixed in the engine; a
// pack can only switch scrubbing on, never add a pattern, so no pack can
// smuggle an expensive or over-broad expression into a run. Patterns are
// RE2, so matching stays linear in the input.
type piiRule struct {
	pattern     *regexp.Regexp
	replacement string
}

// piiRules run in order: credential shapes first so a token assignment is
// redacted whole before the email, hex, or phone rules see its parts.
var piiRules = []piiRule{
	{regexp.MustCompile(`(?i)\bBearer\s+\S+`), "[REDACTED_TOKEN]"},
	{regexp.MustCompile(`(?i)\bToken\s+token=\S+`), "[REDACTED_TOKEN]"},
	{regexp.MustCompile(`(?i)\b(password|passwd|secret|api[_-]?key|token|routing_key|integration_key)\s*[:=]\s*\S+`), "${1}=[REDACTED]"},
	{regexp.MustCompile(`whsec_[A-Za-z0-9_-]{12,}`), "[REDACTED_SECRET]"},
	{regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`), "[REDACTED_EMAIL]"},
	{regexp.MustCompile(`\b(?:[0-9a-f]{32,}|[0-9A-F]{32,})\b`), "[REDACTED_HEX]"},
	{regexp.MustCompile(`\+[1-9]\d{0,2}(?:[\s.-]?\d{1,4}){2,5}\b`), "[REDACTED_PHONE]"},
	{regexp.MustCompile(`(?:\(\d{3}\)\s?|\b\d{3}[\s.-])\d{3}[\s.-]\d{4}\b`), "[REDACTED_PHONE]"},
}

// scrubPII replaces emails, phone numbers, credential assignments, bearer
// and PagerDuty token strings, webhook secrets, and long hex runs.
func scrubPII(s string) string {
	for _, rule := range piiRules {
		s = rule.pattern.ReplaceAllString(s, rule.replacement)
	}
	return s
}
