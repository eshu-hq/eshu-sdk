// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"fmt"
	"strings"
)

// QueryProfile names one supported query runtime profile.
type QueryProfile string

// Query profiles define the supported runtime evidence tiers.
const (
	// ProfileLocalLightweight serves bounded content-backed local reads.
	ProfileLocalLightweight QueryProfile = "local_lightweight"
	// ProfileLocalAuthoritative serves authoritative local reads.
	ProfileLocalAuthoritative QueryProfile = "local_authoritative"
	// ProfileLocalFullStack serves the full local stack.
	ProfileLocalFullStack QueryProfile = "local_full_stack"
	// ProfileProduction serves the production deployment.
	ProfileProduction QueryProfile = "production"
)

// GraphBackend names one supported graph adapter.
//
// Declared locally rather than imported from wirecontract so runtimecontract
// and wirecontract stay zero-cross-dependency leaf modules; parity across both
// packages is enforced by scripts/ci/test-httpwire-parity.sh.
type GraphBackend string

// Graph backends define the canonical and legacy adapter identifiers.
const (
	// GraphBackendNeo4j selects the canonical Neo4j graph backend.
	GraphBackendNeo4j GraphBackend = "neo4j"
	// GraphBackendNornicDB selects the legacy NornicDB adapter identifier
	// (not supported for deployment).
	GraphBackendNornicDB GraphBackend = "nornicdb"
)

// ParseGraphBackend validates raw against the known graph backend identifiers.
// An empty or whitespace-only value selects the canonical Neo4j default.
func ParseGraphBackend(raw string) (GraphBackend, error) {
	switch GraphBackend(strings.TrimSpace(raw)) {
	case "", GraphBackendNeo4j:
		return GraphBackendNeo4j, nil
	case GraphBackendNornicDB:
		return GraphBackendNornicDB, nil
	default:
		return "", fmt.Errorf("invalid graph backend %q", strings.TrimSpace(raw))
	}
}

// NormalizeQueryProfile returns a supported profile or the empty profile.
func NormalizeQueryProfile(raw string) QueryProfile {
	profile, err := ParseQueryProfile(raw)
	if err != nil {
		return ""
	}
	return profile
}

// ParseQueryProfile validates raw against the supported query profiles. An
// empty value parses to the empty profile without error.
func ParseQueryProfile(raw string) (QueryProfile, error) {
	switch QueryProfile(strings.TrimSpace(raw)) {
	case "":
		return "", nil
	case ProfileLocalLightweight:
		return ProfileLocalLightweight, nil
	case ProfileLocalAuthoritative:
		return ProfileLocalAuthoritative, nil
	case ProfileLocalFullStack:
		return ProfileLocalFullStack, nil
	case ProfileProduction:
		return ProfileProduction, nil
	default:
		return "", fmt.Errorf("invalid query profile %q", strings.TrimSpace(raw))
	}
}
