// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package exactdeadcode

import (
	"slices"
	"testing"
)

func TestClassifyGoRootsEntrypointsPublicAPITestsAndDedup(t *testing.T) {
	t.Parallel()

	snap := Snapshot{
		Files: []FileRecord{
			{Path: "cmd/app/main.go", Language: "go", ContentHash: "h1"},
			{Path: "pkg/lib/lib.go", Language: "go", ContentHash: "h2"},
			{Path: "internal/core/core.go", Language: "go", ContentHash: "h3"},
			{Path: "pkg/lib/lib_test.go", Language: "go", ContentHash: "h4", IsTest: true},
			{Path: "pkg/lib/gen.go", Language: "go", ContentHash: "h5", IsGenerated: true},
		},
		Nodes: []NodeRecord{
			{UID: "cmd/app/main.go:function:main", Path: "cmd/app/main.go", Name: "main", Kind: "function", Language: "go"},
			{UID: "cmd/app/main.go:function:init", Path: "cmd/app/main.go", Name: "init", Kind: "function", Language: "go"},
			{UID: "cmd/app/main.go:function:ExportedInCmd", Path: "cmd/app/main.go", Name: "ExportedInCmd", Kind: "function", Language: "go", Exported: true},
			{UID: "pkg/lib/lib.go:function:PublicAPI", Path: "pkg/lib/lib.go", Name: "PublicAPI", Kind: "function", Language: "go", Exported: true},
			{UID: "pkg/lib/lib.go:function:privateHelper", Path: "pkg/lib/lib.go", Name: "privateHelper", Kind: "function", Language: "go"},
			{UID: "pkg/lib/lib.go:method:unexportedType.Run", Path: "pkg/lib/lib.go", Name: "Run", Receiver: "unexportedType", Kind: "method", Language: "go", Exported: true},
			{UID: "pkg/lib/lib.go:function:decoratedFn", Path: "pkg/lib/lib.go", Name: "decoratedFn", Kind: "function", Language: "go", Signature: "@keep func decoratedFn()"},
			{UID: "internal/core/core.go:function:InternalExported", Path: "internal/core/core.go", Name: "InternalExported", Kind: "function", Language: "go", Exported: true},
			{UID: "pkg/lib/lib_test.go:function:TestPublicAPI", Path: "pkg/lib/lib_test.go", Name: "TestPublicAPI", Kind: "function", Language: "go", IsTest: true},
			{UID: "pkg/lib/lib_test.go:function:BenchmarkPublicAPI", Path: "pkg/lib/lib_test.go", Name: "BenchmarkPublicAPI", Kind: "function", Language: "go", IsTest: true},
			{UID: "pkg/lib/lib_test.go:function:FuzzPublicAPI", Path: "pkg/lib/lib_test.go", Name: "FuzzPublicAPI", Kind: "function", Language: "go", IsTest: true},
			{UID: "pkg/lib/lib_test.go:function:ExamplePublicAPI", Path: "pkg/lib/lib_test.go", Name: "ExamplePublicAPI", Kind: "function", Language: "go", IsTest: true},
			{UID: "pkg/lib/lib_test.go:function:TestMain", Path: "pkg/lib/lib_test.go", Name: "TestMain", Kind: "function", Language: "go", IsTest: true},
			{UID: "pkg/lib/lib_test.go:function:TestlowercaseNotRoot", Path: "pkg/lib/lib_test.go", Name: "TestlowercaseNotRoot", Kind: "function", Language: "go", IsTest: true},
			{UID: "pkg/lib/gen.go:function:GenHelper", Path: "pkg/lib/gen.go", Name: "GenHelper", Kind: "function", Language: "go", Exported: true},
		},
		Roots: []SymbolRootRecord{
			// Duplicate of derived main root to verify deduplication.
			{UID: "cmd/app/main.go:function:main", Path: "cmd/app/main.go", Category: RootCategoryLanguageEntrypoints, Kind: "go.main_function"},
		},
	}

	roots := ClassifyGoRoots(snap, Options{ExcludeDecorated: []string{"@keep"}})
	rootUIDs := make([]string, 0, len(roots))
	byUID := make(map[string]SymbolRootRecord, len(roots))
	for _, r := range roots {
		rootUIDs = append(rootUIDs, r.UID)
		byUID[r.UID] = r
	}

	// Verify main was deduplicated (appears exactly once).
	mainCount := 0
	for _, uid := range rootUIDs {
		if uid == "cmd/app/main.go:function:main" {
			mainCount++
		}
	}
	if mainCount != 1 {
		t.Fatalf("main root count = %d, want 1", mainCount)
	}

	wantRoot := map[string]string{
		"cmd/app/main.go:function:main":                   RootCategoryLanguageEntrypoints,
		"cmd/app/main.go:function:init":                   RootCategoryLanguageEntrypoints,
		"pkg/lib/lib.go:function:PublicAPI":               RootCategoryLibraryPublicAPI,
		"pkg/lib/lib.go:function:decoratedFn":             RootCategoryFrameworkCallbackRoots,
		"pkg/lib/lib_test.go:function:TestPublicAPI":      RootCategoryTestRoots,
		"pkg/lib/lib_test.go:function:BenchmarkPublicAPI": RootCategoryTestRoots,
		"pkg/lib/lib_test.go:function:FuzzPublicAPI":      RootCategoryTestRoots,
		"pkg/lib/lib_test.go:function:ExamplePublicAPI":   RootCategoryTestRoots,
		"pkg/lib/lib_test.go:function:TestMain":           RootCategoryTestRoots,
		"pkg/lib/gen.go:function:GenHelper":               RootCategoryGeneratedAndToolOwned,
	}
	for uid, wantCat := range wantRoot {
		r, ok := byUID[uid]
		if !ok {
			t.Errorf("expected root for %q (category %q)", uid, wantCat)
			continue
		}
		if r.Category != wantCat {
			t.Errorf("root %q category = %q, want %q", uid, r.Category, wantCat)
		}
	}

	notRoot := []string{
		"cmd/app/main.go:function:ExportedInCmd",
		"pkg/lib/lib.go:function:privateHelper",
		"pkg/lib/lib.go:method:unexportedType.Run",
		"internal/core/core.go:function:InternalExported",
		"pkg/lib/lib_test.go:function:TestlowercaseNotRoot",
	}
	for _, uid := range notRoot {
		if slices.Contains(rootUIDs, uid) {
			t.Errorf("symbol %q should NOT be classified as a root: %+v", uid, byUID[uid])
		}
	}

	// ClosedWorld must disable library_public_api.
	closedRoots := ClassifyGoRoots(snap, Options{ClosedWorld: true})
	for _, r := range closedRoots {
		if r.UID == "pkg/lib/lib.go:function:PublicAPI" && r.Category == RootCategoryLibraryPublicAPI {
			t.Fatalf("ClosedWorld=true must not classify %q as library_public_api", r.UID)
		}
	}
}

func TestClassifyGoRootsSignatureAwareMainAndRootPackages(t *testing.T) {
	t.Parallel()

	t.Run("root-level app.go main recognized without symbol_roots and excludes sibling exported functions from library_public_api", func(t *testing.T) {
		t.Parallel()

		snap := Snapshot{
			Files: []FileRecord{
				{Path: "app.go", Language: "go", ContentHash: "h1", Extractor: "go_ast"},
				{Path: "helper.go", Language: "go", ContentHash: "h2", Extractor: "go_ast"},
			},
			Coverage: []FileCoverage{
				{Path: "app.go", CoverageMethod: CoverageCompilerGo, ContentHash: "h1"},
				{Path: "helper.go", CoverageMethod: CoverageCompilerGo, ContentHash: "h2"},
			},
			Nodes: []NodeRecord{
				{UID: "app.go:function:main", Path: "app.go", Name: "main", Kind: "function", Language: "go", ModulePath: ".", Signature: "func main()", StartLine: 5},
				{UID: "app.go:function:ExportedInRootMain", Path: "app.go", Name: "ExportedInRootMain", Kind: "function", Language: "go", ModulePath: ".", Exported: true, StartLine: 10},
				{UID: "helper.go:function:ExportedSiblingInRootMain", Path: "helper.go", Name: "ExportedSiblingInRootMain", Kind: "function", Language: "go", ModulePath: ".", Exported: true, StartLine: 5},
			},
		}

		roots := ClassifyGoRoots(snap, Options{})
		byUID := make(map[string]SymbolRootRecord, len(roots))
		for _, r := range roots {
			byUID[r.UID] = r
		}

		mainRoot, ok := byUID["app.go:function:main"]
		if !ok || mainRoot.Category != RootCategoryLanguageEntrypoints || mainRoot.Kind != "go.main_function" {
			t.Fatalf("expected app.go:function:main to be go.main_function root, got %+v (ok=%v)", mainRoot, ok)
		}
		for _, uid := range []string{"app.go:function:ExportedInRootMain", "helper.go:function:ExportedSiblingInRootMain"} {
			if r, found := byUID[uid]; found {
				t.Fatalf("root package main exported symbol %q must not be classified as a root: %+v", uid, r)
			}
		}

		report := Evaluate(snap, Options{})
		if report.Truth.Level != TruthExact {
			t.Fatalf("expected exact truth, got %+v", report.Truth)
		}
		if len(report.Suppressed) != 1 || report.Suppressed[0].UID != "app.go:function:main" || report.Suppressed[0].RootKind != "go.main_function" {
			t.Fatalf("expected main in Suppressed as go.main_function, got %+v", report.Suppressed)
		}
		deadUIDs := make([]string, 0, len(report.Dead))
		for _, d := range report.Dead {
			deadUIDs = append(deadUIDs, d.UID)
		}
		wantDead := []string{"app.go:function:ExportedInRootMain", "helper.go:function:ExportedSiblingInRootMain"}
		if !slices.Equal(deadUIDs, wantDead) {
			t.Fatalf("Dead = %v, want %v", deadUIDs, wantDead)
		}
	})

	t.Run("non-cmd subdirectory tools/runner.go main recognized by signature", func(t *testing.T) {
		t.Parallel()

		snap := Snapshot{
			Files: []FileRecord{
				{Path: "tools/runner.go", Language: "go", ContentHash: "h1"},
				{Path: "tools/util.go", Language: "go", ContentHash: "h2"},
			},
			Nodes: []NodeRecord{
				{UID: "tools/runner.go:function:main", Path: "tools/runner.go", Name: "main", Kind: "function", Language: "go", ModulePath: "tools", Signature: "func main()"},
				{UID: "tools/util.go:function:ExportedToolHelper", Path: "tools/util.go", Name: "ExportedToolHelper", Kind: "function", Language: "go", ModulePath: "tools", Exported: true},
			},
		}

		roots := ClassifyGoRoots(snap, Options{})
		if len(roots) != 1 || roots[0].UID != "tools/runner.go:function:main" || roots[0].Kind != "go.main_function" {
			t.Fatalf("expected only tools/runner.go:function:main as go.main_function, got %+v", roots)
		}
	})

	t.Run("root-level library package without func main keeps PublicAPI as library_public_api", func(t *testing.T) {
		t.Parallel()

		snap := Snapshot{
			Files: []FileRecord{
				{Path: "mylib.go", Language: "go", ContentHash: "h1"},
			},
			Nodes: []NodeRecord{
				{UID: "mylib.go:function:PublicAPI", Path: "mylib.go", Name: "PublicAPI", Kind: "function", Language: "go", ModulePath: ".", Exported: true, Signature: "func PublicAPI()"},
			},
		}

		roots := ClassifyGoRoots(snap, Options{})
		if len(roots) != 1 || roots[0].UID != "mylib.go:function:PublicAPI" || roots[0].Category != RootCategoryLibraryPublicAPI {
			t.Fatalf("expected PublicAPI classified as library_public_api, got %+v", roots)
		}
	})

	t.Run("non-zero-arg func main helper is not classified as go.main_function", func(t *testing.T) {
		t.Parallel()

		snap := Snapshot{
			Files: []FileRecord{
				{Path: "main.go", Language: "go", ContentHash: "h1"},
				{Path: "cmd/tool/main.go", Language: "go", ContentHash: "h2"},
				{Path: "pkg/lib/helper.go", Language: "go", ContentHash: "h3"},
				{Path: "pkg/lib/ret.go", Language: "go", ContentHash: "h4"},
			},
			Nodes: []NodeRecord{
				{UID: "main.go:function:main", Path: "main.go", Name: "main", Kind: "function", Language: "go", Signature: "func main(ctx context.Context) error"},
				{UID: "cmd/tool/main.go:function:main", Path: "cmd/tool/main.go", Name: "main", Kind: "function", Language: "go", Signature: "func main(ctx context.Context) error"},
				{UID: "pkg/lib/helper.go:function:main", Path: "pkg/lib/helper.go", Name: "main", Kind: "function", Language: "go", Signature: "func main(a int)"},
				{UID: "pkg/lib/ret.go:function:main", Path: "pkg/lib/ret.go", Name: "main", Kind: "function", Language: "go", Signature: "func main() error"},
			},
		}

		roots := ClassifyGoRoots(snap, Options{})
		for _, r := range roots {
			if r.Kind == "go.main_function" {
				t.Fatalf("non-zero-arg main must not be classified as go.main_function: %+v", r)
			}
		}
	})

	t.Run("normalized zero-arg main signatures are recognized", func(t *testing.T) {
		t.Parallel()

		snap := Snapshot{
			Files: []FileRecord{
				{Path: "tools/spaced/app.go", Language: "go", ContentHash: "h1"},
				{Path: "tools/annotated/app.go", Language: "go", ContentHash: "h2"},
				{Path: "tools/spaceparen/app.go", Language: "go", ContentHash: "h3"},
			},
			Nodes: []NodeRecord{
				{UID: "tools/spaced/app.go:function:main", Path: "tools/spaced/app.go", Name: "main", Kind: "function", Language: "go", Signature: "func   main( )"},
				{UID: "tools/annotated/app.go:function:main", Path: "tools/annotated/app.go", Name: "main", Kind: "function", Language: "go", Signature: "@entry func main()"},
				{UID: "tools/spaceparen/app.go:function:main", Path: "tools/spaceparen/app.go", Name: "main", Kind: "function", Language: "go", Signature: "func main ()"},
			},
		}

		roots := ClassifyGoRoots(snap, Options{})
		if len(roots) != 3 {
			t.Fatalf("expected 3 go.main_function roots, got %+v", roots)
		}
		for _, r := range roots {
			if r.Kind != "go.main_function" {
				t.Fatalf("expected go.main_function, got %+v", r)
			}
		}
	})

	t.Run("empty-path go.main_function root does not poison root library directory", func(t *testing.T) {
		t.Parallel()

		snap := Snapshot{
			Files: []FileRecord{
				{Path: "mylib.go", Language: "go", ContentHash: "h1"},
			},
			Nodes: []NodeRecord{
				{UID: "mylib.go:function:PublicAPI", Path: "mylib.go", Name: "PublicAPI", Kind: "function", Language: "go", ModulePath: ".", Exported: true, Signature: "func PublicAPI()"},
				{UID: "orphan:function:main", Path: "", Name: "main", Kind: "function", Language: "go", Signature: "func main()"},
			},
			Roots: []SymbolRootRecord{
				{UID: "other:function:main", Path: "", Category: RootCategoryLanguageEntrypoints, Kind: "go.main_function"},
			},
		}

		roots := ClassifyGoRoots(snap, Options{})
		foundPublicAPI := false
		for _, r := range roots {
			if r.UID == "mylib.go:function:PublicAPI" && r.Category == RootCategoryLibraryPublicAPI {
				foundPublicAPI = true
			}
		}
		if !foundPublicAPI {
			t.Fatalf("empty-path main root poisoned root library dir; roots = %+v", roots)
		}
	})

	t.Run("non-main library package with zero-arg func main helper keeps PublicAPI as library_public_api", func(t *testing.T) {
		t.Parallel()

		snap := Snapshot{
			Files: []FileRecord{
				{Path: "pkg/lib/helper.go", Language: "go", PackageName: "lib", ContentHash: "h1"},
			},
			Nodes: []NodeRecord{
				{UID: "pkg/lib/helper.go:function:main", Path: "pkg/lib/helper.go", Name: "main", Kind: "function", Language: "go", ModulePath: "pkg/lib", Signature: "func main()"},
				{UID: "pkg/lib/helper.go:function:PublicAPI", Path: "pkg/lib/helper.go", Name: "PublicAPI", Kind: "function", Language: "go", ModulePath: "pkg/lib", Exported: true, Signature: "func PublicAPI()"},
			},
		}

		roots := ClassifyGoRoots(snap, Options{})
		if len(roots) != 1 || roots[0].UID != "pkg/lib/helper.go:function:PublicAPI" || roots[0].Category != RootCategoryLibraryPublicAPI {
			t.Fatalf("expected only PublicAPI as library_public_api for package lib, got %+v", roots)
		}
	})

	t.Run("explicit package main file recognizes main and excludes sibling exported symbol from library_public_api", func(t *testing.T) {
		t.Parallel()

		snap := Snapshot{
			Files: []FileRecord{
				{Path: "app.go", Language: "go", PackageName: "main", ContentHash: "h1"},
				{Path: "helper.go", Language: "go", PackageName: "main", ContentHash: "h2"},
			},
			Nodes: []NodeRecord{
				{UID: "app.go:function:main", Path: "app.go", Name: "main", Kind: "function", Language: "go", ModulePath: ".", Signature: "func main()"},
				{UID: "helper.go:function:ExportedHelper", Path: "helper.go", Name: "ExportedHelper", Kind: "function", Language: "go", ModulePath: ".", Exported: true, Signature: "func ExportedHelper()"},
			},
		}

		roots := ClassifyGoRoots(snap, Options{})
		if len(roots) != 1 || roots[0].UID != "app.go:function:main" || roots[0].Kind != "go.main_function" {
			t.Fatalf("expected only app.go:function:main as go.main_function, got %+v", roots)
		}
	})
}
