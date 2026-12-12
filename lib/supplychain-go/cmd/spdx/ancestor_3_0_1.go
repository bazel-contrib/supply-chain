package main

import (
	"fmt"

	supplychain "github.com/bazel-contrib/supply-chain/lib/supplychain-go"
	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

// ancestorPackages creates a package for every distinct ancestor of the
// packages, and a descendantOf relationship from each package to its
// ancestors. Relationship ids start at firstRelationship. It also returns what
// is declared about each ancestor package.
func ancestorPackages(packages []*spdx.Package, ancestorsOf map[*spdx.Package][]*supplychain.AncestorAttribute, firstRelationship int) ([]*spdx.Package, []*spdx.Relationship, map[*spdx.Package]*supplychain.AncestorAttribute, error) {
	var ancestors []*spdx.Package
	var relationships []*spdx.Relationship
	byKey := make(map[string]*spdx.Package)
	declared := make(map[*spdx.Package]*supplychain.AncestorAttribute)
	// The packages of ancestors are queued too, for the ancestors they declare.
	queue := append([]*spdx.Package(nil), packages...)
	for i := 0; i < len(queue); i++ {
		pkg := queue[i]
		for _, a := range ancestorsOf[pkg] {
			ancestor, ok := byKey[a.Key()]
			if !ok {
				purl, err := a.ParsedPURL()
				if err != nil {
					return nil, nil, nil, fmt.Errorf("reading an ancestor of %s: %w", pkg.Name, err)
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
						return nil, nil, nil, fmt.Errorf("reading an ancestor of %s: %w", pkg.Name, err)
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
				byKey[a.Key()] = ancestor
				ancestorsOf[ancestor] = a.Ancestors
				queue = append(queue, ancestor)
				declared[ancestor] = a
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
	return ancestors, relationships, declared, nil
}
