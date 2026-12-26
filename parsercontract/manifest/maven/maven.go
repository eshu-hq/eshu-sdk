// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package maven

import (
	"encoding/xml"
	"regexp"
	"sort"
	"strings"
)

type pomProject struct {
	XMLName    xml.Name `xml:"project"`
	GroupID    string   `xml:"groupId"`
	ArtifactID string   `xml:"artifactId"`
	Parent     struct {
		GroupID string `xml:"groupId"`
	} `xml:"parent"`
	Properties pomProperties `xml:"properties"`
}

type pomProperties struct {
	Entries []pomProperty `xml:",any"`
}

type pomProperty struct {
	XMLName xml.Name
	Value   string `xml:",chardata"`
}

func (p pomProperties) values() map[string]string {
	out := make(map[string]string, len(p.Entries))
	for _, entry := range p.Entries {
		name := entry.XMLName.Local
		if name == "" {
			continue
		}
		out[name] = strings.TrimSpace(entry.Value)
	}
	return out
}

var propertyReferencePattern = regexp.MustCompile(`\$\{([^}]+)\}`)

// ExtractPackageCoordinate decodes one Maven POM and returns its normalized
// lowercase "groupId:artifactId" project coordinate, falling back to
// <parent><groupId> when top-level <groupId> is omitted. Returns "" on invalid
// XML, missing coordinates, or unresolved property references.
func ExtractPackageCoordinate(source []byte) string {
	if len(source) == 0 {
		return ""
	}
	var project pomProject
	if err := xml.Unmarshal(source, &project); err != nil {
		return ""
	}
	_, normalized, ok := extractProjectCoordinate(project, project.Properties.values())
	if !ok {
		return ""
	}
	return normalized
}

func extractProjectCoordinate(project pomProject, properties map[string]string) (string, string, bool) {
	groupID := strings.TrimSpace(project.GroupID)
	if groupID == "" {
		groupID = strings.TrimSpace(project.Parent.GroupID)
	}
	artifactID := strings.TrimSpace(project.ArtifactID)
	if groupID == "" || artifactID == "" {
		return "", "", false
	}
	resolvedGroup, unresolvedGroup := resolvePropertyReferences(groupID, properties)
	resolvedArtifact, unresolvedArtifact := resolvePropertyReferences(artifactID, properties)
	if len(unresolvedGroup) > 0 || len(unresolvedArtifact) > 0 {
		return "", "", false
	}
	resolvedGroup = strings.TrimSpace(resolvedGroup)
	resolvedArtifact = strings.TrimSpace(resolvedArtifact)
	if resolvedGroup == "" || resolvedArtifact == "" {
		return "", "", false
	}
	raw := resolvedGroup + ":" + resolvedArtifact
	return raw, strings.ToLower(raw), true
}

func resolvePropertyReferences(raw string, properties map[string]string) (string, []string) {
	if !strings.Contains(raw, "${") {
		return raw, nil
	}
	unresolved := make([]string, 0)
	seen := make(map[string]struct{})
	resolved := propertyReferencePattern.ReplaceAllStringFunc(raw, func(match string) string {
		key := strings.TrimSpace(match[2 : len(match)-1])
		if key == "" {
			return match
		}
		if value, ok := properties[key]; ok && value != "" {
			return value
		}
		if _, recorded := seen[key]; !recorded {
			seen[key] = struct{}{}
			unresolved = append(unresolved, key)
		}
		return match
	})
	sort.Strings(unresolved)
	return resolved, unresolved
}
