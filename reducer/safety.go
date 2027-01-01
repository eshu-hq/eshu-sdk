// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// maxSafetyDepth bounds how deep scanSafe follows nested JSON values.
const maxSafetyDepth = 32

var (
	// rawQueryPattern matches text that reads as a SQL or Cypher statement
	// rather than data: a statement opener at the start of the value (including a bare
	// SELECT, WITH ... MATCH, CALL { <clause> }, and LOAD CSV ... FROM <source>), a
	// stacked second statement (including "; DETACH DELETE"), a MATCH ( ... )
	// pattern followed by DETACH DELETE, or a UNION SELECT tail. Bare English such
	// as "Load CSV files from the bucket", "Call {support} if it fails", or "please
	// DETACH DELETE later" is data, not a query. It is a fail-closed heuristic that
	// backs up, and never replaces, core admission.
	rawQueryPattern = regexp.MustCompile(`(?is)` +
		`^\s*(?:explain\s+)?(?:` +
		`select\b.+?\bfrom\b` +
		`|insert\s+into\b` +
		`|update\s+\S+\s+set\b` +
		`|delete\s+from\b` +
		`|detach\s+delete\b` +
		`|(?:drop|truncate|alter|create)\s+(?:table|database|index|constraint|schema|view|user|role)\b` +
		`|merge\s*\(` +
		`|create\s*\(` +
		`|(?:optional\s+)?match\s*\(` +
		`|call\s+[\w.]+\s*\(` +
		`|unwind\b.+\b(?:return|merge|create|set)\b` +
		`|with\s+[\w.$*,\s]+?\b(?:optional\s+)?match\s*\(\s*\w*\s*` +
		`(?::\w+|\)\s*(?:[-<]|where\b|return\b|set\b|delete\b|with\b))` +
		`|call\s*\{\s*(?:(?:optional\s+)?match|return|create|merge|unwind|with|call|use)\b` +
		`|load\s+csv\s+(?:with\s+headers\s+)?from\s+(?:['"$]|\w+://)` +
		`|select\s+(?:\*|\d+\b|[\w.]+\s*\()` +
		`)` +
		`|\bmatch\s*\([^;]*?\bdetach\s+delete\b` +
		`|;\s*(?:drop|truncate|alter|detach\s+delete|delete\s+from|insert\s+into|update\s+\S+\s+set)\b` +
		`|\bunion\s+(?:all\s+)?select\b`)

	// sensitiveValuePattern matches credential-shaped values: bearer or basic
	// auth headers, well-known token prefixes, cloud access keys, PEM private
	// keys, URLs with embedded credentials, and JWTs.
	sensitiveValuePattern = regexp.MustCompile(
		`(?i)(?:^|\b)(?:bearer|basic)\s+[a-z0-9._~+/=-]{8,}` +
			`|(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9_]{16,}` +
			`|github_pat_[A-Za-z0-9_]{20,}` +
			`|glpat-[A-Za-z0-9_-]{16,}` +
			`|xox[baprs]-[A-Za-z0-9-]{10,}` +
			`|(?:AKIA|ASIA)[0-9A-Z]{16}` +
			`|-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----` +
			`|://[^/\s:@]+:[^/\s@]+@` +
			`|eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`,
	)

	secretWords = map[string]struct{}{
		"password": {}, "passwd": {}, "passphrase": {}, "secret": {}, "secrets": {},
		"token": {}, "tokens": {}, "credential": {}, "credentials": {},
		"authorization": {}, "bearer": {}, "cookie": {}, "cookies": {}, "dsn": {},
		"apikey": {}, "privatekey": {},
	}
	secretJoined = []string{"apikey", "accesskey", "privatekey", "secretkey", "connectionstring"}

	queryWords = map[string]struct{}{
		"sql": {}, "cypher": {}, "gql": {}, "sparql": {}, "query": {}, "queries": {},
		"statement": {}, "statements": {},
	}
)

// scanOptions selects which safety rules scanSafe applies.
type scanOptions struct {
	// queryKeys rejects object keys that name a query (query, sql, cypher).
	queryKeys bool
	// rawQueryValues rejects string values that read as SQL or Cypher text.
	rawQueryValues bool
}

// keyWords splits a key into lower-case words on non-alphanumeric characters
// and lower-to-upper camel-case boundaries, and also returns the joined
// alphanumeric form, so "apiKey", "api_key", and "API-KEY" all classify alike.
func keyWords(key string) (words []string, joined string) {
	var word strings.Builder
	var all strings.Builder
	flush := func() {
		if word.Len() > 0 {
			words = append(words, word.String())
			word.Reset()
		}
	}
	runes := []rune(key)
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if unicode.IsUpper(r) && i > 0 && unicode.IsLower(runes[i-1]) {
			flush()
		}
		lower := unicode.ToLower(r)
		word.WriteRune(lower)
		all.WriteRune(lower)
	}
	flush()
	return words, all.String()
}

// isSecretKeyName reports whether a key reads as credential material.
func isSecretKeyName(key string) bool {
	words, joined := keyWords(key)
	for _, word := range words {
		if _, ok := secretWords[word]; ok {
			return true
		}
	}
	for _, needle := range secretJoined {
		if strings.Contains(joined, needle) {
			return true
		}
	}
	return false
}

// isQueryKeyName reports whether a key names a query or statement.
func isQueryKeyName(key string) bool {
	words, _ := keyWords(key)
	for _, word := range words {
		if _, ok := queryWords[word]; ok {
			return true
		}
	}
	return false
}

// normalizeJSON round-trips a value through encoding/json with UseNumber, so
// the scanner sees only JSON types and a non-serializable value fails closed.
func normalizeJSON(v any) (any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("%w: value must be JSON serializable", ErrUnsafeContent)
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var out any
	if err := decoder.Decode(&out); err != nil {
		return nil, fmt.Errorf("%w: value is not valid JSON", ErrUnsafeContent)
	}
	return out, nil
}

// ValidateShareSafe reports whether v, normalized through JSON, carries no
// credential-like key, no credential-shaped value, and nothing that is not
// JSON. It does not reject query-shaped text, because host-owned metadata and
// input facts may legitimately describe a query. Error text names the path and
// rule and never echoes a value.
func ValidateShareSafe(v any) error {
	return scanValue(v, "value", scanOptions{})
}

// scanValue normalizes v and then scans it. Error text names the offending
// path and rule but never echoes a value, so a secret is not copied into logs.
func scanValue(v any, path string, opts scanOptions) error {
	normalized, err := normalizeJSON(v)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return scanSafe(normalized, path, opts, 0)
}

func scanSafe(v any, path string, opts scanOptions, depth int) error {
	if depth > maxSafetyDepth {
		return fmt.Errorf("%w: %s nests deeper than %d levels", ErrUnsafeContent, path, maxSafetyDepth)
	}
	switch typed := v.(type) {
	case map[string]any:
		for key, child := range typed {
			childPath := path + "." + key
			if isSecretKeyName(key) {
				return fmt.Errorf("%w: %s key is credential-like", ErrUnsafeContent, childPath)
			}
			if opts.queryKeys && isQueryKeyName(key) {
				return fmt.Errorf("%w: %s key names a query", ErrUnsafeContent, childPath)
			}
			if err := scanSafe(child, childPath, opts, depth+1); err != nil {
				return err
			}
		}
	case []any:
		for i, child := range typed {
			if err := scanSafe(child, fmt.Sprintf("%s[%d]", path, i), opts, depth+1); err != nil {
				return err
			}
		}
	case string:
		if sensitiveValuePattern.MatchString(typed) {
			return fmt.Errorf("%w: %s value is credential-like", ErrUnsafeContent, path)
		}
		if opts.rawQueryValues && rawQueryPattern.MatchString(typed) {
			return fmt.Errorf("%w: %s value reads as a raw SQL or Cypher statement", ErrUnsafeContent, path)
		}
	}
	return nil
}
