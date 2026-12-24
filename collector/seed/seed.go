// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package seed

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"strings"
)

const (
	// DefaultBinaryName is the file name the executable is installed under.
	DefaultBinaryName = "collector"
	// DefaultManifestName is the file name the manifest is installed under.
	DefaultManifestName = "manifest.yaml"
	// ImageRefEnv supplies the deployed image reference when --image-ref is not
	// given. The flag wins.
	ImageRefEnv = "COLLECTOR_IMAGE_REF"
)

var (
	// ErrUsage marks a command-line mistake: an unknown flag, a stray argument,
	// or a missing --dest. Hosts that report usage errors with a distinct exit
	// code (2) match it with errors.Is.
	ErrUsage = errors.New("seed: usage error")
	// ErrInvalidImageRef marks an image reference that does not match
	// ImageRefPattern. The error never echoes the reference.
	ErrInvalidImageRef = errors.New("seed: image reference must be name@sha256:<64 lowercase hex digits>")
	// ErrManifestImage marks a manifest that does not declare exactly one
	// artifact image, so a stamp could be dropped or applied twice.
	ErrManifestImage = errors.New("seed: manifest must declare exactly one artifact image to stamp")
)

// ImageRefPattern is the only reference shape seed stamps into a manifest: a
// lowercase repository (dot, dash, or underscore separated path segments, with
// an optional registry port), then a full sha256 digest. It admits no quote,
// "$", "#", bracket, whitespace, or other YAML-significant character, so a
// stamped line is always a plain scalar. Go's "$" matches only at the end of
// the text, never before a final newline.
var ImageRefPattern = regexp.MustCompile(
	`^[a-z0-9]+([._-][a-z0-9]+)*(:[0-9]+)?(/[a-z0-9]+([._-][a-z0-9]+)*)*@sha256:[0-9a-f]{64}$`)

// manifestImageLine matches one manifest artifact image line.
var manifestImageLine = regexp.MustCompile(`(?m)^([ \t]*image:[ \t]*)\S+[ \t]*$`)

// Args is the parsed seed command line.
type Args struct {
	// Dest is the directory the binary and manifest are written into.
	Dest string
	// ImageRef is the selected image reference, empty when none was given.
	ImageRef string
}

// ParseArgs parses `--dest DIR [--image-ref REF]`. When --image-ref is absent
// the reference comes from getenv(ImageRefEnv); see SelectImageRef. Every
// failure wraps ErrUsage. The flag package's own text is not echoed, so a
// mistyped value never reaches a log line.
func ParseArgs(args []string, getenv func(string) string) (Args, error) {
	flags := flag.NewFlagSet("collector seed", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	dest := flags.String("dest", "", "directory to write the collector binary and manifest.yaml into")
	imageRef := flags.String("image-ref", "", "deployed image reference (repository@sha256:<digest>) to stamp into the seeded manifest; defaults to $"+ImageRefEnv)
	if err := flags.Parse(args); err != nil {
		return Args{}, fmt.Errorf("%w: invalid flags", ErrUsage)
	}
	if flags.NArg() > 0 {
		return Args{}, fmt.Errorf("%w: unexpected argument", ErrUsage)
	}
	if strings.TrimSpace(*dest) == "" {
		return Args{}, fmt.Errorf("%w: --dest DIR is required", ErrUsage)
	}
	var envValue string
	if getenv != nil {
		envValue = getenv(ImageRefEnv)
	}
	return Args{Dest: strings.TrimSpace(*dest), ImageRef: SelectImageRef(*imageRef, envValue)}, nil
}

// SelectImageRef returns the reference to stamp: the flag value when it is not
// empty, otherwise the environment value. Each has one trailing newline trimmed
// first (an environment variable often carries one), so a lone newline counts
// as unset. Nothing else is trimmed, so padded input fails validation instead
// of being silently repaired.
func SelectImageRef(flagValue, envValue string) string {
	if ref := strings.TrimSuffix(flagValue, "\n"); ref != "" {
		return ref
	}
	return strings.TrimSuffix(envValue, "\n")
}

// ManifestFor returns the manifest bytes to seed. An empty imageRef returns
// manifest unchanged. Any other value must match ImageRefPattern exactly or
// ErrInvalidImageRef is returned; it is then stamped by StampImageRef.
func ManifestFor(manifest []byte, imageRef string) ([]byte, error) {
	if imageRef == "" {
		return manifest, nil
	}
	if !ImageRefPattern.MatchString(imageRef) {
		return nil, ErrInvalidImageRef
	}
	return StampImageRef(manifest, imageRef)
}

// StampImageRef returns manifest with its one artifact image set to ref and
// everything else untouched. It replaces literally: a template replacement
// would expand "$1" and "${name}" inside the reference and silently alter it.
// It returns ErrManifestImage unless the manifest declares exactly one
// artifact image. It does not validate ref; ManifestFor does.
func StampImageRef(manifest []byte, ref string) ([]byte, error) {
	if len(manifestImageLine.FindAllIndex(manifest, -1)) != 1 {
		return nil, ErrManifestImage
	}
	return manifestImageLine.ReplaceAllFunc(manifest, func(line []byte) []byte {
		prefix := manifestImageLine.FindSubmatch(line)[1]
		return append(append([]byte(nil), prefix...), ref...)
	}), nil
}
