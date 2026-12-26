// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package python

import "strings"

// pipPerRequirementOptions lists the pip per-requirement flags that may trail
// a requirement on the same logical line (especially after backslash line
// continuations produced by `pip-compile --generate-hashes` or `uv pip compile
// --generate-hashes`). They are installer metadata, not part of the PEP 440
// version specifier or PEP 508 environment marker (#12883).
var pipPerRequirementOptions = []string{
	"--hash",
	"--global-option",
	"--install-option",
	"--config-settings",
	"--no-binary",
	"--only-binary",
	"-C",
}

// StripTrailingPipOptions removes whitespace-separated per-requirement pip
// options (and everything after the first such option on the logical line)
// while respecting single- and double-quoted marker literals (#12883).
func StripTrailingPipOptions(line string) string {
	var quote byte
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(line) {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			continue
		}
		if i > 0 && (line[i-1] == ' ' || line[i-1] == '\t') && hasPipOptionPrefix(line[i:]) {
			return strings.TrimSpace(line[:i])
		}
	}
	return line
}

// SanitizePipRequirementSpecifier strips trailing pip per-requirement options
// from both uncollapsed requirement text (whitespace-separated flags including
// `-C`, bare flags, and `--opt value`) and legacy space-collapsed specifier
// values emitted by earlier parser runs (such as `==51.0.1--hash=sha256:...`,
// `==51.0.1--hashsha256:...`, or `==0.34.0-C--build-option=...`) (#12883).
func SanitizePipRequirementSpecifier(raw string) string {
	cleaned := StripTrailingPipOptions(raw)
	cut := len(cleaned)
	for _, opt := range pipPerRequirementOptions {
		if strings.HasPrefix(opt, "--") {
			if idx := indexOutsideQuotes(cleaned, opt); idx >= 0 && idx < cut {
				cut = idx
			}
			continue
		}
		for _, needle := range []string{opt + "=", opt + "--"} {
			if idx := indexOutsideQuotes(cleaned, needle); idx >= 0 && idx < cut {
				cut = idx
			}
		}
		if strings.HasSuffix(cleaned, opt) {
			suffixIdx := len(cleaned) - len(opt)
			if suffixIdx < cut && indexOutsideQuotes(cleaned[suffixIdx:], opt) == 0 {
				cut = suffixIdx
			}
		}
	}
	if cut == len(cleaned) {
		return cleaned
	}
	return strings.TrimSpace(cleaned[:cut])
}

func indexOutsideQuotes(s, needle string) int {
	var quote byte
	for i := 0; i <= len(s)-len(needle); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			continue
		}
		if strings.HasPrefix(s[i:], needle) {
			return i
		}
	}
	return -1
}

func hasPipOptionPrefix(rest string) bool {
	for _, opt := range pipPerRequirementOptions {
		if !strings.HasPrefix(rest, opt) {
			continue
		}
		if len(rest) == len(opt) {
			return true
		}
		next := rest[len(opt)]
		if next == '=' || next == ' ' || next == '\t' {
			return true
		}
	}
	return false
}
