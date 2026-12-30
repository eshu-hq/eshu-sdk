// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package componentgrant

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const registryFileName = "registry.json"

// ProducerGrant is the core-issued authorization for a first-party producer
// to emit an approved core-owned fact kind. JSON tags match Eshu core's
// component.ProducerGrant disk format in registry.json.
type ProducerGrant struct {
	ProducerID     string    `json:"producer_id"`
	Version        string    `json:"version"`
	Kind           string    `json:"kind"`
	SchemaVersions []string  `json:"schema_versions"`
	Scope          string    `json:"scope"`
	ExpiresAt      time.Time `json:"expires_at"`
	Revoked        bool      `json:"revoked"`
}

// GovernedKind pairs one core-owned fact kind with the single schema
// version a granted producer may emit for it.
type GovernedKind struct {
	Kind          string
	SchemaVersion string
}

// DocumentationGovernedKinds returns the governed-kind set shared by the
// document-import and media-import documentation collectors:
// documentation_document at 1.0.0 and documentation_section at 1.1.0. The
// values are a manual mirror of factschema/fact_kinds.go
// (FactKindDocumentationDocument with the family's shared 1.0.0 version and
// DocumentationSectionSchemaVersion); this module must not import
// factschema, so keep the mirror in sync by hand. Each call returns a
// fresh slice the caller may mutate.
func DocumentationGovernedKinds() []GovernedKind {
	return []GovernedKind{
		{Kind: "documentation_document", SchemaVersion: "1.0.0"},
		{Kind: "documentation_section", SchemaVersion: "1.1.0"},
	}
}

// Closed deny-reason vocabulary returned by EvaluateEmissionReason. These
// strings are a public contract: callers and operator logs compare them
// exactly, so they must never embed grant contents or caller input.
const (
	ReasonGranted          = "granted"
	ReasonNoMatchingGrant  = "no_matching_grant"
	ReasonRevoked          = "revoked"
	ReasonExpired          = "expired"
	ReasonScopeMismatch    = "scope_mismatch"
	ReasonSchemaNotCovered = "schema_not_covered"
	ReasonGrantsUnreadable = "grants_unreadable"
)

// registryFile decodes only the grants field from
// <home>/registry.json, ignoring unknown top-level fields such as
// components.
type registryFile struct {
	Grants []ProducerGrant `json:"grants"`
}

// ReadGrants reads producer grants read-only from
// filepath.Join(home, "registry.json"). Every failure mode fails closed to
// nil (zero grants): blank or "." home, missing file, unreadable file, or
// corrupt JSON. It never creates or writes registry.json. The returned
// slice is a clone the caller may mutate.
func ReadGrants(home string) []ProducerGrant {
	trimmed := strings.TrimSpace(home)
	if trimmed == "" {
		return nil
	}
	cleaned := filepath.Clean(trimmed)
	if cleaned == "." {
		return nil
	}
	path := filepath.Join(cleaned, registryFileName)
	// #nosec G304 -- path joins operator-configured ESHU_COMPONENT_HOME with fixed registry.json, read-only.
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var state *registryFile
	if err := json.Unmarshal(raw, &state); err != nil || state == nil {
		return nil
	}
	if len(state.Grants) == 0 {
		return []ProducerGrant{}
	}
	grants := slices.Clone(state.Grants)
	for i := range grants {
		grants[i].SchemaVersions = slices.Clone(grants[i].SchemaVersions)
	}
	return grants
}

// NormalizeGrantVersion canonicalizes a grant or manifest version for
// identity comparison: trim whitespace and ensure a leading v.
func NormalizeGrantVersion(version string) string {
	trimmed := strings.TrimSpace(version)
	if strings.HasPrefix(trimmed, "v") {
		return trimmed
	}
	return "v" + trimmed
}

// GovernedSchemaVersion returns the governed schema version for kind from
// the caller-supplied governed set, or false when kind is blank or outside it.
// Kind lookup trims surrounding whitespace, then compares exact-byte; entries
// with a blank kind or schema version are ignored.
func GovernedSchemaVersion(governed []GovernedKind, kind string) (string, bool) {
	trimmed := strings.TrimSpace(kind)
	if trimmed == "" {
		return "", false
	}
	for _, entry := range governed {
		entryKind := strings.TrimSpace(entry.Kind)
		if entryKind == "" || entry.SchemaVersion == "" {
			continue
		}
		if entryKind == trimmed {
			return entry.SchemaVersion, true
		}
	}
	return "", false
}

// EvaluateEmission reports whether grants authorize one emitted fact for
// the given producer identity at now. isGoverned reports whether kind is in
// the governed set (or the governed set is empty, which fails closed as
// governed). Only governed kinds can be authorized, only at their governed
// schema version, and only by a live grant; every other input is denied.
func EvaluateEmission(
	grants []ProducerGrant,
	governed []GovernedKind,
	producerID, version, kind, schemaVersion string,
	scopes []string,
	now time.Time,
) (allowed, isGoverned bool) {
	allowed, isGoverned, _ = EvaluateEmissionReason(
		grants, governed, producerID, version, kind, schemaVersion, scopes, now,
	)
	return allowed, isGoverned
}

// EvaluateEmissionReason is EvaluateEmission with the closed deny reason:
// ReasonGranted when allowed, otherwise exactly one of the Reason*
// constants naming the first gate no grant passed. A nil grants slice
// (ReadGrants failing closed on an unreadable registry) maps to
// ReasonGrantsUnreadable; an empty but non-nil slice maps to
// ReasonNoMatchingGrant. The reason never echoes grant contents.
func EvaluateEmissionReason(
	grants []ProducerGrant,
	governed []GovernedKind,
	producerID, version, kind, schemaVersion string,
	scopes []string,
	now time.Time,
) (allowed, isGoverned bool, reason string) {
	if len(governed) == 0 {
		return false, true, ReasonSchemaNotCovered
	}
	trimmedKind := strings.TrimSpace(kind)
	wantVersion, ok := GovernedSchemaVersion(governed, trimmedKind)
	if !ok {
		return false, false, ReasonSchemaNotCovered
	}
	if schemaVersion != wantVersion {
		return false, true, ReasonSchemaNotCovered
	}
	if grants == nil {
		return false, true, ReasonGrantsUnreadable
	}

	declared := declaredScopes(scopes)
	wantGrantVersion := NormalizeGrantVersion(version)
	var matched, live, unexpired, scoped []ProducerGrant
	for _, grant := range grants {
		if grant.ProducerID != producerID ||
			NormalizeGrantVersion(grant.Version) != wantGrantVersion ||
			grant.Kind != trimmedKind {
			continue
		}
		matched = append(matched, grant)
		if grant.Revoked {
			continue
		}
		live = append(live, grant)
		if now.IsZero() || !now.Before(grant.ExpiresAt) {
			continue
		}
		unexpired = append(unexpired, grant)
		if !declared[grant.Scope] {
			continue
		}
		scoped = append(scoped, grant)
	}
	switch {
	case len(matched) == 0:
		return false, true, ReasonNoMatchingGrant
	case len(live) == 0:
		return false, true, ReasonRevoked
	case len(unexpired) == 0:
		return false, true, ReasonExpired
	case len(scoped) == 0:
		return false, true, ReasonScopeMismatch
	}
	for _, grant := range scoped {
		if slices.Contains(grant.SchemaVersions, schemaVersion) {
			return true, true, ReasonGranted
		}
	}
	return false, true, ReasonSchemaNotCovered
}

func declaredScopes(scopes []string) map[string]bool {
	declared := make(map[string]bool, len(scopes))
	for _, scope := range scopes {
		if strings.TrimSpace(scope) != "" {
			declared[scope] = true
		}
	}
	return declared
}

// grantedKinds indexes live grants matching producerID, normalized
// version, and declared scopes onto the union of covered schema versions
// per kind. Manifest validation uses it to check that every declared
// schema version has a live grant.
func grantedKinds(
	producerID, version string,
	scopes []string,
	grants []ProducerGrant,
	now time.Time,
) map[string][]string {
	granted := make(map[string][]string)
	declared := declaredScopes(scopes)
	wantVersion := NormalizeGrantVersion(version)
	for _, grant := range grants {
		if grant.Revoked || now.IsZero() || !now.Before(grant.ExpiresAt) {
			continue
		}
		if grant.ProducerID != producerID || NormalizeGrantVersion(grant.Version) != wantVersion {
			continue
		}
		if !declared[grant.Scope] {
			continue
		}
		granted[grant.Kind] = append(granted[grant.Kind], grant.SchemaVersions...)
	}
	return granted
}
