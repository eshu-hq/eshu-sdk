// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Unknown native values need the same key walk as their wire representation.
// MarshalJSON may produce object keys that are invisible in the Go value.
var errCanonicalPayloadRequired = errors.New("canonical JSON payload required")

// ValidateFactPayload checks one fact's payload against the SDK's fact-aware
// redaction and payload-key rules (including reviewed kind-specific carve-outs
// such as azure_tag_observation HMAC tag markers, security_alert secret
// scanning detector metadata, repository fields, and Kubernetes live/posture
// fields). Callers validating already-decoded results (such as producer fixture
// conformance) use this seam so fact-aware key rules stay single-sourced with
// Validator.ValidateResult.
func ValidateFactPayload(fact Fact) error {
	return validateFactPayload(fact)
}

func validateFactPayload(fact Fact) error {
	raw, err := json.Marshal(fact.Payload)
	if err != nil {
		return validationErrorf("payload", ErrInvalidPayload, "must be JSON serializable: %v", err)
	}
	if err := walkFactPayload(fact.Payload, "", fact.Kind, fact.SchemaVersion, 0); !errors.Is(err, errCanonicalPayloadRequired) {
		return err
	}
	canonical, err := decodeCanonicalPayload(raw)
	if err != nil {
		return newValidationError("payload", ErrInvalidPayload, err.Error())
	}
	return walkFactPayload(canonical, "", fact.Kind, fact.SchemaVersion, 0)
}

func walkFactPayload(value any, path, kind, schema string, depth int) error {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			childPath := payloadKeyPath(path, key)
			if depth == 0 && key == "tag_value_fingerprints" && kind == "azure_tag_observation" && schema == "1.0.0" {
				if err := validateAzureTagFingerprints(child); err != nil {
					return wrapPayloadFieldError(childPath, err)
				}
				continue
			}
			if depth == 0 {
				if handled, err := validateRepositoryField(child, key, kind, schema); handled {
					if err != nil {
						return wrapPayloadFieldError(childPath, err)
					}
					continue
				}
				if handled, err := validateKubernetesPostureField(child, key, kind, schema); handled {
					if err != nil {
						return wrapPayloadFieldError(childPath, err)
					}
					continue
				}
				if handled, err := validateKubernetesLiveField(child, key, childPath, kind, schema); handled {
					if err != nil {
						return wrapPayloadFieldError(childPath, err)
					}
					continue
				}
				skipGeneric, err := admitSecretScanningRootField(child, key, childPath, kind, schema)
				if err != nil {
					return err
				}
				if skipGeneric {
					continue
				}
			}
			if err := rejectSecretScanningRawValueKey(kind, key, childPath); err != nil {
				return err
			}
			if err := rejectSensitivePayloadKey(key, child, childPath); err != nil {
				return err
			}
			if err := walkFactPayload(child, childPath, kind, schema, depth+1); err != nil {
				return err
			}
		}
	case map[string]string:
		for key, val := range typed {
			childPath := payloadKeyPath(path, key)
			if err := rejectSecretScanningRawValueKey(kind, key, childPath); err != nil {
				return err
			}
			if err := rejectSensitivePayloadKey(key, val, childPath); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range typed {
			if err := walkFactPayload(child, path, kind, schema, depth+1); err != nil {
				return err
			}
		}
	case []string, nil, string, bool, time.Time, json.Number,
		float64, float32, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		// These values cannot conceal JSON object keys after Marshal succeeds.
	default:
		return errCanonicalPayloadRequired
	}
	return nil
}

func validateAzureTagFingerprints(value any) error {
	switch fingerprints := value.(type) {
	case map[string]string:
		if fingerprints == nil {
			return errors.New("must be an object")
		}
		for key, fingerprint := range fingerprints {
			if !validAzureTagMarker(fingerprint) {
				return fmt.Errorf("invalid marker for tag %q", key)
			}
		}
	case map[string]any:
		if fingerprints == nil {
			return errors.New("must be an object")
		}
		for key, raw := range fingerprints {
			fingerprint, ok := raw.(string)
			if !ok {
				return errCanonicalPayloadRequired
			}
			if !validAzureTagMarker(fingerprint) {
				return fmt.Errorf("invalid marker for tag %q", key)
			}
		}
	default:
		return errCanonicalPayloadRequired
	}
	return nil
}

func validAzureTagMarker(value string) bool {
	const prefix = "redacted:hmac-sha256:"
	if len(value) != len(prefix)+64 || !strings.HasPrefix(value, prefix) {
		return false
	}
	for i := len(prefix); i < len(value); i++ {
		c := value[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// rejectSensitivePayloadKey fails closed on sensitive-looking keys unless the
// value falls inside the key's allowlist carve-out (see redactionSafeValue):
// bool-bound keys (env_from_secret, bearer_token_authentication_enabled,
// resource_is_secret) admit only plain Go bool (or untyped nil),
// IMDS-mode-bound keys (http_tokens, imds_http_tokens) admit only exact plain
// Go string "required" or "optional" (or untyped nil), and count-bound keys
// (secret_mount_count, dns_authorization_count) admit only non-negative whole
// numeric counts (or untyped nil), so a credential string under any of these
// names is still rejected here and in validatePayloadKeys.
func rejectSensitivePayloadKey(key string, value any, path string) error {
	if sensitiveQueryPattern.MatchString(key) && !redactionSafeValue(key, value) {
		return validationErrorf(path, ErrSensitivePayloadKey, "sensitive-looking key %q must be redacted before emission", path)
	}
	return nil
}

func payloadKeyPath(parent, key string) string {
	if parent == "" {
		return key
	}
	return parent + "." + key
}
