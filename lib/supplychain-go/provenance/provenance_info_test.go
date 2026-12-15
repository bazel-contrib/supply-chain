package provenance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bazel-contrib/supply-chain/lib/supplychain-go"
	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/label"
)

// writePackageMetadata writes a minimal package metadata file into dir and
// returns its path.
func writePackageMetadata(t *testing.T, dir string, name string, l string, purl string) string {
	t.Helper()

	path := filepath.Join(dir, name+".package-metadata.json")
	content := fmt.Sprintf(`{"label": %q, "purl": %q, "attributes": {}}`, l, purl)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

// purlString returns the package-url of m as a string.
func purlString(m supplychain.PackageMetadata) string {
	purl := m.GetPURL()
	return purl.ToString()
}

// provenanceJSON returns the JSON encoding of a provenance file.
func provenanceJSON(t *testing.T, l string, typ ComponentType, packageMetadata []string) string {
	t.Helper()

	data, err := json.Marshal(map[string]any{
		"label":            l,
		"type":             typ,
		"package_metadata": packageMetadata,
	})
	require.NoError(t, err)
	return string(data)
}

func TestReadProvenanceInfo(t *testing.T) {
	cases := []struct {
		Name  string
		Input string
		Label string
		Type  ComponentType
	}{
		{
			Name: "application",
			Input: `
			{
				"label": "@//foo:bin",
				"type": "application",
				"package_metadata": []
			}
			`,
			Label: "@//foo:bin",
			Type:  ComponentTypeApplication,
		},
		{
			Name: "library",
			Input: `
			{
				"label": "@rules_go//go/tools:lib",
				"type": "library",
				"package_metadata": []
			}
			`,
			Label: "@rules_go//go/tools:lib",
			Type:  ComponentTypeLibrary,
		},
		{
			Name: "operating-system",
			Input: `
			{
				"label": "@//os",
				"type": "operating-system",
				"package_metadata": []
			}
			`,
			Label: "@//os",
			Type:  ComponentTypeOperatingSystem,
		},
		{
			Name: "missing-package-metadata",
			Input: `
			{
				"label": "@//foo:files",
				"type": "file"
			}
			`,
			Label: "@//foo:files",
			Type:  ComponentTypeFile,
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			p, err := ReadProvenanceInfo(strings.NewReader(tc.Input))
			require.NoError(t, err)

			assert.Equal(t, tc.Label, p.GetLabel().String())
			assert.Equal(t, tc.Type, p.GetType())

			metadata, err := p.GetPackageMetadata()
			require.NoError(t, err)
			assert.Empty(t, metadata)
		})
	}
}

func TestReadProvenanceInfoInvalid(t *testing.T) {
	cases := []struct {
		Name  string
		Input string
	}{
		{
			Name:  "empty",
			Input: "",
		},
		{
			Name:  "malformed",
			Input: `{"label": "@//foo:bar",`,
		},
		{
			Name:  "wrong-type-label",
			Input: `{"label": 42, "type": "library", "package_metadata": []}`,
		},
		{
			Name:  "wrong-type-package-metadata",
			Input: `{"label": "@//foo:bar", "type": "library", "package_metadata": "path"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			_, err := ReadProvenanceInfo(strings.NewReader(tc.Input))
			assert.Error(t, err)
		})
	}
}

func TestReadProvenanceInfoFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "foo.provenance.json")
	require.NoError(t, os.WriteFile(path, []byte(provenanceJSON(t, "@//foo:bar", ComponentTypeLibrary, nil)), 0o644))

	p, err := ReadProvenanceInfoFromFile(path)
	require.NoError(t, err)

	assert.Equal(t, "@//foo:bar", p.GetLabel().String())
	assert.Equal(t, ComponentTypeLibrary, p.GetType())
}

func TestReadProvenanceInfoFromFileMissing(t *testing.T) {
	_, err := ReadProvenanceInfoFromFile(filepath.Join(t.TempDir(), "does-not-exist.json"))
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestGetPackageMetadata(t *testing.T) {
	dir := t.TempDir()
	foo := writePackageMetadata(t, dir, "foo", "@foo//:package_metadata", "pkg:generic/foo@1.0.0")
	bar := writePackageMetadata(t, dir, "bar", "@bar//:package_metadata", "pkg:generic/bar@2.0.0")

	p, err := ReadProvenanceInfo(strings.NewReader(provenanceJSON(t, "@//foo:bar", ComponentTypeLibrary, []string{foo, bar})))
	require.NoError(t, err)

	metadata, err := p.GetPackageMetadata()
	require.NoError(t, err)
	require.Len(t, metadata, 2)

	// Order matches the order in the provenance file.
	assert.Equal(t, "@foo//:package_metadata", metadata[0].GetLabel().String())
	assert.Equal(t, "pkg:generic/foo@1.0.0", purlString(metadata[0]))
	assert.Equal(t, "@bar//:package_metadata", metadata[1].GetLabel().String())
	assert.Equal(t, "pkg:generic/bar@2.0.0", purlString(metadata[1]))
}

func TestGetPackageMetadataErrors(t *testing.T) {
	dir := t.TempDir()
	valid := writePackageMetadata(t, dir, "valid", "@valid//:package_metadata", "pkg:generic/valid")
	missing1 := filepath.Join(dir, "missing1.package-metadata.json")
	missing2 := filepath.Join(dir, "missing2.package-metadata.json")

	p, err := ReadProvenanceInfo(strings.NewReader(provenanceJSON(t, "@//foo:bar", ComponentTypeLibrary, []string{missing1, valid, missing2})))
	require.NoError(t, err)

	metadata, err := p.GetPackageMetadata()
	assert.Nil(t, metadata)
	require.Error(t, err)

	// All failures are reported, not just the first one.
	assert.ErrorIs(t, err, os.ErrNotExist)
	assert.Contains(t, err.Error(), missing1)
	assert.Contains(t, err.Error(), missing2)
}

func TestWriteProvenanceInfoRoundTrip(t *testing.T) {
	dir := t.TempDir()
	foo := writePackageMetadata(t, dir, "foo", "@foo//:package_metadata", "pkg:generic/foo@1.0.0")

	want := &provenanceInfo{
		Label:           label.MustParse("@//foo:bin"),
		Type:            ComponentTypeApplication,
		PackageMetadata: []string{foo},
	}

	var buf bytes.Buffer
	require.NoError(t, WriteProvenanceInfo(&buf, want))

	got, err := ReadProvenanceInfo(&buf)
	require.NoError(t, err)

	assert.Equal(t, want.GetLabel().String(), got.GetLabel().String())
	assert.Equal(t, want.GetType(), got.GetType())

	metadata, err := got.GetPackageMetadata()
	require.NoError(t, err)
	require.Len(t, metadata, 1)
	assert.Equal(t, "@foo//:package_metadata", metadata[0].GetLabel().String())
}

func TestWriteProvenanceInfoFormat(t *testing.T) {
	p := &provenanceInfo{
		Label:           label.MustParse("@//foo:bar"),
		Type:            ComponentTypeFile,
		PackageMetadata: []string{"path/to/foo.package-metadata.json"},
		Dependencies: []*dependencyInfo{
			{Type: DependencyTypeContains, Path: "path/to/baz.provenance.json"},
		},
	}

	var buf bytes.Buffer
	require.NoError(t, WriteProvenanceInfo(&buf, p))

	assert.JSONEq(t, `
	{
		"label": "@//foo:bar",
		"type": "file",
		"package_metadata": ["path/to/foo.package-metadata.json"],
		"dependencies": [
			{"type": "contains", "path": "path/to/baz.provenance.json"}
		]
	}
	`, buf.String())
}

func TestWriteProvenanceInfoToFileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "foo.provenance.json")

	want := &provenanceInfo{
		Label:           label.MustParse("@//foo:src"),
		Type:            ComponentTypeSource,
		PackageMetadata: []string{},
	}
	require.NoError(t, WriteProvenanceInfoToFile(path, want))

	got, err := ReadProvenanceInfoFromFile(path)
	require.NoError(t, err)

	assert.Equal(t, want.GetLabel().String(), got.GetLabel().String())
	assert.Equal(t, want.GetType(), got.GetType())
}

func TestGetDependencies(t *testing.T) {
	dir := t.TempDir()
	lib := writeProvenance(t, dir, "lib", "@//foo:lib", ComponentTypeLibrary)
	tool := writeProvenance(t, dir, "tool", "@//foo:tool", ComponentTypeApplication)

	input := `
	{
		"label": "@//foo:bin",
		"type": "application",
		"package_metadata": [],
		"dependencies": [
			{"type": "static_link", "path": ` + jsonString(t, lib) + `},
			{"type": "dev_dependency", "path": ` + jsonString(t, tool) + `}
		]
	}
	`
	p, err := ReadProvenanceInfo(strings.NewReader(input))
	require.NoError(t, err)

	var types []DependencyType
	var labels []string
	for d := range p.GetDependencies() {
		types = append(types, d.GetType())

		dep, err := d.GetProvenanceInfo()
		require.NoError(t, err)
		labels = append(labels, dep.GetLabel().String())
	}

	assert.Equal(t, []DependencyType{DependencyTypeStaticLink, DependencyTypeDevDependency}, types)
	assert.Equal(t, []string{"@//foo:lib", "@//foo:tool"}, labels)
}

func TestGetDependenciesEmpty(t *testing.T) {
	p, err := ReadProvenanceInfo(strings.NewReader(provenanceJSON(t, "@//foo:bar", ComponentTypeLibrary, nil)))
	require.NoError(t, err)

	for range p.GetDependencies() {
		t.Fatal("expected no dependencies")
	}
}

func TestGetDependenciesStopsEarly(t *testing.T) {
	p := &provenanceInfo{
		Label: label.MustParse("@//foo:bar"),
		Type:  ComponentTypeLibrary,
		Dependencies: []*dependencyInfo{
			{Type: DependencyTypeDependsOn, Path: "a.provenance.json"},
			{Type: DependencyTypeDependsOn, Path: "b.provenance.json"},
		},
	}

	n := 0
	for range p.GetDependencies() {
		n++
		break
	}
	assert.Equal(t, 1, n)
}
