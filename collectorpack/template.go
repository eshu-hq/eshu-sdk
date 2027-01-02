// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collectorpack

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Template variables recognized in query values and POST body strings.
const (
	VarWindowStartRFC3339  = "window.start_rfc3339"
	VarWindowEndRFC3339    = "window.end_rfc3339"
	VarWindowStartUnixNano = "window.start_unix_nano"
	VarWindowEndUnixNano   = "window.end_unix_nano"
	VarWindowStartUnix     = "window.start_unix"
	VarWindowEndUnix       = "window.end_unix"
	VarCursor              = "cursor"
	// VarConfigPrefix prefixes {{config.<key>}}.
	VarConfigPrefix = "config."
	// VarItemPrefix prefixes {{item.<param>}} on fan-out endpoints.
	VarItemPrefix = "item."
)

var (
	templatePattern    = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)
	pathParamPattern   = regexp.MustCompile(`\{([a-z][a-z0-9_]{0,63})\}`)
	identPattern       = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	pathIDPattern      = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	pathSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9_@$:-]{1,128}$`)
	windowVars         = []string{
		VarWindowStartRFC3339, VarWindowEndRFC3339, VarWindowStartUnixNano,
		VarWindowEndUnixNano, VarWindowStartUnix, VarWindowEndUnix,
	}
)

// errTemplate is the unexported cause for malformed template text.
var errTemplate = errors.New("malformed template")

// ValidPathID reports whether s is a safe fan-out path parameter value:
// ^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$ and not a dot-only segment. Values that
// fail are skipped by the engine without any HTTP request.
func ValidPathID(s string) bool {
	return pathIDPattern.MatchString(s) && strings.Trim(s, ".") != ""
}

// ValidFieldPath reports whether path is a dotted item path of 1 to
// HardMaxPathSegments segments. Numeric segments index arrays. The empty path
// is not valid here; callers that accept "the item itself" check for "" first.
func ValidFieldPath(path string) bool {
	if path == "" {
		return false
	}
	segments := strings.Split(path, ".")
	if len(segments) > HardMaxPathSegments {
		return false
	}
	for _, s := range segments {
		if !pathSegmentPattern.MatchString(s) {
			return false
		}
	}
	return true
}

// ExpandTemplate replaces every {{expr}} in s with resolve(expr). It fails on
// stray braces or a resolve error. The pack validator and the engine share
// this grammar so a statically valid template always expands.
func ExpandTemplate(s string, resolve func(expr string) (string, error)) (string, error) {
	var b strings.Builder
	last := 0
	for _, loc := range templatePattern.FindAllStringSubmatchIndex(s, -1) {
		if err := checkLiteralText(s[last:loc[0]]); err != nil {
			return "", err
		}
		b.WriteString(s[last:loc[0]])
		value, err := resolve(s[loc[2]:loc[3]])
		if err != nil {
			return "", err
		}
		b.WriteString(value)
		last = loc[1]
	}
	if err := checkLiteralText(s[last:]); err != nil {
		return "", err
	}
	b.WriteString(s[last:])
	return b.String(), nil
}

func checkLiteralText(s string) error {
	if strings.Contains(s, "{{") || strings.Contains(s, "}}") {
		return fmt.Errorf("%w: unbalanced template braces", errTemplate)
	}
	return nil
}

// checkTemplate validates every variable in s. itemParam is the endpoint's
// fan-out param, or "" when {{item.*}} is not allowed.
func checkTemplate(s, itemParam string) error {
	if len(s) > HardMaxTextLength {
		return fmt.Errorf("%w: template longer than %d bytes", errTemplate, HardMaxTextLength)
	}
	_, err := ExpandTemplate(s, func(expr string) (string, error) {
		if knownVariable(expr, itemParam) {
			return "", nil
		}
		return "", fmt.Errorf("%w: unknown template variable", errTemplate)
	})
	return err
}

func knownVariable(expr, itemParam string) bool {
	switch {
	case expr == VarCursor:
		return true
	case strings.HasPrefix(expr, VarConfigPrefix):
		return identPattern.MatchString(strings.TrimPrefix(expr, VarConfigPrefix))
	case strings.HasPrefix(expr, VarItemPrefix):
		return itemParam != "" && strings.TrimPrefix(expr, VarItemPrefix) == itemParam
	}
	for _, w := range windowVars {
		if expr == w {
			return true
		}
	}
	return false
}

// usesItemParam reports whether s references {{item.<param>}}.
func usesItemParam(s, param string) bool {
	for _, m := range templatePattern.FindAllStringSubmatch(s, -1) {
		if m[1] == VarItemPrefix+param {
			return true
		}
	}
	return false
}

// ExpandPath replaces each {param} placeholder in an endpoint path with
// value(param). Unmatched braces are an error.
func ExpandPath(path string, value func(param string) (string, error)) (string, error) {
	var b strings.Builder
	last := 0
	for _, loc := range pathParamPattern.FindAllStringSubmatchIndex(path, -1) {
		if strings.ContainsAny(path[last:loc[0]], "{}") {
			return "", fmt.Errorf("%w: unbalanced path braces", errTemplate)
		}
		b.WriteString(path[last:loc[0]])
		v, err := value(path[loc[2]:loc[3]])
		if err != nil {
			return "", err
		}
		b.WriteString(v)
		last = loc[1]
	}
	if strings.ContainsAny(path[last:], "{}") {
		return "", fmt.Errorf("%w: unbalanced path braces", errTemplate)
	}
	b.WriteString(path[last:])
	return b.String(), nil
}

// pathParams returns every {param} placeholder name in path.
func pathParams(path string) []string {
	var out []string
	for _, m := range pathParamPattern.FindAllStringSubmatch(path, -1) {
		out = append(out, m[1])
	}
	return out
}
