// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package bundle

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// IndexFile is the manifest name inside a schema bundle directory.
const IndexFile = "index.json"

// Entry is one bundle in index.json. Field order is the on-disk key order.
type Entry struct {
	File            string `json:"file"`
	Source          string `json:"source"`
	Major           int    `json:"major"`
	Version         string `json:"version"`
	SHA256          string `json:"sha256"`
	ResourceCount   int    `json:"resource_count"`
	DataSourceCount int    `json:"data_source_count"`
}

var (
	sourcePattern   = regexp.MustCompile(`^([a-z0-9]+(?:-[a-z0-9]+)*)/([a-z0-9]+(?:-[a-z0-9]+)*)$`)
	fileNamePattern = regexp.MustCompile(`^([a-z0-9]+(?:-[a-z0-9]+)*)\.([a-z0-9]+(?:-[a-z0-9]+)*)\.v(0|[1-9][0-9]{0,5})\.json\.gz$`)
	versionPattern  = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	sha256Pattern   = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// FileName returns the bundle file name for a canonical public-registry
// source ("<namespace>/<type>") and major: "<namespace>.<type>.v<major>.json.gz".
func FileName(source string, major int) (string, error) {
	m := sourcePattern.FindStringSubmatch(source)
	if m == nil {
		return "", fmt.Errorf("bundle source %q is not a canonical <namespace>/<type>", source)
	}
	if major < 0 {
		return "", fmt.Errorf("bundle major %d is negative", major)
	}
	return fmt.Sprintf("%s.%s.v%d.json.gz", m[1], m[2], major), nil
}

// ParseFileName splits a bundle file name into its canonical source and major.
func ParseFileName(name string) (source string, major int, ok bool) {
	m := fileNamePattern.FindStringSubmatch(name)
	if m == nil {
		return "", 0, false
	}
	major, err := strconv.Atoi(m[3])
	if err != nil {
		return "", 0, false
	}
	return m[1] + "/" + m[2], major, true
}

// Checksum returns the lowercase hex SHA-256 of data.
func Checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Validate checks one entry's internal consistency: canonical source, file
// name derived from (source, major), an exact X.Y.Z version whose major
// equals Major, a lowercase hex SHA-256, and non-negative counts.
func (e Entry) Validate() error {
	want, err := FileName(e.Source, e.Major)
	if err != nil {
		return err
	}
	if e.File != want {
		return fmt.Errorf("index entry file %q, want %q for %s v%d", e.File, want, e.Source, e.Major)
	}
	m := versionPattern.FindStringSubmatch(e.Version)
	if m == nil {
		return fmt.Errorf("index entry %s version %q is not an exact X.Y.Z release", e.File, e.Version)
	}
	if m[1] != strconv.Itoa(e.Major) {
		return fmt.Errorf("index entry %s version %q is not major %d", e.File, e.Version, e.Major)
	}
	if !sha256Pattern.MatchString(e.SHA256) {
		return fmt.Errorf("index entry %s sha256 %q is not 64 lowercase hex", e.File, e.SHA256)
	}
	if e.ResourceCount < 0 || e.DataSourceCount < 0 {
		return fmt.Errorf("index entry %s has negative counts", e.File)
	}
	return nil
}

func entryLess(a, b Entry) bool {
	if a.Source != b.Source {
		return a.Source < b.Source
	}
	return a.Major < b.Major
}

// ParseIndex decodes index.json strictly: unknown fields, invalid entries,
// duplicate (source, major) pairs and unsorted order all fail.
func ParseIndex(data []byte) ([]Entry, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var entries []Entry
	if err := dec.Decode(&entries); err != nil {
		return nil, fmt.Errorf("decode %s: %w", IndexFile, err)
	}
	if err := expectEOF(dec); err != nil {
		return nil, fmt.Errorf("decode %s: %w", IndexFile, err)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("%s lists no bundles", IndexFile)
	}
	for i, e := range entries {
		if err := e.Validate(); err != nil {
			return nil, err
		}
		if i > 0 {
			prev := entries[i-1]
			if prev.Source == e.Source && prev.Major == e.Major {
				return nil, fmt.Errorf("%s lists %s v%d twice", IndexFile, e.Source, e.Major)
			}
			if !entryLess(prev, e) {
				return nil, fmt.Errorf("%s is not sorted by (source, major) at %s", IndexFile, e.File)
			}
		}
	}
	return entries, nil
}

// MarshalIndex renders entries sorted by (source, major), one compact entry
// per line, so the manifest stays small, diffable and under the line cap.
func MarshalIndex(entries []Entry) ([]byte, error) {
	sorted := append([]Entry(nil), entries...)
	sort.SliceStable(sorted, func(i, j int) bool { return entryLess(sorted[i], sorted[j]) })
	lines := make([]string, 0, len(sorted))
	for i, e := range sorted {
		if err := e.Validate(); err != nil {
			return nil, err
		}
		if i > 0 && sorted[i-1].Source == e.Source && sorted[i-1].Major == e.Major {
			return nil, fmt.Errorf("duplicate index entry %s v%d", e.Source, e.Major)
		}
		line, err := json.Marshal(e)
		if err != nil {
			return nil, fmt.Errorf("encode index entry: %w", err)
		}
		lines = append(lines, "  "+string(line))
	}
	if len(lines) == 0 {
		return nil, errors.New("refusing to write an empty index")
	}
	return []byte("[\n" + strings.Join(lines, ",\n") + "\n]\n"), nil
}

// Upsert replaces the entry with the same (source, major) or appends it,
// returning a new sorted slice. Entries for other majors or sources are kept.
func Upsert(entries []Entry, e Entry) []Entry {
	out := make([]Entry, 0, len(entries)+1)
	for _, existing := range entries {
		if existing.Source == e.Source && existing.Major == e.Major {
			continue
		}
		out = append(out, existing)
	}
	out = append(out, e)
	sort.SliceStable(out, func(i, j int) bool { return entryLess(out[i], out[j]) })
	return out
}

// CanonicalProviderKey reduces a provider_schemas key from a public registry
// ("registry.terraform.io/<ns>/<type>", "registry.opentofu.org/<ns>/<type>"
// or "<ns>/<type>") to "<ns>/<type>". Private-registry keys are rejected:
// only public-registry providers are packaged.
func CanonicalProviderKey(key string) (string, error) {
	k := strings.ToLower(strings.TrimSpace(key))
	for _, host := range []string{"registry.terraform.io/", "registry.opentofu.org/"} {
		if rest, ok := strings.CutPrefix(k, host); ok {
			k = rest
			break
		}
	}
	if !sourcePattern.MatchString(k) {
		return "", fmt.Errorf("provider key %q is not a public-registry <namespace>/<type>", key)
	}
	return k, nil
}
