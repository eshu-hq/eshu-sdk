// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package fingerprint

import (
	"reflect"
	"testing"
)

// TestGoldenParityCore4cf1194e9b pins byte-identical token hash, shingle
// encoding, MinHash sketch encoding, and LSH band hashes against Eshu core
// commit 4cf1194e9b (P1.2) so persisted Postgres sketches and shingles decode
// identically across eshu-parser and Eshu core.
func TestGoldenParityCore4cf1194e9b(t *testing.T) {
	t.Parallel()

	tokens := []string{
		"I0", "op\x01:=", "L0", "op\x01+", "I1",
		"kw\x01for", "I2", "op\x01:=", "kw\x01range", "I3",
		"kw\x01if", "I2", "op\x01<", "L1", "kw\x01continue",
		"kw\x01return", "I0", "op\x01+", "I1",
	}

	const wantHash = "0e6bc1f47d28571c2ff67d966513ddfc49c371c0c98a6fab47fc747ab71f924e"
	if got := HashTokens(tokens); got != wantHash {
		t.Fatalf("HashTokens() = %q, want %q", got, wantHash)
	}

	const wantShingles = "00ee7e83ef4fa712b5d5efcf3f54002047bbbb09165ee9208dc037af5d968326fa33bd321afb834c9d0607cae71af158fbc0665c63baa16656cf2a4bed660968785adb786642447361d715f95f9702754086b1f9f55c838f3d54b5e832eff29257d398dd95d3cf9826ec5b36be2ec3a4c193168355bf98f1"
	shingles := ShingleIDs(tokens)
	if got := EncodeShingles(shingles); got != wantShingles {
		t.Fatalf("EncodeShingles() = %q, want %q", got, wantShingles)
	}
	decodedShingles, err := DecodeShingles(wantShingles)
	if err != nil {
		t.Fatalf("DecodeShingles(golden) error = %v", err)
	}
	if !reflect.DeepEqual(decodedShingles, shingles) {
		t.Fatalf("DecodeShingles(golden) mismatch")
	}

	const wantSketch = "b9fff3eaad3b881b963dde69e9aee914c5d56edf3879620462c7ebcffa43e306f8a67453e94e2c154a0c06a31779c41908b3e66e803ae0068e2f928bb5cb4b0d4aee0c15f40f130476e2c9c0906a1f14513537210fa29a03f744850f21bcae2542440dce51866e0e3b5468d8282d5c0f5459f34bb8d8f5089963c1e5872c1f0d6659d1eb944f521dc5dfac1ff6ad7d12edb0dcb3dba61d3b60d2745397f32309276c8bf421fad809ef23efa3a8278f1d84108adce8aa7c2d6ea5d211cc43e341da8f20a1d610a01e49bf922a0536e90d4290091fe91ec0168cfc9bc965250819bdc90c41cef7550f4d312648305b0313934264cfcbff3020119681508aeaae02d670453e00b3c21d3b37d9e28b4317035ae14b394caac804c4607db8bcb9c8064ba5383a418033277183de9f60b83b017f73fb7048f58f110bce613d6692c707888eacb425d67116f68ea03ad77fc3036f01993095cfeb058b7947ac8d19370a97ede685f0fb0f12349e186c12a99401fab1456f796217184befa03e6345ca09b36cbf697990b305593a223b9404b313e4e6605ff3bbd2289e4ea47fc06efd30c7b9cb797901525588e7ed28db692f06e294c550d922600ede3b50cbc6906306fc668cb83a44c41d072bc1c8d822a10348aacafc43c501223b564ded8fbef0385cba56842c0a2f0f78b7491f1a0ac2039af6e183b1876b0ca3850131c040e30fa11d733368469e113a527c851dd12b1bb1453abee68da9029c560279ce854d0a3b89222709375415daab30630dd2fb15c65f8bf26cbd370616eb72b423fa6f094b0254187d980c1133249e61f1acbd0e82555ff0df224c0379fc61da561c280c48954e78b6e58a0bf79aca9aa31ddc03ca01185dde50e600f52b621e39b9bb197f30e3bc9d1c5306b35423b13c9ce90434fe9c7e9d86e80f25bccbdb6fa6820a98698480d184a10f2907d7d433223f024ac43d3304811e015e89e87932826500e816704d00365105260648a7685ec304f71656a803b7d406f6225560083ad001cbbb436436c3d51fab3296ef2ff1e40d7b2fbbc7c864eb13e50334063cb6aa39e6f9c36724062901ff5738bfbe866707391f158c4b46372c3b0fa5fbe2fd55038fb1fc719b477609f6166c85e1586707e6b33a97cd4fd614a91af4b5f3da610948b6984227b84f049de246d51abe5a30f7c1aef504b2932daf3739280d6a50168bfa3d652a13ba13ef51df2e2c51e80155ee7fb804fdbb1b73357051ede0430288eb7a5353873f1e1522992dfaa42905e3b155bf0a6dab0c89675c55b7eae50516496a3fc150900c59e5438e9e0ec2024e3c132797c23603700a3838a414ae088abd10d15f33b13f8bc912c48a2ad80b94ee8d6f8ccd510aea07b3850356bc08ed37935a31c9c51aff25dcc0de0a33015519545deebdbe0bba7a7717f1ceb72b"
	sketch := MinHash(tokens)
	if got := EncodeSketch(sketch); got != wantSketch {
		t.Fatalf("EncodeSketch() drifted from core 4cf1194e9b")
	}
	decodedSketch, err := DecodeSketch(wantSketch)
	if err != nil {
		t.Fatalf("DecodeSketch(golden) error = %v", err)
	}
	if !reflect.DeepEqual(decodedSketch, sketch) {
		t.Fatalf("DecodeSketch(golden) mismatch")
	}

	wantBands := []string{
		"128a607d23a7caf0", "6b1122890d233191", "19991224331d5a8b", "a2db00fa266743cf",
		"b7f4e3ddbfaae207", "7aa1f4c016cbe73e", "f8e01fcc3cc536e6", "6178474168539e14",
		"0decb9a74bd87d5a", "2c990cb091c349d0", "99aa8c9993867108", "719f68578acfc4d4",
		"2c9ad7ecb976c1cc", "c5c8a139b0c71dd4", "b77af1bfc40629f6", "c02b4ff914545a84",
		"179b61e4aa1dfdc0", "2f7b9f15fb83be0c", "3f941c51377fc60c", "ed40ba9660f9df3a",
		"4aac909446f92a6b", "10bbd01b6240ea2f", "5614924abd98fa1f", "01c44ada31809a01",
		"e1043cdbc035f15b", "4bdb1bfb112ab928", "ac76f0425d481060", "3fb3c3e21caffeb9",
		"a05f85719852e1f3", "eeb30a12107ae707", "b54cbc8ae097d766", "b4f36480ceda1955",
	}
	if got := BandHashes(decodedSketch); !reflect.DeepEqual(got, wantBands) {
		t.Fatalf("BandHashes() = %v, want %v", got, wantBands)
	}
}
