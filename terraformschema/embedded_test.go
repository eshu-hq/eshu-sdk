// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/terraformschema/internal/bundle"
)

const (
	maxBundleBytes             = 1536 << 10 // 1.5 MiB per compressed bundle
	maxBundleDecompressedBytes = 16 << 20   // 16 MiB per decompressed bundle
	maxTotalBundleBytes        = 6 << 20    // 6.0 MiB across every embedded bundle
)

// wantBundles is the provider matrix: 29 providers, 33 bundles.
var wantBundles = []string{
	"aliyun/alicloud@1", "cloudflare/cloudflare@4", "cloudflare/cloudflare@5",
	"confluentinc/confluent@2", "cyrilgdn/rabbitmq@1", "datadog/datadog@4",
	"fastly/fastly@10", "grafana/grafana@3", "hashicorp/archive@2",
	"hashicorp/aws@5", "hashicorp/aws@6", "hashicorp/azurerm@4",
	"hashicorp/external@2", "hashicorp/google@6", "hashicorp/google-beta@8",
	"hashicorp/helm@2", "hashicorp/helm@3", "hashicorp/http@3",
	"hashicorp/kubernetes@2", "hashicorp/kubernetes@3", "hashicorp/local@2",
	"hashicorp/null@3", "hashicorp/random@3", "hashicorp/time@0",
	"hashicorp/tls@4", "hashicorp/vault@5", "integrations/github@6",
	"mongodb/mongodbatlas@2", "okta/okta@8", "oracle/oci@6",
	"pagerduty/pagerduty@3", "petoju/mysql@3", "snowflakedb/snowflake@2",
}

func embeddedIndex(t *testing.T) []bundle.Entry {
	t.Helper()
	data, err := fs.ReadFile(EmbeddedSchemasFS(), bundle.IndexFile)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := bundle.ParseIndex(data)
	if err != nil {
		t.Fatalf("embedded index: %v", err)
	}
	return entries
}

func TestEmbeddedMatrixAndSizeGuardrails(t *testing.T) {
	t.Parallel()
	entries := embeddedIndex(t)
	var got []string
	total := 0
	for _, e := range entries {
		got = append(got, e.Source+"@"+strconv.Itoa(e.Major))
		data, err := fs.ReadFile(EmbeddedSchemasFS(), e.File)
		if err != nil {
			t.Fatal(err)
		}
		total += len(data)
		if len(data) > maxBundleBytes {
			t.Errorf("%s is %d bytes compressed, cap %d", e.File, len(data), maxBundleBytes)
		}
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		n, err := io.Copy(io.Discard, zr)
		if err != nil {
			t.Fatal(err)
		}
		if n > maxBundleDecompressedBytes {
			t.Errorf("%s is %d bytes decompressed, cap %d", e.File, n, maxBundleDecompressedBytes)
		}
	}
	slices.Sort(got)
	want := slices.Clone(wantBundles)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("embedded matrix\n got %v\nwant %v", got, want)
	}
	if total > maxTotalBundleBytes {
		t.Fatalf("embedded bundles total %d bytes, cap %d", total, maxTotalBundleBytes)
	}
	r, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if n := len(r.Sources()); n != 29 {
		t.Fatalf("embedded registry has %d providers, want 29", n)
	}
}

func TestEmbeddedBundlesAreSlimmedFixedPoints(t *testing.T) {
	t.Parallel()
	// compress/flate output can change between Go releases, so the committed
	// gzip bytes are compared only under the toolchain go.mod names, which is
	// the one CI and package_terraform_schemas.sh use. The JSON fixed point is
	// checked under every toolchain.
	pinned := runtime.Version() == goModToolchain(t)
	if !pinned {
		t.Logf("gzip byte check skipped: running %s, bundles are encoded with %s", runtime.Version(), goModToolchain(t))
	}
	for _, e := range embeddedIndex(t) {
		data, err := fs.ReadFile(EmbeddedSchemasFS(), e.File)
		if err != nil {
			t.Fatal(err)
		}
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(zr)
		if err != nil {
			t.Fatal(err)
		}
		res, err := bundle.Slim(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("%s: %v", e.File, err)
		}
		if !bytes.Equal(res.JSON, raw) {
			t.Errorf("%s is not the slimmer's fixed point (unslimmed or non-canonical JSON)", e.File)
		}
		if !pinned {
			continue
		}
		gz, err := bundle.EncodeGzip(res.JSON)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(gz, data) {
			t.Errorf("%s gzip bytes differ from EncodeGzip under the go.mod toolchain %s; repackage with scripts/package_terraform_schemas.sh", e.File, runtime.Version())
		}
	}
}

// goModToolchain returns "go" plus the module's go directive, for example
// "go1.26.12".
func goModToolchain(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "go "); ok {
			return "go" + strings.TrimSpace(v)
		}
	}
	t.Fatal("go.mod has no go directive")
	return ""
}

func TestEmbeddedRealSchemaSpotChecks(t *testing.T) {
	t.Parallel()
	r, err := Default()
	if err != nil {
		t.Fatal(err)
	}
	if got := r.ProviderMajors("hashicorp/aws"); !slices.Equal(got, []int{5, 6}) {
		t.Fatalf("aws majors = %v", got)
	}
	if got := r.ProviderMajors("fastly/fastly"); !slices.Equal(got, []int{10}) {
		t.Fatalf("fastly majors = %v", got)
	}
	if !r.IsSensitiveAttribute("hashicorp/aws", 5, "aws_db_instance", "password") {
		t.Error("aws v5 aws_db_instance.password must be sensitive")
	}
	if !r.IsSensitiveAttribute("hashicorp/aws", 6, "aws_db_instance", "password_wo") {
		t.Error("aws v6 aws_db_instance.password_wo must be write-only")
	}
	res, err := r.Resolve("registry.terraform.io/hashicorp/aws", 6, "aws_s3_bucket")
	if err != nil || res.Mode != ResolutionExact || !slices.Equal(res.IdentityKeys, []string{"bucket"}) {
		t.Fatalf("aws v6 aws_s3_bucket = %s %v %v", res.Mode, res.IdentityKeys, err)
	}
	res, err = r.Resolve("hashicorp/google-beta", 8, "google_compute_instance")
	if err != nil || res.Mode != ResolutionExact || res.ProviderSource != "hashicorp/google-beta" {
		t.Fatalf("google-beta = %+v, %v", res.Mode, err)
	}
	res, err = r.Resolve("", 0, "google_compute_instance")
	if err != nil || res.ProviderSource != "hashicorp/google" {
		t.Fatalf("empty-source google_compute_instance must prefer hashicorp/google: %q %v", res.ProviderSource, err)
	}
	res, err = r.Resolve("kubernetes", 3, "kubernetes_deployment")
	if err != nil || res.Mode != ResolutionExact || !slices.Contains(res.IdentityKeys, "name") {
		t.Fatalf("kubernetes v3 deployment identity = %v %v", res.IdentityKeys, err)
	}
	res, err = r.ResolveEntity("DataDog/datadog", 4, KindDataSource, "datadog_monitor")
	if err != nil || res.Mode != ResolutionExact {
		t.Fatalf("datadog data source = %s %v", res.Mode, err)
	}
	res, err = r.Resolve("Snowflake-Labs/snowflake", 0, "snowflake_database")
	if err != nil || res.Mode != ResolutionUnionFallback || res.AliasedFrom != "snowflake-labs/snowflake" {
		t.Fatalf("snowflake alias = %+v %v", res.Mode, err)
	}
	res, err = r.Resolve("hashicorp/cloudflare", 5, "cloudflare_record")
	if err != nil || res.Reason != NotFoundProviderNotBundled {
		t.Fatalf("hashicorp/cloudflare must not be bundled: %+v %v", res.Reason, err)
	}
	res, err = r.Resolve("cloudflare", 4, "cloudflare_record")
	if err != nil || res.Mode != ResolutionExact || res.ProviderSource != "cloudflare/cloudflare" {
		t.Fatalf("bare cloudflare v4 = %+v %v", res, err)
	}
	if len(r.ResourceTypes()) < 5000 {
		t.Fatalf("ResourceTypes = %d, want a large union", len(r.ResourceTypes()))
	}
}
