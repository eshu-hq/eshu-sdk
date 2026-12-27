// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// versionTerm matches one Terraform version-constraint term: an optional
// operator, an optional "v", one to three numeric components, and optional
// pre-release and build suffixes.
var versionTerm = regexp.MustCompile(`^(=|!=|>=|<=|>|<|~>)?\s*v?(0|[1-9][0-9]*)(?:\.(0|[1-9][0-9]*))?(?:\.(0|[1-9][0-9]*))?(-[0-9a-z-]+(?:\.[0-9a-z-]+)*)?(?:\+[0-9a-z-]+(?:\.[0-9a-z-]+)*)?$`)

// ParseMajorVersion extracts the single provider major version that a version
// or version constraint pins. It returns (major, true) only when every
// version the input admits shares one major: "5.100.0", "v6.2.0", "= 5.1.0",
// "~> 5.0" and ">= 5.0, < 6.0" all yield (5, true). Open ranges (">= 5.0"),
// ranges that cross a major ("~> 5", ">= 5.0, < 7.0"), empty, contradictory
// and malformed input yield (0, false).
func ParseMajorVersion(versionOrConstraint string) (int, bool) {
	input := strings.ToLower(strings.TrimSpace(versionOrConstraint))
	if input == "" {
		return 0, false
	}
	lo, hi := 0, math.MaxInt
	for _, term := range strings.Split(input, ",") {
		tlo, thi, ok := majorRange(strings.TrimSpace(term))
		if !ok {
			return 0, false
		}
		lo, hi = max(lo, tlo), min(hi, thi)
	}
	if lo != hi {
		return 0, false
	}
	return lo, true
}

// majorRange returns the inclusive range of majors one constraint term admits.
func majorRange(term string) (lo, hi int, ok bool) {
	m := versionTerm.FindStringSubmatch(term)
	if m == nil {
		return 0, 0, false
	}
	major, err := strconv.Atoi(m[2])
	if err != nil {
		return 0, 0, false
	}
	components := 1
	restZero := true
	for _, part := range m[3:5] {
		if part == "" {
			continue
		}
		components++
		if part != "0" {
			restZero = false
		}
	}
	switch m[1] {
	case "", "=":
		return major, major, true
	case "!=":
		return 0, math.MaxInt, true
	case ">", ">=":
		return major, math.MaxInt, true
	case "<=":
		return 0, major, true
	case "<":
		// "< 6.0.0" excludes all of 6; "< 6.0.0-beta" still admits 6.0.0-alpha.
		if restZero && m[5] == "" {
			if major == 0 {
				return 1, 0, true // admits nothing
			}
			return 0, major - 1, true
		}
		return 0, major, true
	default: // "~>"
		if components == 1 {
			return major, math.MaxInt, true
		}
		return major, major, true
	}
}
