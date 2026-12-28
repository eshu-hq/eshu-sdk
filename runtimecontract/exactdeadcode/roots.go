// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package exactdeadcode

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// IsGoTestFile reports whether relPath is a Go test file (*_test.go).
func IsGoTestFile(relPath string) bool {
	return strings.HasSuffix(normalizeRelPath(relPath), "_test.go")
}

// ClassifyGoRoots merges pre-extracted snapshot.Roots with derived Go roots
// (main/init entrypoints, library_public_api, modeled signature callbacks,
// generated files, decorator overrides, and Go test roots) without duplicates.
//
// When FileRecord.PackageName is populated on a Go file, go.main_function is
// derived only when PackageName == "main" (preventing a zero-arg func main()
// helper in a non-main library package from becoming a root or demoting
// library_public_api siblings). When FileRecord.PackageName is empty (snapshots
// that do not record package clauses), a non-test zero-arg func main()
// signature decides main-package context.
func ClassifyGoRoots(snapshot Snapshot, opts Options) []SymbolRootRecord {
	fileByPath := make(map[string]FileRecord, len(snapshot.Files))
	for _, f := range snapshot.Files {
		f.Path = normalizeRelPath(f.Path)
		fileByPath[f.Path] = f
	}

	mainDirs := discoverMainDirs(snapshot, fileByPath)
	roots := make([]SymbolRootRecord, 0, len(snapshot.Roots)+len(snapshot.Nodes))

	for _, r := range snapshot.Roots {
		r.Path = normalizeRelPath(r.Path)
		roots = append(roots, r)
	}

	for _, n := range snapshot.Nodes {
		n.Path = normalizeRelPath(n.Path)
		if !isGoNode(n, fileByPath) {
			continue
		}
		f := fileByPath[n.Path]
		isTest := n.IsTest || isTestFileRecord(f) || IsGoTestFile(n.Path)
		isGenerated := f.IsGenerated

		if isGenerated {
			roots = append(roots, SymbolRootRecord{
				UID:      n.UID,
				Path:     n.Path,
				Category: RootCategoryGeneratedAndToolOwned,
				Kind:     "go.generated_file",
			})
		}

		if isTest {
			if n.Kind == "function" && n.Receiver == "" {
				if testKind, ok := goTestRootKind(n.Name); ok {
					roots = append(roots, SymbolRootRecord{
						UID:      n.UID,
						Path:     n.Path,
						Category: RootCategoryTestRoots,
						Kind:     testKind,
					})
				}
			}
			continue
		}

		if n.Kind == "function" && n.Receiver == "" {
			if n.Name == "init" {
				roots = append(roots, SymbolRootRecord{
					UID:      n.UID,
					Path:     n.Path,
					Category: RootCategoryLanguageEntrypoints,
					Kind:     "go.init_function",
				})
			} else if n.Name == "main" && (isGoMainFuncNode(n, fileByPath) || (strings.TrimSpace(f.PackageName) == "" && strings.TrimSpace(n.Signature) == "" && n.Path != "" && mainDirs[pathDir(n.Path)])) {
				roots = append(roots, SymbolRootRecord{
					UID:      n.UID,
					Path:     n.Path,
					Category: RootCategoryLanguageEntrypoints,
					Kind:     "go.main_function",
				})
			}
		}

		if cb, ok := classifySignatureCallback(n); ok {
			roots = append(roots, cb)
		}

		if matchDecoratorOverride(n.Signature, opts.ExcludeDecorated) {
			roots = append(roots, SymbolRootRecord{
				UID:      n.UID,
				Path:     n.Path,
				Category: RootCategoryFrameworkCallbackRoots,
				Kind:     "go.user_decorator_override",
			})
		}

		if !opts.ClosedWorld && !isGenerated && isLibraryPublicAPI(n, mainDirs) {
			roots = append(roots, SymbolRootRecord{
				UID:      n.UID,
				Path:     n.Path,
				Category: RootCategoryLibraryPublicAPI,
				Kind:     "go.exported_package_symbol",
			})
		}
	}

	return dedupAndSortRoots(roots)
}

func discoverMainDirs(snapshot Snapshot, fileByPath map[string]FileRecord) map[string]bool {
	mainDirs := make(map[string]bool)
	for _, r := range snapshot.Roots {
		if r.Kind == "go.main_function" {
			if p := normalizeRelPath(r.Path); p != "" {
				mainDirs[pathDir(p)] = true
			}
		}
	}
	for _, f := range fileByPath {
		if f.Path == "" || isTestFileRecord(f) || IsGoTestFile(f.Path) {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(f.Language), "go") && strings.TrimSpace(f.PackageName) == "main" {
			mainDirs[pathDir(f.Path)] = true
		}
	}
	for _, n := range snapshot.Nodes {
		n.Path = normalizeRelPath(n.Path)
		if n.Path == "" || !isGoNode(n, fileByPath) {
			continue
		}
		if n.IsTest || isTestPath(n.Path, fileByPath) {
			continue
		}
		if isGoMainFuncNode(n, fileByPath) {
			mainDirs[pathDir(n.Path)] = true
		}
	}
	return mainDirs
}

func isZeroArgMainSignature(sig string) bool {
	norm := strings.Join(strings.Fields(sig), " ")
	norm = strings.ReplaceAll(norm, "( )", "()")
	norm = strings.ReplaceAll(norm, "main ()", "main()")
	return norm == "func main()" || strings.HasSuffix(norm, " func main()")
}

func isGoMainFuncNode(n NodeRecord, fileByPath map[string]FileRecord) bool {
	if n.Kind != "function" || n.Name != "main" || n.Receiver != "" {
		return false
	}
	if f, ok := fileByPath[n.Path]; ok {
		if pkg := strings.TrimSpace(f.PackageName); pkg != "" {
			if pkg != "main" {
				return false
			}
			return strings.TrimSpace(n.Signature) == "" || isZeroArgMainSignature(n.Signature)
		}
	}
	if strings.TrimSpace(n.Signature) != "" {
		return isZeroArgMainSignature(n.Signature)
	}
	return isMainPathOrModule(n)
}

func isMainFilePath(relPath string) bool {
	p := normalizeRelPath(relPath)
	return p == "main.go" || strings.HasSuffix(p, "/main.go")
}

func isMainPathOrModule(n NodeRecord) bool {
	if isMainFilePath(n.Path) || hasPathSegment(n.Path, "cmd") {
		return true
	}
	if n.ModulePath == "main" || strings.HasPrefix(n.Qualified, "main.") {
		return true
	}
	return false
}

func isMainContext(n NodeRecord, mainDirs map[string]bool) bool {
	if isMainPathOrModule(n) {
		return true
	}
	if normalizeRelPath(n.Path) == "" {
		return false
	}
	return mainDirs[pathDir(n.Path)]
}

func isLibraryPublicAPI(n NodeRecord, mainDirs map[string]bool) bool {
	exported := n.Exported || isGoExported(n.Name)
	if !exported {
		return false
	}
	if n.Kind == "method" && n.Receiver != "" && !isGoExported(n.Receiver) {
		return false
	}
	if hasPathSegment(n.Path, "internal") || hasPathSegment(n.Path, "cmd") {
		return false
	}
	if isMainContext(n, mainDirs) {
		return false
	}
	return true
}

func isNonLibraryExportedGoCandidate(n NodeRecord, opts Options, mainDirs map[string]bool) bool {
	if !isCallableKind(n.Kind) {
		return false
	}
	exported := n.Exported || isGoExported(n.Name)
	if !exported {
		return false
	}
	if n.Kind == "method" && n.Receiver != "" && !isGoExported(n.Receiver) {
		return false
	}
	if opts.ClosedWorld {
		return true
	}
	return hasPathSegment(n.Path, "internal") || hasPathSegment(n.Path, "cmd") || isMainContext(n, mainDirs)
}

func goTestRootKind(name string) (string, bool) {
	if name == "TestMain" {
		return "go.test_main", true
	}
	if hasGoTestingPrefix(name, "Test") {
		return "go.test_function", true
	}
	if hasGoTestingPrefix(name, "Benchmark") {
		return "go.benchmark_function", true
	}
	if hasGoTestingPrefix(name, "Fuzz") {
		return "go.fuzz_function", true
	}
	if hasGoTestingPrefix(name, "Example") {
		return "go.example_function", true
	}
	return "", false
}

func hasGoTestingPrefix(name, prefix string) bool {
	if !strings.HasPrefix(name, prefix) {
		return false
	}
	if len(name) == len(prefix) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(name[len(prefix):])
	return !unicode.IsLower(r)
}

func classifySignatureCallback(n NodeRecord) (SymbolRootRecord, bool) {
	if n.Kind != "method" || n.Signature == "" {
		return SymbolRootRecord{}, false
	}
	switch n.Name {
	case "ServeHTTP":
		if strings.Contains(n.Signature, "ResponseWriter") && strings.Contains(n.Signature, "Request") {
			return SymbolRootRecord{
				UID:       n.UID,
				Path:      n.Path,
				Category:  RootCategoryHTTPAndRPCRoots,
				Kind:      "go.net_http_handler",
				Framework: FrameworkNetHTTP,
			}, true
		}
	case "Reconcile":
		if strings.Contains(n.Signature, "Request") && strings.Contains(n.Signature, "Result") {
			return SymbolRootRecord{
				UID:       n.UID,
				Path:      n.Path,
				Category:  RootCategoryFrameworkCallbackRoots,
				Kind:      "go.controller_runtime_reconciler",
				Framework: FrameworkControllerRuntime,
			}, true
		}
	case "SetupWithManager":
		if strings.Contains(n.Signature, "Manager") {
			return SymbolRootRecord{
				UID:       n.UID,
				Path:      n.Path,
				Category:  RootCategoryFrameworkCallbackRoots,
				Kind:      "go.controller_runtime_setup",
				Framework: FrameworkControllerRuntime,
			}, true
		}
	}
	return SymbolRootRecord{}, false
}

func matchDecoratorOverride(sig string, decorators []string) bool {
	if sig == "" || len(decorators) == 0 {
		return false
	}
	for _, dec := range decorators {
		dec = strings.TrimSpace(dec)
		if dec != "" && strings.Contains(sig, dec) {
			return true
		}
	}
	return false
}
