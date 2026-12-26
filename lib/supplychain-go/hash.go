package supplychain

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// HashAttributeKind is the kind of the hash attribute written by the `hash`
// rule of `@package_metadata//attributes:hash.bzl`.
const HashAttributeKind = "build.bazel.attribute.hash"

// HashAttribute holds the hashes of a package: the hex-encoded digest of each
// algorithm. The algorithm is lowercase and spelled as in the `HashAlgorithm`
// vocabulary of SPDX 3.0.1 (e.g. "sha256", "sha3_256").
type HashAttribute map[string]string

// HashAttributeDescriptor describes the hash attribute of a `PackageMetadata`.
var HashAttributeDescriptor = PackageAttributeDescriptor[HashAttribute]{
	Kind: HashAttributeKind,
	Parser: func(r io.Reader) (*HashAttribute, error) {
		var digests map[string]string
		if err := json.NewDecoder(r).Decode(&digests); err != nil {
			return nil, err
		}
		if len(digests) == 0 {
			return nil, fmt.Errorf("hash attribute must have at least one digest")
		}
		a := HashAttribute{}
		for algorithm, digest := range digests {
			if algorithm == "" {
				return nil, fmt.Errorf("hash attribute has an empty algorithm")
			}
			algorithm, digest = strings.ToLower(algorithm), strings.ToLower(digest)
			if _, err := hex.DecodeString(digest); err != nil || digest == "" {
				return nil, fmt.Errorf("hash attribute has an invalid %s digest %q", algorithm, digest)
			}
			if previous, ok := a[algorithm]; ok && previous != digest {
				return nil, fmt.Errorf("hash attribute has two different %s digests", algorithm)
			}
			a[algorithm] = digest
		}
		return &a, nil
	},
}

// GetHashAttribute returns the hash attribute of the `PackageMetadata`, or nil
// if it does not declare one.
func GetHashAttribute(m PackageMetadata) (*HashAttribute, error) {
	if !slices.Contains(m.ListAttributeKinds(), HashAttributeKind) {
		return nil, nil
	}
	return GetPackageAttribute(m, HashAttributeDescriptor)
}

// Checksums returns the checksums of the attribute, sorted by algorithm.
func (a HashAttribute) Checksums() []Checksum {
	var checksums []Checksum
	for _, algorithm := range slices.Sorted(maps.Keys(a)) {
		checksums = append(checksums, Checksum{Algorithm: algorithm, Hex: a[algorithm]})
	}
	return checksums
}

// GetChecksums returns the checksums of the `PackageMetadata`: the ones of the
// hash attribute, sorted by algorithm, then the entries of the legacy integrity
// attribute. A checksum that is declared twice is returned once. It is an error
// for an algorithm to have two different digests.
//
// The algorithms are not filtered: a tool drops the ones its format cannot
// represent.
func GetChecksums(m PackageMetadata) ([]Checksum, error) {
	var checksums []Checksum
	hashes, err := GetHashAttribute(m)
	if err != nil {
		return nil, err
	}
	if hashes != nil {
		checksums = hashes.Checksums()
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
