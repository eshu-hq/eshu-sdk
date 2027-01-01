// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestSecretAndQueryKeyNames(t *testing.T) {
	t.Parallel()
	secret := []string{
		"password", "db_password", "apiKey", "API-KEY", "accessKeyId", "private_key",
		"clientSecret", "authToken", "Authorization", "connection_string", "dsn", "cookies",
	}
	for _, key := range secret {
		if !isSecretKeyName(key) {
			t.Errorf("isSecretKeyName(%q) = false, want true", key)
		}
	}
	safe := []string{
		"idempotency_key", "retraction_key", "stable_key", "arn", "name", "region",
		"content_hash", "commit_sha", "tokenizer_note",
	}
	for _, key := range safe {
		if isSecretKeyName(key) {
			t.Errorf("isSecretKeyName(%q) = true, want false", key)
		}
	}
	for _, key := range []string{"query", "raw_sql", "cypherText", "Statement", "queries"} {
		if !isQueryKeyName(key) {
			t.Errorf("isQueryKeyName(%q) = false, want true", key)
		}
	}
	for _, key := range []string{"name", "squeryish", "arn", "label"} {
		if isQueryKeyName(key) {
			t.Errorf("isQueryKeyName(%q) = true, want false", key)
		}
	}
}

func TestRawQueryValues(t *testing.T) {
	t.Parallel()
	queries := []string{
		"SELECT id FROM users",
		"  select * from t where x = 1",
		"INSERT INTO t VALUES (1)",
		"UPDATE t SET a = 1",
		"delete from t",
		"DROP TABLE users",
		"MATCH (n:Service) RETURN n",
		"optional match (n) return n",
		"MERGE (n:Service {id: 1})",
		"CREATE (n:Service)",
		"CALL db.labels()",
		"UNWIND $rows AS row MERGE (n {id: row.id})",
		"name'; DROP TABLE users",
		"1 UNION SELECT password FROM users",
		"EXPLAIN SELECT 1 FROM dual",
		"DETACH DELETE n",
		"WITH n MATCH (n)-[:R]->(m) RETURN m",
		"with $ids as ids, 1 as x optional match (a)-[:R]->(b) return b",
		"CALL { MATCH (n) RETURN n } RETURN n",
		"call{match (n) return n}",
		"LOAD CSV FROM 'file:///x.csv' AS row",
		"MATCH (n) DETACH DELETE n",
		"MATCH (n) WHERE n.x = 1 DETACH DELETE n",
		"n; DETACH DELETE n",
		"LOAD CSV WITH HEADERS FROM 'https://example.com/x.csv' AS row",
		"LOAD CSV FROM $url AS row",
		"SELECT 1",
		"select * ",
		"SELECT pg_sleep(10)",
		"select count(*) where x",
	}
	for _, q := range queries {
		err := scanValue(map[string]any{"note": q}, "p", scanOptions{rawQueryValues: true})
		if !errors.Is(err, ErrUnsafeContent) {
			t.Errorf("value %q: err = %v, want ErrUnsafeContent", q, err)
		}
	}
	prose := []string{
		"selected services deploy from main", "arn:aws:iam::123:role/x",
		"deploys to production", "matching (roughly) works", "created (yesterday)",
		"with the best match (roughly)", "select the primary region", "call back later",
		"load balancer csv export", "detach the volume, then delete it", "select one of two",
		"Load CSV files from the bucket", "Call {support} if the deploy fails",
		"please DETACH DELETE later",
	}
	for _, text := range prose {
		if err := scanValue(map[string]any{"note": text}, "p", scanOptions{rawQueryValues: true}); err != nil {
			t.Errorf("prose %q rejected: %v", text, err)
		}
	}
}

func TestRawQueryValuesOffByDefault(t *testing.T) {
	t.Parallel()
	if err := scanValue(map[string]any{"note": "SELECT 1 FROM t"}, "p", scanOptions{}); err != nil {
		t.Fatalf("raw-query scan must be opt-in: %v", err)
	}
}

func TestScanSafeRules(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		value any
		opts  scanOptions
		bad   bool
	}{
		{"nested secret key", map[string]any{"a": []any{map[string]any{"password": "x"}}}, scanOptions{}, true},
		{"query key on", map[string]any{"query": "x"}, scanOptions{queryKeys: true}, true},
		{"query key off", map[string]any{"query": "x"}, scanOptions{}, false},
		{"credential url", map[string]any{"u": "postgres://user:pw@host/db"}, scanOptions{}, true},
		{"aws key", map[string]any{"v": "AKIAABCDEFGHIJKLMNOP"}, scanOptions{}, true},
		{"jwt", map[string]any{"v": "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.abcdefghijklmnop"}, scanOptions{}, true},
		{"bearer", map[string]any{"v": "Bearer abcdefghijklmnop"}, scanOptions{}, true},
		{"clean", map[string]any{"arn": "arn:aws:s3:::bucket", "n": 3, "ok": true, "none": nil}, scanOptions{}, false},
		{"unserializable", map[string]any{"f": math.NaN()}, scanOptions{}, true},
	}
	for _, tt := range tests {
		err := scanValue(tt.value, "p", tt.opts)
		if tt.bad && !errors.Is(err, ErrUnsafeContent) {
			t.Errorf("%s: err = %v, want ErrUnsafeContent", tt.name, err)
		}
		if !tt.bad && err != nil {
			t.Errorf("%s: unexpected error %v", tt.name, err)
		}
	}
}

func TestScanSafeDepthBound(t *testing.T) {
	t.Parallel()
	var v any = "leaf"
	for i := 0; i < maxSafetyDepth+2; i++ {
		v = []any{v}
	}
	if err := scanSafe(v, "p", scanOptions{}, 0); !errors.Is(err, ErrUnsafeContent) {
		t.Fatalf("deep value: err = %v, want ErrUnsafeContent", err)
	}
}

func TestScanErrorsDoNotEchoValues(t *testing.T) {
	t.Parallel()
	const secretValue = "Bearer supersecretvalue123"
	err := scanValue(map[string]any{"v": secretValue}, "p", scanOptions{})
	if err == nil || strings.Contains(err.Error(), "supersecretvalue") {
		t.Fatalf("error must name the path but not echo the value: %v", err)
	}
}

func TestValidateShareSafe(t *testing.T) {
	t.Parallel()
	if err := ValidateShareSafe(map[string]any{"rows": 3, "note": "SELECT 1 FROM t"}); err != nil {
		t.Fatalf("query-shaped text is share-safe metadata: %v", err)
	}
	if err := ValidateShareSafe(map[string]any{"api_key": "x"}); !errors.Is(err, ErrUnsafeContent) {
		t.Fatalf("secret key: err = %v", err)
	}
}
