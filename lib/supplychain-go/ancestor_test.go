package supplychain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeAncestorFiles(t *testing.T, metadata string) string {
	t.Helper()
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
		return path
	}
	cpe := write("cpe.json", `["cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*","cpe:/a:oracle:openjdk:21.0.8"]`)
	supplier := write("supplier.json", `{"name":"Oracle","type":"organization"}`)
	originator := write("originator.json", `{"name":"A. Creator","type":"person","email":"creator@example"}`)
	replacer := strings.NewReplacer("$CPE", cpe, "$SUPPLIER", supplier, "$ORIGINATOR", originator)
	return write("metadata.json", replacer.Replace(metadata))
}

func parseAncestor(t *testing.T, metadata string) (*AncestorAttribute, error) {
	t.Helper()
	path := writeAncestorFiles(t, metadata)
	reference, err := json.Marshal(map[string]string{"package_metadata": path})
	require.NoError(t, err)
	return AncestorAttributeDescriptor.Parser(strings.NewReader(string(reference)))
}

func TestAncestorAttributeParser(t *testing.T) {
	t.Run("purl only", func(t *testing.T) {
		got, err := parseAncestor(t, `{"label":"//:openjdk","purl":"pkg:generic/openjdk@21.0.8","attributes":{}}`)
		require.NoError(t, err)
		assert.Equal(t, &AncestorAttribute{Label: "//:openjdk", PURL: "pkg:generic/openjdk@21.0.8"}, got)

		purl, err := got.ParsedPURL()
		require.NoError(t, err)
		assert.Equal(t, "openjdk", purl.Name)
		assert.Equal(t, "21.0.8", purl.Version)
		assert.Equal(t, "//:openjdk", got.Key())
	})

	t.Run("all attributes", func(t *testing.T) {
		got, err := parseAncestor(t, `{"label":"//:openjdk","purl":"pkg:generic/openjdk@21.0.8","attributes":{
			"build.bazel.attribute.cpe":"$CPE",
			"build.bazel.attribute.supplier":"$SUPPLIER",
			"build.bazel.attribute.originator":"$ORIGINATOR"}}`)
		require.NoError(t, err)
		assert.Equal(t, &AncestorAttribute{
			Label:      "//:openjdk",
			PURL:       "pkg:generic/openjdk@21.0.8",
			CPE:        []string{"cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*", "cpe:/a:oracle:openjdk:21.0.8"},
			Supplier:   &PackageAgent{Name: "Oracle", Type: PackageAgentTypeOrganization},
			Originator: &PackageAgent{Name: "A. Creator", Type: PackageAgentTypePerson, Email: "creator@example"},
		}, got)
	})

	t.Run("invalid metadata", func(t *testing.T) {
		_, err := parseAncestor(t, `{"label":"//:openjdk","purl":"not-a-purl","attributes":{}}`)
		assert.Error(t, err)
	})

	t.Run("missing metadata file", func(t *testing.T) {
		_, err := AncestorAttributeDescriptor.Parser(strings.NewReader(`{"package_metadata":"/does/not/exist.json"}`))
		assert.Error(t, err)
	})

	for _, input := range []string{
		`{}`,
		`{"package_metadata":""}`,
		`{"purl":"pkg:generic/openjdk@21.0.8"}`,
		`{"package_metadata":"x.json","unknown":"field"}`,
	} {
		t.Run(input, func(t *testing.T) {
			_, err := AncestorAttributeDescriptor.Parser(strings.NewReader(input))
			assert.Error(t, err)
		})
	}
}

func TestAncestorAttributeParserFollowsAncestorsOfAncestors(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
		return path
	}
	openjdk := write("openjdk.json", `{"label":"//:openjdk","purl":"pkg:generic/openjdk@25.0.5.1","attributes":{}}`)
	toOpenJDK := write("to-openjdk.json", `{"package_metadata":"`+openjdk+`"}`)
	source := write("source.json", `{"label":"//:source","purl":"pkg:github/adoptium/jdk25u@jdk-25.0.5.1","attributes":{"build.bazel.attribute.ancestor":["`+toOpenJDK+`"]}}`)

	got, err := AncestorAttributeDescriptor.Parser(strings.NewReader(`{"package_metadata":"` + source + `"}`))
	require.NoError(t, err)
	assert.Equal(t, "//:source", got.Label)
	require.Len(t, got.Ancestors, 1)
	assert.Equal(t, "//:openjdk", got.Ancestors[0].Label)
	assert.Empty(t, got.Ancestors[0].Ancestors)
}
