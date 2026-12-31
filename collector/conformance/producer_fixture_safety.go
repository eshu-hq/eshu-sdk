// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"sort"
	"strings"

	collector "github.com/eshu-hq/eshu-sdk/collector"
)

var (
	urlTokenPattern      = regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^\s"'<>` + "`" + `\\]+`)
	credentialURLPattern = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://[^/\s:@]+:[^/\s@]+@`)
	pemPrivateKeyPattern = regexp.MustCompile(`(?i)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)
	awsAccessKeyPattern  = regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)
	githubTokenPattern   = regexp.MustCompile(`\b(?:(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9_]{20,}|github_pat_[A-Za-z0-9_]{20,})\b`)
	gitlabTokenPattern   = regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}\b`)
	bearerTokenPattern   = regexp.MustCompile(`(?i)\bBearer\s+([^\s"']+)`)
)

var placeholderRootDomains = []string{
	"example.test",
	"example.com",
	"example.org",
	"example.net",
}

func validateProducerFixtureShareSafety(decoded any, opts ProducerFixtureOptions) error {
	if err := validateCanonicalFactsShareSafety(decoded); err != nil {
		return err
	}
	scrubbed := scrubFactPayloadsAndFencingToken(decoded)
	if err := collector.ValidateShareSafeKeys(scrubbed); err != nil {
		return fmt.Errorf("producer fixture share-safety check failed: %w", err)
	}

	enforceHosts := opts.EnforcePlaceholderHosts || len(opts.AllowedURLHosts) > 0
	allowedHosts := normalizeAllowedURLHosts(opts.AllowedURLHosts)

	return scanStringsForLeaks(decoded, "", allowedHosts, enforceHosts)
}

// validateCanonicalFactsShareSafety runs the SDK's single-sourced fact-aware
// payload validator on every canonicalized fact payload. Delegating to
// collector.ValidateFactPayload guarantees reviewed fact-specific carve-outs
// (such as azure_tag_observation HMAC markers, security_alert secret scanning
// detector names, repository fields, and Kubernetes live/posture fields) stay
// in lockstep with Validator.ValidateResult while rejecting sensitive keys.
func validateCanonicalFactsShareSafety(decoded any) error {
	root, ok := decoded.(map[string]any)
	if !ok {
		return nil
	}
	facts, ok := root["facts"].([]any)
	if !ok {
		return nil
	}
	for i, rawFact := range facts {
		factMap, ok := rawFact.(map[string]any)
		if !ok {
			continue
		}
		payload, ok := factMap["payload"].(map[string]any)
		if !ok {
			continue
		}
		kind, _ := factMap["kind"].(string)
		schemaVersion, _ := factMap["schema_version"].(string)
		if err := collector.ValidateFactPayload(collector.Fact{
			Kind:          kind,
			SchemaVersion: schemaVersion,
			Payload:       payload,
		}); err != nil {
			return fmt.Errorf("producer fixture facts[%d] share-safety check failed: %w", i, err)
		}
	}
	return nil
}

// scrubFactPayloadsAndFencingToken builds a shallow copy of the canonicalized
// Result with claim.fencing_token and each fact's payload map omitted so
// collector.ValidateShareSafeKeys can validate all remaining envelope fields
// without disagreeing with fact-aware collector.ValidateFactPayload. Every
// string value (including claim.fencing_token and all fact payloads) is still
// scanned for raw secrets and disallowed URLs by scanStringsForLeaks.
func scrubFactPayloadsAndFencingToken(decoded any) any {
	root, ok := decoded.(map[string]any)
	if !ok {
		return decoded
	}
	rootCopy := shallowCopyMap(root)

	if claim, ok := rootCopy["claim"].(map[string]any); ok {
		claimCopy := shallowCopyMap(claim)
		delete(claimCopy, "fencing_token")
		rootCopy["claim"] = claimCopy
	}

	if facts, ok := rootCopy["facts"].([]any); ok {
		factsCopy := make([]any, len(facts))
		for i, rawFact := range facts {
			fact, ok := rawFact.(map[string]any)
			if !ok {
				factsCopy[i] = rawFact
				continue
			}
			if _, hasPayload := fact["payload"]; !hasPayload {
				factsCopy[i] = rawFact
				continue
			}
			factCopy := shallowCopyMap(fact)
			delete(factCopy, "payload")
			factsCopy[i] = factCopy
		}
		rootCopy["facts"] = factsCopy
	}
	return rootCopy
}

func shallowCopyMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func normalizeAllowedURLHosts(hosts []string) map[string]struct{} {
	if len(hosts) == 0 {
		return nil
	}
	out := make(map[string]struct{}, len(hosts))
	for _, host := range hosts {
		normalized := normalizeHost(host)
		if normalized != "" {
			out[normalized] = struct{}{}
		}
	}
	return out
}

func normalizeHost(host string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
}

func scanStringsForLeaks(value any, path string, allowedHosts map[string]struct{}, enforceHosts bool) error {
	switch typed := value.(type) {
	case string:
		return checkStringShareSafety(typed, path, allowedHosts, enforceHosts)
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for k := range typed {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if err := scanStringsForLeaks(typed[k], qualify(path, k), allowedHosts, enforceHosts); err != nil {
				return err
			}
		}
	case []any:
		for i, elem := range typed {
			elemPath := fmt.Sprintf("%s[%d]", path, i)
			if err := scanStringsForLeaks(elem, elemPath, allowedHosts, enforceHosts); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkStringShareSafety(text, path string, allowedHosts map[string]struct{}, enforceHosts bool) error {
	if pemPrivateKeyPattern.MatchString(text) {
		return fmt.Errorf("producer fixture contains a PEM private key indicator at %q", path)
	}
	if awsAccessKeyPattern.MatchString(text) {
		return fmt.Errorf("producer fixture contains an AWS access key indicator at %q", path)
	}
	if githubTokenPattern.MatchString(text) {
		return fmt.Errorf("producer fixture contains a GitHub token indicator at %q", path)
	}
	if gitlabTokenPattern.MatchString(text) {
		return fmt.Errorf("producer fixture contains a GitLab token indicator at %q", path)
	}
	if hasNonRedactedBearerToken(text) {
		return fmt.Errorf("producer fixture contains a non-redacted Bearer token at %q", path)
	}
	if credentialURLPattern.MatchString(text) {
		return fmt.Errorf("producer fixture contains a credential-bearing URL at %q", path)
	}
	for _, token := range urlTokenPattern.FindAllString(text, -1) {
		if err := checkURLToken(trimURLTokenPunctuation(token), path, allowedHosts, enforceHosts); err != nil {
			return err
		}
	}
	return nil
}

func hasNonRedactedBearerToken(text string) bool {
	matches := bearerTokenPattern.FindAllStringSubmatch(text, -1)
	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		if !isRedactedBearerPlaceholder(match[1]) {
			return true
		}
	}
	return false
}

func isRedactedBearerPlaceholder(token string) bool {
	cleaned := strings.TrimRight(token, ".,;)")
	lower := strings.ToLower(cleaned)
	if lower == "redacted" || lower == "[redacted]" || lower == "<redacted>" || strings.HasPrefix(lower, "redacted:") {
		return true
	}
	return cleaned != "" && strings.Trim(cleaned, "*") == ""
}

func trimURLTokenPunctuation(token string) string {
	trimmed := strings.TrimRight(token, ".,;)}")
	if strings.HasSuffix(trimmed, "]") && !strings.Contains(trimmed, "[") {
		trimmed = strings.TrimRight(trimmed, "]")
	}
	return trimmed
}

func checkURLToken(rawURL, path string, allowedHosts map[string]struct{}, enforceHosts bool) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		lower := strings.ToLower(rawURL)
		if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
			return fmt.Errorf("producer fixture contains a malformed HTTP(S) URL at %q", path)
		}
		return nil
	}
	if parsed.User != nil {
		return fmt.Errorf("producer fixture contains a credential-bearing URL at %q", path)
	}
	host := normalizeHost(parsed.Hostname())
	if isLoopbackOrUnspecifiedHost(host) {
		return fmt.Errorf("producer fixture contains a loopback or unspecified host URL (%s) at %q", host, path)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if enforceHosts && (scheme == "http" || scheme == "https") {
		if host == "" || !isAllowedURLHost(host, allowedHosts) {
			return fmt.Errorf(
				"producer fixture contains disallowed URL host %q at %q (must use a reserved placeholder domain or an entry in AllowedURLHosts)",
				host,
				path,
			)
		}
	}
	return nil
}

func isLoopbackOrUnspecifiedHost(host string) bool {
	if host == "" {
		return false
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	unmapped := addr.Unmap()
	return unmapped.IsLoopback() || unmapped.IsUnspecified()
}

func isAllowedURLHost(host string, allowed map[string]struct{}) bool {
	for _, root := range placeholderRootDomains {
		if host == root || strings.HasSuffix(host, "."+root) {
			return true
		}
	}
	_, ok := allowed[host]
	return ok
}
