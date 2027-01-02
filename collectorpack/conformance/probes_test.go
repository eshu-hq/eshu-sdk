// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/collectorpack/engine"
)

func TestProbesPass(t *testing.T) {
	for _, p := range append(boundsProbes(), redactionProbes()...) {
		t.Run(p.name, func(t *testing.T) {
			if err := runProbe(context.Background(), p); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestProbeChecksDetectDivergence proves the probe assertions are sensitive:
// the same two-page replay fails every mismatched expectation.
func TestProbeChecksDetectDivergence(t *testing.T) {
	base := probe{
		name: "two-pages",
		pack: probePack(paginate(collectorpack.PaginationSpec{
			Mode: collectorpack.PaginationPage, PageParam: "page", PageSize: 1, PerPageParam: "per_page",
		})),
		cassette: probeCassette(
			ex("", "/items", "page=1&per_page=1", itemsBody("a")),
			ex("", "/items", "page=2&per_page=1", itemsBody()),
		),
	}
	base.check = expectRun(1, 2)
	if err := runProbe(context.Background(), base); err != nil {
		t.Fatalf("baseline probe: %v", err)
	}
	for name, check := range map[string]func(caseRun) error{
		"facts":    expectRun(2, 2),
		"requests": expectRun(1, 3),
		"warnings": expectRun(1, 2, collectorpack.WarningPartialCoverage),
		"error":    expectErr(engine.ErrMaxFactsExceeded),
	} {
		p := base
		p.check = check
		if err := runProbe(context.Background(), p); err == nil || !strings.Contains(err.Error(), "two-pages") {
			t.Errorf("%s: mismatched probe err = %v", name, err)
		}
	}
	missing := base
	missing.cassette = probeCassette(ex("", "/items", "page=1&per_page=1", itemsBody("a")))
	missing.check = func(caseRun) error { return nil }
	if err := runProbe(context.Background(), missing); err == nil || !strings.Contains(err.Error(), "unexpected requests") {
		t.Errorf("cassette miss err = %v", err)
	}
	broken := base
	broken.cassette.BaseURL = "://bad"
	if err := runProbe(context.Background(), broken); err == nil {
		t.Error("bad base URL accepted")
	}
}

func TestInjectedValuesBasicAuth(t *testing.T) {
	pack := probePack(func(p *collectorpack.Pack) {
		p.Auth = collectorpack.Auth{Type: collectorpack.AuthBasic, UsernameEnv: "PROBE_USER", PasswordEnv: "PROBE_PASS"}
	})
	if names := authEnvNames(pack); len(names) != 2 {
		t.Fatalf("authEnvNames = %v", names)
	}
	got := injectedValues(pack, map[string]string{"PROBE_USER": "u", "PROBE_PASS": "p"})
	if len(got) != 1 || got[0] != "dTpw" {
		t.Fatalf("injectedValues = %v, want base64(u:p)", got)
	}
	c := probeCassette(ex("", "/items", "", itemsBody("a")))
	c.Env = nil
	out, err := executeCase(context.Background(), pack, c, runVariant{})
	if err != nil {
		t.Fatal(err)
	}
	if err := assertSecretSafe(pack, map[string]string{"PROBE_USER": canary("PROBE_USER"), "PROBE_PASS": canary("PROBE_PASS")}, out); err != nil {
		t.Fatalf("basic-auth canary run: %v", err)
	}
}

// TestInjectedValuesBasicAuthWithTenantHeader proves basic auth still requires
// an env-sourced tenant header on every request alongside the credentials.
func TestInjectedValuesBasicAuthWithTenantHeader(t *testing.T) {
	pack := probePack(func(p *collectorpack.Pack) {
		p.Auth = collectorpack.Auth{
			Type: collectorpack.AuthBasic, UsernameEnv: "PROBE_USER", PasswordEnv: "PROBE_PASS",
			TenantHeader: &collectorpack.TenantHeader{HeaderName: "X-Org", Env: "PROBE_ORG", Required: true},
		}
	})
	got := injectedValues(pack, map[string]string{"PROBE_USER": "u", "PROBE_PASS": "p", "PROBE_ORG": "org-1"})
	if want := []string{"dTpw", "org-1"}; !slices.Equal(got, want) {
		t.Fatalf("injectedValues = %v, want %v", got, want)
	}
	env := map[string]string{}
	for _, name := range authEnvNames(pack) {
		env[name] = canary(name)
	}
	c := probeCassette(ex("", "/items", "", itemsBody("a")))
	c.Env = nil
	out, err := executeCase(context.Background(), pack, c, runVariant{env: env})
	if err != nil {
		t.Fatal(err)
	}
	if err := assertSecretSafe(pack, env, out); err != nil {
		t.Fatalf("basic-auth tenant canary run: %v", err)
	}
	wrongTenant := maps.Clone(env)
	wrongTenant["PROBE_ORG"] = canary("OTHER")
	if err := assertSecretSafe(pack, wrongTenant, out); err == nil || !strings.Contains(err.Error(), "missing an injected credential") {
		t.Fatalf("missing tenant header err = %v", err)
	}
}
