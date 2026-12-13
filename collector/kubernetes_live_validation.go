// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

// kubernetesLiveSchemaV1 matches the version-1 schema line of the
// kubernetes_live.* facts. The carve-outs below never apply to another major
// version, to a prerelease, or to a malformed version string.
var kubernetesLiveSchemaV1 = regexp.MustCompile(`^1\.[0-9]+\.[0-9]+$`)

type kubernetesLiveShape int

const (
	// kubernetesLiveNameList is an array of Kubernetes object names, or null.
	kubernetesLiveNameList kubernetesLiveShape = iota
	// kubernetesLiveName is one Kubernetes object name or type string, or null.
	kubernetesLiveName
)

type kubernetesLiveField struct{ kind, key string }

// kubernetesLiveReferenceFields lists the metadata-only Secret reference
// fields at the root of version-1 kubernetes_live facts whose JSON names
// contain "secret". Each records which Secret an object points at (a name or a
// Secret type), never a Secret value (eshu-hq/eshu#12233). The match is
// exact on (kind, root key) and on value shape; these names are deliberately
// absent from redactionSafePayloadKeys, so the context-free walks still
// reject them.
var kubernetesLiveReferenceFields = map[kubernetesLiveField]kubernetesLiveShape{
	{"kubernetes_live.pod_template", "secret_refs"}:           kubernetesLiveNameList,
	{"kubernetes_live.ingress", "tls_secret_names"}:           kubernetesLiveNameList,
	{"kubernetes_live.gateway_route", "tls_secret_names"}:     kubernetesLiveNameList,
	{"kubernetes_live.secret_metadata", "secret_type"}:        kubernetesLiveName,
	{"kubernetes_live.external_secret", "target_secret_name"}: kubernetesLiveName,
}

const (
	kubernetesLiveExternalSecretKind    = "kubernetes_live.external_secret"
	kubernetesLiveRemoteRefsKey         = "remote_refs"
	kubernetesLiveSecretKeyField        = "secret_key"
	kubernetesLivePlatformResourceKind  = "kubernetes_live.platform_resource"
	kubernetesLiveCrossplaneKey         = "crossplane"
	kubernetesLiveCredentialSecretField = "credential_secret_name"
)

// validateKubernetesLiveField admits the metadata-only Secret reference fields
// of version-1 kubernetes_live facts. It reports handled=true when it fully
// validated the field, so the caller skips the generic key heuristic for it.
// Values outside the documented shape fail here instead of falling back to
// the generic walk, and Go types that could emit another JSON shape return
// errCanonicalPayloadRequired so the wire form is checked.
func validateKubernetesLiveField(value any, key, path, kind, schema string) (bool, error) {
	if !kubernetesLiveSchemaV1.MatchString(schema) {
		return false, nil
	}
	if shape, ok := kubernetesLiveReferenceFields[kubernetesLiveField{kind, key}]; ok {
		if shape == kubernetesLiveNameList {
			return true, validateKubernetesLiveNameList(value)
		}
		return true, validateStringOrNull(value)
	}
	if kind == kubernetesLiveExternalSecretKind && key == kubernetesLiveRemoteRefsKey {
		return validateExternalSecretRemoteRefs(value, path, kind, schema)
	}
	if kind == kubernetesLivePlatformResourceKind && key == kubernetesLiveCrossplaneKey {
		return validatePlatformResourceCrossplane(value, path, kind, schema)
	}
	return false, nil
}

func validateKubernetesLiveNameList(value any) error {
	switch typed := value.(type) {
	case nil, []string:
		return nil
	case []any:
		for _, element := range typed {
			if _, ok := element.(string); ok {
				continue
			}
			if isKnownNonString(element) {
				return errors.New("must be an array of strings or null")
			}
			return errCanonicalPayloadRequired
		}
		return nil
	}
	if isKnownNonString(value) || isKnownString(value) {
		return errors.New("must be an array of strings or null")
	}
	return errCanonicalPayloadRequired
}

// validateStringOrNull admits a string or JSON null. It is the shared value
// check behind the kubernetes_live name carve-outs and the security_alert
// secret scanning detector-name carve-out. A type whose JSON shape is not
// known natively defers to the canonical wire form, and the error never
// echoes the value.
func validateStringOrNull(value any) error {
	switch value.(type) {
	case nil, string:
		return nil
	}
	if isKnownNonString(value) {
		return errors.New("must be a string or null")
	}
	return errCanonicalPayloadRequired
}

// isKnownString reports whether value is a plain string, the one scalar that
// is never valid where an array is required.
func isKnownString(value any) bool {
	_, ok := value.(string)
	return ok
}

// isKnownNonString reports whether value is a Go type whose JSON shape is
// already known and is not a string. Any other type might marshal to a string
// and is resolved through the canonical wire form instead.
//
// A typed-nil map or slice marshals to null, which every caller admits, so it
// is not a known non-string: it falls through to the canonical wire form, which
// decodes it to nil. Rejecting it natively would disagree with the wire verdict
// and, because the key walk is in random map order, with itself whenever a
// sibling key forces the canonical walk.
func isKnownNonString(value any) bool {
	switch typed := value.(type) {
	case nil, bool, json.Number, float64, float32,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return true
	case map[string]any:
		return typed != nil
	case map[string]string:
		return typed != nil
	case []any:
		return typed != nil
	case []string:
		return typed != nil
	}
	return false
}

// validateExternalSecretRemoteRefs admits secret_key, a Secret data key name,
// inside the elements of the root remote_refs array. Every other key in those
// elements keeps the generic sensitive-key check, so only the exact path
// remote_refs[].secret_key is carved out. Any other container shape is left
// to the generic walk, which rejects secret_key wherever it appears.
func validateExternalSecretRemoteRefs(value any, path, kind, schema string) (bool, error) {
	switch refs := value.(type) {
	case []any:
		for _, ref := range refs {
			var err error
			switch object := ref.(type) {
			case map[string]any:
				err = walkExternalSecretRemoteRef(object, path, kind, schema)
			case map[string]string:
				err = walkExternalSecretRemoteRefStringMap(object, path)
			default:
				err = walkFactPayload(ref, path, kind, schema, 2)
			}
			if err != nil {
				return true, err
			}
		}
		return true, nil
	case []map[string]any:
		for _, object := range refs {
			if err := walkExternalSecretRemoteRef(object, path, kind, schema); err != nil {
				return true, err
			}
		}
		return true, nil
	case []map[string]string:
		for _, object := range refs {
			if err := walkExternalSecretRemoteRefStringMap(object, path); err != nil {
				return true, err
			}
		}
		return true, nil
	}
	return false, nil
}

func walkExternalSecretRemoteRef(ref map[string]any, path, kind, schema string) error {
	for key, child := range ref {
		childPath := payloadKeyPath(path, key)
		if key == kubernetesLiveSecretKeyField {
			if err := validateStringOrNull(child); err != nil {
				return fmt.Errorf("%s: %w", childPath, err)
			}
			continue
		}
		if err := rejectSensitivePayloadKey(key, child, childPath); err != nil {
			return err
		}
		if err := walkFactPayload(child, childPath, kind, schema, 2); err != nil {
			return err
		}
	}
	return nil
}

// walkExternalSecretRemoteRefStringMap applies the remote_refs[] element rules
// to a native map[string]string element: secret_key is a Secret data key name
// and is skipped (its value is always a string), and every other key keeps the
// generic sensitive-key check. Values are strings, so there is nothing deeper
// to walk.
func walkExternalSecretRemoteRefStringMap(ref map[string]string, path string) error {
	for key, val := range ref {
		if key == kubernetesLiveSecretKeyField {
			continue
		}
		if err := rejectSensitivePayloadKey(key, val, payloadKeyPath(path, key)); err != nil {
			return err
		}
	}
	return nil
}

// validatePlatformResourceCrossplane admits credential_secret_name, a Secret
// object name reference, inside the root crossplane summary object of
// kubernetes_live.platform_resource. Every other key inside crossplane keeps
// the generic sensitive-key check, so only crossplane.credential_secret_name
// is carved out and only for string-or-null values.
func validatePlatformResourceCrossplane(value any, path, kind, schema string) (bool, error) {
	switch obj := value.(type) {
	case nil:
		return true, nil
	case map[string]any:
		for key, child := range obj {
			childPath := payloadKeyPath(path, key)
			if key == kubernetesLiveCredentialSecretField {
				if err := validateStringOrNull(child); err != nil {
					return true, fmt.Errorf("%s: %w", childPath, err)
				}
				continue
			}
			if err := rejectSensitivePayloadKey(key, child, childPath); err != nil {
				return true, err
			}
			if err := walkFactPayload(child, childPath, kind, schema, 2); err != nil {
				return true, err
			}
		}
		return true, nil
	case map[string]string:
		for key, val := range obj {
			if key == kubernetesLiveCredentialSecretField {
				continue
			}
			if err := rejectSensitivePayloadKey(key, val, payloadKeyPath(path, key)); err != nil {
				return true, err
			}
		}
		return true, nil
	}
	return false, nil
}
