// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package pathrule

import (
	"path/filepath"
	"strings"
)

// IsExcludedYAMLPath reports whether path matches a non-Ansible YAML file
// convention (Helm charts/values/templates, Kustomize, Atlantis, Compose,
// GitLab CI, GitHub Actions workflows, Pubspec, pnpm/yarn lockfiles, Stack).
func IsExcludedYAMLPath(path string) bool {
	slashed := strings.ToLower(filepath.ToSlash(path))
	return isExcludedYAMLPath(slashed)
}

func isExcludedYAMLPath(slashed string) bool {
	base := filepath.Base(slashed)
	switch {
	case base == "chart.yaml", base == "chart.yml":
		return true
	case base == "kustomization.yaml", base == "kustomization.yml":
		return true
	case base == "atlantis.yaml", base == "atlantis.yml":
		return true
	case base == ".gitlab-ci.yml", base == ".gitlab-ci.yaml":
		return true
	case base == "pubspec.yaml", base == "pubspec.yml", base == "pubspec.lock":
		return true
	case base == "pnpm-lock.yaml", base == "pnpm-lock.yml", base == ".yarnrc.yml":
		return true
	case base == "stack.yaml":
		return true
	case strings.HasPrefix(base, "values.") && (strings.HasSuffix(base, ".yaml") || strings.HasSuffix(base, ".yml")):
		return true
	case strings.HasPrefix(base, "values-") && (strings.HasSuffix(base, ".yaml") || strings.HasSuffix(base, ".yml")):
		return true
	case base == "values.yaml", base == "values.yml":
		return true
	case base == "compose.yaml", base == "compose.yml",
		(strings.HasPrefix(base, "compose.") || strings.HasPrefix(base, "docker-compose")) &&
			(strings.HasSuffix(base, ".yaml") || strings.HasSuffix(base, ".yml")):
		return true
	case strings.Contains(slashed, ".github/workflows/"):
		return true
	case strings.Contains(slashed, "/templates/") || strings.HasPrefix(slashed, "templates/"):
		return true
	}
	return false
}
