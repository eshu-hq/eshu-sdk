// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package lineending

import "bytes"

// NormalizeLineEndings returns source with every carriage return rewritten to
// '\n', but ONLY when source contains no '\n' at all. Any source that already
// carries a newline is returned as the caller's own slice, untouched.
//
// Why this exists (issue #6306). A classic-Mac file separates lines with a
// lone '\r' and carries no '\n' anywhere. Normalizing once at the read
// boundary fixes line numbering for tree-sitter, bufio.ScanLines, and regex
// scanners without perturbing LF or CRLF files or shifting byte offsets.
//
// Two consequences callers depend on:
//
//   - Any source containing '\n' (every LF and CRLF file) is returned as the
//     SAME slice.
//   - The caller's slice is never mutated; the bare-CR rewrite allocates a copy.
func NormalizeLineEndings(source []byte) []byte {
	// Test for '\n' first, not '\r'. Nearly every real file has a newline
	// within its first line, so this returns after a few dozen bytes; probing
	// for '\r' first would scan an entire LF-only file to prove a negative.
	if bytes.IndexByte(source, '\n') >= 0 {
		return source
	}
	first := bytes.IndexByte(source, '\r')
	if first < 0 {
		return source
	}
	return rewriteCarriageReturns(source, first)
}

// rewriteCarriageReturns copies source and replaces every '\r' from first
// onward with '\n'. It is only reached for a source with no '\n' anywhere, so
// there is no CRLF pair to preserve and every '\r' is a line separator. first
// is the offset of the leading '\r', so the prefix before it needs no scan.
func rewriteCarriageReturns(source []byte, first int) []byte {
	normalized := make([]byte, len(source))
	copy(normalized, source)
	for index := first; index < len(normalized); index++ {
		if normalized[index] == '\r' {
			normalized[index] = '\n'
		}
	}
	return normalized
}
