// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

// IsSensitiveKeyName reports whether key matches the context-free sensitive
// name heuristic: a case-insensitive match against sensitiveQueryPattern
// (token|secret|password|credential|api[_-]?key|authorization) that is not
// carved out by the exact-name redactionSafePayloadKeys allowlist.
//
// This read-only predicate lets callers classify names before sharing a
// document. It uses the same regex and allowlist as validatePayloadKeys but
// has no fact kind, schema version, path, or value context. Fact validation
// can apply a narrower rule when all of that context is available.
func IsSensitiveKeyName(key string) bool {
	if _, safe := redactionSafePayloadKeys[key]; safe {
		return false
	}
	return sensitiveQueryPattern.MatchString(key)
}

// ValidateShareSafeKeys walks an arbitrary decoded JSON document (the result of
// json.Unmarshal into any) and rejects object keys that are sensitive-shaped
// per IsSensitiveKeyName at any depth.
//
// This context-free check does not require a map[string]any root or perform
// JSON-serializability checks. It calls validatePayloadKeys for an already
// decoded artifact. It cannot authorize the fact-specific Azure tag exception:
// a tagged Fact can admit an HMAC marker under an original sensitive-looking
// tag name, but an arbitrary shared document with that key is still rejected.
func ValidateShareSafeKeys(doc any) error {
	return validatePayloadKeys("", doc)
}

// redactionSafePayloadKeys allowlists exact payload field names that trip
// sensitiveQueryPattern's substring heuristic but are not, in fact, raw
// credentials: they are redaction-safe join-key fingerprints a collector
// emits by design to correlate facts (for example a hash of a Vault ACL
// policy name), never the secret value itself. The allowlist is keyed by
// EXACT field name, not a broader pattern, so it cannot silently widen the
// heuristic to cover an actually-sensitive field that happens to share a
// name; each entry is a deliberate, reviewed exception, not a generic escape
// hatch. Add an entry here only when the field's own type documents why it
// is a fingerprint/reference rather than a credential (see
// secretsiam/v1.VaultAuthRole.TokenPolicyJoinKeys for the motivating case).
var redactionSafePayloadKeys = map[string]struct{}{
	"token_policy_join_keys": {},
	// token_count is an integer body-size metric (lexer tokens), not a
	// credential; see reducerderived/v1.CodeDriftedMember.TokenCount.
	"token_count": {},
	// env_from_secret is a bool recording only WHETHER container env references
	// secrets (SecretKeyRef != nil; values never read), so "secret" is a
	// false positive (eshu-hq/eshu#9327). Value-bound to plain Go bool or
	// untyped nil; see redactionSafeValue.
	"env_from_secret": {},
	// token_ttl_seconds is an integer Vault role TTL duration in seconds,
	// not a credential (eshu-hq/eshu#8869: vault_auth_role emission went
	// invalid_result on this key).
	"token_ttl_seconds": {},
	// token_policy_count is an integer count of attached Vault policies,
	// not a credential.
	"token_policy_count": {},
	// token_policy_name_fingerprints holds HMAC redaction markers over
	// Vault policy names, never the names themselves.
	"token_policy_name_fingerprints": {},
	// bearer_token_authentication_enabled is a bool recording only WHETHER
	// bearer-token authentication is enabled, never a credential, so
	// "token" is a false positive (eshu-hq/eshu-sdk#71). Value-bound to
	// plain Go bool or untyped nil; see redactionSafeValue.
	"bearer_token_authentication_enabled": {},
	// http_tokens carries the AWS EC2/Terraform aws_launch_template
	// metadata_options.http_tokens IMDSv2 mode enum ("required" or
	// "optional"), never a credential, so "token" is a false positive
	// (eshu-hq/eshu#12317). Value-bound to exact plain Go string
	// "required"/"optional" or untyped nil; see redactionSafeValue.
	"http_tokens": {},
	// imds_http_tokens carries the AWS EC2 launch-template IMDSv2 mode enum
	// ("required" or "optional"; see
	// factschema/aws/v1.ResourceEC2LaunchTemplateAttributes.IMDSHTTPTokens),
	// never a credential, so "token" is a false positive
	// (eshu-hq/eshu#12317). Value-bound to exact plain Go string
	// "required"/"optional" or untyped nil; see redactionSafeValue.
	"imds_http_tokens": {},
}

// redactionValueBoundKeys is the subset of redactionSafePayloadKeys whose
// carve-out is value-bound: these keys admit only plain Go bool (or untyped
// nil) because any other type under such a name could be a credential.
// Every entry here must also appear in redactionSafePayloadKeys and must not
// overlap redactionIMDSModeBoundKeys; the drift-pinning test enforces these
// collections stay in sync so a future bool entry cannot fail open.
var redactionValueBoundKeys = map[string]struct{}{
	"env_from_secret":                     {},
	"bearer_token_authentication_enabled": {},
}

// redactionIMDSModeBoundKeys is the subset of redactionSafePayloadKeys whose
// carve-out is value-bound to the AWS IMDSv2 mode enum: these keys admit only
// exact plain Go string "required" or "optional" (or untyped nil) because any
// other string or type under such a name could be a credential. Every entry
// here must also appear in redactionSafePayloadKeys and must not overlap
// redactionValueBoundKeys; the drift-pinning test enforces these collections
// stay in sync so a future entry cannot fail open.
var redactionIMDSModeBoundKeys = map[string]struct{}{
	"http_tokens":      {},
	"imds_http_tokens": {},
}

// redactionSafeValue reports whether value falls inside an allowlisted key's
// carve-out. Most allowlisted keys admit any value; keys in
// redactionValueBoundKeys admit only plain Go bool (or untyped nil), and keys
// in redactionIMDSModeBoundKeys admit only exact plain Go string "required" or
// "optional" (or untyped nil) — any other value there could be a credential.
// Non-allowlisted keys are never safe.
func redactionSafeValue(key string, value any) bool {
	if _, safe := redactionSafePayloadKeys[key]; !safe {
		return false
	}
	if _, bound := redactionValueBoundKeys[key]; bound {
		switch value.(type) {
		case bool, nil:
			return true
		default:
			return false
		}
	}
	if _, bound := redactionIMDSModeBoundKeys[key]; bound {
		switch typed := value.(type) {
		case nil:
			return true
		case string:
			return typed == "required" || typed == "optional"
		default:
			return false
		}
	}
	return true
}
