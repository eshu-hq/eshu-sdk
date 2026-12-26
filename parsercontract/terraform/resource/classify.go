// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package resource

import "strings"

// ClassifyResourceCategory returns a broad infrastructure category for a
// Terraform provider resource or data-source type.
func ClassifyResourceCategory(resourceType string) string {
	normalized := strings.ToLower(strings.TrimSpace(resourceType))
	if classification, ok := resourceClassifications[normalized]; ok {
		return classification.category
	}

	servicePart := terraformResourceServicePart(normalized)
	if servicePart == "" {
		return "infrastructure"
	}

	if service := ClassifyResourceService(normalized); service != "" {
		if category, ok := serviceCategories[service]; ok {
			return category
		}
	}
	return "infrastructure"
}

// ClassifyResourceService returns the provider service family for a Terraform
// resource type, using the longest known category prefix when one exists.
func ClassifyResourceService(resourceType string) string {
	normalized := strings.ToLower(strings.TrimSpace(resourceType))
	if classification, ok := resourceClassifications[normalized]; ok {
		return classification.service
	}

	servicePart := terraformResourceServicePart(normalized)
	if servicePart == "" {
		return ""
	}
	tokens := strings.Split(servicePart, "_")
	for length := len(tokens); length > 0; length-- {
		prefix := strings.Join(tokens[:length], "_")
		if _, ok := serviceCategories[prefix]; ok {
			return prefix
		}
	}
	return tokens[0]
}

// terraformResourceServicePart strips the provider prefix from a Terraform type
// such as aws_rds_cluster so service-prefix matching can stay provider-neutral.
func terraformResourceServicePart(resourceType string) string {
	_, servicePart, ok := strings.Cut(strings.TrimSpace(resourceType), "_")
	if !ok || servicePart == "" {
		return ""
	}
	return servicePart
}
