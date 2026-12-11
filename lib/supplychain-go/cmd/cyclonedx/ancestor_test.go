package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
)

// ancestorSpec describes the `package_metadata` of an ancestor in a test.
type ancestorSpec struct {
	label, purl string
	cpe         []string
	supplier    string // JSON of the supplier attribute, if any
	originator  string // JSON of the originator attribute, if any
}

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

func generateWithAncestors(t *testing.T, ancestors ...ancestorSpec) (cdx.Component, error) {
	t.Helper()
	dir := t.TempDir()
	paths := []string{}
	for _, a := range ancestors {
		paths = append(paths, writeAncestor(t, dir, a))
	}
	list, _ := json.Marshal(paths)
	meta := writeFile(t, dir, "dep.json", `{"label":"//lib:dep","purl":"pkg:generic/zulu@21","attributes":{"build.bazel.attribute.ancestor":`+string(list)+`}}`)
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
		ancestorSpec{
			label:      "//:openjdk",
			purl:       "pkg:generic/openjdk@21.0.8",
			cpe:        []string{"cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*", "cpe:/a:oracle:openjdk:21.0.8"},
			supplier:   `{"name":"Oracle","type":"organization","url":"https://openjdk.org"}`,
			originator: `{"name":"OpenJDK Community","type":"organization"}`,
		},
		ancestorSpec{label: "//:base", purl: "pkg:github/acme/base@1.0.0"},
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
			Supplier:   &cdx.OrganizationalEntity{Name: "Oracle", URL: &[]string{"https://openjdk.org"}},
			Publisher:  "OpenJDK Community",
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
	ancestor := writeAncestor(t, dir, ancestorSpec{label: "//:openjdk", purl: "pkg:generic/openjdk@21.0.8"})
	patch := writeFile(t, dir, "patch.json", `{"description":"Fix.","integrity":["`+sha256SRI+`"],"type":"backport","url":"https://example.com/a.patch"}`)
	meta := writeFile(t, dir, "dep.json", `{"label":"//lib:dep","purl":"pkg:generic/zulu@21","attributes":{"build.bazel.attribute.ancestor":["`+ancestor+`"],"build.bazel.attribute.patch":["`+patch+`"]}}`)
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
	if _, err := generateWithAncestors(t, ancestorSpec{label: "//:openjdk", purl: "pkg:generic/openjdk@21.0.8", cpe: []string{"not-a-cpe"}}); err == nil {
		t.Error("a malformed CPE of an ancestor must fail the generator")
	}
}

func TestGenerateBOM_RejectsMissingAncestorMetadata(t *testing.T) {
	dir := t.TempDir()
	reference := writeFile(t, dir, "ref.json", `{"package_metadata":"`+filepath.Join(dir, "missing.json")+`"}`)
	meta := writeFile(t, dir, "dep.json", `{"label":"//lib:dep","purl":"pkg:generic/zulu@21","attributes":{"build.bazel.attribute.ancestor":["`+reference+`"]}}`)
	node := sbom.NodeConfig{Label: "//lib:dep", MetadataFile: meta}
	_, err := GenerateBOM(sbom.GraphConfig{Nodes: []sbom.NodeConfig{node}},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}}})
	if err == nil {
		t.Error("an ancestor whose package_metadata is missing must fail the generator")
	}
}
