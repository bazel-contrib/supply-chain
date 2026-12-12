package main

import (
	"fmt"

	supplychain "github.com/bazel-contrib/supply-chain/lib/supplychain-go"
	spdx2 "github.com/spdx/tools-golang/spdx"
	"github.com/spdx/tools-golang/spdx/v2/common"
)

// ancestorPackages23 creates a package for every distinct ancestor of the
// packages, and a DESCENDANT_OF relationship from each package to its
// ancestors.
func ancestorPackages23(packages []*spdx2.Package, ancestorsOf map[*spdx2.Package][]*supplychain.AncestorAttribute) ([]*spdx2.Package, []*spdx2.Relationship, error) {
	var ancestors []*spdx2.Package
	var relationships []*spdx2.Relationship
	byKey := make(map[string]*spdx2.Package)
	// The packages of ancestors are queued too, for the ancestors they declare.
	queue := append([]*spdx2.Package(nil), packages...)
	for i := 0; i < len(queue); i++ {
		pkg := queue[i]
		for _, a := range ancestorsOf[pkg] {
			ancestor, ok := byKey[a.Key()]
			if !ok {
				purl, err := a.ParsedPURL()
				if err != nil {
					return nil, nil, fmt.Errorf("reading an ancestor of %s: %w", pkg.PackageName, err)
				}
				ancestor = &spdx2.Package{
					PackageSPDXIdentifier:   common.ElementID(fmt.Sprintf("ancestor-%d", len(ancestors))),
					PackageName:             purl.Name,
					PackageVersion:          purl.Version,
					PackageDownloadLocation: "NOASSERTION",
					PackageLicenseConcluded: "NOASSERTION",
					PackageLicenseDeclared:  "NOASSERTION",
					PackageExternalReferences: []*spdx2.PackageExternalReference{
						{Category: "PACKAGE-MANAGER", RefType: "purl", Locator: purl.String()},
					},
				}
				for _, cpe := range a.CPE {
					version, err := supplychain.CPEVersionOf(cpe)
					if err != nil {
						return nil, nil, fmt.Errorf("reading an ancestor of %s: %w", pkg.PackageName, err)
					}
					refType := "cpe23Type"
					if version == supplychain.CPE22 {
						refType = "cpe22Type"
					}
					ancestor.PackageExternalReferences = append(ancestor.PackageExternalReferences, &spdx2.PackageExternalReference{
						Category: "SECURITY",
						RefType:  refType,
						Locator:  cpe,
					})
				}
				if a.Supplier != nil {
					ancestor.PackageSupplier = packageSupplier23(a.Supplier)
				}
				if a.Originator != nil {
					ancestor.PackageOriginator = packageOriginator23(a.Originator)
				}
				byKey[a.Key()] = ancestor
				ancestorsOf[ancestor] = a.Ancestors
				queue = append(queue, ancestor)
				ancestors = append(ancestors, ancestor)
			}
			relationships = append(relationships, &spdx2.Relationship{
				RefA:         common.MakeDocElementID("", string(pkg.PackageSPDXIdentifier)),
				RefB:         common.MakeDocElementID("", string(ancestor.PackageSPDXIdentifier)),
				Relationship: "DESCENDANT_OF",
			})
		}
	}
	return ancestors, relationships, nil
}
