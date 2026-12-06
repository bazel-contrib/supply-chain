package supplychain

import (
	"encoding/json"
	"io"
)

// ComponentTypeAttributeKind is the kind of the component type attribute written by the
// `component_type` rule of `@package_metadata//attributes:component_type.bzl`.
const ComponentTypeAttributeKind = "build.bazel.attribute.component_type"

// ComponentTypeAttribute is the component type of a package, in the vocabulary
// of each SBOM format. A format whose type is not declared is empty.
type ComponentTypeAttribute struct {
	// SPDX is the SPDX 3.0.1 software purpose, such as "operatingSystem".
	SPDX string `json:"spdx,omitempty"`
	// CycloneDX is the CycloneDX component type, such as "operating-system".
	CycloneDX string `json:"cyclonedx,omitempty"`
}

// ComponentTypeAttributeDescriptor describes the component type attribute of a `PackageMetadata`.
var ComponentTypeAttributeDescriptor = PackageAttributeDescriptor[ComponentTypeAttribute]{
	Kind: ComponentTypeAttributeKind,
	Parser: func(r io.Reader) (*ComponentTypeAttribute, error) {
		var t ComponentTypeAttribute
		if err := json.NewDecoder(r).Decode(&t); err != nil {
			return nil, err
		}
		return &t, nil
	},
}

// GetComponentTypeAttribute returns the component type of the `PackageMetadata`,
// which is empty if it does not declare one.
func GetComponentTypeAttribute(m PackageMetadata) (ComponentTypeAttribute, error) {
	for _, kind := range m.ListAttributeKinds() {
		if kind == ComponentTypeAttributeKind {
			t, err := GetPackageAttribute(m, ComponentTypeAttributeDescriptor)
			if err != nil {
				return ComponentTypeAttribute{}, err
			}
			return *t, nil
		}
	}
	return ComponentTypeAttribute{}, nil
}
