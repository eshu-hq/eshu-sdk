// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/eshu-hq/eshu-sdk/terraformschema/internal/bundle"
)

// Registry is an immutable, concurrency-safe set of loaded provider schema
// bundles keyed by canonical provider source and major version. Every value
// a Registry returns is a copy the caller owns.
type Registry struct {
	providers     map[string]*providerBundles
	sources       []string
	resourceTypes []string
	unionCache    sync.Map // unionKey -> *unionResult
}

type providerBundles struct {
	source  string
	majors  []int
	byMajor map[int]*schemaBundle
}

type schemaBundle struct {
	file        string
	version     string
	major       int
	resources   map[string]BlockSchema
	dataSources map[string]BlockSchema
}

func (b *schemaBundle) schemas(kind Kind) map[string]BlockSchema {
	if kind == KindDataSource {
		return b.dataSources
	}
	return b.resources
}

var defaultRegistry = sync.OnceValues(LoadEmbedded)

// Default returns the registry over the embedded bundles, loaded once per
// process. A load error is returned on every call.
func Default() (*Registry, error) { return defaultRegistry() }

// LoadEmbedded loads a fresh registry from EmbeddedSchemasFS().
func LoadEmbedded() (*Registry, error) { return LoadFromFS(EmbeddedSchemasFS()) }

// LoadFromDir loads a registry from a directory on disk (see LoadFromFS).
func LoadFromDir(dir string) (*Registry, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("terraform schema dir %q: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("terraform schema dir %q is not a directory", dir)
	}
	return LoadFromFS(os.DirFS(dir))
}

// LoadFromFS loads every schema bundle at the root of fsys.
//
// When index.json is present the load is strict: every *.json and *.json.gz
// file must be listed and every listed file must exist, each file's SHA-256
// must match, each document must carry exactly the one provider its entry
// names, and its resource and data-source counts must match. Without an index
// (for example an operator ESHU_TERRAFORM_SCHEMA_DIR holding raw
// "<provider>-<version>.json.gz" files) every *.json and *.json.gz file is
// loaded in name order and the major comes from the file name. Either way a
// corrupt gzip or JSON document, an empty provider_schemas map, or two
// bundles for one (source, major) fails the whole load.
func LoadFromFS(fsys fs.FS) (*Registry, error) {
	if fsys == nil {
		return nil, errors.New("load terraform schemas: nil filesystem")
	}
	names, err := schemaFileNames(fsys)
	if err != nil {
		return nil, err
	}
	r := &Registry{providers: map[string]*providerBundles{}}
	index, err := fs.ReadFile(fsys, bundle.IndexFile)
	switch {
	case err == nil:
		err = r.loadIndexed(fsys, index, names)
	case errors.Is(err, fs.ErrNotExist):
		err = r.loadUnindexed(fsys, names)
	default:
		err = fmt.Errorf("read %s: %w", bundle.IndexFile, err)
	}
	if err != nil {
		return nil, err
	}
	r.finish()
	return r, nil
}

func schemaFileNames(fsys fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("list terraform schemas: %w", err)
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || name == bundle.IndexFile {
			continue
		}
		if strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".json.gz") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names, nil
}

func (r *Registry) loadIndexed(fsys fs.FS, index []byte, names []string) error {
	entries, err := bundle.ParseIndex(index)
	if err != nil {
		return err
	}
	listed := make(map[string]bool, len(entries))
	for _, e := range entries {
		listed[e.File] = true
	}
	for _, name := range names {
		if !listed[name] {
			return fmt.Errorf("schema file %q is not listed in %s", name, bundle.IndexFile)
		}
	}
	for _, e := range entries {
		data, err := fs.ReadFile(fsys, e.File)
		if err != nil {
			return fmt.Errorf("read indexed schema %q: %w", e.File, err)
		}
		if got := bundle.Checksum(data); got != e.SHA256 {
			return fmt.Errorf("schema %q sha256 %s does not match %s entry %s", e.File, got, bundle.IndexFile, e.SHA256)
		}
		doc, err := decodeDocument(data, e.File)
		if err != nil {
			return fmt.Errorf("read schema %q: %w", e.File, err)
		}
		if len(doc.ProviderSchemas) != 1 {
			return fmt.Errorf("schema %q carries %d providers, want exactly 1", e.File, len(doc.ProviderSchemas))
		}
		for key, p := range doc.ProviderSchemas {
			canonical, _, err := providerKeySource(key)
			if err != nil {
				return fmt.Errorf("schema %q: %w", e.File, err)
			}
			if canonical != e.Source {
				return fmt.Errorf("schema %q provider %q is not %s source %q", e.File, key, bundle.IndexFile, e.Source)
			}
			if len(p.ResourceSchemas) != e.ResourceCount || len(p.DataSourceSchemas) != e.DataSourceCount {
				return fmt.Errorf("schema %q counts %d/%d do not match %s entry %d/%d", e.File,
					len(p.ResourceSchemas), len(p.DataSourceSchemas), bundle.IndexFile, e.ResourceCount, e.DataSourceCount)
			}
			if err := r.add(canonical, e.Major, e.Version, e.File, p); err != nil {
				return err
			}
		}
	}
	return nil
}

// legacyVersion matches "<name>-<version>.json[.gz]" schema file names.
var legacyVersion = regexp.MustCompile(`-v?([0-9]+\.[0-9]+\.[0-9]+[0-9a-z.+-]*)\.json(?:\.gz)?$`)

func (r *Registry) loadUnindexed(fsys fs.FS, names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("no terraform schema files (*.json, *.json.gz) found")
	}
	for _, name := range names {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return fmt.Errorf("read schema %q: %w", name, err)
		}
		doc, err := decodeDocument(data, name)
		if err != nil {
			return fmt.Errorf("read schema %q: %w", name, err)
		}
		major, version := 0, ""
		if src, m, ok := bundle.ParseFileName(name); ok {
			major = m
			if len(doc.ProviderSchemas) != 1 {
				return fmt.Errorf("schema %q carries %d providers, want exactly 1", name, len(doc.ProviderSchemas))
			}
			for key := range doc.ProviderSchemas {
				if canonical, _, err := providerKeySource(key); err != nil || canonical != src {
					return fmt.Errorf("schema %q provider %q does not match its file name", name, key)
				}
			}
		} else if m := legacyVersion.FindStringSubmatch(name); m != nil {
			version = m[1]
			if parsed, ok := ParseMajorVersion(version); ok {
				major = parsed
			}
		}
		for _, key := range sortedKeys(doc.ProviderSchemas) {
			_, canonical, err := providerKeySource(key)
			if err != nil {
				return fmt.Errorf("schema %q: %w", name, err)
			}
			if err := r.add(canonical, major, version, name, doc.ProviderSchemas[key]); err != nil {
				return err
			}
		}
	}
	return nil
}

// providerKeySource canonicalizes a provider_schemas key. verbatim ignores
// the alias table (an indexed bundle must hold exactly the provider its entry
// names); normalized applies it (an unindexed legacy bundle for a retired
// namespace is served under its successor).
func providerKeySource(key string) (verbatim, normalized string, err error) {
	p, err := parseSource(key)
	if err != nil {
		return "", "", err
	}
	normalized = p.source.Canonical()
	if p.aliasedFrom != "" {
		return p.aliasedFrom, normalized, nil
	}
	return normalized, normalized, nil
}

func (r *Registry) add(source string, major int, version, file string, p bundle.Provider) error {
	pb := r.providers[source]
	if pb == nil {
		pb = &providerBundles{source: source, byMajor: map[int]*schemaBundle{}}
		r.providers[source] = pb
	}
	if prev, dup := pb.byMajor[major]; dup {
		return fmt.Errorf("duplicate terraform schema bundle for %s v%d: %q and %q", source, major, prev.file, file)
	}
	b := &schemaBundle{
		file:        file,
		version:     version,
		major:       major,
		resources:   make(map[string]BlockSchema, len(p.ResourceSchemas)),
		dataSources: make(map[string]BlockSchema, len(p.DataSourceSchemas)),
	}
	for name, s := range p.ResourceSchemas {
		b.resources[name] = convertBlock(s.Block, "")
	}
	for name, s := range p.DataSourceSchemas {
		b.dataSources[name] = convertBlock(s.Block, "")
	}
	pb.byMajor[major] = b
	pb.majors = append(pb.majors, major)
	return nil
}

func (r *Registry) finish() {
	seen := map[string]bool{}
	for source, pb := range r.providers {
		r.sources = append(r.sources, source)
		slices.Sort(pb.majors)
		for _, b := range pb.byMajor {
			for name := range b.resources {
				seen[name] = true
			}
		}
	}
	slices.Sort(r.sources)
	r.resourceTypes = sortedKeys(seen)
}

// lookupProvider resolves a provider source to its bundles. A bare type
// prefers hashicorp/<type>, then the one bundled public namespace providing
// <type>; several such namespaces are ambiguous. A nil result with a nil
// error means the provider is not bundled.
func (r *Registry) lookupProvider(raw string) (*providerBundles, parsedSource, error) {
	p, err := parseSource(raw)
	if err != nil {
		return nil, p, err
	}
	canonical := p.source.Canonical()
	if pb := r.providers[canonical]; pb != nil || !p.bare {
		return pb, p, nil
	}
	var candidates []string
	for _, source := range r.sources {
		if _, typ, ok := strings.Cut(source, "/"); ok && typ == p.source.Type {
			candidates = append(candidates, source)
		}
	}
	switch len(candidates) {
	case 0:
		return nil, p, nil
	case 1:
		ns, typ, _ := strings.Cut(candidates[0], "/")
		p.source.Namespace, p.source.Type = ns, typ
		return r.providers[candidates[0]], p, nil
	default:
		return nil, p, fmt.Errorf("%w: %q matches %v", ErrAmbiguousProviderSource, raw, candidates)
	}
}
