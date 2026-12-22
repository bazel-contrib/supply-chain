package main

import (
	"testing"
	"time"

	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

func vcsRefs301(t *testing.T, vcs string) []string {
	t.Helper()
	attributes := map[string]string{}
	if vcs != "" {
		attributes["build.bazel.attribute.vcs"] = vcs
	}
	doc := generateAgentDocument301(t, writeAgentMetadata301(t, t.TempDir(), attributes))
	var locators []string
	for _, ref := range agentPackage301(t, doc).ExternalRefs {
		ref := ref.(*spdx.ExternalRef)
		if ref.Type == spdx.ExternalRefType_Vcs {
			locators = append(locators, ref.Locators...)
		}
	}
	return locators
}

func TestGenerateDocument301_MapsVCS(t *testing.T) {
	got := vcsRefs301(t, `{"revision":"9c21e8229f8052c43d71313a07bb208b5db706f4","type":"git","url":"https://github.com/acmecorp/coyote"}`)
	want := "git+https://github.com/acmecorp/coyote@9c21e8229f8052c43d71313a07bb208b5db706f4"
	if len(got) != 1 || got[0] != want {
		t.Fatalf("vcs external references = %v, want [%s]", got, want)
	}
}

func TestGenerateDocument301_MapsVCSWithoutRevision(t *testing.T) {
	got := vcsRefs301(t, `{"type":"git","url":"https://git.example.com/internal/tool"}`)
	if len(got) != 1 || got[0] != "git+https://git.example.com/internal/tool" {
		t.Fatalf("vcs external references = %v", got)
	}
}

func TestGenerateDocument301_WithoutVCSHasNoVCSReference(t *testing.T) {
	if got := vcsRefs301(t, ""); len(got) != 0 {
		t.Fatalf("vcs external references = %v, want none", got)
	}
}

func TestGenerateDocument301_InvalidVCSFails(t *testing.T) {
	metadata := writeAgentMetadata301(t, t.TempDir(), map[string]string{
		"build.bazel.attribute.vcs": `{"type":"cvs","url":"https://example.com/repo"}`,
	})
	_, err := GenerateDocument301(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
		}},
		time.Unix(0, 0).UTC(),
	)
	if err == nil {
		t.Fatal("GenerateDocument301() succeeded for an unknown vcs type")
	}
}
