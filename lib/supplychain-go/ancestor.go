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
//
// The ancestor is described by a `package_metadata` target of its own: this
// holds what the `PackageMetadata` declares about it.
type AncestorAttribute struct {
	// Label is the label of the `package_metadata` target describing the
	// ancestor.
	Label string
	// PURL is the package URL of the ancestor, and gives its name and version.
	PURL string
	// CPE holds the CPE names of the ancestor, in declaration order.
	CPE []string
	// Supplier is the supplier of the ancestor, or nil if it does not declare
	// one.
	Supplier *PackageAgent
	// Originator is the originator of the ancestor, or nil if it does not
	// declare one.
	Originator *PackageAgent
	// Ancestors are the ancestors of the ancestor, in declaration order.
	Ancestors []*AncestorAttribute
}

// ParsedPURL returns the parsed package URL of the ancestor.
func (a *AncestorAttribute) ParsedPURL() (packageurl.PackageURL, error) {
	return packageurl.FromString(a.PURL)
}

// Key identifies the ancestor, so that packages declaring the same one can
// share it.
func (a *AncestorAttribute) Key() string {
	return a.Label
}

// ancestorAttributeFile is the content of the attribute file of an ancestor.
type ancestorAttributeFile struct {
	// PackageMetadata is the path of the metadata file of the ancestor.
	PackageMetadata string `json:"package_metadata"`
}

// AncestorAttributeDescriptor describes the ancestor attribute of a
// `PackageMetadata`.
var AncestorAttributeDescriptor = PackageAttributeDescriptor[AncestorAttribute]{
	Kind: AncestorAttributeKind,
}

// The parser reads the ancestors of the ancestor, so it is set here to break
// the initialization cycle.
func init() {
	AncestorAttributeDescriptor.Parser = func(r io.Reader) (*AncestorAttribute, error) {
		var file ancestorAttributeFile
		decoder := json.NewDecoder(r)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&file); err != nil {
			return nil, err
		}
		if file.PackageMetadata == "" {
			return nil, fmt.Errorf("invalid ancestor attribute: package_metadata must not be empty")
		}
		m, err := ReadPackageMetadataFromFile(file.PackageMetadata)
		if err != nil {
			return nil, fmt.Errorf("invalid ancestor attribute: reading package_metadata %s: %w", file.PackageMetadata, err)
		}
		a := &AncestorAttribute{
			Label: m.GetLabel().String(),
			PURL:  m.GetPURL().String(),
		}
		cpes, err := GetCPEAttribute(m)
		if err != nil {
			return nil, fmt.Errorf("invalid ancestor attribute: %s: %w", a.Label, err)
		}
		if cpes != nil {
			a.CPE = *cpes
		}
		if a.Supplier, err = GetSupplierAttribute(m); err != nil {
			return nil, fmt.Errorf("invalid ancestor attribute: %s: %w", a.Label, err)
		}
		if a.Originator, err = GetOriginatorAttribute(m); err != nil {
			return nil, fmt.Errorf("invalid ancestor attribute: %s: %w", a.Label, err)
		}
		if a.Ancestors, err = GetAncestorAttributes(m); err != nil {
			return nil, fmt.Errorf("invalid ancestor attribute: %s: %w", a.Label, err)
		}
		return a, nil
	}
}

// GetAncestorAttributes returns the ancestor attributes of the
// `PackageMetadata` in declaration order, or nil if it does not declare any.
func GetAncestorAttributes(m PackageMetadata) ([]*AncestorAttribute, error) {
	if !slices.Contains(m.ListAttributeKinds(), AncestorAttributeKind) {
		return nil, nil
	}
	return GetPackageAttributes(m, AncestorAttributeDescriptor)
}
