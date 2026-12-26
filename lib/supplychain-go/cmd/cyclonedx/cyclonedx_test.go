package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cdx "github.com/CycloneDX/cyclonedx-go"
	supplychain "github.com/bazel-contrib/supply-chain/lib/supplychain-go"
	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writePackage(t *testing.T, dir, name, licenseJSON string) sbom.NodeConfig {
	t.Helper()
	attributes := "{}"
	if licenseJSON != "" {
		licensePath := filepath.Join(dir, name+".license.json")
		require.NoError(t, os.WriteFile(licensePath, []byte(licenseJSON), 0o644))
		attributes = fmt.Sprintf(`{"build.bazel.attribute.license": %q}`, licensePath)
	}
	metadataPath := filepath.Join(dir, name+".metadata.json")
	require.NoError(t, os.WriteFile(metadataPath, []byte(fmt.Sprintf(
		`{"label": "@@//%s:package_metadata", "purl": "pkg:generic/%s@1.0.0", "attributes": %s}`,
		name, name, attributes,
	)), 0o644))
	return sbom.NodeConfig{Label: "//" + name, MetadataFile: metadataPath}
}

func writePackageMetadata(t *testing.T, dir, name, label, purl string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	content := `{"label": "` + label + `", "purl": "` + purl + `", "attributes": {}}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	return path
}

func TestGenerateBOM_UsesPURLDownloadQualifier(t *testing.T) {
	dir := t.TempDir()
	depMeta := writePackageMetadata(t, dir, "dep.json", "//lib:dep", "pkg:golang/github.com/example/dep@v1.2.3?download_url=https://example.com/dep.tar.gz")

	bom, err := GenerateBOM(
		sbom.GraphConfig{
			Nodes: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: depMeta}},
		},
		sbom.Classifications{
			Dependencies: sbom.DependencyNodes{
				Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: depMeta}},
			},
		},
	)
	if err != nil {
		t.Fatalf("GenerateBOM() error = %v", err)
	}

	assertDistributionReference(t, (*bom.Components)[0], "https://example.com/dep.tar.gz")
}

func TestGenerateBOM_UsesPURLURLDownloadQualifier(t *testing.T) {
	dir := t.TempDir()
	depMeta := writePackageMetadata(t, dir, "dep.json", "//lib:dep", "pkg:golang/github.com/example/dep@v1.2.3?url_download=https://example.com/dep.tar.gz")

	bom, err := GenerateBOM(
		sbom.GraphConfig{
			Nodes: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: depMeta}},
		},
		sbom.Classifications{
			Dependencies: sbom.DependencyNodes{
				Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: depMeta}},
			},
		},
	)
	if err != nil {
		t.Fatalf("GenerateBOM() error = %v", err)
	}

	assertDistributionReference(t, (*bom.Components)[0], "https://example.com/dep.tar.gz")
}

func TestGenerateBOM_WithoutDownloadQualifierOmitsDistributionReference(t *testing.T) {
	dir := t.TempDir()
	depMeta := writePackageMetadata(t, dir, "dep.json", "//lib:dep", "pkg:golang/github.com/example/dep@v1.2.3")

	bom, err := GenerateBOM(
		sbom.GraphConfig{
			Nodes: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: depMeta}},
		},
		sbom.Classifications{
			Dependencies: sbom.DependencyNodes{
				Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: depMeta}},
			},
		},
	)
	if err != nil {
		t.Fatalf("GenerateBOM() error = %v", err)
	}

	if refs := (*bom.Components)[0].ExternalReferences; refs != nil {
		t.Fatalf("ExternalReferences = %#v, want nil", *refs)
	}
	if licenses := (*bom.Components)[0].Licenses; licenses != nil {
		t.Fatalf("Licenses = %#v, want nil when no component license is known", *licenses)
	}
	if supplier := (*bom.Components)[0].Supplier; supplier != nil {
		t.Fatalf("Supplier = %#v, want nil when no supplier is declared", supplier)
	}
	if publisher := (*bom.Components)[0].Publisher; publisher != "" {
		t.Fatalf("Publisher = %q, want empty when no originator is declared", publisher)
	}
}

func TestGenerateBOM_MapsSupplierAndOriginator(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata(t, dir, map[string]string{
		"build.bazel.attribute.supplier":   `{"name":"ACME Corp","type":"organization","url":"https://acme.example","email":"oss@acme.example"}`,
		"build.bazel.attribute.originator": `{"name":"A. Creator","type":"person","email":"creator@example"}`,
	})
	bom, err := GenerateBOM(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	component := (*bom.Components)[0]
	if component.Supplier == nil || component.Supplier.Name != "ACME Corp" {
		t.Fatalf("Supplier = %#v, want ACME Corp", component.Supplier)
	}
	if component.Supplier.URL == nil || !reflect.DeepEqual(*component.Supplier.URL, []string{"https://acme.example"}) {
		t.Fatalf("Supplier.URL = %#v", component.Supplier.URL)
	}
	if component.Supplier.Contact == nil || len(*component.Supplier.Contact) != 1 || (*component.Supplier.Contact)[0].Email != "oss@acme.example" {
		t.Fatalf("Supplier.Contact = %#v", component.Supplier.Contact)
	}
	if component.Publisher != "A. Creator" {
		t.Fatalf("Publisher = %q, want originator name", component.Publisher)
	}
}

func TestGenerateBOM_MapsPersonSupplier(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata(t, dir, map[string]string{
		"build.bazel.attribute.supplier": `{"name":"A. Supplier","type":"person","email":"supplier@example"}`,
	})
	bom, err := GenerateBOM(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	supplier := (*bom.Components)[0].Supplier
	if supplier == nil || supplier.Name != "A. Supplier" || supplier.Contact == nil || (*supplier.Contact)[0].Email != "supplier@example" {
		t.Fatalf("Supplier = %#v", supplier)
	}
}

func writeAgentMetadata(t *testing.T, dir string, agents map[string]string) string {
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

func assertDistributionReference(t *testing.T, component cdx.Component, wantURL string) {
	t.Helper()
	if component.ExternalReferences == nil {
		t.Fatal("ExternalReferences is nil, want distribution reference")
	}
	for _, ref := range *component.ExternalReferences {
		if ref.Type == cdx.ERTypeDistribution {
			if ref.URL != wantURL {
				t.Fatalf("distribution external reference URL = %q, want %q", ref.URL, wantURL)
			}
			return
		}
	}
	t.Fatalf("ExternalReferences = %#v, want distribution reference", *component.ExternalReferences)
}

func TestGenerateBOM_RetainsPackageEdges(t *testing.T) {
	for _, wrappers := range []bool{false, true} {
		t.Run(fmt.Sprintf("wrappers=%t", wrappers), func(t *testing.T) {
			dir := t.TempDir()
			root := sbom.NodeConfig{Label: "//app:root", MetadataFile: writePackageMetadata(t, dir, "root.json", "//fixture:root", "pkg:golang/example.com/app@v1")}
			direct := sbom.NodeConfig{Label: "//module_a:library", MetadataFile: writePackageMetadata(t, dir, "direct.json", "//fixture:direct", "pkg:golang/example.com/module_a@v1")}
			dep := sbom.NodeConfig{Label: "//module_b:other", MetadataFile: writePackageMetadata(t, dir, "dep.json", "//fixture:dep", "pkg:golang/example.com/module_b@v1")}
			alias := sbom.NodeConfig{Label: "//module_b:used", MetadataFile: dep.MetadataFile}
			graph := sbom.GraphConfig{
				RootTarget: root.Label,
				Nodes:      []sbom.NodeConfig{root, direct, dep, alias},
				Edges: []sbom.EdgeConfig{
					{From: root.Label, To: direct.Label, Type: "depends_on"},
					{From: direct.Label, To: alias.Label, Type: "depends_on"},
					{From: alias.Label, To: dep.Label, Type: "depends_on"},
					{From: direct.Label, To: alias.Label, Type: "depends_on"},
				},
			}
			if wrappers {
				graph.Nodes = append(graph.Nodes, sbom.NodeConfig{Label: "//app:wrapper"}, sbom.NodeConfig{Label: "//module_a:wrapper"})
				graph.Edges[0].To = "//app:wrapper"
				graph.Edges[1].To = "//module_a:wrapper"
				graph.Edges[3].To = "//module_a:wrapper"
				graph.Edges = append(graph.Edges,
					sbom.EdgeConfig{From: "//app:wrapper", To: direct.Label, Type: "depends_on"},
					sbom.EdgeConfig{From: "//module_a:wrapper", To: alias.Label, Type: "depends_on"},
				)
			}
			classifications, err := sbom.ComputeClassifications(graph, false)
			if err != nil {
				t.Fatal(err)
			}
			bom, err := GenerateBOM(graph, classifications)
			if err != nil {
				t.Fatal(err)
			}
			if bom.Components == nil || len(*bom.Components) != 2 {
				t.Fatal("expected two dependency components")
			}
			if bom.Metadata == nil || bom.Metadata.Component == nil || bom.Metadata.Component.BOMRef != "pkg:golang/example.com/app@v1" {
				t.Fatal("expected app as root component")
			}
			if bom.Dependencies == nil {
				t.Fatal("dependencies is nil")
			}
			got := make(map[string][]string)
			for _, dependency := range *bom.Dependencies {
				if _, exists := got[dependency.Ref]; exists {
					t.Fatalf("duplicate dependency ref %s", dependency.Ref)
				}
				if dependency.Dependencies == nil {
					t.Fatalf("missing children for %s", dependency.Ref)
				}
				got[dependency.Ref] = *dependency.Dependencies
			}
			want := map[string][]string{
				"pkg:golang/example.com/app@v1":      {"pkg:golang/example.com/module_a@v1"},
				"pkg:golang/example.com/module_a@v1": {"pkg:golang/example.com/module_b@v1"},
				"pkg:golang/example.com/module_b@v1": {},
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("dependencies = %v, want %v", got, want)
			}
		})
	}
}

func TestHashesOf(t *testing.T) {
	got, err := hashesOf(supplychain.IntegrityAttribute{"sha256-" + strings.Repeat("A", 43) + "=", "md5-AAAA"})
	if err != nil {
		t.Fatal(err)
	}
	want := []cdx.Hash{{Algorithm: cdx.HashAlgoSHA256, Value: strings.Repeat("00", 32)}}
	if got == nil || !reflect.DeepEqual(*got, want) {
		t.Errorf("hashesOf = %v, want %v", got, want)
	}

	if got, err := hashesOf(supplychain.IntegrityAttribute{"md5-AAAA"}); err != nil || got != nil {
		t.Errorf("hashesOf(unsupported only) = %v, %v, want nil, nil", got, err)
	}
	if _, err := hashesOf(supplychain.IntegrityAttribute{"sha256-AAAA"}); err == nil {
		t.Error("hashesOf(malformed) succeeded, want an error")
	}
}

func TestGenerateBOM_MapsCopyrightNotice(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name       string
		attributes map[string]string
		want       string
	}{
		{"declared", map[string]string{
			"build.bazel.attribute.copyright_notice": `["Copyright © 2026 The authors","Copyright © 1999 A. Cöntributor"]`,
		}, "Copyright © 2026 The authors\nCopyright © 1999 A. Cöntributor"},
		{"absent", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			metadata := writeAgentMetadata(t, dir, tc.attributes)
			bom, err := GenerateBOM(
				sbom.GraphConfig{},
				sbom.Classifications{Dependencies: sbom.DependencyNodes{
					Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
				}},
			)
			if err != nil {
				t.Fatal(err)
			}
			if got := (*bom.Components)[0].Copyright; got != tc.want {
				t.Fatalf("Copyright = %q, want %q", got, tc.want)
			}
			var notices []string
			if properties := (*bom.Components)[0].Properties; properties != nil {
				for _, p := range *properties {
					if p.Name == "bazel:copyright" {
						notices = append(notices, p.Value)
					}
				}
			}
			var wantNotices []string
			if tc.want != "" {
				wantNotices = strings.Split(tc.want, "\n")
			}
			if !reflect.DeepEqual(notices, wantNotices) {
				t.Fatalf("bazel:copyright properties = %q, want %q", notices, wantNotices)
			}
		})
	}
}

func TestGenerateBOM_MapsLicenseCopyrightNotices(t *testing.T) {
	metadata := writeAgentMetadata(t, t.TempDir(), map[string]string{
		"build.bazel.attribute.license": `{"label":"//:l","expression":{"operator":"OR","operands":[{"kind":{"identifier":"MIT","name":"MIT License","copyright":["Copyright © 2026 The authors"]}},{"kind":{"identifier":"Apache-2.0","name":"Apache License 2.0","copyright":["Copyright © 2019 A. Cöntributor","Copyright © 2020 B. Cöntributor"]}}]}}`,
	})
	bom, err := GenerateBOM(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	component := (*bom.Components)[0]
	if want := "Copyright © 2026 The authors\nCopyright © 2019 A. Cöntributor\nCopyright © 2020 B. Cöntributor"; component.Copyright != want {
		t.Fatalf("Copyright = %q, want the aggregate of the license notices %q", component.Copyright, want)
	}
	if component.Properties != nil {
		t.Fatalf("Properties = %#v, want none: the notices of a license are properties of the license", *component.Properties)
	}
	choice := (*component.Licenses)[0]
	if choice.Properties != nil {
		t.Fatalf("expression Properties = %#v, want none: the notices are annotations", *choice.Properties)
	}
	details := *choice.ExpressionDetails
	if len(details) != 2 || details[0].BOMRef != "license:pkg:generic/dep@1.0:MIT" || details[1].BOMRef != "license:pkg:generic/dep@1.0:Apache-2.0" {
		t.Fatalf("ExpressionDetails = %#v, want a bom-ref for MIT and Apache-2.0", details)
	}
	type note struct{ ref, subject, text string }
	var got []note
	for _, a := range *bom.Annotations {
		if a.Subjects == nil || len(*a.Subjects) != 1 || a.Annotator == nil {
			t.Fatalf("annotation = %#v, want one subject and an annotator", a)
		}
		got = append(got, note{a.BOMRef, string((*a.Subjects)[0]), a.Text})
	}
	want := []note{
		{"copyright:pkg:generic/dep@1.0:MIT:1", "license:pkg:generic/dep@1.0:MIT", "Copyright © 2026 The authors"},
		{"copyright:pkg:generic/dep@1.0:Apache-2.0:1", "license:pkg:generic/dep@1.0:Apache-2.0", "Copyright © 2019 A. Cöntributor"},
		{"copyright:pkg:generic/dep@1.0:Apache-2.0:2", "license:pkg:generic/dep@1.0:Apache-2.0", "Copyright © 2020 B. Cöntributor"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("annotations = %#v, want %#v", got, want)
	}
}

func TestGenerateBOM_MapsSingleLicenseCopyrightNotices(t *testing.T) {
	metadata := writeAgentMetadata(t, t.TempDir(), map[string]string{
		"build.bazel.attribute.license": `{"label":"//:l","expression":{"kind":{"identifier":"MIT","name":"MIT License","copyright":["Copyright © 2026 The authors"]}}}`,
	})
	bom, err := GenerateBOM(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	component := (*bom.Components)[0]
	if component.Properties != nil {
		t.Fatalf("Properties = %#v, want none", *component.Properties)
	}
	license := (*component.Licenses)[0].License
	want := []cdx.Property{{Name: "bazel:copyright", Value: "Copyright © 2026 The authors"}}
	if license == nil || license.Properties == nil || !reflect.DeepEqual(*license.Properties, want) {
		t.Fatalf("license = %#v, want Properties %#v", license, want)
	}
}

func TestGenerateBOM_AggregatesPackageAndLicenseCopyrightNotices(t *testing.T) {
	metadata := writeAgentMetadata(t, t.TempDir(), map[string]string{
		"build.bazel.attribute.copyright_notice": `["Copyright © 2026 The authors","Copyright © 2019 A. Cöntributor"]`,
		"build.bazel.attribute.license":          `{"label":"//:l","expression":{"kind":{"identifier":"MIT","name":"MIT License","copyright":["Copyright © 2019 A. Cöntributor","Copyright © 1999 Old Authors"]}}}`,
	})
	bom, err := GenerateBOM(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	component := (*bom.Components)[0]
	if want := "Copyright © 2026 The authors\nCopyright © 2019 A. Cöntributor\nCopyright © 1999 Old Authors"; component.Copyright != want {
		t.Fatalf("Copyright = %q, want %q", component.Copyright, want)
	}
	// The pieces stay separate: the package notices on the component, the
	// license notices on the license.
	wantComponent := []cdx.Property{
		{Name: "bazel:copyright", Value: "Copyright © 2026 The authors"},
		{Name: "bazel:copyright", Value: "Copyright © 2019 A. Cöntributor"},
	}
	if component.Properties == nil || !reflect.DeepEqual(*component.Properties, wantComponent) {
		t.Fatalf("Properties = %#v, want %#v", component.Properties, wantComponent)
	}
	wantLicense := []cdx.Property{
		{Name: "bazel:copyright", Value: "Copyright © 2019 A. Cöntributor"},
		{Name: "bazel:copyright", Value: "Copyright © 1999 Old Authors"},
	}
	license := (*component.Licenses)[0].License
	if license == nil || license.Properties == nil || !reflect.DeepEqual(*license.Properties, wantLicense) {
		t.Fatalf("license = %#v, want Properties %#v", license, wantLicense)
	}
}

func TestGenerateBOM_FailsOnDistinctMetadataWithTheSamePURL(t *testing.T) {
	license := `{"label":"//:l","expression":{"operator":"OR","operands":[{"kind":{"identifier":"MIT","name":"MIT License","copyright":["Copyright © 2026 The authors"]}},{"kind":{"identifier":"Apache-2.0","name":"Apache License 2.0"}}]}}`
	first := writeAgentMetadata(t, t.TempDir(), map[string]string{"build.bazel.attribute.license": license})
	second := writeAgentMetadata(t, t.TempDir(), map[string]string{"build.bazel.attribute.license": license})
	tests := []struct {
		name            string
		root            *sbom.NodeConfig
		direct, transit []sbom.NodeConfig
	}{
		{"two direct dependencies", nil, []sbom.NodeConfig{{Label: "//lib:a", MetadataFile: first}, {Label: "//lib:b", MetadataFile: second}}, nil},
		{"direct and transitive dependencies", nil, []sbom.NodeConfig{{Label: "//lib:a", MetadataFile: first}}, []sbom.NodeConfig{{Label: "//lib:b", MetadataFile: second}}},
		{"root and dependency", &sbom.NodeConfig{Label: "//lib:a", MetadataFile: first}, []sbom.NodeConfig{{Label: "//lib:b", MetadataFile: second}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := GenerateBOM(sbom.GraphConfig{}, sbom.Classifications{
				RootComponent: tt.root,
				Dependencies:  sbom.DependencyNodes{Direct: tt.direct, Transitive: tt.transit},
			})
			if err == nil || !strings.Contains(err.Error(), "//lib:a and //lib:b declare the same package URL pkg:generic/dep@1.0") {
				t.Fatalf("GenerateBOM() error = %v, want the labels and the package URL", err)
			}
		})
	}
}

func writeConcluded(t *testing.T, dir string, requireResolved bool, licenses map[string]string) *sbom.ConcludedLicenses {
	t.Helper()
	var entries []map[string]string
	for purl, licenseJSON := range licenses {
		path := filepath.Join(dir, fmt.Sprintf("concluded-%d.json", len(entries)))
		require.NoError(t, os.WriteFile(path, []byte(licenseJSON), 0o644))
		entries = append(entries, map[string]string{
			"label":   fmt.Sprintf("//conclusions:c%d", len(entries)),
			"purl":    purl,
			"license": path,
		})
	}
	manifest, err := json.Marshal(map[string]any{
		"conclusions":              entries,
		"require_resolved_choices": requireResolved,
	})
	require.NoError(t, err)
	manifestPath := filepath.Join(dir, "concluded.json")
	require.NoError(t, os.WriteFile(manifestPath, manifest, 0o644))

	concluded, err := sbom.LoadConcludedLicenses(manifestPath)
	require.NoError(t, err)
	return concluded
}

func applied(t *testing.T, concluded *sbom.ConcludedLicenses, classifications sbom.Classifications) sbom.Classifications {
	t.Helper()
	require.NoError(t, concluded.Apply(&classifications))
	return classifications
}

func classify(nodes ...sbom.NodeConfig) sbom.Classifications {
	return sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: nodes}}
}

// The declared license of an overridden component is always kept as evidence.
func TestGenerateBOMConcludedLicenseKeepsDeclared(t *testing.T) {
	dir := t.TempDir()
	root := writePackage(t, dir, "root", `{"kind":{"identifier":"MIT","name":"MIT License"},"label":"//root:license"}`)
	custom := writePackage(t, dir, "custom", `{"expression":{"operator":"OR","operands":[
		{"kind":{"identifier":"LicenseRef-acme","name":"ACME License"}},
		{"kind":{"identifier":"MIT","name":"MIT License"}}]},"label":"//custom:license"}`)
	concluded := writeConcluded(t, dir, false, map[string]string{
		"pkg:generic/root@1.0.0":   `{"kind":{"identifier":"Apache-2.0","name":"Apache"},"label":"//legal"}`,
		"pkg:generic/custom@1.0.0": `{"kind":{"identifier":"MIT","name":"MIT License"},"label":"//legal"}`,
	})

	classifications := classify(custom)
	classifications.RootComponent = &root
	bom, err := GenerateBOM(sbom.GraphConfig{}, applied(t, concluded, classifications))
	require.NoError(t, err)

	require.NotNil(t, bom.Metadata.Component)
	assert.Equal(t, &cdx.Evidence{Licenses: &cdx.Licenses{{License: &cdx.License{ID: "MIT", Acknowledgement: cdx.LicenseAcknowledgementDeclared}}}}, bom.Metadata.Component.Evidence)
	assert.Equal(t, &cdx.Licenses{{License: &cdx.License{ID: "Apache-2.0", Acknowledgement: cdx.LicenseAcknowledgementConcluded}}}, bom.Metadata.Component.Licenses)

	require.Len(t, *bom.Components, 1)
	component := (*bom.Components)[0]
	require.NotNil(t, component.Evidence)
	require.Len(t, *component.Evidence.Licenses, 1)
	assert.Equal(t, "LicenseRef-acme OR MIT", (*component.Evidence.Licenses)[0].Expression)
	assert.Equal(t, &cdx.Licenses{{License: &cdx.License{ID: "MIT", Acknowledgement: cdx.LicenseAcknowledgementConcluded}}}, component.Licenses)
}

func TestGenerateBOMConcludedLicenses(t *testing.T) {
	dir := t.TempDir()
	single := writePackage(t, dir, "single", `{"kind":{"identifier":"MIT","name":"MIT License"},"label":"//single:license"}`)
	dual := writePackage(t, dir, "dual", `{"expression":{"operator":"OR","operands":[
		{"kind":{"identifier":"Apache-2.0","name":"Apache"}},
		{"kind":{"identifier":"MIT","name":"MIT License"}}]},"label":"//dual:license"}`)
	compound := writePackage(t, dir, "compound", `{"expression":{"operator":"OR","operands":[
		{"kind":{"identifier":"Apache-2.0","name":"Apache"}},
		{"kind":{"identifier":"MIT","name":"MIT License"}}]},"label":"//compound:license"}`)
	none := writePackage(t, dir, "none", "")
	untouched := writePackage(t, dir, "untouched", `{"kind":{"identifier":"MIT","name":"MIT License"},"label":"//untouched:license"}`)

	concluded := writeConcluded(t, dir, false, map[string]string{
		"pkg:generic/single@1.0.0":   `{"kind":{"identifier":"LicenseRef-legal","name":"Legal"},"label":"//legal"}`,
		"pkg:generic/dual@1.0.0":     `{"kind":{"identifier":"MIT","name":"MIT License"},"label":"//legal"}`,
		"pkg:generic/compound@1.0.0": `{"expression":{"operator":"AND","operands":[{"kind":{"identifier":"MIT","name":"m"}},{"kind":{"identifier":"BSD-3-Clause","name":"b"}}]},"label":"//legal"}`,
		"pkg:generic/none@1.0.0":     `{"kind":{"identifier":"Apache-2.0","name":"Apache"},"label":"//legal"}`,
	})

	bom, err := GenerateBOM(sbom.GraphConfig{}, applied(t, concluded, classify(single, dual, compound, none, untouched)))
	require.NoError(t, err)

	components := map[string]cdx.Component{}
	for _, c := range *bom.Components {
		components[c.Name] = c
	}

	// The concluded license is the component license, the declared one is
	// evidence.
	assert.Equal(t,
		&cdx.Licenses{{License: &cdx.License{Name: "Legal", Acknowledgement: cdx.LicenseAcknowledgementConcluded}}},
		components["single"].Licenses)
	assert.Equal(t,
		&cdx.Evidence{Licenses: &cdx.Licenses{{License: &cdx.License{ID: "MIT", Acknowledgement: cdx.LicenseAcknowledgementDeclared}}}},
		components["single"].Evidence)

	// Choosing one license of a choice.
	assert.Equal(t,
		&cdx.Licenses{{License: &cdx.License{ID: "MIT", Acknowledgement: cdx.LicenseAcknowledgementConcluded}}},
		components["dual"].Licenses)
	require.NotNil(t, components["dual"].Evidence)
	require.Len(t, *components["dual"].Evidence.Licenses, 1)
	declaredChoice := (*components["dual"].Evidence.Licenses)[0]
	assert.Equal(t, "Apache-2.0 OR MIT", declaredChoice.Expression)
	require.NotNil(t, declaredChoice.Acknowledgement)
	assert.Equal(t, cdx.LicenseAcknowledgementDeclared, *declaredChoice.Acknowledgement)

	// A concluded expression is acknowledged as concluded too.
	require.Len(t, *components["compound"].Licenses, 1)
	concludedChoice := (*components["compound"].Licenses)[0]
	assert.Equal(t, "MIT AND BSD-3-Clause", concludedChoice.Expression)
	require.NotNil(t, concludedChoice.Acknowledgement)
	assert.Equal(t, cdx.LicenseAcknowledgementConcluded, *concludedChoice.Acknowledgement)

	// Nothing declared: there is no declared evidence.
	assert.Equal(t,
		&cdx.Licenses{{License: &cdx.License{ID: "Apache-2.0", Acknowledgement: cdx.LicenseAcknowledgementConcluded}}},
		components["none"].Licenses)
	assert.Nil(t, components["none"].Evidence)

	// Without an override the declared license is the component license.
	assert.Equal(t, &cdx.Licenses{{License: &cdx.License{ID: "MIT"}}}, components["untouched"].Licenses)
	assert.Nil(t, components["untouched"].Evidence)
}

// The copyright notices of a declared license are not lost when a conclusion
// replaces it: they stay in the copyright of the component, and are annotated
// on the declared expression, apart from those of the concluded expression.
func TestGenerateBOMConcludedLicenseKeepsDeclaredCopyrightNotices(t *testing.T) {
	dir := t.TempDir()
	dual := writePackage(t, dir, "dual", `{"label":"//dual:license","expression":{"operator":"OR","operands":[
		{"kind":{"identifier":"Apache-2.0","name":"Apache","copyright":["Copyright © 2019 Apache authors"]}},
		{"kind":{"identifier":"MIT","name":"MIT License","copyright":["Copyright © 2026 MIT authors"]}}]}}`)
	concluded := writeConcluded(t, dir, false, map[string]string{
		"pkg:generic/dual@1.0.0": `{"label":"//legal","expression":{"operator":"AND","operands":[
			{"kind":{"identifier":"MIT","name":"MIT License","copyright":["Copyright © 2027 Legal"]}},
			{"kind":{"identifier":"BSD-3-Clause","name":"BSD"}}]}}`,
	})

	bom, err := GenerateBOM(sbom.GraphConfig{}, applied(t, concluded, classify(dual)))
	require.NoError(t, err)

	component := (*bom.Components)[0]
	assert.Equal(t,
		"Copyright © 2019 Apache authors\nCopyright © 2026 MIT authors\nCopyright © 2027 Legal",
		component.Copyright)

	type note struct{ ref, subject, text string }
	var got []note
	for _, a := range *bom.Annotations {
		got = append(got, note{a.BOMRef, string((*a.Subjects)[0]), a.Text})
	}
	assert.ElementsMatch(t, []note{
		{"copyright:pkg:generic/dual@1.0.0:MIT:1", "license:pkg:generic/dual@1.0.0:MIT", "Copyright © 2027 Legal"},
		{"declared-copyright:pkg:generic/dual@1.0.0:Apache-2.0:1", "declared-license:pkg:generic/dual@1.0.0:Apache-2.0", "Copyright © 2019 Apache authors"},
		{"declared-copyright:pkg:generic/dual@1.0.0:MIT:1", "declared-license:pkg:generic/dual@1.0.0:MIT", "Copyright © 2026 MIT authors"},
	}, got)

	require.NotNil(t, component.Evidence)
	details := *(*component.Evidence.Licenses)[0].ExpressionDetails
	require.Len(t, details, 2)
	assert.Equal(t, "declared-license:pkg:generic/dual@1.0.0:Apache-2.0", details[0].BOMRef)
	assert.Equal(t, "declared-license:pkg:generic/dual@1.0.0:MIT", details[1].BOMRef)
}
