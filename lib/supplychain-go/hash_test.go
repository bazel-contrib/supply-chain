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
	got, err := parse(`{"SHA3_256":"ABCDEF01","sha1":"00"}`)
	require.NoError(t, err)
	assert.Equal(t, &HashAttribute{"sha3_256": "abcdef01", "sha1": "00"}, got)

	// The algorithm is not checked against a list, nor is the size of the digest.
	got, err = parse(`{"whirlpool":"00"}`)
	require.NoError(t, err)
	assert.Equal(t, &HashAttribute{"whirlpool": "00"}, got)

	for name, input := range map[string]string{
		"no digests":      `{}`,
		"no algorithm":    `{"":"00"}`,
		"no digest":       `{"sha256":""}`,
		"not hex":         `{"sha256":"xyz1"}`,
		"odd length":      `{"sha256":"abc"}`,
		"differing cases": `{"sha256":"00","SHA256":"01"}`,
		"not a map":       `["sha256"]`,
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
	read := func(attributes string) PackageMetadata {
		m, err := ReadPackageMetadata(strings.NewReader(`{"label": "//:pkg", "purl": "pkg:generic/pkg@1", "attributes": {` + attributes + `}}`))
		require.NoError(t, err)
		return m
	}
	hashes := write("hash.json", `{"sha256":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855","sha1":"a9993e364706816aba3e25717850c26c9cd0d89d"}`)
	legacy := write("integrity.json", `["`+sriSha256+`","sha512-`+strings.Repeat("A", 86)+`=="]`)

	checksums, err := GetChecksums(read(`"` + HashAttributeKind + `": "` + hashes + `", "` + IntegrityAttributeKind + `": "` + legacy + `"`))
	require.NoError(t, err)
	// The hash attribute comes first, sorted by algorithm, then the legacy
	// integrity. The sha256 declared by both is returned once.
	assert.Equal(t, []Checksum{
		{Algorithm: "sha1", Hex: "a9993e364706816aba3e25717850c26c9cd0d89d"},
		{Algorithm: "sha256", Hex: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{Algorithm: "sha512", Hex: strings.Repeat("00", 64)},
	}, checksums)

	// An algorithm cannot have two digests.
	conflicting := write("conflict.json", `["sha256-`+strings.Repeat("A", 43)+`="]`)
	_, err = GetChecksums(read(`"` + HashAttributeKind + `": "` + hashes + `", "` + IntegrityAttributeKind + `": "` + conflicting + `"`))
	assert.ErrorContains(t, err, "sha256 has two different digests")

	checksums, err = GetChecksums(read(``))
	require.NoError(t, err)
	assert.Empty(t, checksums)
}
