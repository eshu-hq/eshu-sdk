// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package seed

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Options configures Install.
type Options struct {
	// Dest is the directory to write into. It is created when missing.
	Dest string
	// ExecutablePath is the file copied as the binary, normally os.Executable().
	ExecutablePath string
	// Manifest is the manifest content, already stamped by ManifestFor.
	Manifest []byte
	// BinaryName and ManifestName default to DefaultBinaryName and
	// DefaultManifestName.
	BinaryName, ManifestName string
	// DirMode is the mode for Dest when it is created. Zero means 0o755: the
	// seeded directory holds only public artifacts and must stay traversable by
	// a runtime UID that differs from the seeder's across a container volume
	// handoff.
	DirMode os.FileMode
}

// Report describes what Install wrote.
type Report struct {
	// BinaryName and ManifestName are the file names written, after defaults.
	BinaryName, ManifestName       string
	BinarySHA256, ManifestSHA256   string
	BinaryChanged, ManifestChanged bool
}

// String renders the two operator lines a seed command prints.
func (r Report) String() string {
	return fmt.Sprintf("seeded %s sha256:%s changed=%t\nseeded %s sha256:%s changed=%t\n",
		r.BinaryName, r.BinarySHA256, r.BinaryChanged,
		r.ManifestName, r.ManifestSHA256, r.ManifestChanged)
}

// Install writes the executable (mode 0755) and manifest (mode 0644) into
// opts.Dest. It is idempotent: a file that already holds the right bytes and
// mode is left untouched and reported unchanged, and a changed file is replaced
// through a temp file and an atomic rename so a concurrent reader never sees a
// partial file, which lets an init container run it on every pod start. Errors
// name the operation and cause only, never a path.
func Install(opts Options) (Report, error) {
	dest := strings.TrimSpace(opts.Dest)
	if dest == "" {
		return Report{}, errors.New("seed: destination is required")
	}
	dirMode := opts.DirMode
	if dirMode == 0 {
		dirMode = 0o755
	}
	if err := os.MkdirAll(dest, dirMode); err != nil {
		return Report{}, fmt.Errorf("create destination: %w", unwrapPathError(err))
	}
	// Reads of existing destination files go through this root so a symlink
	// planted in the volume cannot redirect the idempotency check outside it.
	root, err := os.OpenRoot(dest)
	if err != nil {
		return Report{}, fmt.Errorf("open destination: %w", unwrapPathError(err))
	}
	defer func() { _ = root.Close() }()
	binary, err := os.Open(opts.ExecutablePath)
	if err != nil {
		return Report{}, fmt.Errorf("open executable: %w", unwrapPathError(err))
	}
	defer func() { _ = binary.Close() }()

	binaryName, manifestName := opts.BinaryName, opts.ManifestName
	if binaryName == "" {
		binaryName = DefaultBinaryName
	}
	if manifestName == "" {
		manifestName = DefaultManifestName
	}
	report := Report{BinaryName: binaryName, ManifestName: manifestName}
	report.BinarySHA256, report.BinaryChanged, err = installFile(root, dest, binaryName, 0o755, binary)
	if err != nil {
		return Report{}, err
	}
	report.ManifestSHA256, report.ManifestChanged, err = installFile(root, dest, manifestName, 0o644, bytes.NewReader(opts.Manifest))
	if err != nil {
		return Report{}, err
	}
	return report, nil
}

// Run is the whole `collector seed` subcommand: parse args, validate and stamp
// the manifest, install, and print the Report to stdout. Failures wrap
// ErrUsage, ErrInvalidImageRef, ErrManifestImage, or the Install error, so a
// host maps them to its own exit codes with errors.Is.
func Run(args []string, stdout io.Writer, getenv func(string) string, executablePath string, manifest []byte) error {
	parsed, err := ParseArgs(args, getenv)
	if err != nil {
		return err
	}
	stamped, err := ManifestFor(manifest, parsed.ImageRef)
	if err != nil {
		return err
	}
	report, err := Install(Options{Dest: parsed.Dest, ExecutablePath: executablePath, Manifest: stamped})
	if err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	_, err = io.WriteString(stdout, report.String())
	return err
}

// installFile writes content to name inside dest through a temp file and an atomic rename,
// unless the file already holds identical bytes and the wanted mode. It
// returns the content digest and whether the file changed.
func installFile(root *os.Root, dest, name string, mode os.FileMode, content io.Reader) (string, bool, error) {
	path := filepath.Join(dest, name)
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".seed-*")
	if err != nil {
		return "", false, fmt.Errorf("create temp file: %w", unwrapPathError(err))
	}
	tempPath := temp.Name()
	cleanup := func() { _ = os.Remove(tempPath) }
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(temp, hash), content); err != nil {
		_ = temp.Close()
		cleanup()
		return "", false, fmt.Errorf("write %s: %w", filepath.Base(path), unwrapPathError(err))
	}
	if err := temp.Close(); err != nil {
		cleanup()
		return "", false, fmt.Errorf("close %s: %w", filepath.Base(path), unwrapPathError(err))
	}
	sum := hex.EncodeToString(hash.Sum(nil))
	if existing, err := root.Stat(name); err == nil && existing.Mode().IsRegular() && existing.Mode().Perm() == mode {
		if current, err := fileSHA(root, name); err == nil && current == sum {
			cleanup()
			return sum, false, nil
		}
	}
	if err := os.Chmod(tempPath, mode); err != nil {
		cleanup()
		return "", false, fmt.Errorf("chmod %s: %w", filepath.Base(path), unwrapPathError(err))
	}
	if err := os.Rename(tempPath, path); err != nil {
		cleanup()
		return "", false, fmt.Errorf("install %s: %w", filepath.Base(path), unwrapPathError(err))
	}
	return sum, true, nil
}

func fileSHA(root *os.Root, name string) (string, error) {
	file, err := root.Open(name)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// unwrapPathError drops the path from an *fs.PathError so messages carry the
// operation and cause only.
func unwrapPathError(err error) error {
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return pathErr.Err
	}
	return err
}
