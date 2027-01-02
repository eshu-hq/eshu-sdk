// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package engine

import (
	"net/url"
	"strings"
)

// linkValue is one RFC 8288 link-value: a target and its parameters.
type linkValue struct {
	target string
	params map[string]string
}

// nextLink returns the first rel="next" target across Link header values.
// With requireResults, only links carrying results="true" (the Sentry
// convention) count.
func nextLink(values []string, requireResults bool) (*url.URL, bool) {
	for _, value := range values {
		for _, link := range parseLinks(value) {
			if !hasToken(link.params["rel"], "next") {
				continue
			}
			if requireResults && link.params["results"] != "true" {
				continue
			}
			target, err := url.Parse(link.target)
			if err != nil {
				continue
			}
			return target, true
		}
	}
	return nil, false
}

func hasToken(list, token string) bool {
	for field := range strings.FieldsSeq(list) {
		if strings.EqualFold(field, token) {
			return true
		}
	}
	return false
}

// parseLinks parses a Link header value. Malformed trailing text ends the
// parse; links already read are kept.
func parseLinks(s string) []linkValue {
	var out []linkValue
	for {
		s = strings.TrimLeft(s, " \t,")
		end := strings.IndexByte(s, '>')
		if !strings.HasPrefix(s, "<") || end < 0 {
			return out
		}
		link := linkValue{target: s[1:end], params: map[string]string{}}
		s = parseParams(s[end+1:], link.params)
		out = append(out, link)
	}
}

// parseParams reads ;name=value pairs (quoted or token values) and returns
// the unread remainder.
func parseParams(s string, params map[string]string) string {
	for {
		s = strings.TrimLeft(s, " \t")
		if !strings.HasPrefix(s, ";") {
			return s
		}
		s = strings.TrimLeft(s[1:], " \t")
		i := strings.IndexAny(s, "=;,")
		if i < 0 {
			params[strings.ToLower(strings.TrimSpace(s))] = ""
			return ""
		}
		name := strings.ToLower(strings.TrimSpace(s[:i]))
		if s[i] != '=' {
			params[name] = ""
			s = s[i:]
			continue
		}
		s = strings.TrimLeft(s[i+1:], " \t")
		var value string
		if strings.HasPrefix(s, `"`) {
			j := strings.IndexByte(s[1:], '"')
			if j < 0 {
				params[name] = s[1:]
				return ""
			}
			value, s = s[1:1+j], s[j+2:]
		} else {
			j := strings.IndexAny(s, ";,")
			if j < 0 {
				j = len(s)
			}
			value, s = strings.TrimSpace(s[:j]), s[j:]
		}
		params[name] = value
	}
}
