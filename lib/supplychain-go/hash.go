package supplychain

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// HashAttributeKind is the kind of the hash attribute written by the `hash`
// rule of `@package_metadata//attributes:hash.bzl`.
const HashAttributeKind = "build.bazel.attribute.hash"

// HashAttribute is a hash of a package. A package can declare several of them.
type HashAttribute struct {
	// Algorithm is the name of the hash algorithm, lowercase, spelled as in the
	// `HashAlgorithm` vocabulary of SPDX 3.0.1 (e.g. "sha256", "sha3_256").
	Algorithm string `json:"algorithm"`
	// Digest is the digest, hex-encoded.
	Digest string `json:"digest"`
}

// HashAttributeDescriptor describes the hash attribute of a `PackageMetadata`.
var HashAttributeDescriptor = PackageAttributeDescriptor[HashAttribute]{
	Kind: HashAttributeKind,
	Parser: func(r io.Reader) (*HashAttribute, error) {
		var a HashAttribute
		if err := json.NewDecoder(r).Decode(&a); err != nil {
			return nil, err
		}
		if a.Algorithm == "" {
			return nil, fmt.Errorf("hash attribute must have an algorithm")
		}
		a.Algorithm = strings.ToLower(a.Algorithm)
		a.Digest = strings.ToLower(a.Digest)
		if _, err := hex.DecodeString(a.Digest); err != nil || a.Digest == "" {
			return nil, fmt.Errorf("hash attribute has an invalid %s digest %q", a.Algorithm, a.Digest)
		}
		return &a, nil
	},
}

// GetHashAttributes returns the hash attributes of the `PackageMetadata` in
// declaration order, or nil if it does not declare any.
func GetHashAttributes(m PackageMetadata) ([]*HashAttribute, error) {
	if !slices.Contains(m.ListAttributeKinds(), HashAttributeKind) {
		return nil, nil
	}
	return GetPackageAttributes(m, HashAttributeDescriptor)
}

// GetChecksums returns the checksums of the `PackageMetadata`: the hash
// attributes in declaration order, then the entries of the legacy integrity
// attribute. A checksum that is declared twice is returned once. It is an error
// for an algorithm to have two different digests.
//
// The algorithms are not filtered: a tool drops the ones its format cannot
// represent.
func GetChecksums(m PackageMetadata) ([]Checksum, error) {
	var checksums []Checksum
	hashes, err := GetHashAttributes(m)
	if err != nil {
		return nil, err
	}
	for _, h := range hashes {
		checksums = append(checksums, Checksum{Algorithm: h.Algorithm, Hex: h.Digest})
	}
	integrity, err := GetIntegrityAttribute(m)
	if err != nil {
		return nil, err
	}
	if integrity != nil {
		legacy, err := integrity.Checksums()
		if err != nil {
			return nil, err
		}
		checksums = append(checksums, legacy...)
	}
	return withoutRepeats(checksums)
}

// withoutRepeats drops the repeated checksums, keeping the order of the first
// occurrences. It fails if an algorithm has two different digests.
func withoutRepeats(checksums []Checksum) ([]Checksum, error) {
	digests := map[string]string{}
	var out []Checksum
	for _, c := range checksums {
		if digest, ok := digests[c.Algorithm]; ok {
			if digest != c.Hex {
				return nil, fmt.Errorf("%s has two different digests: %s and %s", c.Algorithm, digest, c.Hex)
			}
			continue
		}
		digests[c.Algorithm] = c.Hex
		out = append(out, c)
	}
	return out, nil
}
