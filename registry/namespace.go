// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry

import (
	"fmt"
	"strings"
)

// PublisherNamespaceGranted reports whether componentID sits in publisher's
// namespace. Index membership uses the same check and never grants runtime
// trust.
func PublisherNamespaceGranted(componentID, publisher string) bool {
	return ValidatePublisherNamespace(componentID, publisher) == nil
}

// ValidatePublisherNamespace verifies that componentID is namespaced under
// publisher (allowing `<publisher>.*`, `dev.<publisher>.*`, and for `eshu-hq`
// additionally `eshu.*` and `dev.eshu.*`).
func ValidatePublisherNamespace(componentID, publisher string) error {
	id := strings.TrimSpace(componentID)
	pub := strings.TrimSpace(publisher)
	if id == "" || pub == "" {
		return fmt.Errorf("publisher namespace requires metadata.id and metadata.publisher")
	}
	if !strings.Contains(id, ".") {
		return fmt.Errorf("component id %q must be namespaced under publisher namespace %q", id, pub)
	}
	if strings.HasPrefix(id, pub+".") || strings.HasPrefix(id, "dev."+pub+".") {
		return nil
	}
	if pub == "eshu-hq" && (strings.HasPrefix(id, "dev.eshu.") || strings.HasPrefix(id, "eshu.")) {
		return nil
	}
	return fmt.Errorf("component id %q is outside publisher namespace %q", id, pub)
}
