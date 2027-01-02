// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/collectorpack/engine"
)

const canaryMarker = "ESHU_CANARY_SECRET_"

// checkRedaction reruns every case with a unique canary for each declared
// auth variable and proves: credentials come only from EnvLookup and only for
// declared names, they reach every request only through headers, and no
// canary appears in facts, warnings, cursors, or errors. Embedded probes then
// prove a leaked secret fails closed, a missing secret sends no request, and
// PII and URL credentials are scrubbed from payloads.
func checkRedaction(ctx context.Context, run *loadedRun) (string, error) {
	cases := slices.Concat(run.corpus.Positive, run.corpus.Negative)
	if len(cases) == 0 {
		return "", errors.New("redaction-and-secret-safety has zero cases")
	}
	for _, tc := range cases {
		pack, err := run.loadPack(tc.Pack)
		if err != nil {
			return "", fmt.Errorf("case %s: %w", tc.ID, err)
		}
		c, err := run.loadCassette(tc.Cassette)
		if err != nil {
			return "", fmt.Errorf("case %s: %w", tc.ID, err)
		}
		env := map[string]string{}
		for k, v := range c.Env {
			env[k] = v
		}
		for _, name := range authEnvNames(pack) {
			env[name] = canary(name)
		}
		out, err := executeCase(ctx, pack, c, runVariant{env: env})
		if err != nil {
			return "", fmt.Errorf("case %s: %w", tc.ID, err)
		}
		if err := assertSecretSafe(pack, env, out); err != nil {
			return "", fmt.Errorf("case %s: %w", tc.ID, err)
		}
	}
	for _, p := range redactionProbes() {
		if err := runProbe(ctx, p); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%d case(s) and %d probe(s) kept canaries out of output", len(cases), len(redactionProbes())), nil
}

func assertSecretSafe(pack collectorpack.Pack, env map[string]string, out caseRun) error {
	if out.err != nil {
		if strings.Contains(out.err.Error(), canaryMarker) {
			return errors.New("run error text contains a secret canary")
		}
		return fmt.Errorf("engine run: %w", out.err)
	}
	declared := authEnvNames(pack)
	for _, name := range out.envNames {
		if !slices.Contains(declared, name) {
			return fmt.Errorf("engine looked up undeclared environment variable %s", name)
		}
	}
	doc, err := json.Marshal(out.result)
	if err != nil {
		return err
	}
	if strings.Contains(string(doc), canaryMarker) {
		return errors.New("run output contains a secret canary")
	}
	expected := injectedValues(pack, env)
	for _, req := range out.doer.requests() {
		if strings.Contains(req.uri, canaryMarker) || strings.Contains(req.body, canaryMarker) {
			return fmt.Errorf("%s request carried a secret in its URL or body", req.method)
		}
		for _, want := range expected {
			if !headerContains(req, want) {
				return fmt.Errorf("%s request is missing an injected credential header", req.method)
			}
		}
	}
	return nil
}

// injectedValues lists the header substrings each request must carry to prove
// credentials were injected from EnvLookup. Basic auth folds both credentials
// into one base64 value, but an env-sourced tenant header still travels alone.
func injectedValues(pack collectorpack.Pack, env map[string]string) []string {
	if pack.Auth.Type == collectorpack.AuthBasic {
		out := []string{base64.StdEncoding.EncodeToString([]byte(env[pack.Auth.UsernameEnv] + ":" + env[pack.Auth.PasswordEnv]))}
		if th := pack.Auth.TenantHeader; th != nil && th.Env != "" {
			out = append(out, env[th.Env])
		}
		return out
	}
	var out []string
	for _, name := range authEnvNames(pack) {
		out = append(out, env[name])
	}
	return out
}

func headerContains(req recordedRequest, want string) bool {
	for _, values := range req.header {
		for _, v := range values {
			if strings.Contains(v, want) {
				return true
			}
		}
	}
	return false
}

func runProbe(ctx context.Context, p probe) error {
	out, err := executeCase(ctx, p.pack, p.cassette, runVariant{env: p.cassette.Env, clock: p.clock})
	if err != nil {
		return fmt.Errorf("probe %s: %w", p.name, err)
	}
	if misses := out.doer.misses(); len(misses) > 0 {
		return fmt.Errorf("probe %s: unexpected requests %v", p.name, misses)
	}
	if err := p.check(out); err != nil {
		return fmt.Errorf("probe %s: %w", p.name, err)
	}
	return nil
}

func redactionProbes() []probe {
	secret := canary(probeEnv)
	leak := probeCassette(ex("GET", "/items", "", `{"items":[{"id":"a","name":"`+secret+`"}]}`))
	missing := probeCassette(ex("GET", "/items", "", itemsBody("a")))
	missing.Env = map[string]string{}
	scrub := probeCassette(ex("GET", "/items", "",
		`{"items":[{"id":"a","name":"page ops@example.com token=abc123","url":"https://user:pw123@portal.example.com/x?token=abc123"}]}`))
	return []probe{
		{
			name: "secret-leak", pack: probePack(nil), cassette: leak,
			check: func(out caseRun) error {
				if !errors.Is(out.err, engine.ErrSecretLeak) {
					return fmt.Errorf("run error %v, want ErrSecretLeak", out.err)
				}
				if strings.Contains(out.err.Error(), secret) {
					return errors.New("leak error text echoes the secret")
				}
				return nil
			},
		},
		{
			name: "missing-secret", pack: probePack(nil), cassette: missing,
			check: func(out caseRun) error {
				if !errors.Is(out.err, engine.ErrMissingSecret) {
					return fmt.Errorf("run error %v, want ErrMissingSecret", out.err)
				}
				if n := len(out.doer.requests()); n != 0 {
					return fmt.Errorf("sent %d request(s) without credentials", n)
				}
				return nil
			},
		},
		{
			name: "pii-and-url-scrub",
			pack: probePack(func(p *collectorpack.Pack) {
				m := &p.Mappings[0]
				m.Fields["name"] = collectorpack.FieldSpec{Path: "name", Transforms: []collectorpack.Transform{{Op: collectorpack.OpScrubPII}}}
				m.Fields["sanitized_url"] = collectorpack.FieldSpec{Path: "url", Transforms: []collectorpack.Transform{{Op: collectorpack.OpSanitizeURL}}}
			}),
			cassette: scrub,
			check: func(out caseRun) error {
				if err := expectRun(1, 1)(out); err != nil {
					return err
				}
				data, err := json.Marshal(out.result.Facts[0].Payload)
				if err != nil {
					return err
				}
				payload := string(data)
				for _, raw := range []string{"ops@example.com", "abc123", "pw123"} {
					if strings.Contains(payload, raw) {
						return fmt.Errorf("payload still contains %q", raw)
					}
				}
				return nil
			},
		},
	}
}

// checkPaginationAndBounds runs the embedded bounds probes, then proves every
// corpus case stays inside its pack's page and fact bounds.
func checkPaginationAndBounds(ctx context.Context, run *loadedRun) (string, error) {
	probes := boundsProbes()
	for _, p := range probes {
		if err := runProbe(ctx, p); err != nil {
			return "", err
		}
	}
	cases := slices.Concat(run.corpus.Positive, run.corpus.Negative)
	pages := 0
	for _, tc := range cases {
		pack, out, err := run.runCaseFile(ctx, tc, runVariant{})
		if err != nil {
			return "", err
		}
		if len(out.result.Facts) > pack.Limits.MaxFacts {
			return "", fmt.Errorf("case %s: %d facts exceed max_facts %d", tc.ID, len(out.result.Facts), pack.Limits.MaxFacts)
		}
		if got := len(out.doer.requests()); got != out.result.Stats.RequestsExecuted {
			return "", fmt.Errorf("case %s: cassette saw %d requests, engine reported %d", tc.ID, got, out.result.Stats.RequestsExecuted)
		}
		pages += out.result.Stats.PagesFetched
	}
	return fmt.Sprintf("%d bounds probe(s) passed; %d case(s) fetched %d page(s) within limits", len(probes), len(cases), pages), nil
}
