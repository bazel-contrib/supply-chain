package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

func TestGeneratorTool(t *testing.T) {
	want := "pkg:bazel/supply-chain-go@1.2.3"
	released := generatorTool(want)
	if len(released.ExternalIdentifiers) != 1 {
		t.Fatalf("released tool has %d external identifiers, want 1", len(released.ExternalIdentifiers))
	}
	if got := released.ExternalIdentifiers[0].(interface{ GetIdentifier() string }).GetIdentifier(); got != want {
		t.Errorf("purl = %q, want %q", got, want)
	}

	if got := generatorTool("").ExternalIdentifiers; len(got) != 0 {
		t.Errorf("tool without a purl has identifiers %v, want none", got)
	}
}

func TestOriginatedBy(t *testing.T) {
	got := originatedBy("github", "acmecorp")
	if len(got) != 1 || got[0].(*spdx.Organization).Name != "acmecorp" {
		t.Errorf("originatedBy(github, acmecorp) = %v, want organization acmecorp", got)
	}
	for _, tc := range [][2]string{{"github", ""}, {"maven", "org.acme"}, {"bazel", ""}} {
		if got := originatedBy(tc[0], tc[1]); got != nil {
			t.Errorf("originatedBy(%q, %q) = %v, want none", tc[0], tc[1], got)
		}
	}
}

func TestGenerateDocument301_MapsSupplierAndOriginator(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, map[string]string{
		"build.bazel.attribute.supplier":   `{"name":"ACME Corp","type":"organization","url":"https://acme.example","email":"oss@acme.example"}`,
		"build.bazel.attribute.originator": `{"name":"A. Creator","type":"person","email":"creator@example"}`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)

	supplier, ok := pkg.SuppliedBy.(*spdx.Organization)
	if !ok || supplier.Name != "ACME Corp" {
		t.Fatalf("SuppliedBy = %#v, want ACME Corp organization", pkg.SuppliedBy)
	}
	if len(supplier.ExternalIdentifiers) != 1 || supplier.ExternalIdentifiers[0].(*spdx.ExternalIdentifier).Identifier != "oss@acme.example" {
		t.Fatalf("supplier email = %#v", supplier.ExternalIdentifiers)
	}
	if len(supplier.ExternalRefs) != 1 || supplier.ExternalRefs[0].(*spdx.ExternalRef).Locators[0] != "https://acme.example" {
		t.Fatalf("supplier URL = %#v", supplier.ExternalRefs)
	}

	if len(pkg.OriginatedBy) != 1 {
		t.Fatalf("OriginatedBy = %#v, want one agent", pkg.OriginatedBy)
	}
	originator, ok := pkg.OriginatedBy[0].(*spdx.Person)
	if !ok || originator.Name != "A. Creator" {
		t.Fatalf("OriginatedBy = %#v, want A. Creator person", pkg.OriginatedBy[0])
	}
	if len(originator.ExternalIdentifiers) != 1 || originator.ExternalIdentifiers[0].(*spdx.ExternalIdentifier).Identifier != "creator@example" {
		t.Fatalf("originator email = %#v", originator.ExternalIdentifiers)
	}

	element := doc.RootElements[0].(*spdx.SBOM)
	if len(element.Elements) != 3 {
		t.Fatalf("SBOM Elements = %d, want package plus two agents", len(element.Elements))
	}
}

func TestGenerateDocument301_AbsentAgentsAreOmitted(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, nil)
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	if pkg.SuppliedBy != nil || len(pkg.OriginatedBy) != 0 {
		t.Fatalf("package agent fields are populated: supplied=%#v originated=%#v", pkg.SuppliedBy, pkg.OriginatedBy)
	}
	if got := len(doc.RootElements[0].(*spdx.SBOM).Elements); got != 1 {
		t.Fatalf("SBOM Elements = %d, want only the package", got)
	}
}

func TestGenerateDocument301_MapsPersonSupplier(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, map[string]string{
		"build.bazel.attribute.supplier": `{"name":"A. Supplier","type":"person","email":"supplier@example"}`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	supplier, ok := pkg.SuppliedBy.(*spdx.Person)
	if !ok || supplier.Name != "A. Supplier" {
		t.Fatalf("SuppliedBy = %#v, want A. Supplier person", pkg.SuppliedBy)
	}
	if len(supplier.ExternalIdentifiers) != 1 || supplier.ExternalIdentifiers[0].(*spdx.ExternalIdentifier).Identifier != "supplier@example" {
		t.Fatalf("supplier email = %#v", supplier.ExternalIdentifiers)
	}
	if len(pkg.OriginatedBy) != 0 {
		t.Fatalf("OriginatedBy = %#v, want empty", pkg.OriginatedBy)
	}
}

func TestGenerateDocument301_DeduplicatesIdenticalAgents(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, map[string]string{
		"build.bazel.attribute.supplier":   `{"name":"Same Entity","type":"organization"}`,
		"build.bazel.attribute.originator": `{"name":"Same Entity","type":"organization"}`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	if len(pkg.OriginatedBy) != 1 || pkg.SuppliedBy != pkg.OriginatedBy[0] {
		t.Fatalf("agent references differ: supplier=%#v originator=%#v", pkg.SuppliedBy, pkg.OriginatedBy)
	}
	if got := len(doc.RootElements[0].(*spdx.SBOM).Elements); got != 2 {
		t.Fatalf("SBOM Elements = %d, want package plus one deduplicated agent", got)
	}
}

func generateAgentDocument301(t *testing.T, metadata string) *spdx.Document {
	t.Helper()
	doc, err := GenerateDocument301(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
		}},
		time.Unix(0, 0).UTC(),
	)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func agentPackage301(t *testing.T, doc *spdx.Document) *spdx.Package {
	t.Helper()
	element, ok := doc.RootElements[0].(*spdx.SBOM)
	if !ok || len(element.RootElements) != 0 || len(element.Elements) == 0 {
		t.Fatalf("unexpected SBOM root: %#v", doc.RootElements)
	}
	for _, entry := range element.Elements {
		if pkg, ok := entry.(*spdx.Package); ok {
			return pkg
		}
	}
	t.Fatal("package element not found")
	return nil
}

func writeAgentMetadata301(t *testing.T, dir string, agents map[string]string) string {
	t.Helper()
	attributes := make(map[string]string, len(agents))
	for kind, content := range agents {
		path := filepath.Join(dir, strings.TrimPrefix(kind, "build.bazel.attribute.")+".json")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		attributes[kind] = path
	}
	data, err := json.Marshal(map[string]any{
		"label":      "//lib:dep",
		"purl":       "pkg:generic/dep@1.0",
		"attributes": attributes,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "metadata.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestGenerateDocument301_MapsCopyrightNotice(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, map[string]string{
		"build.bazel.attribute.copyright_notice": `["Copyright © 2026 The authors","Copyright © 1999 A. Cöntributor"]`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	if want := "Copyright © 2026 The authors\nCopyright © 1999 A. Cöntributor"; pkg.CopyrightText != want {
		t.Fatalf("CopyrightText = %q, want %q", pkg.CopyrightText, want)
	}
	var got []string
	for _, element := range doc.RootElements[0].(*spdx.SBOM).Elements {
		if a, ok := element.(*spdx.Annotation); ok {
			got = append(got, a.ID+" "+a.Statement)
		}
	}
	want := []string{
		"copyright-dep-0-1 Copyright © 2026 The authors",
		"copyright-dep-0-2 Copyright © 1999 A. Cöntributor",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("annotations = %q, want %q", got, want)
	}
}

func TestGenerateDocument301_AbsentCopyrightNoticeIsOmitted(t *testing.T) {
	dir := t.TempDir()
	pkg := agentPackage301(t, generateAgentDocument301(t, writeAgentMetadata301(t, dir, nil)))
	if pkg.CopyrightText != "" {
		t.Fatalf("CopyrightText = %q, want empty", pkg.CopyrightText)
	}
}

func TestGenerateDocument301_AnnotatesLicenseCopyrightNotices(t *testing.T) {
	metadata := writeAgentMetadata301(t, t.TempDir(), map[string]string{
		"build.bazel.attribute.license": `{"label":"//:l","expression":{"operator":"OR","operands":[{"kind":{"identifier":"MIT","name":"MIT License","copyright":["Copyright © 2026 The authors"]}},{"kind":{"identifier":"Apache-2.0","name":"Apache License 2.0","copyright":["Copyright © 2019 A. Cöntributor","Copyright © 2020 B. Cöntributor"]}}]}}`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	if want := "Copyright © 2026 The authors\nCopyright © 2019 A. Cöntributor\nCopyright © 2020 B. Cöntributor"; pkg.CopyrightText != want {
		t.Fatalf("CopyrightText = %q, want the aggregate of the license notices %q", pkg.CopyrightText, want)
	}
	var got []string
	for _, element := range doc.RootElements[0].(*spdx.SBOM).Elements {
		if a, ok := element.(*spdx.Annotation); ok {
			if a.Subject != spdx.AnyElement(pkg) || a.Type != spdx.AnnotationType_Other {
				t.Fatalf("annotation = %#v, want an annotation of the package", a)
			}
			got = append(got, a.ID+" "+a.Statement)
		}
	}
	want := []string{
		"copyright-dep-0-MIT-1 Copyright © 2026 The authors",
		"copyright-dep-0-Apache-2.0-1 Copyright © 2019 A. Cöntributor",
		"copyright-dep-0-Apache-2.0-2 Copyright © 2020 B. Cöntributor",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("annotations = %q, want %q", got, want)
	}
	// Each license notice is related to the element of its license.
	related := map[string]string{}
	for _, element := range doc.RootElements[0].(*spdx.SBOM).Elements {
		r, ok := element.(*spdx.Relationship)
		if !ok || r.Type != spdx.RelationshipType_Other {
			continue
		}
		a, ok := r.From.(*spdx.Annotation)
		if !ok || len(r.To) != 1 {
			t.Fatalf("relationship = %#v, want from an annotation to one element", r)
		}
		related[a.ID] = r.To[0].GetID()
	}
	wantRelated := map[string]string{
		"copyright-dep-0-MIT-1":        "https://spdx.org/licenses/MIT",
		"copyright-dep-0-Apache-2.0-1": "https://spdx.org/licenses/Apache-2.0",
		"copyright-dep-0-Apache-2.0-2": "https://spdx.org/licenses/Apache-2.0",
	}
	if !reflect.DeepEqual(related, wantRelated) {
		t.Fatalf("annotation relationships = %q, want %q", related, wantRelated)
	}
}

func TestGenerateDocument_ConcludedLicenses(t *testing.T) {
	dir := t.TempDir()
	overridden := writeLicensedPackage(t, dir, "dual", `{"expression":{"operator":"OR","operands":[{"kind":{"identifier":"LicenseRef-acme","name":"ACME License"}},{"kind":{"identifier":"MIT","name":"MIT License"}}]},"label":"//x:license"}`)
	concludedPath := filepath.Join(dir, "concluded.license.json")
	if err := os.WriteFile(concludedPath, []byte(`{"expression":{"kind":{"identifier":"MIT","name":"MIT License"}},"label":"//legal"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	overridden.ConcludedLicenseFile = concludedPath
	plain := writeLicensedPackage(t, dir, "plain", `{"expression":{"kind":{"identifier":"MIT","name":"MIT License"}},"label":"//x:license"}`)

	doc, err := GenerateDocument301(sbom.GraphConfig{}, sbom.Classifications{
		Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{overridden, plain}},
	}, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("GenerateDocument301() error = %v", err)
	}

	got := map[string]string{}
	for _, relationship := range relationshipsOf(doc) {
		switch relationship.Type {
		case spdx.RelationshipType_HasDeclaredLicense:
			got[relationship.From.(*spdx.Package).Name+" declared"] = fmt.Sprintf("%T", relationship.To[0])
		case spdx.RelationshipType_HasConcludedLicense:
			got[relationship.From.(*spdx.Package).Name+" concluded"] = fmt.Sprintf("%T", relationship.To[0])
		}
	}
	// The declared license is kept; only the overridden package has a conclusion.
	want := map[string]string{
		"dual declared":  "*v3_0.DisjunctiveLicenseSet",
		"dual concluded": "*v3_0.ListedLicense",
		"plain declared": "*v3_0.ListedLicense",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("license relationships = %v, want %v", got, want)
	}
}

func relationshipsOf(doc *spdx.Document) []*spdx.Relationship {
	var relationships []*spdx.Relationship
	for _, element := range sbomOf(doc).Elements {
		if relationship, ok := element.(*spdx.Relationship); ok {
			relationships = append(relationships, relationship)
		}
	}
	return relationships
}

func writeLicensedPackage(t *testing.T, dir, name, licenseJSON string) sbom.NodeConfig {
	t.Helper()
	licensePath := filepath.Join(dir, name+".license.json")
	if err := os.WriteFile(licensePath, []byte(licenseJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name+".metadata.json")
	content := fmt.Sprintf(`{"label": "//fixture:%s", "purl": "pkg:generic/%s@1.0.0", "attributes": {"build.bazel.attribute.license": %q}}`, name, name, licensePath)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return sbom.NodeConfig{Label: "//" + name, MetadataFile: path}
}

func sbomOf(doc *spdx.Document) *spdx.SBOM {
	return doc.RootElements[0].(*spdx.SBOM)
}

// The copyright of a package aggregates the notices of its declared and of its
// concluded license.
func TestGenerateDocument_ConcludedLicenseNoticesInPackageCopyright(t *testing.T) {
	dir := t.TempDir()
	node := writeLicensedPackage(t, dir, "dep", `{"expression":{"kind":{"identifier":"Apache-2.0","name":"Apache","copyright":["Copyright © 2019 Apache authors"]}},"label":"//x:license"}`)
	concludedPath := filepath.Join(dir, "concluded.license.json")
	if err := os.WriteFile(concludedPath, []byte(`{"expression":{"kind":{"identifier":"MIT","name":"MIT License","copyright":["Copyright © 2027 Legal"]}},"label":"//legal"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	node.ConcludedLicenseFile = concludedPath

	doc, err := GenerateDocument301(sbom.GraphConfig{}, sbom.Classifications{
		Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}},
	}, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatalf("GenerateDocument301() error = %v", err)
	}
	var got string
	for _, element := range sbomOf(doc).Elements {
		if pkg, ok := element.(*spdx.Package); ok && pkg.Name == "dep" {
			got = pkg.CopyrightText
		}
	}
	if want := "Copyright © 2019 Apache authors\nCopyright © 2027 Legal"; got != want {
		t.Fatalf("CopyrightText = %q, want %q", got, want)
	}
}
