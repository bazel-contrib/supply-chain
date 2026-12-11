package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
	spdx2 "github.com/spdx/tools-golang/spdx"
	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

const (
	openJDK = `{"cpe":["cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*"],"purl":"pkg:generic/openjdk@21.0.8"}`
	base    = `{"purl":"pkg:generic/base@1.0.0"}`
)

// writeAncestorMetadata writes the metadata of a package with the ancestors.
func writeAncestorMetadata(t *testing.T, dir, name, label string, ancestors ...string) string {
	t.Helper()
	list := ""
	for i, a := range ancestors {
		path := filepath.Join(dir, name+"-ancestor"+string(rune('0'+i))+".json")
		if err := os.WriteFile(path, []byte(a), 0o644); err != nil {
			t.Fatal(err)
		}
		if i > 0 {
			list += ","
		}
		list += `"` + path + `"`
	}
	content := `{"label":"` + label + `","purl":"pkg:generic/` + name + `@1","attributes":{"build.bazel.attribute.ancestor":[` + list + `]}}`
	path := filepath.Join(dir, name+".json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func ancestorGraph(t *testing.T, ancestorsOf map[string][]string) (sbom.GraphConfig, sbom.Classifications) {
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
	graph, classifications := ancestorGraph(t, map[string][]string{
		"a": {openJDK, base},
		"b": {openJDK},
	})
	doc, err := GenerateDocument301(graph, classifications, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}

	var packages, relationships = map[string]*spdx.Package{}, []*spdx.Relationship{}
	for _, element := range doc.RootElements[0].(*spdx.SBOM).Elements {
		switch e := element.(type) {
		case *spdx.Package:
			packages[e.Name] = e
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
	if len(packages) != 4 { // a, b, openjdk, base
		t.Errorf("got %d packages, want 4: the ancestor shared by two packages must be reported once", len(packages))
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
	graph, classifications := ancestorGraph(t, map[string][]string{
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
