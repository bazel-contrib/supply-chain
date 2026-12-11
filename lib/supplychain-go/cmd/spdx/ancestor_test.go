package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
	spdx2 "github.com/spdx/tools-golang/spdx"
	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

// ancestorSpec describes the `package_metadata` of an ancestor in a test.
type ancestorSpec struct {
	label, purl string
	cpe         []string
	supplier    string // JSON of the supplier attribute, if any
	originator  string // JSON of the originator attribute, if any
}

var (
	openJDK = ancestorSpec{
		label:      "//:openjdk",
		purl:       "pkg:generic/openjdk@21.0.8",
		cpe:        []string{"cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*"},
		supplier:   `{"name":"Oracle","type":"organization","url":"https://openjdk.org"}`,
		originator: `{"name":"OpenJDK Community","type":"organization"}`,
	}
	base = ancestorSpec{label: "//:base", purl: "pkg:generic/base@1.0.0"}
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// writeAncestor writes the metadata of an ancestor, and the attribute file of
// the `ancestor` attribute pointing to it. It returns the attribute file.
func writeAncestor(t *testing.T, dir string, a ancestorSpec) string {
	t.Helper()
	id := strings.NewReplacer("/", "_", ":", "_", "@", "_").Replace(a.label)
	attributes := map[string]string{}
	if len(a.cpe) > 0 {
		encoded, _ := json.Marshal(a.cpe)
		attributes["build.bazel.attribute.cpe"] = writeFile(t, dir, id+".cpe.json", string(encoded))
	}
	if a.supplier != "" {
		attributes["build.bazel.attribute.supplier"] = writeFile(t, dir, id+".supplier.json", a.supplier)
	}
	if a.originator != "" {
		attributes["build.bazel.attribute.originator"] = writeFile(t, dir, id+".originator.json", a.originator)
	}
	metadata, _ := json.Marshal(map[string]any{"label": a.label, "purl": a.purl, "attributes": attributes})
	metadataPath := writeFile(t, dir, id+".package-metadata.json", string(metadata))
	reference, _ := json.Marshal(map[string]string{"package_metadata": metadataPath})
	return writeFile(t, dir, id+".package-attribute.json", string(reference))
}

// writeAncestorMetadata writes the metadata of a package with the ancestors.
func writeAncestorMetadata(t *testing.T, dir, name, label string, ancestors ...ancestorSpec) string {
	t.Helper()
	paths := []string{}
	for _, a := range ancestors {
		paths = append(paths, writeAncestor(t, dir, a))
	}
	list, _ := json.Marshal(paths)
	return writeFile(t, dir, name+".json", `{"label":"`+label+`","purl":"pkg:generic/`+name+`@1","attributes":{"build.bazel.attribute.ancestor":`+string(list)+`}}`)
}

func ancestorGraph(t *testing.T, ancestorsOf map[string][]ancestorSpec) (sbom.GraphConfig, sbom.Classifications) {
	t.Helper()
	dir := t.TempDir()
	var nodes []sbom.NodeConfig
	for _, name := range []string{"a", "b"} {
		nodes = append(nodes, sbom.NodeConfig{
			Label:        "//lib:" + name,
			MetadataFile: writeAncestorMetadata(t, dir, name, "//lib:"+name, ancestorsOf[name]...),
		})
	}
	return sbom.GraphConfig{Nodes: nodes}, sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: nodes}}
}

func TestGenerateDocument301_MapsAncestors(t *testing.T) {
	graph, classifications := ancestorGraph(t, map[string][]ancestorSpec{
		"a": {openJDK, base},
		"b": {openJDK},
	})
	doc, err := GenerateDocument301(graph, classifications, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}

	var packages, relationships = map[string]*spdx.Package{}, []*spdx.Relationship{}
	packageElements := 0
	for _, element := range doc.RootElements[0].(*spdx.SBOM).Elements {
		switch e := element.(type) {
		case *spdx.Package:
			packages[e.Name] = e
			packageElements++
		case *spdx.Relationship:
			if e.Type == spdx.RelationshipType_DescendantOf {
				relationships = append(relationships, e)
			}
		}
	}

	openjdk, ok := packages["openjdk"]
	if !ok {
		t.Fatalf("no package for the ancestor openjdk; packages: %v", packages)
	}
	if openjdk.Version != "21.0.8" || string(openjdk.PackageURL) != "pkg:generic/openjdk@21.0.8" {
		t.Errorf("openjdk = %+v", openjdk)
	}
	if len(openjdk.ExternalIdentifiers) != 1 ||
		openjdk.ExternalIdentifiers[0].(*spdx.ExternalIdentifier).Identifier != "cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*" ||
		openjdk.ExternalIdentifiers[0].(*spdx.ExternalIdentifier).Type != spdx.ExternalIdentifierType_Cpe23 {
		t.Errorf("openjdk identifiers = %+v", openjdk.ExternalIdentifiers)
	}
	if openjdk.SuppliedBy == nil || openjdk.SuppliedBy.(*spdx.Organization).Name != "Oracle" {
		t.Errorf("openjdk supplier = %+v", openjdk.SuppliedBy)
	}
	if len(openjdk.OriginatedBy) != 1 || openjdk.OriginatedBy[0].(*spdx.Organization).Name != "OpenJDK Community" {
		t.Errorf("openjdk originator = %+v", openjdk.OriginatedBy)
	}
	if _, ok := packages["base"]; !ok {
		t.Error("no package for the ancestor base")
	}

	// a -> openjdk, a -> base, b -> openjdk. The ancestor shared by a and b is
	// a single package.
	if len(relationships) != 3 {
		t.Fatalf("got %d descendantOf relationships, want 3", len(relationships))
	}
	for _, r := range relationships {
		if len(r.To) != 1 {
			t.Fatalf("relationship %s has %d targets", r.ID, len(r.To))
		}
	}
	if packageElements != 4 { // a, b, openjdk, base
		t.Errorf("got %d package elements, want 4: the ancestor shared by two packages must be reported once", packageElements)
	}
}

func TestGenerateDocument301_NoAncestorsChangesNothing(t *testing.T) {
	graph, classifications := ancestorGraph(t, nil)
	doc, err := GenerateDocument301(graph, classifications, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	for _, element := range doc.RootElements[0].(*spdx.SBOM).Elements {
		if r, ok := element.(*spdx.Relationship); ok && r.Type == spdx.RelationshipType_DescendantOf {
			t.Errorf("unexpected descendantOf relationship %s", r.ID)
		}
	}
}

func TestGenerateDocument23_MapsAncestors(t *testing.T) {
	graph, classifications := ancestorGraph(t, map[string][]ancestorSpec{
		"a": {openJDK},
		"b": {openJDK},
	})
	doc, err := GenerateDocument23(graph, classifications, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}

	var openjdk []*spdx2.Package
	for _, p := range doc.Packages {
		if p.PackageName == "openjdk" {
			openjdk = append(openjdk, p)
		}
	}
	if len(openjdk) != 1 {
		t.Fatalf("got %d packages for the ancestor, want 1", len(openjdk))
	}
	if openjdk[0].PackageVersion != "21.0.8" {
		t.Errorf("version = %q", openjdk[0].PackageVersion)
	}
	var cpe string
	for _, ref := range openjdk[0].PackageExternalReferences {
		if ref.RefType == "cpe23Type" {
			cpe = ref.Locator
		}
	}
	if cpe != "cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*" {
		t.Errorf("cpe = %q", cpe)
	}
	if openjdk[0].PackageSupplier == nil || openjdk[0].PackageSupplier.Supplier != "Oracle" {
		t.Errorf("supplier = %+v", openjdk[0].PackageSupplier)
	}
	if openjdk[0].PackageOriginator == nil || openjdk[0].PackageOriginator.Originator != "OpenJDK Community" {
		t.Errorf("originator = %+v", openjdk[0].PackageOriginator)
	}

	descendants := 0
	for _, r := range doc.Relationships {
		if r.Relationship == "DESCENDANT_OF" {
			descendants++
			if string(r.RefB.ElementRefID) != string(openjdk[0].PackageSPDXIdentifier) {
				t.Errorf("DESCENDANT_OF points to %s, want %s", r.RefB.ElementRefID, openjdk[0].PackageSPDXIdentifier)
			}
		}
	}
	if descendants != 2 {
		t.Errorf("got %d DESCENDANT_OF relationships, want 2", descendants)
	}
}
