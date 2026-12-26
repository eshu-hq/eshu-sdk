// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package composer

import (
	"encoding/json"
	"regexp"

	"github.com/eshu-hq/eshu-sdk/parsercontract/pathrule"
)

// FixtureDirPattern is pathrule.FixtureDirPattern: whole directory segments
// named test, tests, fixtures, testdata, or examples, in any ASCII letter
// case. A composer.json under such a directory is test scaffolding or sample
// code, not a published package (#8223).
const FixtureDirPattern = pathrule.FixtureDirPattern

// InFixtureDir reports whether the repository-relative slash path sits under a
// directory matching FixtureDirPattern. The final element is a file name and
// never counts.
func InFixtureDir(relativePath string) bool {
	return pathrule.InFixtureDir(relativePath)
}

// packageNamePattern is composer's own package-name grammar (the "name"
// property of the composer.json schema): lowercase vendor/name, each part
// alphanumeric runs joined by '.', '_', or one or two '-'. A name that fails it
// is never stamped or keyed.
var packageNamePattern = regexp.MustCompile(`^[a-z0-9]([_.-]?[a-z0-9]+)*/[a-z0-9](([_.]|-{1,2})?[a-z0-9]+)*$`)

// ValidPackageName reports whether name is a composer package name under the
// composer.json schema grammar. Surrounding whitespace is not trimmed: a name
// with it is not one composer would accept.
func ValidPackageName(name string) bool {
	return packageNamePattern.MatchString(name)
}

// ManifestName returns the "name" of a composer.json document when it is a
// string in the composer package-name grammar, and "" otherwise (invalid JSON,
// a non-object document, a missing, non-string, or malformed name). It is the
// one name rule both the parser's package_id stamp and the definition loader's
// producer anchor apply, so the two cannot disagree.
func ManifestName(content []byte) string {
	var document struct {
		Name any `json:"name"`
	}
	if err := json.Unmarshal(content, &document); err != nil {
		return ""
	}
	name, _ := document.Name.(string)
	if !ValidPackageName(name) {
		return ""
	}
	return name
}
