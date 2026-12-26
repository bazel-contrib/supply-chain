package supplychain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashAttributeParser(t *testing.T) {
	parse := func(input string) (*HashAttribute, error) {
		return HashAttributeDescriptor.Parser(strings.NewReader(input))
	}
	got, err := parse(`{"algorithm":"SHA3_256","digest":"ABCDEF01"}`)
	require.NoError(t, err)
	assert.Equal(t, &HashAttribute{Algorithm: "sha3_256", Digest: "abcdef01"}, got)

	// The algorithm is not checked against a list, nor is the size of the digest.
	got, err = parse(`{"algorithm":"whirlpool","digest":"00"}`)
	require.NoError(t, err)
	assert.Equal(t, &HashAttribute{Algorithm: "whirlpool", Digest: "00"}, got)

	for name, input := range map[string]string{
		"no algorithm": `{"digest":"00"}`,
		"no digest":    `{"algorithm":"sha256"}`,
		"not hex":      `{"algorithm":"sha256","digest":"xyz1"}`,
		"odd length":   `{"algorithm":"sha256","digest":"abc"}`,
		"not json":     `sha256`,
	} {
		_, err := parse(input)
		assert.Error(t, err, name)
	}
}

func TestGetChecksums(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
		return p
	}
	sha1 := write("sha1.json", `{"algorithm":"sha1","digest":"a9993e364706816aba3e25717850c26c9cd0d89d"}`)
	sha256 := write("sha256.json", `{"algorithm":"sha256","digest":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"}`)
	legacy := write("integrity.json", `["`+sriSha256+`","sha512-`+strings.Repeat("A", 86)+`=="]`)

	m, err := ReadPackageMetadata(strings.NewReader(`{
		"label": "//:pkg",
		"purl": "pkg:generic/pkg@1",
		"attributes": {
			"` + HashAttributeKind + `": ["` + sha1 + `", "` + sha256 + `"],
			"` + IntegrityAttributeKind + `": "` + legacy + `"
		}
	}`))
	require.NoError(t, err)
	checksums, err := GetChecksums(m)
	require.NoError(t, err)
	// The hash attributes come first, in order, then the legacy integrity. The
	// sha256 declared by both is returned once.
	assert.Equal(t, []Checksum{
		{Algorithm: "sha1", Hex: "a9993e364706816aba3e25717850c26c9cd0d89d"},
		{Algorithm: "sha256", Hex: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{Algorithm: "sha512", Hex: strings.Repeat("00", 64)},
	}, checksums)

	// An algorithm cannot have two digests.
	conflicting := write("conflict.json", `{"algorithm":"sha1","digest":"`+strings.Repeat("00", 20)+`"}`)
	m, err = ReadPackageMetadata(strings.NewReader(`{
		"label": "//:pkg",
		"purl": "pkg:generic/pkg@1",
		"attributes": {"` + HashAttributeKind + `": ["` + sha1 + `", "` + conflicting + `"]}
	}`))
	require.NoError(t, err)
	_, err = GetChecksums(m)
	assert.ErrorContains(t, err, "sha1 has two different digests")

	none, err := ReadPackageMetadata(strings.NewReader(`{"label": "//:pkg", "purl": "pkg:generic/pkg@1", "attributes": {}}`))
	require.NoError(t, err)
	checksums, err = GetChecksums(none)
	require.NoError(t, err)
	assert.Empty(t, checksums)
}
