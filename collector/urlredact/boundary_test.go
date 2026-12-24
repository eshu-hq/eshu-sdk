// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package urlredact

import "testing"

// TestEmptyAuthorityPathIsNotUserinfo pins a deliberate boundary shared with
// Eshu core's urlredact: userinfo exists only inside an authority, as net/url
// reads it. A scheme URL with an empty authority carries "user:PW@host" in its
// path, so it is not reported. Tightening this changes the rule core owns and
// would also flag purls (pkg:npm/lodash@4.17.21), so it lands in core first
// and every copy moves together; see doc.go.
func TestEmptyAuthorityPathIsNotUserinfo(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"svc:/user:PW@h.internal/x",
		"svc:///user:PW@h/x",
		"pkg:/@scope/x",
		"file:///a@b/c",
		"pkg:npm/lodash@4.17.21",
	} {
		if CarriesUserinfo(value) {
			t.Errorf("CarriesUserinfo(%q) = true, want false: userinfo is read only inside an authority", value)
		}
	}
	for _, value := range []string{"svc://user:PW@h/x", "svc:user:PW@h/x"} {
		if !CarriesUserinfo(value) {
			t.Errorf("CarriesUserinfo(%q) = false, want true", value)
		}
	}
}
