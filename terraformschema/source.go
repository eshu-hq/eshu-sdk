// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	// DefaultRegistryHost is the host Terraform implies for a source address
	// with no hostname.
	DefaultRegistryHost = "registry.terraform.io"
	// OpenTofuRegistryHost is the public OpenTofu registry. It mirrors the
	// Terraform registry namespace, so its addresses share canonical keys.
	OpenTofuRegistryHost = "registry.opentofu.org"
	// impliedNamespace is the namespace Terraform implies for a bare type.
	impliedNamespace = "hashicorp"
)

// ProviderSource is a parsed Terraform provider source address.
type ProviderSource struct {
	Hostname  string
	Namespace string
	Type      string
}

// Canonical returns the registry-independent key: "<namespace>/<type>" for the
// public Terraform and OpenTofu registries (or an empty hostname), and
// "<hostname>/<namespace>/<type>" for any private registry.
func (s ProviderSource) Canonical() string {
	if isPublicRegistry(s.Hostname) {
		return s.Namespace + "/" + s.Type
	}
	return s.Hostname + "/" + s.Namespace + "/" + s.Type
}

func isPublicRegistry(host string) bool {
	return host == "" || host == DefaultRegistryHost || host == OpenTofuRegistryHost
}

// sourceAliases maps retired public namespaces to their successors. The table
// is closed: only owner-reviewed renames belong here.
var sourceAliases = map[string]string{
	"snowflake-labs/snowflake": "snowflakedb/snowflake",
	"oktadeveloper/okta":       "okta/okta",
}

var (
	labelPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	hostPattern  = regexp.MustCompile(`^[a-z0-9]+(?:[.-][a-z0-9]+)*(?::[0-9]{1,5})?$`)
	aliasPattern = regexp.MustCompile(`^[a-z_][a-z0-9_-]*$`)
)

// parsedSource is the internal parse result: the address, whether the input
// named only a type (so registry lookups may search namespaces), and the
// canonical form an alias rewrote.
type parsedSource struct {
	source      ProviderSource
	bare        bool
	aliasedFrom string
}

// ParseProviderSource parses a provider source address. Input is trimmed and
// lowercased. It accepts "<type>", "<namespace>/<type>",
// "<hostname>/<namespace>/<type>", the state forms `provider["<source>"]` and
// `provider["<source>"].<alias>`, and the legacy `provider.<type>` and
// `provider.<type>.<alias>` forms. A bare type takes Terraform's implied
// "hashicorp" namespace. Retired public namespaces are rewritten through a
// closed alias table (snowflake-labs/snowflake and oktadeveloper/okta).
func ParseProviderSource(raw string) (ProviderSource, error) {
	p, err := parseSource(raw)
	if err != nil {
		return ProviderSource{}, err
	}
	return p.source, nil
}

// NormalizeProviderSource returns the canonical key of a provider source
// address (see ParseProviderSource and ProviderSource.Canonical).
func NormalizeProviderSource(raw string) (string, error) {
	s, err := ParseProviderSource(raw)
	if err != nil {
		return "", err
	}
	return s.Canonical(), nil
}

func parseSource(raw string) (parsedSource, error) {
	input := strings.ToLower(strings.TrimSpace(raw))
	addr, err := stripProviderReference(input)
	if err != nil {
		return parsedSource{}, invalidSource(raw, err.Error())
	}
	parts := strings.Split(addr, "/")
	var out parsedSource
	switch len(parts) {
	case 1:
		out.bare = true
		out.source = ProviderSource{Hostname: DefaultRegistryHost, Namespace: impliedNamespace, Type: parts[0]}
	case 2:
		out.source = ProviderSource{Hostname: DefaultRegistryHost, Namespace: parts[0], Type: parts[1]}
	case 3:
		if !hostPattern.MatchString(parts[0]) {
			return parsedSource{}, invalidSource(raw, "malformed hostname")
		}
		out.source = ProviderSource{Hostname: parts[0], Namespace: parts[1], Type: parts[2]}
	default:
		return parsedSource{}, invalidSource(raw, "too many path segments")
	}
	if !labelPattern.MatchString(out.source.Type) {
		return parsedSource{}, invalidSource(raw, "malformed provider type")
	}
	if !labelPattern.MatchString(out.source.Namespace) {
		return parsedSource{}, invalidSource(raw, "malformed namespace")
	}
	if isPublicRegistry(out.source.Hostname) {
		key := out.source.Namespace + "/" + out.source.Type
		if target, ok := sourceAliases[key]; ok {
			ns, typ, _ := strings.Cut(target, "/")
			out.aliasedFrom = key
			out.source.Namespace, out.source.Type = ns, typ
		}
	}
	return out, nil
}

// stripProviderReference removes the `provider["..."]` and `provider.<type>`
// reference wrappers that Terraform state and plan JSON use.
func stripProviderReference(input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("empty source")
	}
	if rest, ok := strings.CutPrefix(input, `provider["`); ok {
		inner, tail, found := strings.Cut(rest, `"]`)
		if !found {
			return "", fmt.Errorf("unterminated provider reference")
		}
		if tail != "" {
			alias, ok := strings.CutPrefix(tail, ".")
			if !ok || !aliasPattern.MatchString(alias) {
				return "", fmt.Errorf("malformed provider alias")
			}
		}
		if inner == "" {
			return "", fmt.Errorf("empty source")
		}
		return inner, nil
	}
	if rest, ok := strings.CutPrefix(input, "provider."); ok {
		typ, alias, hasAlias := strings.Cut(rest, ".")
		if strings.Contains(typ, "/") {
			return "", fmt.Errorf("legacy provider reference names a bare type only")
		}
		if hasAlias && !aliasPattern.MatchString(alias) {
			return "", fmt.Errorf("malformed provider alias")
		}
		return typ, nil
	}
	return input, nil
}

func invalidSource(raw, reason string) error {
	return fmt.Errorf("%w: %q: %s", ErrInvalidProviderSource, raw, reason)
}
