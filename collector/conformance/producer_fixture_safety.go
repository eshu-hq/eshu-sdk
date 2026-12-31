// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"sort"
	"strings"

	collector "github.com/eshu-hq/eshu-sdk/collector"
)

const azureTagMarkerPrefix = "redacted:hmac-sha256:"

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
	scrubbed, err := scrubSafeShareKeyExceptions(decoded)
	if err != nil {
		return err
	}
	if err := collector.ValidateShareSafeKeys(scrubbed); err != nil {
		return fmt.Errorf("producer fixture share-safety check failed: %w", err)
	}

	enforceHosts := opts.EnforcePlaceholderHosts || len(opts.AllowedURLHosts) > 0
	allowedHosts := normalizeAllowedURLHosts(opts.AllowedURLHosts)

	return scanStringsForLeaks(decoded, "", allowedHosts, enforceHosts)
}

// scrubSafeShareKeyExceptions builds a shallow view of a canonicalized Result
// suitable for collector.ValidateShareSafeKeys by excluding the SDK's own
// claim.fencing_token envelope field and verified azure_tag_observation v1.0.0
// tag_value_fingerprints maps whose entries are all valid HMAC redaction
// markers. String values in those fields are still scanned for raw secrets and
// disallowed URLs by scanStringsForLeaks.
func scrubSafeShareKeyExceptions(decoded any) (any, error) {
	root, ok := decoded.(map[string]any)
	if !ok {
		return decoded, nil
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
			kind, _ := fact["kind"].(string)
			schemaVersion, _ := fact["schema_version"].(string)
			if kind != "azure_tag_observation" || schemaVersion != "1.0.0" {
				factsCopy[i] = rawFact
				continue
			}
			payload, ok := fact["payload"].(map[string]any)
			if !ok {
				factsCopy[i] = rawFact
				continue
			}
			rawFingerprints, exists := payload["tag_value_fingerprints"]
			if !exists {
				factsCopy[i] = rawFact
				continue
			}
			if err := validateAzureTagFingerprintsMap(rawFingerprints); err != nil {
				return nil, fmt.Errorf("producer fixture facts[%d].payload.tag_value_fingerprints: %w", i, err)
			}
			payloadCopy := shallowCopyMap(payload)
			delete(payloadCopy, "tag_value_fingerprints")
			factCopy := shallowCopyMap(fact)
			factCopy["payload"] = payloadCopy
			factsCopy[i] = factCopy
		}
		rootCopy["facts"] = factsCopy
	}
	return rootCopy, nil
}

func validateAzureTagFingerprintsMap(raw any) error {
	fingerprints, ok := raw.(map[string]any)
	if !ok || fingerprints == nil {
		return errors.New("must be an object of HMAC redaction markers")
	}
	for tagKey, val := range fingerprints {
		marker, ok := val.(string)
		if !ok || !isValidAzureTagMarker(marker) {
			return fmt.Errorf("tag %q does not carry a valid HMAC redaction marker", tagKey)
		}
	}
	return nil
}

func isValidAzureTagMarker(value string) bool {
	if len(value) != len(azureTagMarkerPrefix)+64 || !strings.HasPrefix(value, azureTagMarkerPrefix) {
		return false
	}
	for i := len(azureTagMarkerPrefix); i < len(value); i++ {
		c := value[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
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
