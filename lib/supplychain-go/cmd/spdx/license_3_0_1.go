package main

import (
	"fmt"

	supplychain "github.com/bazel-contrib/supply-chain/lib/supplychain-go"
	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

// licenseCollector creates the license elements of the packages.
//
// A license on the SPDX license list is a listed license. Any other license is
// a custom license that carries the text of its license file, if it has one.
// A custom id can be declared with different texts (e.g. different copyright
// lines); each text gets its own element, and the ids after the first are
// suffixed to keep them unique. Exceptions work alike.
type licenseCollector struct {
	elements []spdx.AnyElement
	byKey    map[licenseKey]spdx.AnyElement
	variants map[string]int
	// taken holds the ids of the elements: the identifiers the packages
	// declare, which must keep their id, and the ids given to variants.
	taken map[string]bool
	// Counters of the nodes without an identifier of their own. The ids are
	// assigned here, in order of appearance, because the library would number
	// them in an order that changes between runs.
	nodes map[string]int
}

type licenseKey struct {
	id, text  string
	exception bool
}

// packageLicenses creates the license elements of the packages and the
// hasDeclaredLicense and hasConcludedLicense relationships to them.
// Relationship ids start at firstRelationship. It also returns, by license
// attribute, the element of each license that has copyright notices, by the
// identifier it has in the expression.
func packageLicenses(packages []*spdx.Package, declared, concluded map[*spdx.Package]*supplychain.LicenseAttribute, firstRelationship int) ([]spdx.AnyElement, []*spdx.Relationship, map[*supplychain.LicenseAttribute]map[string]spdx.AnyElement, error) {
	c := &licenseCollector{
		byKey:    make(map[licenseKey]spdx.AnyElement),
		variants: make(map[string]int),
		taken:    make(map[string]bool),
		nodes:    make(map[string]int),
	}
	// A variant must not take the id that a package declares for its own
	// license, whichever package comes first.
	for _, pkg := range packages {
		for _, attributes := range []map[*spdx.Package]*supplychain.LicenseAttribute{declared, concluded} {
			if attribute, ok := attributes[pkg]; ok {
				for _, kind := range attribute.Root().Kinds() {
					c.taken[kind.RefID(false)] = true
					c.taken[kind.RefID(true)] = true
				}
			}
		}
	}
	var relationships []*spdx.Relationship
	noticed := make(map[*supplychain.LicenseAttribute]map[string]spdx.AnyElement)
	for _, pkg := range packages {
		for _, kind := range []struct {
			attributes map[*spdx.Package]*supplychain.LicenseAttribute
			relation   spdx.RelationshipType
		}{
			{declared, spdx.RelationshipType_HasDeclaredLicense},
			{concluded, spdx.RelationshipType_HasConcludedLicense},
		} {
			attribute, ok := kind.attributes[pkg]
			if !ok {
				continue
			}
			root := attribute.Root()
			text, err := attribute.Texts()
			if err != nil {
				return nil, nil, nil, fmt.Errorf("reading the license text of %s: %w", pkg.Name, err)
			}
			node, err := c.node(root, text)
			if err != nil {
				return nil, nil, nil, err
			}
			relationships = append(relationships, &spdx.Relationship{
				ID:   fmt.Sprintf("rel-%d", firstRelationship+len(relationships)),
				From: pkg,
				To:   spdx.ElementList{node},
				Type: kind.relation,
			})
			for _, licenseKind := range root.Kinds() {
				if len(licenseKind.Copyright) == 0 {
					continue
				}
				if noticed[attribute] == nil {
					noticed[attribute] = make(map[string]spdx.AnyElement)
				}
				noticed[attribute][licenseKind.RefID(false)] = c.license(licenseKind, text[licenseKind.Identifier])
			}
		}
	}
	return c.elements, relationships, noticed, nil
}

func (c *licenseCollector) node(e supplychain.LicenseExpression, texts map[string]string) (spdx.AnyLicenseInfo, error) {
	switch {
	case e.IsSingle():
		license := c.license(*e.Kind, texts[e.Kind.Identifier])
		if e.OrLater {
			return &spdx.OrLaterOperator{ID: c.nodeID("OrLaterOperator"), SubjectLicense: license}, nil
		}
		return license, nil
	case e.Operator == supplychain.LicenseWith:
		leaf := e.Operands[0]
		license := c.license(*leaf.Kind, texts[leaf.Kind.Identifier])
		var subject spdx.AnyExtendableLicense = license
		if leaf.OrLater {
			subject = &spdx.OrLaterOperator{ID: c.nodeID("OrLaterOperator"), SubjectLicense: license}
		}
		return &spdx.WithAdditionOperator{
			ID:                       c.nodeID("WithAdditionOperator"),
			SubjectExtendableLicense: subject,
			SubjectAddition:          c.addition(*e.Exception, texts[e.Exception.Identifier]),
		}, nil
	}

	// The id is taken before the operands so that it follows the expression.
	kind := "DisjunctiveLicenseSet"
	if e.Operator == supplychain.LicenseAnd {
		kind = "ConjunctiveLicenseSet"
	}
	id := c.nodeID(kind)
	var members spdx.LicenseInfoList
	for _, operand := range e.Operands {
		member, err := c.node(operand, texts)
		if err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	if e.Operator == supplychain.LicenseAnd {
		return &spdx.ConjunctiveLicenseSet{ID: id, Members: members}, nil
	}
	return &spdx.DisjunctiveLicenseSet{ID: id, Members: members}, nil
}

func (c *licenseCollector) license(kind supplychain.LicenseKind, text string) spdx.AnyLicense {
	if !kind.IsCustom() {
		key := licenseKey{id: kind.Identifier}
		return c.define(key, func(string) spdx.AnyElement {
			return &spdx.ListedLicense{ID: "https://spdx.org/licenses/" + kind.Identifier, Name: kind.Identifier}
		}).(spdx.AnyLicense)
	}
	return c.define(licenseKey{id: kind.RefID(false), text: text}, func(id string) spdx.AnyElement {
		return &spdx.CustomLicense{ID: id, Name: nameOf(kind), Text: text}
	}).(spdx.AnyLicense)
}

func (c *licenseCollector) addition(kind supplychain.LicenseKind, text string) spdx.AnyLicenseAddition {
	if !kind.IsCustom() {
		key := licenseKey{id: kind.Identifier, exception: true}
		return c.define(key, func(string) spdx.AnyElement {
			return &spdx.ListedLicenseException{ID: "https://spdx.org/licenses/" + kind.Identifier, Name: kind.Identifier}
		}).(spdx.AnyLicenseAddition)
	}
	return c.define(licenseKey{id: kind.RefID(true), text: text, exception: true}, func(id string) spdx.AnyElement {
		return &spdx.CustomLicenseAddition{ID: id, Name: nameOf(kind), AdditionText: text}
	}).(spdx.AnyLicenseAddition)
}

// define returns the element of key, creating it with make if it is new. make
// gets the id of the element: the identifier, suffixed if another element
// already uses it with a different text. A suffixed id is never one that a
// package declares.
func (c *licenseCollector) define(key licenseKey, make func(id string) spdx.AnyElement) spdx.AnyElement {
	if element, ok := c.byKey[key]; ok {
		return element
	}
	id := key.id
	idKey := fmt.Sprintf("%v:%s", key.exception, key.id)
	if c.variants[idKey] > 0 {
		for n := c.variants[idKey]; ; n++ {
			if candidate := fmt.Sprintf("%s-%d", key.id, n); !c.taken[candidate] {
				id = candidate
				c.variants[idKey] = n
				break
			}
		}
	}
	c.variants[idKey]++
	c.taken[id] = true
	element := make(id)
	c.byKey[key] = element
	c.elements = append(c.elements, element)
	return element
}

func (c *licenseCollector) nodeID(kind string) string {
	c.nodes[kind]++
	return fmt.Sprintf("%s-%d", kind, c.nodes[kind])
}

func nameOf(kind supplychain.LicenseKind) string {
	if kind.Name == "" {
		return kind.Identifier
	}
	return kind.Name
}
