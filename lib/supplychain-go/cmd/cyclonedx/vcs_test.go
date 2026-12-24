package main

import (
	"testing"

	cdx "github.com/CycloneDX/cyclonedx-go"
	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
)

func generateVCSComponent(t *testing.T, vcs string) (cdx.Component, error) {
	t.Helper()
	metadata := writeAgentMetadata(t, t.TempDir(), map[string]string{"build.bazel.attribute.vcs": vcs})
	bom, err := GenerateBOM(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
		}},
	)
	if err != nil {
		return cdx.Component{}, err
	}
	return (*bom.Components)[0], nil
}

func vcsReferences(component cdx.Component) []string {
	var urls []string
	if component.ExternalReferences == nil {
		return urls
	}
	for _, ref := range *component.ExternalReferences {
		if ref.Type == cdx.ERTypeVCS {
			urls = append(urls, ref.URL)
		}
	}
	return urls
}

func TestGenerateBOM_MapsVCS(t *testing.T) {
	component, err := generateVCSComponent(t,
		`{"url":"git+https://github.com/acmecorp/coyote@9c21e8229f8052c43d71313a07bb208b5db706f4"}`)
	if err != nil {
		t.Fatal(err)
	}
	urls := vcsReferences(component)
	want := "git+https://github.com/acmecorp/coyote@9c21e8229f8052c43d71313a07bb208b5db706f4"
	if len(urls) != 1 || urls[0] != want {
		t.Fatalf("vcs references = %v, want [%s]", urls, want)
	}
}

func TestGenerateBOM_ReportsVCSURLUnchanged(t *testing.T) {
	component, err := generateVCSComponent(t, `{"url":"https://git.example.com/internal/tool"}`)
	if err != nil {
		t.Fatal(err)
	}
	urls := vcsReferences(component)
	if len(urls) != 1 || urls[0] != "https://git.example.com/internal/tool" {
		t.Fatalf("vcs references = %v", urls)
	}
}

func TestGenerateBOM_VCSKeepsDistributionReference(t *testing.T) {
	dir := t.TempDir()
	vcs := writeFile(t, dir, "vcs.json", `{"url":"git+https://github.com/acmecorp/coyote@abc123"}`)
	meta := writeFile(t, dir, "dep.json",
		`{"label":"//lib:dep","purl":"pkg:generic/dep@1.0?download_url=https://example.com/dep.tar.gz","attributes":{"build.bazel.attribute.vcs":"`+vcs+`"}}`)
	bom, err := GenerateBOM(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: meta}},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	component := (*bom.Components)[0]
	assertDistributionReference(t, component, "https://example.com/dep.tar.gz")
	if urls := vcsReferences(component); len(urls) != 1 {
		t.Fatalf("vcs references = %v, want one", urls)
	}
}

func TestGenerateBOM_WithoutVCSHasNoVCSReference(t *testing.T) {
	dir := t.TempDir()
	meta := writePackageMetadata(t, dir, "dep.json", "//lib:dep", "pkg:generic/dep@1.0")
	bom, err := GenerateBOM(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: meta}},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if urls := vcsReferences((*bom.Components)[0]); len(urls) != 0 {
		t.Fatalf("vcs references = %v, want none", urls)
	}
}

func TestGenerateBOM_InvalidVCSFails(t *testing.T) {
	if _, err := generateVCSComponent(t, `{"url":""}`); err == nil {
		t.Fatal("GenerateBOM() succeeded for an empty vcs url")
	}
}
