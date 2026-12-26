// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package paging

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector"
)

const (
	// DefaultStdoutLimitBytes is the default host stdout limit for one
	// collector invocation (4 MiB).
	DefaultStdoutLimitBytes int64 = 4 << 20
	// PageEnvelopeHeadroomBytes reserves envelope, claim, generation, and
	// status framing bytes on each paged stdout write (64 KiB).
	PageEnvelopeHeadroomBytes int64 = 64 << 10
	// DefaultMaxPageBytes is the default per-page fact byte ceiling matching
	// collector.PageBoundForStdout(DefaultStdoutLimitBytes).
	DefaultMaxPageBytes int64 = DefaultStdoutLimitBytes - PageEnvelopeHeadroomBytes
	// DefaultMaxResultPages caps how many continuation pages one generation
	// may span by default.
	DefaultMaxResultPages = 64
	// FailureClassPageBudgetExceeded is the canonical failure class collectors
	// report when a generation exceeds its configured page budget.
	FailureClassPageBudgetExceeded = "page-budget-exceeded"
)

var (
	// ErrPageLimitExceeded reports a fact set whose paged partition exceeds MaxPages.
	ErrPageLimitExceeded = errors.New("result exceeds maximum page budget")
	// ErrInvalidCursor reports a malformed, unknown-version, or mismatched continuation cursor.
	ErrInvalidCursor = errors.New("invalid continuation cursor")
	// ErrDigestMismatch reports that re-collected facts changed between continuation pages.
	ErrDigestMismatch = errors.New("re-collected facts digest mismatch")
)

// Options configures PaginateResult.
type Options struct {
	// ProtocolVersion overrides result.ProtocolVersion when non-blank. When
	// both are blank it defaults to collector.ProtocolVersionV1Alpha3.
	ProtocolVersion string
	// Continuation carries the host's resume cursor on continuation calls.
	Continuation *collector.PageContinuation
	// MaxPageBytes bounds wire bytes per page; non-positive values default to
	// DefaultMaxPageBytes.
	MaxPageBytes int64
	// MaxPages bounds total pages per generation; non-positive values default
	// to DefaultMaxResultPages.
	MaxPages int
	// MaxPageFacts optionally caps facts per page in addition to MaxPageBytes.
	// Non-positive values leave fact count unbounded beyond MaxPageBytes.
	MaxPageFacts int
	// GenerationID, ObservedAt, FreshnessHint, and TrustedDeletion override
	// result.Generation fields on page 0 when set. On continuation calls the
	// generation metadata pinned in the cursor is restored verbatim.
	GenerationID    string
	ObservedAt      time.Time
	FreshnessHint   string
	TrustedDeletion bool
	// Ext carries optional collector-specific JSON pins inside minted cursors.
	Ext json.RawMessage
	// StatusBuilder optionally constructs each emitted page's Status slice.
	// When nil, a standalone-valid default preserves base statuses, updates
	// StatusComplete fact counts to the page fact count, and ensures partial
	// pages always carry a partial or warning status.
	StatusBuilder func(state collector.ResultState, pageFacts []collector.Fact, baseStatuses []collector.Status) []collector.Status
}

// CanonicalFactOrder returns a new slice of facts sorted deterministically by
// (Kind, StableKey, wire JSON) without mutating the input slice.
func CanonicalFactOrder(facts []collector.Fact) []collector.Fact {
	if len(facts) == 0 {
		return nil
	}
	ordered := make([]collector.Fact, len(facts))
	copy(ordered, facts)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Kind != ordered[j].Kind {
			return ordered[i].Kind < ordered[j].Kind
		}
		return ordered[i].StableKey < ordered[j].StableKey
	})

	// Marshal wire JSON only for adjacent runs tied on (Kind, StableKey).
	for start := 0; start < len(ordered); {
		end := start + 1
		for end < len(ordered) &&
			ordered[end].Kind == ordered[start].Kind &&
			ordered[end].StableKey == ordered[start].StableKey {
			end++
		}
		if end-start > 1 {
			sortFactTieRun(ordered[start:end])
		}
		start = end
	}
	return ordered
}

func sortFactTieRun(run []collector.Fact) {
	type tiedFact struct {
		fact collector.Fact
		wire string
	}
	items := make([]tiedFact, len(run))
	for i, fact := range run {
		var wire string
		if raw, err := json.Marshal(fact); err == nil {
			wire = string(raw)
		}
		items[i] = tiedFact{fact: fact, wire: wire}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].wire < items[j].wire
	})
	for i := range items {
		run[i] = items[i].fact
	}
}

// PageDigest computes a payload-inclusive SHA-256 digest ("sha256:<hex>") over
// facts in canonical order, hashing each fact's kind, stable key, and canonical
// payload JSON. Any payload marshal failure fails closed.
func PageDigest(facts []collector.Fact) (string, error) {
	return pageDigestOrdered(CanonicalFactOrder(facts))
}

func pageDigestOrdered(ordered []collector.Fact) (string, error) {
	hasher := sha256.New()
	writeDigestField(hasher, []byte("collector.paging.digest.v2"))
	var countBuf [8]byte
	binary.BigEndian.PutUint64(countBuf[:], uint64(len(ordered)))
	_, _ = hasher.Write(countBuf[:])
	for _, fact := range ordered {
		payloadJSON, err := json.Marshal(fact.Payload)
		if err != nil {
			return "", fmt.Errorf("marshal payload for fact %q stable key %q: %w", fact.Kind, fact.StableKey, err)
		}
		writeDigestField(hasher, []byte(fact.Kind))
		writeDigestField(hasher, []byte(fact.StableKey))
		writeDigestField(hasher, payloadJSON)
	}
	return "sha256:" + hex.EncodeToString(hasher.Sum(nil)), nil
}

func writeDigestField(w interface{ Write([]byte) (int, error) }, data []byte) {
	var lenBuf [8]byte
	binary.BigEndian.PutUint64(lenBuf[:], uint64(len(data)))
	_, _ = w.Write(lenBuf[:])
	_, _ = w.Write(data)
}

// SplitFactsWithLimit delegates byte-bounded partitioning to collector.SplitFacts
// and enforces a maximum page count (defaulting non-positive maxPages to
// DefaultMaxResultPages). Exceeding maxPages fails closed with ErrPageLimitExceeded.
func SplitFactsWithLimit(facts []collector.Fact, maxPageBytes int64, maxPages int) ([][]collector.Fact, error) {
	if maxPages <= 0 {
		maxPages = DefaultMaxResultPages
	}
	pages, err := collector.SplitFacts(facts, maxPageBytes)
	if err != nil {
		return nil, err
	}
	if len(pages) > maxPages {
		return nil, fmt.Errorf("%w: %d pages exceeds limit %d", ErrPageLimitExceeded, len(pages), maxPages)
	}
	return pages, nil
}

// SplitFactsWithBounds partitions facts respecting both maxPageBytes and an
// optional per-page fact ceiling (maxPageFacts > 0), then enforces maxPages.
// When maxPageFacts <= 0 it delegates directly to SplitFactsWithLimit.
func SplitFactsWithBounds(facts []collector.Fact, maxPageBytes int64, maxPages int, maxPageFacts int) ([][]collector.Fact, error) {
	if maxPageFacts <= 0 {
		return SplitFactsWithLimit(facts, maxPageBytes, maxPages)
	}
	if maxPages <= 0 {
		maxPages = DefaultMaxResultPages
	}
	if len(facts) == 0 || maxPageBytes <= 0 {
		return collector.SplitFacts(facts, maxPageBytes)
	}
	pages := make([][]collector.Fact, 0, 1)
	var current []collector.Fact
	var currentBytes int64
	flush := func() {
		if len(current) > 0 {
			pages = append(pages, current)
			current = nil
			currentBytes = 0
		}
	}
	for _, fact := range facts {
		size, err := collector.FactWireBytes(fact)
		if err != nil {
			// Delegate to collector.SplitFacts so ValidationError and ErrInvalidPayload match identically.
			return collector.SplitFacts([]collector.Fact{fact}, maxPageBytes)
		}
		if int64(size) > maxPageBytes {
			// Delegate to collector.SplitFacts so ErrPageBoundExceeded and message format match identically.
			return collector.SplitFacts([]collector.Fact{fact}, maxPageBytes)
		}
		if len(current) > 0 && (currentBytes+int64(size) > maxPageBytes || len(current) >= maxPageFacts) {
			flush()
		}
		current = append(current, fact)
		currentBytes += int64(size)
	}
	flush()
	if len(pages) > maxPages {
		return nil, fmt.Errorf("%w: %d pages exceeds limit %d", ErrPageLimitExceeded, len(pages), maxPages)
	}
	return pages, nil
}

// PaginateResult applies versioned pagination directly to result, stamping
// result.Page when multi-page continuation is required and verifying resume
// cursors, digests, generation pins, and byte ceilings on continuation calls.
func PaginateResult(result collector.Result, opts Options) (collector.Result, error) {
	protocolVersion := strings.TrimSpace(opts.ProtocolVersion)
	if protocolVersion == "" {
		protocolVersion = strings.TrimSpace(result.ProtocolVersion)
	}
	if protocolVersion == "" {
		protocolVersion = collector.ProtocolVersionV1Alpha3
	}
	maxPageBytes := opts.MaxPageBytes
	if maxPageBytes <= 0 {
		maxPageBytes = DefaultMaxPageBytes
	}
	maxPages := opts.MaxPages
	if maxPages <= 0 {
		maxPages = DefaultMaxResultPages
	}

	out := result
	out.ProtocolVersion = protocolVersion
	out.Page = nil

	if opts.Continuation != nil {
		return resumePaginatedResult(out, opts, maxPageBytes, maxPages)
	}
	return firstPaginatedResult(out, opts, maxPageBytes, maxPages)
}

func firstPaginatedResult(out collector.Result, opts Options, maxPageBytes int64, maxPages int) (collector.Result, error) {
	out.Generation = resolveGeneration(out, opts)
	switch out.State {
	case collector.ResultComplete, collector.ResultPartial:
	default:
		return out, nil
	}
	if len(out.Facts) == 0 {
		out.Statuses = buildPageStatuses(out.State, nil, out.Statuses, opts.StatusBuilder)
		return out, nil
	}
	ordered := CanonicalFactOrder(out.Facts)
	pages, err := SplitFactsWithBounds(ordered, maxPageBytes, maxPages, opts.MaxPageFacts)
	if err != nil {
		return collector.Result{}, err
	}
	if len(pages) == 1 {
		out.Facts = pages[0]
		out.Statuses = buildPageStatuses(out.State, out.Facts, out.Statuses, opts.StatusBuilder)
		return out, nil
	}
	if out.ProtocolVersion != collector.ProtocolVersionV1Alpha3 {
		return collector.Result{}, fmt.Errorf("%w: multi-page result (%d pages) requires %s", collector.ErrInvalidPage, len(pages), collector.ProtocolVersionV1Alpha3)
	}
	digest, err := pageDigestOrdered(ordered)
	if err != nil {
		return collector.Result{}, err
	}
	pageSizes := make([]int, len(pages))
	for i, page := range pages {
		pageSizes[i] = len(page)
	}
	var observedAtNanos int64
	if !out.Generation.ObservedAt.IsZero() {
		observedAtNanos = out.Generation.ObservedAt.UTC().UnixNano()
	}
	cursorToken, err := EncodeCursor(Cursor{
		Version:         CursorVersion,
		NextPage:        1,
		TotalFacts:      len(ordered),
		GenerationID:    out.Generation.ID,
		ObservedAtNanos: observedAtNanos,
		FreshnessHint:   out.Generation.FreshnessHint,
		TrustedDeletion: out.Generation.TrustedDeletion,
		Digest:          digest,
		PageSizes:       pageSizes,
		Offset:          len(pages[0]),
		Ext:             opts.Ext,
	})
	if err != nil {
		return collector.Result{}, err
	}
	out.Facts = pages[0]
	out.Page = &collector.ResultPage{
		Cursor:     cursorToken,
		More:       true,
		PageIndex:  0,
		TotalFacts: len(ordered),
	}
	out.Statuses = buildPageStatuses(out.State, out.Facts, out.Statuses, opts.StatusBuilder)
	return out, nil
}

func resumePaginatedResult(out collector.Result, opts Options, maxPageBytes int64, maxPages int) (collector.Result, error) {
	if out.ProtocolVersion != collector.ProtocolVersionV1Alpha3 {
		return collector.Result{}, fmt.Errorf("%w: continuation requires %s", ErrInvalidCursor, collector.ProtocolVersionV1Alpha3)
	}
	switch out.State {
	case collector.ResultComplete, collector.ResultPartial:
	default:
		return collector.Result{}, fmt.Errorf("%w: cannot resume %s result", ErrInvalidCursor, out.State)
	}
	cursor, err := DecodeCursor(opts.Continuation.Cursor)
	if err != nil {
		return collector.Result{}, err
	}
	if len(cursor.PageSizes) == 0 {
		return collector.Result{}, fmt.Errorf("%w: cursor missing page_sizes", ErrInvalidCursor)
	}
	if len(cursor.PageSizes) > maxPages {
		return collector.Result{}, fmt.Errorf("%w: %d pages exceeds limit %d", ErrPageLimitExceeded, len(cursor.PageSizes), maxPages)
	}
	if out.Claim.GenerationID != "" && out.Claim.GenerationID != cursor.GenerationID {
		return collector.Result{}, fmt.Errorf("%w: cursor generation does not match claim generation", ErrInvalidCursor)
	}

	ordered := CanonicalFactOrder(out.Facts)
	digest, err := pageDigestOrdered(ordered)
	if err != nil {
		return collector.Result{}, err
	}
	if len(ordered) != cursor.TotalFacts || digest != cursor.Digest {
		return collector.Result{}, fmt.Errorf("%w: re-collected facts changed between pages", ErrDigestMismatch)
	}

	pageIdx := cursor.NextPage
	if pageIdx < 0 || pageIdx >= len(cursor.PageSizes) {
		return collector.Result{}, fmt.Errorf("%w: next_page %d out of range for %d pages", ErrInvalidCursor, pageIdx, len(cursor.PageSizes))
	}
	start := 0
	for i := 0; i < pageIdx; i++ {
		start += cursor.PageSizes[i]
	}
	end := start + cursor.PageSizes[pageIdx]
	if start < 0 || end < start || end > len(ordered) {
		return collector.Result{}, fmt.Errorf("%w: page slice [%d:%d] out of range for %d facts", ErrInvalidCursor, start, end, len(ordered))
	}
	pageFacts := ordered[start:end]

	// Guard against a lowered maxPageBytes ceiling on resume.
	checked, err := collector.SplitFacts(pageFacts, maxPageBytes)
	if err != nil {
		return collector.Result{}, err
	}
	if len(checked) > 1 {
		return collector.Result{}, fmt.Errorf("%w: resumed page %d exceeds max page bytes %d", collector.ErrPageBoundExceeded, pageIdx, maxPageBytes)
	}

	out.Generation.ID = cursor.GenerationID
	if cursor.ObservedAtNanos != 0 {
		out.Generation.ObservedAt = time.Unix(0, cursor.ObservedAtNanos).UTC()
	}
	out.Generation.FreshnessHint = cursor.FreshnessHint
	out.Generation.TrustedDeletion = cursor.TrustedDeletion
	out.Facts = pageFacts

	more := pageIdx+1 < len(cursor.PageSizes)
	page := &collector.ResultPage{
		More:       more,
		PageIndex:  pageIdx,
		TotalFacts: cursor.TotalFacts,
	}
	if more {
		nextCursor := cursor
		nextCursor.NextPage = pageIdx + 1
		nextCursor.Offset = end
		token, err := EncodeCursor(nextCursor)
		if err != nil {
			return collector.Result{}, err
		}
		page.Cursor = token
	}
	out.Page = page
	out.Statuses = buildPageStatuses(out.State, out.Facts, out.Statuses, opts.StatusBuilder)
	return out, nil
}

func resolveGeneration(result collector.Result, opts Options) collector.Generation {
	gen := result.Generation
	if strings.TrimSpace(opts.GenerationID) != "" {
		gen.ID = opts.GenerationID
	} else if strings.TrimSpace(gen.ID) == "" {
		gen.ID = result.Claim.GenerationID
	}
	if !opts.ObservedAt.IsZero() {
		gen.ObservedAt = opts.ObservedAt
	}
	if opts.FreshnessHint != "" {
		gen.FreshnessHint = opts.FreshnessHint
	}
	if opts.TrustedDeletion {
		gen.TrustedDeletion = true
	}
	return gen
}

func buildPageStatuses(
	state collector.ResultState,
	pageFacts []collector.Fact,
	base []collector.Status,
	builder func(collector.ResultState, []collector.Fact, []collector.Status) []collector.Status,
) []collector.Status {
	cloned := make([]collector.Status, len(base))
	copy(cloned, base)
	if builder != nil {
		return builder(state, pageFacts, cloned)
	}
	if len(cloned) == 0 {
		if state == collector.ResultPartial {
			return []collector.Status{{
				Class:     collector.StatusWarning,
				Partial:   true,
				FactCount: len(pageFacts),
			}}
		}
		return []collector.Status{{
			Class:     collector.StatusComplete,
			FactCount: len(pageFacts),
		}}
	}
	hasPartialOrWarning := false
	for i := range cloned {
		if cloned[i].Class == collector.StatusComplete {
			cloned[i].FactCount = len(pageFacts)
		}
		if cloned[i].Partial || cloned[i].Class == collector.StatusWarning {
			hasPartialOrWarning = true
		}
	}
	if state == collector.ResultPartial && !hasPartialOrWarning {
		cloned = append(cloned, collector.Status{
			Class:     collector.StatusWarning,
			Partial:   true,
			FactCount: len(pageFacts),
		})
	}
	return cloned
}
