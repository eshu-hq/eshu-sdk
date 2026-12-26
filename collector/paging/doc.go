// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package paging implements versioned collector-sdk/v1alpha3 result pagination,
// canonical fact ordering, payload-inclusive page digests, and strict
// continuation cursor codecs for out-of-tree collectors.
//
// Collectors that collect more facts than fit one bounded stdout write call
// PaginateResult (or SplitFactsWithLimit / SplitFactsWithBounds together with
// EncodeCursor / DecodeCursor) to emit deterministic, standalone-valid
// collector.Result pages that resume cleanly across host continuation calls.
//
// This package imports only the Go standard library and
// github.com/eshu-hq/eshu-sdk/collector.
package paging
