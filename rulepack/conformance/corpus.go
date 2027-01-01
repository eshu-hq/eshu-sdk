// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/eshu-hq/eshu-sdk/rulepack"
	"github.com/eshu-hq/eshu-sdk/rulepack/evaluator"
	"gopkg.in/yaml.v3"
)

type loadedRun struct {
	root                  string
	corpus                Corpus
	targetPack            string
	targetName            string
	targetBytes           []byte
	requireAllIntentKinds bool
	packCache             map[string]rulepack.Pack
	invalidPacks          []string
	invalidPackBytes      [][]byte
}

func loadRun(opts Options) (*loadedRun, error) {
	packPath := strings.TrimSpace(opts.PackPath)
	fixturesPath := strings.TrimSpace(opts.FixturesPath)
	if fixturesPath != "" && packPath == "" {
		return nil, fmt.Errorf("fixtures path requires pack path")
	}
	if packPath != "" {
		return loadExternalRun(packPath, fixturesPath, opts.RequireAllIntentKinds)
	}
	if opts.Corpus != nil {
		corpus := *opts.Corpus
		if len(corpus.ValidPacks) == 0 {
			return nil, fmt.Errorf("supplied correlation-dsl corpus lists zero valid packs")
		}
		root := strings.TrimSpace(opts.CorpusRoot)
		if root != "" {
			abs, err := filepath.Abs(root)
			if err != nil {
				return nil, fmt.Errorf("resolve corpus root: %w", err)
			}
			root = abs
		}
		invalidBytes := [][]byte(nil)
		if len(corpus.InvalidPacks) == 0 {
			invalidBytes = syntheticInvalidPacks()
		}
		return &loadedRun{
			root:                  root,
			corpus:                corpus,
			packCache:             map[string]rulepack.Pack{},
			requireAllIntentKinds: opts.RequireAllIntentKinds,
			invalidPacks:          append([]string(nil), corpus.InvalidPacks...),
			invalidPackBytes:      invalidBytes,
		}, nil
	}

	dir := strings.TrimSpace(opts.CorpusDir)
	if dir == "" {
		return nil, fmt.Errorf("either PackPath, CorpusDir, or Corpus must be provided")
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve corpus dir: %w", err)
	}
	corpusPath := filepath.Join(root, "corpus.yaml")
	corpus, err := ReadCorpus(corpusPath)
	if err != nil {
		return nil, err
	}
	if len(corpus.ValidPacks) == 0 {
		return nil, fmt.Errorf("correlation-dsl corpus %s lists zero valid packs", corpusPath)
	}
	invalidBytes := [][]byte(nil)
	if len(corpus.InvalidPacks) == 0 {
		invalidBytes = syntheticInvalidPacks()
	}
	return &loadedRun{
		root:                  root,
		corpus:                corpus,
		packCache:             map[string]rulepack.Pack{},
		requireAllIntentKinds: opts.RequireAllIntentKinds,
		invalidPacks:          append([]string(nil), corpus.InvalidPacks...),
		invalidPackBytes:      invalidBytes,
	}, nil
}

func loadExternalRun(packPath, fixturesPath string, requireAll bool) (*loadedRun, error) {
	absPack, err := filepath.Abs(packPath)
	if err != nil {
		return nil, fmt.Errorf("resolve pack path: %w", err)
	}
	// #nosec G304 -- offline conformance runner reads the operator-supplied pack YAML file
	data, err := os.ReadFile(absPack)
	if err != nil {
		return nil, fmt.Errorf("read pack %s: %w", absPack, err)
	}
	run := &loadedRun{
		targetPack:            absPack,
		targetBytes:           data,
		requireAllIntentKinds: requireAll,
		packCache:             map[string]rulepack.Pack{},
	}
	if decoded, decodeErr := rulepack.Decode(data); decodeErr == nil {
		run.targetName = decoded.Metadata.Name
	}

	if fixturesPath == "" {
		fixturesPath = discoverCompanionFixtures(absPack)
	}
	if fixturesPath == "" {
		return nil, fmt.Errorf("pack %s has no companion fixtures; pass FixturesPath or place <pack>.fixtures.yaml beside the pack", absPack)
	}
	fixtureCorpus, fixtureRoot, err := loadCompanionFixtures(fixturesPath, absPack)
	if err != nil {
		return nil, err
	}
	run.root = fixtureRoot
	run.corpus = fixtureCorpus
	if len(fixtureCorpus.InvalidPacks) > 0 {
		run.invalidPacks = append([]string(nil), fixtureCorpus.InvalidPacks...)
	} else {
		run.invalidPackBytes = syntheticInvalidPacks()
	}
	if err := run.filterCorpusToTargetPack(); err != nil {
		return nil, err
	}
	return run, nil
}

func (r *loadedRun) filterCorpusToTargetPack() error {
	var err error
	r.corpus.Positive, err = r.filterCases(r.corpus.Positive)
	if err != nil {
		return err
	}
	r.corpus.Negative, err = r.filterCases(r.corpus.Negative)
	if err != nil {
		return err
	}
	r.corpus.Ambiguous, err = r.filterCases(r.corpus.Ambiguous)
	if err != nil {
		return err
	}
	filtered := r.corpus.Retraction[:0]
	for _, tc := range r.corpus.Retraction {
		ok, matchErr := r.caseTargetsTargetPack(tc.Pack)
		if matchErr != nil {
			return matchErr
		}
		if ok {
			if r.targetPack != "" {
				tc.Pack = r.targetPack
			}
			filtered = append(filtered, tc)
		}
	}
	r.corpus.Retraction = filtered
	return nil
}

func (r *loadedRun) filterCases(cases []Case) ([]Case, error) {
	out := make([]Case, 0, len(cases))
	for _, tc := range cases {
		ok, err := r.caseTargetsTargetPack(tc.Pack)
		if err != nil {
			return nil, err
		}
		if ok {
			if r.targetPack != "" {
				tc.Pack = r.targetPack
			}
			out = append(out, tc)
		}
	}
	return out, nil
}

func (r *loadedRun) caseTargetsTargetPack(rel string) (bool, error) {
	if r.targetPack == "" {
		return true, nil
	}
	path := r.resolvePath(rel)
	if rel == r.targetPack || path == r.targetPack {
		return true, nil
	}
	if r.targetName == "" {
		return false, nil
	}
	p, _, err := r.loadPack(rel)
	if err != nil {
		return false, fmt.Errorf("resolve fixture pack %s: %w", rel, err)
	}
	return p.Metadata.Name == r.targetName, nil
}

// ReadCorpus reads and validates a correlation-dsl corpus YAML file.
func ReadCorpus(path string) (Corpus, error) {
	// #nosec G304 -- offline conformance runner reads the local corpus YAML manifest
	data, err := os.ReadFile(path)
	if err != nil {
		return Corpus{}, fmt.Errorf("read correlation-dsl corpus %s: %w", path, err)
	}
	var corpus Corpus
	if err := yaml.Unmarshal(data, &corpus); err != nil {
		return Corpus{}, fmt.Errorf("decode correlation-dsl corpus %s: %w", path, err)
	}
	if corpus.SchemaVersion != 0 && corpus.SchemaVersion != 1 {
		return Corpus{}, fmt.Errorf("correlation-dsl corpus %s has unsupported schema_version %d", path, corpus.SchemaVersion)
	}
	return corpus, nil
}

func discoverCompanionFixtures(packPath string) string {
	dir := filepath.Dir(packPath)
	base := filepath.Base(packPath)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	candidates := []string{
		packPath + ".fixtures.yaml",
		filepath.Join(dir, stem+".fixtures.yaml"),
		filepath.Join(dir, stem+".fixtures"),
		filepath.Join(dir, "fixtures.yaml"),
		filepath.Join(dir, "corpus.yaml"),
	}
	for _, candidate := range candidates {
		if st, err := os.Stat(candidate); err == nil {
			if st.IsDir() {
				for _, name := range []string{"corpus.yaml", "fixtures.yaml", "cases.yaml"} {
					nested := filepath.Join(candidate, name)
					if _, err := os.Stat(nested); err == nil {
						return nested
					}
				}
				continue
			}
			return candidate
		}
	}
	return ""
}

func loadCompanionFixtures(fixturesPath, packPath string) (Corpus, string, error) {
	abs, err := filepath.Abs(fixturesPath)
	if err != nil {
		return Corpus{}, "", fmt.Errorf("resolve fixtures path: %w", err)
	}
	st, err := os.Stat(abs)
	if err != nil {
		return Corpus{}, "", fmt.Errorf("stat fixtures %s: %w", abs, err)
	}
	path := abs
	root := filepath.Dir(abs)
	if st.IsDir() {
		root = abs
		found := ""
		for _, name := range []string{"corpus.yaml", "fixtures.yaml", "cases.yaml"} {
			candidate := filepath.Join(abs, name)
			if _, err := os.Stat(candidate); err == nil {
				found = candidate
				break
			}
		}
		if found == "" {
			return Corpus{}, "", fmt.Errorf("fixtures dir %s has no corpus.yaml, fixtures.yaml, or cases.yaml", abs)
		}
		path = found
	}
	corpus, err := ReadCorpus(path)
	if err != nil {
		return Corpus{}, "", err
	}
	defaultPack := packPath
	for i := range corpus.Positive {
		if corpus.Positive[i].Pack == "" {
			corpus.Positive[i].Pack = defaultPack
		}
	}
	for i := range corpus.Negative {
		if corpus.Negative[i].Pack == "" {
			corpus.Negative[i].Pack = defaultPack
		}
	}
	for i := range corpus.Ambiguous {
		if corpus.Ambiguous[i].Pack == "" {
			corpus.Ambiguous[i].Pack = defaultPack
		}
	}
	for i := range corpus.Retraction {
		if corpus.Retraction[i].Pack == "" {
			corpus.Retraction[i].Pack = defaultPack
		}
	}
	if len(corpus.ValidPacks) == 0 {
		corpus.ValidPacks = []string{packPath}
	}
	return corpus, root, nil
}

func (r *loadedRun) resolvePath(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(r.root, rel)
}

func (r *loadedRun) loadPack(rel string) (rulepack.Pack, []byte, error) {
	path := r.resolvePath(rel)
	if r.targetPack != "" && (rel == r.targetPack || path == r.targetPack) {
		p, err := rulepack.Decode(r.targetBytes)
		if err != nil {
			return rulepack.Pack{}, r.targetBytes, fmt.Errorf("decode pack %s: %w", path, err)
		}
		return p, r.targetBytes, nil
	}
	if cached, ok := r.packCache[path]; ok {
		// #nosec G304 -- offline conformance runner reads local pack YAML files from the configured corpus
		data, err := os.ReadFile(path)
		if err != nil {
			return rulepack.Pack{}, nil, fmt.Errorf("read pack %s: %w", path, err)
		}
		return cached, data, nil
	}
	// #nosec G304 -- offline conformance runner reads local pack YAML files from the configured corpus
	data, err := os.ReadFile(path)
	if err != nil {
		return rulepack.Pack{}, nil, fmt.Errorf("read pack %s: %w", path, err)
	}
	p, err := rulepack.Decode(data)
	if err != nil {
		return rulepack.Pack{}, data, fmt.Errorf("decode pack %s: %w", path, err)
	}
	r.packCache[path] = p
	return p, data, nil
}

func factsFromFixture(in []FactFixture) []evaluator.Fact {
	out := make([]evaluator.Fact, 0, len(in))
	for _, f := range in {
		if f.Tombstone {
			continue
		}
		out = append(out, evaluator.Fact{
			ID:         f.ID,
			Kind:       f.Kind,
			ScopeID:    f.ScopeID,
			Attributes: f.Attributes,
			Stale:      f.Stale,
			TruthLevel: rulepack.TruthLevel(f.TruthLevel),
		})
	}
	return out
}

func isGraphIntent(kind evaluator.IntentKind) bool {
	switch kind {
	case evaluator.IntentNode, evaluator.IntentEdge, evaluator.IntentNodeProperties, evaluator.IntentFinding:
		return true
	default:
		return false
	}
}

func countGraphWrites(res evaluator.Result) int {
	n := 0
	for _, in := range res.Intents {
		if isGraphIntent(in.Kind) {
			n++
		}
	}
	return n
}
