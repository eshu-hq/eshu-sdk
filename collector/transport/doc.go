// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package transport provides reusable HTTP, TLS, retry, and bounded failure
// helpers for collector authors.
//
// The helpers execute requests and classify provider failures. Callers own
// source-specific endpoint traversal, redaction, fact emission, workflow
// decisions, and telemetry. This package does not import Eshu core internals.
//
// NewSafeHTTPClient is the opt-in HTTPS client for operator-supplied
// destinations: AllowedHosts is an exact DNS allowlist, redirects are refused,
// ambient proxies are ignored, and SafeDialControl blocks private or reserved
// addresses after DNS resolution. ErrSSRFBlocked is a terminal, non-transient
// failure. Pair it with StatusPolicy.TerminalRedirects so a refused 3xx is a
// terminal failure. ParseRetryAfter remains clamped to MaxRetryAfter;
// JSONRequest MaxRetryAfter can lower that clamp for one call.
package transport
