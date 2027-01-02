// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"gopkg.in/yaml.v3"
)

type loadedRun struct {
	root             string
	corpus           Corpus
	targetPack       string
	targetBytes      []byte
	invalidPackBytes []namedDoc
	packs            map[string]collectorpack.Pack
}

type namedDoc struct {
	name string
	data []byte
}

func loadRun(opts Options) (*loadedRun, error) {
	packPath := strings.TrimSpace(opts.PackPath)
	fixturesPath := strings.TrimSpace(opts.FixturesPath)
	if fixturesPath != "" && packPath == "" {
		return nil, errors.New("fixtures path requires pack path")
	}
	if packPath != "" {
		return loadExternalRun(packPath, fixturesPath)
	}
	var (
		corpus Corpus
		root   string
		err    error
	)
	switch {
	case opts.Corpus != nil:
		corpus = *opts.Corpus
		root = strings.TrimSpace(opts.CorpusRoot)
		if err := checkRelativePaths(corpus); err != nil {
			return nil, fmt.Errorf("collector-pack corpus: %w", err)
		}
	case strings.TrimSpace(opts.CorpusDir) != "":
		root = strings.TrimSpace(opts.CorpusDir)
		corpus, err = ReadCorpus(filepath.Join(root, "corpus.yaml"))
		if err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("either PackPath, CorpusDir, or Corpus must be provided")
	}
	if root != "" {
		if root, err = filepath.Abs(root); err != nil {
			return nil, fmt.Errorf("resolve corpus root: %w", err)
		}
	}
	if len(corpus.ValidPacks) == 0 {
		return nil, errors.New("collector-pack corpus lists zero valid packs")
	}
	return &loadedRun{root: root, corpus: corpus, packs: map[string]collectorpack.Pack{}}, nil
}

func loadExternalRun(packPath, fixturesPath string) (*loadedRun, error) {
	absPack, err := filepath.Abs(packPath)
	if err != nil {
		return nil, fmt.Errorf("resolve pack path: %w", err)
	}
	data, err := readLocalFile(absPack)
	if err != nil {
		return nil, fmt.Errorf("read pack %s: %w", absPack, err)
	}
	if fixturesPath == "" {
		fixturesPath = discoverCompanionFixtures(absPack)
	}
	if fixturesPath == "" {
		return nil, fmt.Errorf("pack %s has no companion fixtures; pass FixturesPath or place <pack>.fixtures.yaml beside the pack", filepath.Base(absPack))
	}
	corpus, root, err := loadCompanionFixtures(fixturesPath)
	if err != nil {
		return nil, err
	}
	run := &loadedRun{
		root: root, corpus: corpus, targetPack: absPack, targetBytes: data,
		packs: map[string]collectorpack.Pack{},
	}
	// Every fixture case runs against the target pack; a fixtures file
	// describes exactly one pack.
	for i := range run.corpus.Positive {
		run.corpus.Positive[i].Pack = absPack
	}
	for i := range run.corpus.Negative {
		run.corpus.Negative[i].Pack = absPack
	}
	run.corpus.ValidPacks = []string{absPack}
	if len(run.corpus.InvalidPacks) == 0 {
		run.invalidPackBytes = syntheticInvalidPacks(data)
	}
	return run, nil
}

// ReadCorpus reads and validates a collector-pack corpus or fixtures YAML
// file. Every pack and cassette path must be relative to the corpus
// directory; absolute paths are rejected. Unknown fields and trailing YAML
// documents are rejected. See readLocalFile for the symlink rule.
func ReadCorpus(path string) (Corpus, error) {
	data, err := readLocalFile(path)
	if err != nil {
		return Corpus{}, fmt.Errorf("read collector-pack corpus %s: %w", path, err)
	}
	var corpus Corpus
	if len(bytes.TrimSpace(data)) > 0 {
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(&corpus); err != nil {
			return Corpus{}, fmt.Errorf("decode collector-pack corpus %s: %w", path, err)
		}
		var extra yaml.Node
		if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
			return Corpus{}, fmt.Errorf("decode collector-pack corpus %s: unexpected second document", path)
		}
	}
	if corpus.SchemaVersion != 0 && corpus.SchemaVersion != 1 {
		return Corpus{}, fmt.Errorf("collector-pack corpus %s has unsupported schema_version %d", path, corpus.SchemaVersion)
	}
	for _, group := range [][]Case{corpus.Positive, corpus.Negative} {
		for _, tc := range group {
			if strings.TrimSpace(tc.ID) == "" || strings.TrimSpace(tc.Cassette) == "" {
				return Corpus{}, fmt.Errorf("collector-pack corpus %s: every case needs id and cassette", path)
			}
		}
	}
	if err := checkRelativePaths(corpus); err != nil {
		return Corpus{}, fmt.Errorf("collector-pack corpus %s: %w", path, err)
	}
	return corpus, nil
}

// checkRelativePaths rejects absolute pack and cassette paths so a corpus
// cannot name files by host location instead of by corpus-relative path.
func checkRelativePaths(corpus Corpus) error {
	paths := append(slices.Clone(corpus.ValidPacks), corpus.InvalidPacks...)
	for _, group := range [][]Case{corpus.Positive, corpus.Negative} {
		for _, tc := range group {
			paths = append(paths, tc.Pack, tc.Cassette)
		}
	}
	for _, p := range paths {
		if filepath.IsAbs(p) {
			return fmt.Errorf("path %q must be relative to the corpus directory", p)
		}
	}
	return nil
}

func discoverCompanionFixtures(packPath string) string {
	dir := filepath.Dir(packPath)
	stem := strings.TrimSuffix(filepath.Base(packPath), filepath.Ext(packPath))
	for _, candidate := range []string{
		packPath + ".fixtures.yaml",
		filepath.Join(dir, stem+".fixtures.yaml"),
		filepath.Join(dir, stem+".fixtures", "fixtures.yaml"),
		filepath.Join(dir, "fixtures.yaml"),
	} {
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
	}
	return ""
}

func loadCompanionFixtures(fixturesPath string) (Corpus, string, error) {
	abs, err := filepath.Abs(fixturesPath)
	if err != nil {
		return Corpus{}, "", fmt.Errorf("resolve fixtures path: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return Corpus{}, "", fmt.Errorf("stat fixtures %s: %w", filepath.Base(abs), err)
	}
	path, root := abs, filepath.Dir(abs)
	if st.IsDir() {
		path, root = filepath.Join(abs, "fixtures.yaml"), abs
	}
	corpus, err := ReadCorpus(path)
	if err != nil {
		return Corpus{}, "", err
	}
	return corpus, root, nil
}

func (r *loadedRun) resolvePath(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(r.root, rel)
}

// readPack returns the raw bytes of one pack path.
func (r *loadedRun) readPack(rel string) ([]byte, string, error) {
	path := r.resolvePath(rel)
	if r.targetPack != "" && path == r.targetPack {
		return r.targetBytes, path, nil
	}
	data, err := readLocalFile(path)
	if err != nil {
		return nil, path, fmt.Errorf("read pack %s: %w", rel, err)
	}
	return data, path, nil
}

// loadPack decodes and caches one pack.
func (r *loadedRun) loadPack(rel string) (collectorpack.Pack, error) {
	data, path, err := r.readPack(rel)
	if err != nil {
		return collectorpack.Pack{}, err
	}
	if cached, ok := r.packs[path]; ok {
		return cached, nil
	}
	p, err := collectorpack.Decode(data)
	if err != nil {
		return collectorpack.Pack{}, fmt.Errorf("pack %s: %w", rel, err)
	}
	r.packs[path] = p
	return p, nil
}

func (r *loadedRun) loadCassette(rel string) (Cassette, error) {
	data, err := readLocalFile(r.resolvePath(rel))
	if err != nil {
		return Cassette{}, fmt.Errorf("read cassette %s: %w", rel, err)
	}
	c, err := decodeCassette(data)
	if err != nil {
		return Cassette{}, fmt.Errorf("cassette %s: %w", rel, err)
	}
	return c, nil
}

// readLocalFile opens the parent directory of path with os.OpenRoot and reads
// the final path component inside it. Only that final component is confined:
// a symlinked file pointing outside its parent directory fails closed, while
// symlinks in the parent path itself resolve normally.
func readLocalFile(path string) ([]byte, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(filepath.Dir(abs))
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(filepath.Base(abs))
}
