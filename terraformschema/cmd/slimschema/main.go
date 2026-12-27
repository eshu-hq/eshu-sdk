// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Command slimschema packages one raw `terraform providers schema -json`
// document into a terraformschema bundle: it slims the document, proves the
// resource, data-source, sensitive and write-only counts survived, writes
// "<namespace>.<type>.v<major>.json.gz" with deterministic gzip, and upserts
// that bundle's entry in index.json without touching any other entry.
//
// Usage:
//
//	slimschema -in raw.json -source hashicorp/aws -major 6 -version 6.75.0 -out-dir schemas
//
// -in may name a gzip file (".gz"), which lets existing bundles be re-slimmed.
package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/eshu-hq/eshu-sdk/terraformschema/internal/bundle"
)

// maxRawBytes caps one raw (unslimmed) schema document.
const maxRawBytes = 512 << 20

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type options struct {
	in, source, version, outDir string
	major                       int
}

func run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("slimschema", flag.ContinueOnError)
	fl.SetOutput(stderr)
	var o options
	fl.StringVar(&o.in, "in", "", "raw schema JSON (or .gz) to package")
	fl.StringVar(&o.source, "source", "", "canonical provider source, <namespace>/<type>")
	fl.IntVar(&o.major, "major", -1, "provider major version of the bundle")
	fl.StringVar(&o.version, "version", "", "exact resolved provider version, X.Y.Z")
	fl.StringVar(&o.outDir, "out-dir", "", "bundle directory holding index.json")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if fl.NArg() != 0 || o.in == "" || o.source == "" || o.major < 0 || o.version == "" || o.outDir == "" {
		_, _ = fmt.Fprintln(stderr, "slimschema: -in, -source, -major, -version and -out-dir are required")
		return 2
	}
	summary, err := pack(o)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "slimschema: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, summary)
	return 0
}

func pack(o options) (string, error) {
	file, err := bundle.FileName(o.source, o.major)
	if err != nil {
		return "", err
	}
	raw, err := readRaw(o.in)
	if err != nil {
		return "", err
	}
	res, err := bundle.Slim(bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("%s: %w", o.in, err)
	}
	key, err := bundle.CanonicalProviderKey(res.ProviderKey)
	if err != nil {
		return "", err
	}
	if key != o.source {
		return "", fmt.Errorf("%s holds provider %q, not %s", o.in, res.ProviderKey, o.source)
	}
	gz, err := bundle.EncodeGzip(res.JSON)
	if err != nil {
		return "", err
	}
	entry := bundle.Entry{
		File:            file,
		Source:          o.source,
		Major:           o.major,
		Version:         o.version,
		SHA256:          bundle.Checksum(gz),
		ResourceCount:   res.Counts.Resources,
		DataSourceCount: res.Counts.DataSources,
	}
	if err := entry.Validate(); err != nil {
		return "", err
	}
	entries, err := readIndex(o.outDir)
	if err != nil {
		return "", err
	}
	index, err := bundle.MarshalIndex(bundle.Upsert(entries, entry))
	if err != nil {
		return "", err
	}
	if err := writeAtomic(o.outDir, file, gz); err != nil {
		return "", err
	}
	if err := writeAtomic(o.outDir, bundle.IndexFile, index); err != nil {
		return "", err
	}
	return fmt.Sprintf("packaged %s version=%s resources=%d data_sources=%d sensitive=%d write_only=%d compressed=%d decompressed=%d sha256=%s",
		file, o.version, res.Counts.Resources, res.Counts.DataSources, res.Counts.Sensitive,
		res.Counts.WriteOnly, len(gz), len(res.JSON), entry.SHA256), nil
}

func readRaw(path string) ([]byte, error) {
	f, err := os.Open(path) // #nosec G304 -- operator-chosen input file
	if err != nil {
		return nil, fmt.Errorf("open raw schema: %w", err)
	}
	defer func() { _ = f.Close() }()
	var r io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		zr, err := gzip.NewReader(f)
		if err != nil {
			return nil, fmt.Errorf("decompress %s: %w", path, err)
		}
		defer func() { _ = zr.Close() }()
		r = zr
	}
	data, err := io.ReadAll(io.LimitReader(r, maxRawBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if len(data) > maxRawBytes {
		return nil, fmt.Errorf("%s exceeds %d bytes", path, maxRawBytes)
	}
	return data, nil
}

func readIndex(dir string) ([]bundle.Entry, error) {
	data, err := os.ReadFile(filepath.Join(dir, bundle.IndexFile)) // #nosec G304 -- operator-chosen bundle dir
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read index: %w", err)
	}
	return bundle.ParseIndex(data)
}

// writeAtomic writes data to dir/name through a temp file and rename, so an
// interrupted run never leaves a truncated bundle or index behind.
func writeAtomic(dir, name string, data []byte) error {
	tmp, err := os.CreateTemp(dir, "."+name+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp for %s: %w", name, err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", name, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", name, err)
	}
	if err := os.Chmod(tmpName, 0o644); err != nil { // #nosec G302 -- committed, world-readable bundle
		return fmt.Errorf("chmod %s: %w", name, err)
	}
	if err := os.Rename(tmpName, filepath.Join(dir, name)); err != nil {
		return fmt.Errorf("rename %s: %w", name, err)
	}
	return nil
}
