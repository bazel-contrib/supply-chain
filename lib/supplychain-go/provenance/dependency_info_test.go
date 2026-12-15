package provenance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeProvenance writes a provenance file into dir and returns its path.
func writeProvenance(t *testing.T, dir string, name string, l string, typ ComponentType) string {
	t.Helper()

	path := filepath.Join(dir, name+".provenance.json")
	require.NoError(t, os.WriteFile(path, []byte(provenanceJSON(t, l, typ, nil)), 0o644))
	return path
}

// unmarshalDependencyInfo decodes data into a DependencyInfo.
func unmarshalDependencyInfo(t *testing.T, data string) (DependencyInfo, error) {
	t.Helper()

	var d dependencyInfo
	if err := json.Unmarshal([]byte(data), &d); err != nil {
		return nil, err
	}
	return &d, nil
}

func TestDependencyInfoUnmarshal(t *testing.T) {
	cases := []struct {
		Input string
		Type  DependencyType
	}{
		{Input: `{"type": "depends_on", "path": "a.provenance.json"}`, Type: DependencyTypeDependsOn},
		{Input: `{"type": "contains", "path": "a.provenance.json"}`, Type: DependencyTypeContains},
		{Input: `{"type": "static_link", "path": "a.provenance.json"}`, Type: DependencyTypeStaticLink},
		{Input: `{"type": "dynamic_link", "path": "a.provenance.json"}`, Type: DependencyTypeDynamicLink},
		{Input: `{"type": "test_dependency", "path": "a.provenance.json"}`, Type: DependencyTypeTestDepdendecy},
		{Input: `{"type": "dev_dependency", "path": "a.provenance.json"}`, Type: DependencyTypeDevDependency},
	}

	for _, tc := range cases {
		t.Run(string(tc.Type), func(t *testing.T) {
			d, err := unmarshalDependencyInfo(t, tc.Input)
			require.NoError(t, err)
			assert.Equal(t, tc.Type, d.GetType())
			assert.Equal(t, "a.provenance.json", d.(*dependencyInfo).Path)
		})
	}
}

func TestDependencyInfoUnmarshalInvalid(t *testing.T) {
	cases := []struct {
		Name  string
		Input string
	}{
		{Name: "malformed", Input: `{"type": "depends_on",`},
		{Name: "wrong-type-type", Input: `{"type": 1, "path": "a.provenance.json"}`},
		{Name: "wrong-type-path", Input: `{"type": "depends_on", "path": ["a.provenance.json"]}`},
		{Name: "not-an-object", Input: `"depends_on"`},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			_, err := unmarshalDependencyInfo(t, tc.Input)
			assert.Error(t, err)
		})
	}
}

func TestDependencyInfoMarshal(t *testing.T) {
	d := &dependencyInfo{
		Type: DependencyTypeStaticLink,
		Path: "path/to/baz.provenance.json",
	}

	data, err := json.Marshal(d)
	require.NoError(t, err)
	assert.JSONEq(t, `{"type": "static_link", "path": "path/to/baz.provenance.json"}`, string(data))
}

func TestDependencyInfoRoundTrip(t *testing.T) {
	want := &dependencyInfo{
		Type: DependencyTypeDevDependency,
		Path: "path/to/tool.provenance.json",
	}

	data, err := json.Marshal(want)
	require.NoError(t, err)

	got, err := unmarshalDependencyInfo(t, string(data))
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestDependencyInfoGetProvenanceInfo(t *testing.T) {
	dir := t.TempDir()
	path := writeProvenance(t, dir, "dep", "@dep//:lib", ComponentTypeLibrary)

	d, err := unmarshalDependencyInfo(t, `{"type": "static_link", "path": `+jsonString(t, path)+`}`)
	require.NoError(t, err)

	p, err := d.GetProvenanceInfo()
	require.NoError(t, err)
	assert.Equal(t, "@dep//:lib", p.GetLabel().String())
	assert.Equal(t, ComponentTypeLibrary, p.GetType())
}

func TestDependencyInfoGetProvenanceInfoMissing(t *testing.T) {
	d := &dependencyInfo{
		Type: DependencyTypeDependsOn,
		Path: filepath.Join(t.TempDir(), "does-not-exist.provenance.json"),
	}

	_, err := d.GetProvenanceInfo()
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestDependencyInfoGetProvenanceInfoInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.provenance.json")
	require.NoError(t, os.WriteFile(path, []byte("not json"), 0o644))

	d := &dependencyInfo{
		Type: DependencyTypeDependsOn,
		Path: path,
	}

	_, err := d.GetProvenanceInfo()
	assert.Error(t, err)
}

// jsonString returns s encoded as a JSON string literal.
func jsonString(t *testing.T, s string) string {
	t.Helper()

	data, err := json.Marshal(s)
	require.NoError(t, err)
	return string(data)
}
