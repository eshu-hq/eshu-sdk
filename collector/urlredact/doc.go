// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package urlredact is the shared URL credential-redaction rule collectors and
// hosts read instead of each carrying a private sanitizer.
//
// Query removes the value of every query-string pair whose name
// collector.IsSensitiveKeyName flags, keeping names, order, and the original
// separator bytes so an endpoint stays readable. Authority and CarriesUserinfo
// answer where userinfo hides when a URL is not hierarchical: url.Parse only
// surfaces userinfo inside an authority, and a value only has an authority
// after "//", so `svc:PASSWORD@h.internal:5432/tool` parses with User nil and
// the password in Opaque. ParseErrorReason keeps parse-failure messages free of
// the input, because net/url quotes the offending value inside nested errors.
//
// The escape helpers (DecodedByteAt, DecodedEscapeBefore, IndexBoundary,
// IndexBoundaryBySpelling, Decode) read a structural separator through exactly
// one layer of percent-encoding, so "?redirect_uri=%2Fcb%3Faccess_token%3D..."
// is the same credential as its literal spelling. BoundaryDepth names the two
// depths a scan can read at.
//
// Userinfo is read the way net/url reads it: only inside an authority. A value
// such as "svc:/user:PW@h.internal/x" or "svc:///user:PW@h/x" has an empty
// authority and carries the text in its path, so CarriesUserinfo reports false.
// That boundary is deliberate and shared with Eshu core's urlredact, which owns
// the rule: an "@" after the first "/" is left alone so a purl such as
// "pkg:npm/lodash@4.17.21" is not flagged. Any change to it lands in core first
// and moves the copies together (this package, eshu-cli, and the mirror in
// collector/validation.go).
//
// The package makes no judgement about what a value looks like: there is no
// entropy check and no secret-pattern list. It asks the shared name predicate
// about the left half of a pair, exactly as every other redaction walk does.
//
// It was hoisted from eshu-cli internal/urlredact, itself a freeze copy of the
// Eshu core package of the same name, so the dependency on
// collector.IsSensitiveKeyName points inward and wirecontract stays standard
// library only. The prose scanner (FreeText) and its shared boundary corpus
// stay in core, which owns the report-bundle domain.
package urlredact
