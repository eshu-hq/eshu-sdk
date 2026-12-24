// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package seed_test

import (
	"fmt"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collector/seed"
)

func ExampleManifestFor() {
	manifest := []byte("artifacts:\n  - platform: linux/amd64\n    image: ghcr.io/eshu-hq/example@sha256:" + strings.Repeat("0", 64) + "\n")
	ref := "ghcr.io/eshu-hq/example@sha256:" + strings.Repeat("a", 64)

	stamped, err := seed.ManifestFor(manifest, ref)
	fmt.Println(err)
	fmt.Println(strings.Contains(string(stamped), "image: "+ref))

	_, err = seed.ManifestFor(manifest, "latest")
	fmt.Println(err)
	// Output:
	// <nil>
	// true
	// seed: image reference must be name@sha256:<64 lowercase hex digits>
}

func ExampleSelectImageRef() {
	fmt.Printf("%q\n", seed.SelectImageRef("", "ghcr.io/x@sha256:abc\n"))
	// Output: "ghcr.io/x@sha256:abc"
}

func ExampleParseArgs() {
	args, err := seed.ParseArgs([]string{"--dest", "/component"}, func(string) string { return "" })
	fmt.Println(args.Dest, err)
	// Output: /component <nil>
}
