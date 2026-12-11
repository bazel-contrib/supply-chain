package main

import (
	"fmt"
	"strings"

	supplychain "github.com/bazel-contrib/supply-chain/lib/supplychain-go"
	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

// ancestorKey identifies an ancestor, so that packages declaring the same one
// share a single package for it.
func ancestorKey(a *supplychain.AncestorAttribute) string {
	return a.PURL + "\x00" + strings.Join(a.CPE, "\x00")
}

// ancestorPackages creates a package for every distinct ancestor of the
// packages, and a descendantOf relationship from each package to its
// ancestors. Relationship ids start at firstRelationship.
func ancestorPackages(packages []*spdx.Package, ancestorsOf map[*spdx.Package][]*supplychain.AncestorAttribute, firstRelationship int) ([]*spdx.Package, []*spdx.Relationship, error) {
	var ancestors []*spdx.Package
	var relationships []*spdx.Relationship
	byKey := make(map[string]*spdx.Package)
	for _, pkg := range packages {
		for _, a := range ancestorsOf[pkg] {
			ancestor, ok := byKey[ancestorKey(a)]
			if !ok {
				purl, err := a.ParsedPURL()
				if err != nil {
					return nil, nil, fmt.Errorf("reading an ancestor of %s: %w", pkg.Name, err)
				}
				ancestor = &spdx.Package{
					ID:         fmt.Sprintf("ancestor-%d", len(ancestors)),
					Name:       purl.Name,
					Version:    purl.Version,
					PackageURL: spdx.URI(purl.String()),
				}
				for _, cpe := range a.CPE {
					version, err := supplychain.CPEVersionOf(cpe)
					if err != nil {
						return nil, nil, fmt.Errorf("reading an ancestor of %s: %w", pkg.Name, err)
					}
					identifierType := spdx.ExternalIdentifierType_Cpe23
					if version == supplychain.CPE22 {
						identifierType = spdx.ExternalIdentifierType_Cpe22
					}
					ancestor.ExternalIdentifiers = append(ancestor.ExternalIdentifiers, &spdx.ExternalIdentifier{
						Type:       identifierType,
						Identifier: cpe,
					})
				}
				byKey[ancestorKey(a)] = ancestor
				ancestors = append(ancestors, ancestor)
			}
			relationships = append(relationships, &spdx.Relationship{
				ID:   fmt.Sprintf("rel-%d", firstRelationship+len(relationships)),
				From: pkg,
				To:   spdx.ElementList{ancestor},
				Type: spdx.RelationshipType_DescendantOf,
			})
		}
	}
	return ancestors, relationships, nil
}
