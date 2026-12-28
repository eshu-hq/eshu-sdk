// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package urlredact

import (
	"net/url"
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector"
)

// SanitizeURL returns raw stripped of credentials so it is safe to record in a
// fact SourceRef.URI or diagnostic log. Unparseable URLs and non-hierarchical
// strings carrying userinfo fail closed to the empty string; other
// non-hierarchical inputs have fragments stripped. Hierarchical URLs drop
// userinfo, strip fragments, and remove every query parameter whose name is
// sensitive per collector.IsSensitiveKeyName or matches common signed-URL
// credential keys.
func SanitizeURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		if CarriesUserinfo(trimmed) {
			return ""
		}
		parsed.Fragment = ""
		parsed.RawFragment = ""
		return parsed.String()
	}
	parsed.User = nil
	parsed.Fragment = ""
	parsed.RawFragment = ""
	query := parsed.Query()
	for key := range query {
		if isSanitizeDropQueryKey(key) {
			query.Del(key)
		}
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

var extraSensitiveQueryKeys = []string{
	"auth",
	"jwt",
	"key",
	"passwd",
	"sig",
	"signature",
	"x-amz-signature",
}

func isSanitizeDropQueryKey(key string) bool {
	if collector.IsSensitiveKeyName(key) {
		return true
	}
	return slices.Contains(extraSensitiveQueryKeys, strings.ToLower(strings.TrimSpace(key)))
}
