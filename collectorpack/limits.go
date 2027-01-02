// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import (
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector"
)

// APIVersion is the only accepted api_version.
const APIVersion = "collector-pack/v1"

// Hard caps. A pack's own Limits may lower the first group but never raise
// them; the second group is structural and not overridable. Changing a cap is
// a contract change.
const (
	HardMaxPages             = 1000
	HardMaxFacts             = 100000
	HardMinResponseBytes     = 1024
	HardMaxResponseBytes     = 32 * 1024 * 1024
	HardMaxRetryAfterSeconds = 300
	HardMaxFanoutConcurrency = 16
	HardMaxEndpoints         = 32

	HardMaxMappings       = 64
	HardMaxFanoutItems    = 10000
	HardMaxRetries        = 5
	HardMaxTransformChain = 16
	HardMaxFields         = 64
	HardMaxLookupEntries  = 10000
	HardMaxDegradeRules   = 16
	HardMaxUnwindDepth    = 2
	HardMaxTextLength     = 512
	HardMaxPathSegments   = 12
	HardMaxPredicateDepth = 6
	// HardMaxQueryParams bounds one endpoint's query list and each repeated
	// parameter's values.
	HardMaxQueryParams = 32
	// HardMaxHeaders bounds default_headers and auth headers.
	HardMaxHeaders = 8

	DefaultDeadlineRatio = 0.80
	MaxDeadlineRatio     = 0.95
)

// DefaultSchemaVersion is the mapping schema_version applied when omitted.
const DefaultSchemaVersion = "1.0.0"

// Normalized returns a copy of p with documented defaults applied: auth type
// none, method GET, format json, items_mode array, pagination mode none,
// start_page 1 for page pagination, fan-out deadline_ratio 0.80, mapping
// schema_version 1.0.0 and source_confidence reported, and lowercase, sorted,
// de-duplicated allowed_hosts. Digest and Validate both work on the normalized
// copy, so an omitted default and an explicit one are the same pack. The
// result is a deep copy: no map, slice, pointer, or decoded body, literal, or
// default value is shared with the receiver, which is never mutated.
func (p Pack) Normalized() Pack {
	out := p.clone()
	if out.Auth.Type == "" {
		out.Auth.Type = AuthNone
	}
	out.Connection.AllowedHosts = normalizeHosts(out.Connection.AllowedHosts)
	for i := range out.Endpoints {
		out.Endpoints[i] = normalizeEndpoint(out.Endpoints[i])
	}
	for i := range out.Mappings {
		m := &out.Mappings[i]
		if m.SchemaVersion == "" {
			m.SchemaVersion = DefaultSchemaVersion
		}
		if m.SourceConfidence == "" {
			m.SourceConfidence = collector.SourceConfidenceReported
		}
	}
	return out
}

func normalizeEndpoint(ep Endpoint) Endpoint {
	if ep.Method == "" {
		ep.Method = MethodGet
	}
	if ep.Format == "" {
		ep.Format = FormatJSON
	}
	if ep.ItemsMode == "" {
		ep.ItemsMode = ItemsArray
	}
	pg := PaginationSpec{Mode: PaginationNone}
	if ep.Pagination != nil {
		pg = *ep.Pagination
	}
	if pg.Mode == "" {
		pg.Mode = PaginationNone
	}
	if pg.Mode == PaginationPage && pg.StartPage == 0 {
		pg.StartPage = 1
	}
	ep.Pagination = &pg
	if ep.Fanout != nil && ep.Fanout.DeadlineRatio == nil {
		ratio := DefaultDeadlineRatio
		ep.Fanout.DeadlineRatio = &ratio
	}
	return ep
}

func normalizeHosts(hosts []string) []string {
	if hosts == nil {
		return nil
	}
	out := make([]string, 0, len(hosts))
	for _, h := range hosts {
		out = append(out, strings.TrimSuffix(strings.ToLower(strings.TrimSpace(h)), "."))
	}
	slices.Sort(out)
	return slices.Compact(out)
}
