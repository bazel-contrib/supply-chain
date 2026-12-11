package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
)

func generateWithAncestors(t *testing.T, ancestors ...string) (cdx.Component, error) {
	t.Helper()
	dir := t.TempDir()
	list := ""
	for i, a := range ancestors {
		p := filepath.Join(dir, "ancestor"+string(rune('0'+i))+".json")
		if err := os.WriteFile(p, []byte(a), 0o644); err != nil {
			t.Fatal(err)
		}
		if i > 0 {
			list += ","
		}
		list += `"` + p + `"`
	}
	meta := filepath.Join(dir, "dep.json")
	content := `{"label":"//lib:dep","purl":"pkg:generic/zulu@21","attributes":{"build.bazel.attribute.ancestor":[` + list + `]}}`
	if err := os.WriteFile(meta, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	node := sbom.NodeConfig{Label: "//lib:dep", MetadataFile: meta}
	bom, err := GenerateBOM(sbom.GraphConfig{Nodes: []sbom.NodeConfig{node}},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}}})
	if err != nil {
		return cdx.Component{}, err
	}
	return (*bom.Components)[0], nil
}

func TestGenerateBOM_Ancestors(t *testing.T) {
	c, err := generateWithAncestors(t,
		`{"cpe":["cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*","cpe:/a:oracle:openjdk:21.0.8"],"purl":"pkg:generic/openjdk@21.0.8"}`,
		`{"purl":"pkg:github/acme/base@1.0.0"}`,
	)
	if err != nil {
		t.Fatal(err)
	}
	if c.Pedigree == nil || c.Pedigree.Ancestors == nil {
		t.Fatalf("pedigree.ancestors is missing: %+v", c.Pedigree)
	}
	if c.Pedigree.Patches != nil {
		t.Errorf("a package without patches got patches: %+v", c.Pedigree.Patches)
	}
	want := []cdx.Component{
		{
			Type:       cdx.ComponentTypeLibrary,
			Name:       "openjdk",
			Version:    "21.0.8",
			PackageURL: "pkg:generic/openjdk@21.0.8",
			CPE:        "cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*",
			Properties: &[]cdx.Property{{Name: "bazel:cpe", Value: "cpe:/a:oracle:openjdk:21.0.8"}},
		},
		{
			Type:       cdx.ComponentTypeLibrary,
			Name:       "acme/base",
			Version:    "1.0.0",
			PackageURL: "pkg:github/acme/base@1.0.0",
		},
	}
	if got := *c.Pedigree.Ancestors; !reflect.DeepEqual(got, want) {
		t.Errorf("ancestors = %+v, want %+v", got, want)
	}
}

func TestGenerateBOM_AncestorsKeepPatches(t *testing.T) {
	dir := t.TempDir()
	ancestor := filepath.Join(dir, "ancestor.json")
	patch := filepath.Join(dir, "patch.json")
	if err := os.WriteFile(ancestor, []byte(`{"purl":"pkg:generic/openjdk@21.0.8"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(patch, []byte(`{"description":"Fix.","integrity":["`+sha256SRI+`"],"type":"backport","url":"https://example.com/a.patch"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	meta := filepath.Join(dir, "dep.json")
	content := `{"label":"//lib:dep","purl":"pkg:generic/zulu@21","attributes":{"build.bazel.attribute.ancestor":["` + ancestor + `"],"build.bazel.attribute.patch":["` + patch + `"]}}`
	if err := os.WriteFile(meta, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	node := sbom.NodeConfig{Label: "//lib:dep", MetadataFile: meta}
	bom, err := GenerateBOM(sbom.GraphConfig{Nodes: []sbom.NodeConfig{node}},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}}})
	if err != nil {
		t.Fatal(err)
	}
	pedigree := (*bom.Components)[0].Pedigree
	if pedigree == nil || pedigree.Patches == nil || pedigree.Ancestors == nil {
		t.Fatalf("pedigree must hold both patches and ancestors: %+v", pedigree)
	}
}

func TestGenerateBOM_RejectsMalformedAncestor(t *testing.T) {
	if _, err := generateWithAncestors(t, `{"purl":"pkg:generic/openjdk@21.0.8","cpe":["not-a-cpe"]}`); err == nil {
		t.Error("a malformed CPE of an ancestor must fail the generator")
	}
}

