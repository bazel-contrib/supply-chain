package supplychain

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"

	"github.com/package-url/packageurl-go"
)

// AncestorAttributeKind is the kind of the ancestor attribute written by the
// `ancestor` rule of `@package_metadata//attributes:ancestor.bzl`.
const AncestorAttributeKind = "build.bazel.attribute.ancestor"

// AncestorAttribute is a package that another package is derived from, e.g. the
// OpenJDK a JDK distribution is built from. A package can declare several of
// them.
type AncestorAttribute struct {
	// PURL is the package URL of the ancestor, and gives its name and version.
	PURL string `json:"purl"`
	// CPE holds the CPE names of the ancestor, in declaration order.
	CPE []string `json:"cpe,omitempty"`
}

// ParsedPURL returns the parsed package URL of the ancestor.
func (a *AncestorAttribute) ParsedPURL() (packageurl.PackageURL, error) {
	return packageurl.FromString(a.PURL)
}

// AncestorAttributeDescriptor describes the ancestor attribute of a
// `PackageMetadata`.
var AncestorAttributeDescriptor = PackageAttributeDescriptor[AncestorAttribute]{
	Kind: AncestorAttributeKind,
	Parser: func(r io.Reader) (*AncestorAttribute, error) {
		var a AncestorAttribute
		decoder := json.NewDecoder(r)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&a); err != nil {
			return nil, err
		}
		if _, err := a.ParsedPURL(); err != nil {
			return nil, fmt.Errorf("invalid ancestor attribute: purl %q: %w", a.PURL, err)
		}
		for _, cpe := range a.CPE {
			if _, err := CPEVersionOf(cpe); err != nil {
				return nil, fmt.Errorf("invalid ancestor attribute: %w", err)
			}
		}
		return &a, nil
	},
}

// GetAncestorAttributes returns the ancestor attributes of the
// `PackageMetadata` in declaration order, or nil if it does not declare any.
func GetAncestorAttributes(m PackageMetadata) ([]*AncestorAttribute, error) {
	if !slices.Contains(m.ListAttributeKinds(), AncestorAttributeKind) {
		return nil, nil
	}
	return GetPackageAttributes(m, AncestorAttributeDescriptor)
}
