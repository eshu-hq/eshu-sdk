// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"errors"
	"fmt"
	"regexp"
)

// repositorySchemaV1 matches the version-1 schema line of repository facts.
// The imports_map carve-out never applies to another major version, to a
// prerelease, or to a malformed version string.
var repositorySchemaV1 = regexp.MustCompile(`^1\.[0-9]+\.[0-9]+$`)

const (
	repositoryFactKind       = "repository"
	repositoryImportsMapKey  = "imports_map"
)

// validateRepositoryField admits the root imports_map field of version-1
// repository facts. imports_map maps parsed source-code symbol names (which
// may legitimately contain substrings such as "secret", "password", or
// "token", for example "read_secret") to lists of repository-relative file
// paths — never secret values or nested objects. It reports handled=true when
// it fully validated the field so the caller skips the generic key heuristic
// for it. Any value outside map[string][]string (or null) fails closed here,
// and unknown Go types return errCanonicalPayloadRequired so the wire form is
// checked.
func validateRepositoryField(value any, key, kind, schema string) (bool, error) {
	if kind != repositoryFactKind || key != repositoryImportsMapKey || !repositorySchemaV1.MatchString(schema) {
		return false, nil
	}
	return true, validateRepositoryImportsMap(value)
}

func validateRepositoryImportsMap(value any) error {
	switch typed := value.(type) {
	case nil, map[string][]string:
		return nil
	case map[string]any:
		for symbol, rawPaths := range typed {
			if err := validateRepositoryImportsMapPaths(rawPaths); err != nil {
				if errors.Is(err, errCanonicalPayloadRequired) {
					return err
				}
				return fmt.Errorf("symbol %q: %w", symbol, err)
			}
		}
		return nil
	default:
		if isKnownNonObject(value) {
			return errors.New("must be an object mapping symbol names to arrays of file paths, or null")
		}
		return errCanonicalPayloadRequired
	}
}

func validateRepositoryImportsMapPaths(value any) error {
	switch typed := value.(type) {
	case nil, []string:
		return nil
	case []any:
		for _, elem := range typed {
			if _, ok := elem.(string); ok {
				continue
			}
			if isKnownNonString(elem) {
				return errors.New("paths must be an array of strings or null")
			}
			return errCanonicalPayloadRequired
		}
		return nil
	default:
		if isKnownNonSlice(value) {
			return errors.New("paths must be an array of strings or null")
		}
		return errCanonicalPayloadRequired
	}
}

func isKnownNonObject(value any) bool {
	switch value.(type) {
	case string, bool, []any, []string,
		float64, float32, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return true
	default:
		return false
	}
}

func isKnownNonSlice(value any) bool {
	switch value.(type) {
	case string, bool, map[string]any, map[string]string,
		float64, float32, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return true
	default:
		return false
	}
}
