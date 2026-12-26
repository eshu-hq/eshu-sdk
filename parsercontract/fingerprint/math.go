// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package fingerprint

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
)

// Tunables fixed by the #6834 theory proof. Do not change without
// re-running the precision study and updating the evidence doc.
const (
	// SketchRegs is the MinHash register count.
	SketchRegs = 128
	// ShingleK is the token shingle width for the sketch.
	ShingleK = 5
	// LSHBands is the LSH band count; LSHRows is rows per band.
	LSHBands = 32
	LSHRows  = 4
	// MinTokenCount is the emission floor from the #6834 theory proof: function
	// bodies with fewer leaf tokens are not fingerprinted. Absent fingerprint
	// keys mean "not fingerprinted", never "unique".
	MinTokenCount = 50
)

// Result is the fingerprint of one function body node.
type Result struct {
	// Exact is the sha256 hex of the kind+text leaf stream, comments excluded.
	Exact string
	// Renamed is the sha256 hex with identifiers/literals positionally
	// renamed. Empty when RenamedSupported is false.
	Renamed string
	// RenamedSupported is false for exact-only tiers.
	RenamedSupported bool
	// TokenCount is the leaf count of the walked body.
	TokenCount int
	// Sketch holds SketchRegs MinHash registers. Nil for exact-only tiers.
	Sketch []uint64
	// Bands holds LSHBands hex band hashes. Empty for exact-only tiers.
	Bands []string
	// Shingles holds the sorted unique FNV-64a shingle identities the
	// #6837 reducer verifies exact Jaccard over. Nil for exact-only tiers.
	Shingles []uint64
}

// HashTokens returns the lowercase hex SHA-256 of toks separated by NUL bytes.
func HashTokens(toks []string) string {
	h := sha256.New()
	for _, t := range toks {
		h.Write([]byte(t))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// SplitMix64 applies one SplitMix64 finalizer step for deterministic MinHash
// permutation mixing.
func SplitMix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// ShingleHash hashes one shingle string for MinHash register reg.
func ShingleHash(sh string, reg uint64) uint64 {
	h := fnv.New64a()
	// hash.Hash.Write never returns an error; the blank assignment records
	// the intentional ignore for the gosec unhandled-error rule.
	_, _ = h.Write([]byte(sh))
	return SplitMix64(h.Sum64() + reg*0x9e3779b97f4a7c15)
}

// RenamedShingles renders the ShingleK token shingles MinHash sketches.
// Short bodies yield one shingle from the available tokens.
func RenamedShingles(toks []string) []string {
	shingles := []string{}
	if len(toks) < ShingleK {
		shingles = append(shingles, strings.Join(toks, "\x02"))
		return shingles
	}
	for i := 0; i+ShingleK <= len(toks); i++ {
		shingles = append(shingles, strings.Join(toks[i:i+ShingleK], "\x02"))
	}
	return shingles
}

// ShingleIDs renders the sorted unique FNV-64a identities of the renamed
// shingles: the exact set the #6837 reducer verifies Jaccard over.
// Sorted for merge-join intersection without re-sorting per pair.
func ShingleIDs(toks []string) []uint64 {
	seen := map[uint64]bool{}
	ids := []uint64{}
	for _, s := range RenamedShingles(toks) {
		h := fnv.New64a()
		_, _ = h.Write([]byte(s))
		if id := h.Sum64(); !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// MinHash computes SketchRegs registers over ShingleK shingles with
// stdlib-only mixing. Deterministic for identical input.
func MinHash(toks []string) []uint64 {
	shingles := RenamedShingles(toks)
	sketch := make([]uint64, SketchRegs)
	for r := uint64(0); r < SketchRegs; r++ {
		best := ^uint64(0)
		for _, s := range shingles {
			if v := ShingleHash(s, r); v < best {
				best = v
			}
		}
		sketch[r] = best
	}
	return sketch
}

// bands hashes the sketch into LSHBands hex band keys.
func bands(sketch []uint64) []string {
	out := make([]string, 0, LSHBands)
	for b := 0; b < LSHBands; b++ {
		h := fnv.New64a()
		for r := 0; r < LSHRows; r++ {
			var buf [8]byte
			binary.LittleEndian.PutUint64(buf[:], sketch[b*LSHRows+r])
			_, _ = h.Write(buf[:])
		}
		out = append(out, fmt.Sprintf("%016x", h.Sum64()))
	}
	return out
}
