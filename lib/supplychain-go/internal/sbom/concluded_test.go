package sbom_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	mitLicense  = `{"kind":{"identifier":"MIT","name":"MIT License"},"label":"//:mit"}`
	dualLicense = `{"expression":{"operator":"OR","operands":[
		{"kind":{"identifier":"MIT","name":"MIT License"}},
		{"kind":{"identifier":"Apache-2.0","name":"Apache"}}]},"label":"//:dual"}`
)

func write(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

// conclusion is a `license_conclusion` target of the manifest.
type conclusion struct {
	purl, vers, license string
}

func manifest(t *testing.T, conclusions []conclusion, requireResolved bool, requireMatched ...bool) string {
	t.Helper()
	dir := t.TempDir()
	var entries []map[string]string
	for i, c := range conclusions {
		entry := map[string]string{
			"label":   fmt.Sprintf("//conclusions:c%d", i),
			"purl":    c.purl,
			"license": write(t, dir, fmt.Sprintf("attribute-%d.json", i), c.license),
		}
		if c.vers != "" {
			entry["vers"] = c.vers
		}
		entries = append(entries, entry)
	}
	content, err := json.Marshal(map[string]any{
		"conclusions":                        entries,
		"require_resolved_choices":           requireResolved,
		"require_matched_concluded_licenses": len(requireMatched) > 0 && requireMatched[0],
	})
	require.NoError(t, err)
	return write(t, dir, "manifest.json", string(content))
}

// pkg writes a package_metadata file for pkg:generic/<name>@<version>, with
// the license attribute when licenseJSON is not empty.
func pkg(t *testing.T, dir, name, version, licenseJSON string) sbom.NodeConfig {
	t.Helper()
	attributes := "{}"
	if licenseJSON != "" {
		attributes = `{"build.bazel.attribute.license": "` + write(t, dir, name+".license.json", licenseJSON) + `"}`
	}
	metadata := write(t, dir, name+".metadata.json",
		`{"label":"@@//`+name+`:package_metadata","purl":"pkg:generic/`+name+`@`+version+`?arch=x86#sub","attributes":`+attributes+`}`)
	return sbom.NodeConfig{Label: "//" + name, MetadataFile: metadata}
}

func load(t *testing.T, conclusions []conclusion, requireResolved bool) *sbom.ConcludedLicenses {
	t.Helper()
	c, err := sbom.LoadConcludedLicenses(manifest(t, conclusions, requireResolved))
	require.NoError(t, err)
	return c
}

func TestApplyMatchesOnTypeNamespaceNameAndVersion(t *testing.T) {
	dir := t.TempDir()
	match := pkg(t, dir, "lib", "1.0", mitLicense)
	otherVersion := pkg(t, dir, "other", "2.0", mitLicense)
	root := pkg(t, dir, "root", "1.0", "")
	noMetadata := sbom.NodeConfig{Label: "//none"}

	c := load(t, []conclusion{{purl: "pkg:generic/lib@1.0", license: dualLicense}, {purl: "pkg:generic/root@1.0", license: mitLicense}}, false)
	classifications := sbom.Classifications{
		RootComponent: &root,
		Dependencies: sbom.DependencyNodes{
			Direct:     []sbom.NodeConfig{match, noMetadata},
			Transitive: []sbom.NodeConfig{otherVersion},
		},
	}
	require.NoError(t, c.Apply(&classifications))

	// Qualifiers and subpaths of the package do not take part in the match.
	assert.NotEmpty(t, classifications.Dependencies.Direct[0].ConcludedLicenseFile)
	assert.Empty(t, classifications.Dependencies.Direct[1].ConcludedLicenseFile)
	assert.Empty(t, classifications.Dependencies.Transitive[0].ConcludedLicenseFile)
	assert.NotEmpty(t, classifications.RootComponent.ConcludedLicenseFile)
	assert.Empty(t, root.ConcludedLicenseFile, "the input root is not modified")

	attribute, err := sbom.ReadLicenseAttribute(classifications.Dependencies.Direct[0].ConcludedLicenseFile)
	require.NoError(t, err)
	assert.Equal(t, "MIT OR Apache-2.0", attribute.Root().String())
}

func TestApplyNoOverrides(t *testing.T) {
	dir := t.TempDir()
	node := pkg(t, dir, "lib", "1.0", mitLicense)

	var nilLicenses *sbom.ConcludedLicenses
	for _, c := range []*sbom.ConcludedLicenses{nilLicenses, load(t, nil, false)} {
		classifications := sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}}}
		require.NoError(t, c.Apply(&classifications))
		assert.Empty(t, classifications.Dependencies.Direct[0].ConcludedLicenseFile)
	}

	// Without a manifest, the package metadata is not even read: a graph can be
	// classified before the files it references are staged.
	empty, err := sbom.LoadConcludedLicenses("")
	require.NoError(t, err)
	missing := sbom.NodeConfig{Label: "//missing", MetadataFile: filepath.Join(dir, "missing.json")}
	assert.NoError(t, empty.Apply(&sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{missing}}}))
}

func TestApplyUnmatched(t *testing.T) {
	dir := t.TempDir()
	used := pkg(t, dir, "used", "1", mitLicense)
	classifications := func() *sbom.Classifications {
		return &sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{used}}}
	}
	licenses := []conclusion{{purl: "pkg:generic/used@1", license: mitLicense}, {purl: "pkg:generic/stale@1", license: mitLicense}}

	// By default, a list shared by many SBOMs may have entries for packages
	// that are not in this one.
	shared := classifications()
	require.NoError(t, load(t, licenses, false).Apply(shared))
	assert.NotEmpty(t, shared.Dependencies.Direct[0].ConcludedLicenseFile)

	c, err := sbom.LoadConcludedLicenses(manifest(t, licenses, false, true))
	require.NoError(t, err)
	err = c.Apply(classifications())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "//conclusions:c1")
	assert.NotContains(t, err.Error(), "//conclusions:c0")
}

func TestApplyRequireResolvedChoices(t *testing.T) {
	dir := t.TempDir()
	dual := pkg(t, dir, "dual", "1", dualLicense)
	none := pkg(t, dir, "none", "1", "")
	apply := func(c *sbom.ConcludedLicenses, nodes ...sbom.NodeConfig) error {
		return c.Apply(&sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: nodes}})
	}

	assert.NoError(t, apply(load(t, nil, false), dual), "not required")
	assert.NoError(t, apply(load(t, nil, true), none), "no license")

	err := apply(load(t, nil, true), dual)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "MIT OR Apache-2.0")
	assert.Contains(t, err.Error(), "//dual")

	assert.NoError(t, apply(load(t, []conclusion{{purl: "pkg:generic/dual@1", license: mitLicense}}, true), dual), "resolved by the conclusion")

	err = apply(load(t, []conclusion{{purl: "pkg:generic/dual@1", license: dualLicense}}, true), dual)
	require.Error(t, err, "a conclusion that still offers a choice")
}

func TestConcludedLicensesInvalidTargets(t *testing.T) {
	cases := []struct {
		purl, vers, message string
	}{
		{"pkg:generic/lib@1#sub", "", "must not have a subpath"},
		{"not-a-purl", "", "invalid PURL"},
		{"pkg:generic/lib@1", "vers:semver/>=1.0.0", "must not have a version when `vers` is set"},
		{"pkg:generic/lib", "semver/>=1.0.0", "must start with 'vers:'"},
		{"pkg:generic/lib", "vers:semver/>=2.0.0|<1.0.0", "not sorted"},
		{"pkg:generic/lib", "vers:semver/1.0", "MAJOR.MINOR.PATCH"},
		{"pkg:generic/lib", "vers:maven/1.0", "unsupported type"},
	}
	for _, c := range cases {
		_, err := sbom.LoadConcludedLicenses(manifest(t, []conclusion{{purl: c.purl, vers: c.vers, license: mitLicense}}, false))
		require.Error(t, err, c.purl, c.vers)
		assert.Contains(t, err.Error(), c.message, c.purl, c.vers)
		assert.Contains(t, err.Error(), "//conclusions:c0", "the error names the conclusion")
	}
}

// The concluded licenses end up in the classifications computed from a graph,
// and in their JSON, which is what the SBOM generators read.
func TestApplyToComputedClassificationsJSON(t *testing.T) {
	dir := t.TempDir()
	root := pkg(t, dir, "root", "1", mitLicense)
	direct := pkg(t, dir, "direct", "1", dualLicense)
	transitive := pkg(t, dir, "transitive", "1", dualLicense)
	untouched := pkg(t, dir, "untouched", "1", mitLicense)
	root.Label, direct.Label, transitive.Label, untouched.Label = "//root", "//direct", "//transitive", "//untouched"

	graph := sbom.GraphConfig{
		RootTarget: "//root",
		Nodes:      []sbom.NodeConfig{root, direct, transitive, untouched},
		Edges: []sbom.EdgeConfig{
			{From: "//root", To: "//direct", Type: "depends_on"},
			{From: "//root", To: "//untouched", Type: "depends_on"},
			{From: "//direct", To: "//transitive", Type: "depends_on"},
		},
	}
	classifications, err := sbom.ComputeClassifications(graph, false)
	require.NoError(t, err)

	c := load(t, []conclusion{
		{purl: "pkg:generic/root@1", license: mitLicense},
		{purl: "pkg:generic/direct@1", license: mitLicense},
		{purl: "pkg:generic/transitive@1", license: mitLicense},
	}, false)
	require.NoError(t, c.Apply(&classifications))

	encoded, err := json.Marshal(classifications)
	require.NoError(t, err)
	var decoded sbom.Classifications
	require.NoError(t, json.Unmarshal(encoded, &decoded))

	concluded := map[string]string{}
	for _, node := range append(append([]sbom.NodeConfig{*decoded.RootComponent}, decoded.Dependencies.Direct...), decoded.Dependencies.Transitive...) {
		concluded[node.Label] = node.ConcludedLicenseFile
	}
	assert.NotEmpty(t, concluded["//root"])
	assert.NotEmpty(t, concluded["//direct"])
	assert.NotEmpty(t, concluded["//transitive"])
	assert.Empty(t, concluded["//untouched"])

	// Nodes without a conclusion do not carry the field at all.
	assert.Contains(t, string(encoded), `"concluded_license_file"`)
	var raw struct {
		Dependencies struct {
			Direct []map[string]any `json:"direct"`
		} `json:"dependencies"`
	}
	require.NoError(t, json.Unmarshal(encoded, &raw))
	for _, node := range raw.Dependencies.Direct {
		if node["label"] == "//untouched" {
			assert.NotContains(t, node, "concluded_license_file")
		}
	}
}

// Packages that only differ by their qualifiers (e.g. the arch of a deb
// package) share the concluded license of their type, namespace, name and version.
func TestApplyToPackagesDifferingByQualifiers(t *testing.T) {
	dir := t.TempDir()
	node := func(name, purl string) sbom.NodeConfig {
		license := write(t, dir, name+".license.json", dualLicense)
		metadata := write(t, dir, name+".metadata.json",
			`{"label":"@@//`+name+`:package_metadata","purl":"`+purl+`","attributes":{"build.bazel.attribute.license":"`+license+`"}}`)
		return sbom.NodeConfig{Label: "//" + name, MetadataFile: metadata}
	}
	amd64 := node("libfoo_amd64", "pkg:deb/debian/libfoo@1.0?arch=amd64")
	arm64 := node("libfoo_arm64", "pkg:deb/debian/libfoo@1.0?arch=arm64")
	otherVersion := node("libfoo_other", "pkg:deb/debian/libfoo@2.0?arch=amd64")

	c := load(t, []conclusion{{purl: "pkg:deb/debian/libfoo@1.0", license: mitLicense}}, true)
	classifications := sbom.Classifications{Dependencies: sbom.DependencyNodes{
		Direct: []sbom.NodeConfig{amd64, arm64},
	}}
	require.NoError(t, c.Apply(&classifications))
	for _, n := range classifications.Dependencies.Direct {
		assert.NotEmpty(t, n.ConcludedLicenseFile, n.Label)
	}

	// Another version is not concluded, and its choice is unresolved.
	err := load(t, []conclusion{{purl: "pkg:deb/debian/libfoo@1.0", license: mitLicense}}, true).Apply(
		&sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{amd64, otherVersion}}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "//libfoo_other")
}

func TestApplyVersionlessPURLMatchesAnyVersion(t *testing.T) {
	dir := t.TempDir()
	v1 := pkg(t, dir, "lib", "1.0", mitLicense)
	v2 := pkg(t, dir, "lib", "2.0", mitLicense)

	c := load(t, []conclusion{{purl: "pkg:generic/lib", license: mitLicense}}, false)
	classifications := sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{v1, v2}}}
	require.NoError(t, c.Apply(&classifications))
	assert.NotEmpty(t, classifications.Dependencies.Direct[0].ConcludedLicenseFile)
	assert.NotEmpty(t, classifications.Dependencies.Direct[1].ConcludedLicenseFile)
}

func TestApplyMatchesVersWithinRange(t *testing.T) {
	cases := []struct {
		name, purl, vers, pkgPURL string
		match                     bool
	}{
		{"inside", "pkg:npm/lib", "vers:semver/>=1.0.0|<2.0.0", "pkg:npm/lib@1.5.0", true},
		{"lower bound included", "pkg:npm/lib", "vers:semver/>=1.0.0|<2.0.0", "pkg:npm/lib@1.0.0", true},
		{"upper bound excluded", "pkg:npm/lib", "vers:semver/>=1.0.0|<2.0.0", "pkg:npm/lib@2.0.0", false},
		{"below", "pkg:npm/lib", "vers:semver/>=1.0.0|<2.0.0", "pkg:npm/lib@0.9.0", false},
		{"pre-release is below its release", "pkg:npm/lib", "vers:npm/>=1.0.0|<2.0.0", "pkg:npm/lib@2.0.0-rc.1", true},
		{"open-ended", "pkg:npm/lib", "vers:npm/>=1.0.0", "pkg:npm/lib@10.0.0", true},
		{"excluded version", "pkg:npm/lib", "vers:semver/>=1.0.0|!=1.5.0|<2.0.0", "pkg:npm/lib@1.5.0", false},
		{"all versions", "pkg:npm/lib", "vers:semver/*", "pkg:npm/lib@1.5.0", true},
		{"any version, none given", "pkg:npm/lib", "vers:all/*", "pkg:npm/lib", true},
		{"no version is in no range", "pkg:npm/lib", "vers:semver/>=1.0.0", "pkg:npm/lib", false},
		{"other name", "pkg:npm/lib", "vers:semver/>=1.0.0", "pkg:npm/other@1.0.0", false},
		{"qualifier differs", "pkg:deb/debian/lib?arch=amd64", "vers:intdot/>=1.0", "pkg:deb/debian/lib@1.2?arch=arm64", false},
		{"qualifier matches", "pkg:deb/debian/lib?arch=amd64", "vers:intdot/>=1.0", "pkg:deb/debian/lib@1.2?arch=amd64", true},
		{"intdot ignores a missing trailing zero", "pkg:deb/debian/lib", "vers:intdot/1.2", "pkg:deb/debian/lib@1.2.0", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			metadata := write(t, dir, "metadata.json",
				`{"label":"@@//lib:package_metadata","purl":"`+tc.pkgPURL+`","attributes":{}}`)
			node := sbom.NodeConfig{Label: "//lib", MetadataFile: metadata}

			c := load(t, []conclusion{{purl: tc.purl, vers: tc.vers, license: mitLicense}}, false)
			classifications := sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}}}
			require.NoError(t, c.Apply(&classifications))
			assert.Equal(t, tc.match, classifications.Dependencies.Direct[0].ConcludedLicenseFile != "")
		})
	}
}

// A version that the vers type cannot order must not silently skip the conclusion.
func TestApplyVersionOfAnotherSchemeFails(t *testing.T) {
	dir := t.TempDir()
	metadata := write(t, dir, "metadata.json", `{"label":"@@//lib:package_metadata","purl":"pkg:npm/lib@1.2","attributes":{}}`)
	node := sbom.NodeConfig{Label: "//lib", MetadataFile: metadata}

	c := load(t, []conclusion{{purl: "pkg:npm/lib", vers: "vers:npm/>=1.0.0", license: mitLicense}}, false)
	err := c.Apply(&sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "//conclusions:c0")
	assert.Contains(t, err.Error(), "pkg:npm/lib@1.2")
}

// Ranges may overlap, so a package matched by several conclusions is an error.
func TestApplyOverlappingConclusionsFail(t *testing.T) {
	dir := t.TempDir()
	node := pkg(t, dir, "lib", "1.5.0", mitLicense)
	classifications := func() *sbom.Classifications {
		return &sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}}}
	}

	overlapping := load(t, []conclusion{
		{purl: "pkg:generic/lib", vers: "vers:semver/>=1.0.0|<2.0.0", license: mitLicense},
		{purl: "pkg:generic/lib", vers: "vers:semver/>=1.5.0", license: dualLicense},
	}, false)
	err := overlapping.Apply(classifications())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "//conclusions:c0, //conclusions:c1 all match")

	// A conclusion by exact version and one by range overlap as well.
	err = load(t, []conclusion{
		{purl: "pkg:generic/lib@1.5.0", license: mitLicense},
		{purl: "pkg:generic/lib", vers: "vers:semver/>=1.0.0", license: dualLicense},
	}, false).Apply(classifications())
	require.Error(t, err)

	disjoint := load(t, []conclusion{
		{purl: "pkg:generic/lib", vers: "vers:semver/<1.0.0", license: mitLicense},
		{purl: "pkg:generic/lib", vers: "vers:semver/>=1.0.0", license: dualLicense},
	}, false)
	c := classifications()
	require.NoError(t, disjoint.Apply(c))
	attribute, err := sbom.ReadLicenseAttribute(c.Dependencies.Direct[0].ConcludedLicenseFile)
	require.NoError(t, err)
	assert.Equal(t, "MIT OR Apache-2.0", attribute.Root().String())
}

// Every PURL component, specified or not, on the key and on the package.
func TestApplyMatchingPURLComponents(t *testing.T) {
	cases := []struct {
		name    string
		key     string
		pkgPURL string
		match   bool
	}{
		{"all required only", "pkg:npm/lib", "pkg:npm/lib", true},
		{"type differs", "pkg:npm/lib", "pkg:gem/lib", false},
		{"name differs", "pkg:npm/lib", "pkg:npm/other", false},

		{"namespace on both", "pkg:maven/org.acme/lib@1", "pkg:maven/org.acme/lib@1", true},
		{"namespace differs", "pkg:maven/org.acme/lib@1", "pkg:maven/org.other/lib@1", false},
		{"namespace only on key", "pkg:maven/org.acme/lib@1", "pkg:maven/lib@1", false},
		{"namespace only on package", "pkg:maven/lib@1", "pkg:maven/org.acme/lib@1", false},
		{"no namespace on both", "pkg:maven/lib@1", "pkg:maven/lib@1", true},

		{"version on both", "pkg:npm/lib@1.0", "pkg:npm/lib@1.0", true},
		{"version differs", "pkg:npm/lib@1.0", "pkg:npm/lib@2.0", false},
		{"version only on key", "pkg:npm/lib@1.0", "pkg:npm/lib", false},
		{"version only on package", "pkg:npm/lib", "pkg:npm/lib@1.0", true},
		{"version on both unset", "pkg:npm/lib", "pkg:npm/lib", true},
		{"versionless key with namespace", "pkg:maven/org.acme/lib", "pkg:maven/org.acme/lib@3", true},
		{"versionless key other namespace", "pkg:maven/org.acme/lib", "pkg:maven/org.other/lib@3", false},

		{"qualifier on key and package", "pkg:deb/debian/lib@1?arch=amd64", "pkg:deb/debian/lib@1?arch=amd64", true},
		{"qualifier value differs", "pkg:deb/debian/lib@1?arch=amd64", "pkg:deb/debian/lib@1?arch=arm64", false},
		{"qualifier only on key", "pkg:deb/debian/lib@1?arch=amd64", "pkg:deb/debian/lib@1", false},
		{"key qualifiers are a subset", "pkg:deb/debian/lib@1?arch=amd64", "pkg:deb/debian/lib@1?arch=amd64&distro=bookworm", true},
		{"missing second key qualifier", "pkg:deb/debian/lib@1?arch=amd64&distro=bookworm", "pkg:deb/debian/lib@1?arch=amd64", false},
		{"qualifier on versionless key", "pkg:deb/debian/lib?arch=amd64", "pkg:deb/debian/lib@9?arch=amd64", true},
		{"qualifier on versionless key differs", "pkg:deb/debian/lib?arch=amd64", "pkg:deb/debian/lib@9?arch=arm64", false},
		{"qualifiers on package", "pkg:deb/debian/lib@1", "pkg:deb/debian/lib@1?arch=amd64", true},
		{"qualifiers on package, versionless key", "pkg:deb/debian/lib", "pkg:deb/debian/lib@1?arch=amd64", true},
		{"subpath on package", "pkg:github/org/lib@1", "pkg:github/org/lib@1#src/main", true},
		{"qualifiers and subpath on package", "pkg:npm/lib@1", "pkg:npm/lib@1?a=b#c", true},
		{"qualifiers, other version", "pkg:npm/lib@1", "pkg:npm/lib@2?a=b#c", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			metadata := write(t, dir, "metadata.json",
				`{"label":"@@//lib:package_metadata","purl":"`+tc.pkgPURL+`","attributes":{}}`)
			node := sbom.NodeConfig{Label: "//lib", MetadataFile: metadata}

			c := load(t, []conclusion{{purl: tc.key, license: mitLicense}}, false)
			classifications := sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}}}
			require.NoError(t, c.Apply(&classifications))
			if tc.match {
				assert.NotEmpty(t, classifications.Dependencies.Direct[0].ConcludedLicenseFile)
			} else {
				assert.Empty(t, classifications.Dependencies.Direct[0].ConcludedLicenseFile)
			}
		})
	}
}

// The PURL may leave the version and qualifiers out, but never carries a subpath.
func TestParseConclusionTargetPURL(t *testing.T) {
	valid := []string{"pkg:npm/lib", "pkg:npm/lib@1", "pkg:maven/org.acme/lib", "pkg:maven/org.acme/lib@1",
		"pkg:npm/lib?a=b", "pkg:npm/lib@1?a=b&c=d"}
	for _, key := range valid {
		_, _, err := sbom.ParseConclusionTarget(key, "")
		assert.NoError(t, err, key)
	}
	invalid := []string{
		"pkg:npm/lib#sub", "pkg:npm/lib@1?a=b#sub", // subpath
		"npm/lib",  // scheme missing
		"pkg:lib",  // type missing
		"pkg:npm/", // name missing
	}
	for _, key := range invalid {
		_, _, err := sbom.ParseConclusionTarget(key, "")
		assert.Error(t, err, key)
	}
}

func TestConcludedLicensesDuplicateLabelsFail(t *testing.T) {
	dir := t.TempDir()
	license := write(t, dir, "license.json", mitLicense)
	data := `{"conclusions":[
		{"label":"//c:a","purl":"pkg:generic/a@1","license":"` + license + `"},
		{"label":"//c:a","purl":"pkg:generic/b@1","license":"` + license + `"}]}`
	_, err := sbom.LoadConcludedLicenses(write(t, dir, "manifest.json", data))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "//c:a is used by more than one license conclusion")
}

// Only the manifest concludes licenses: a conclusion that the graph carries is
// dropped, whether there is a manifest or not.
func TestApplyDropsConclusionsOfTheGraph(t *testing.T) {
	dir := t.TempDir()
	carried := write(t, dir, "carried.json", mitLicense)
	for name, c := range map[string]*sbom.ConcludedLicenses{
		"no manifest": nil,
		"no match":    load(t, []conclusion{{purl: "pkg:generic/other@1", license: mitLicense}}, false),
	} {
		node := pkg(t, dir, "lib", "1.0", mitLicense)
		node.ConcludedLicenseFile = carried
		root := pkg(t, dir, "root", "1.0", mitLicense)
		root.ConcludedLicenseFile = carried
		classifications := sbom.Classifications{
			RootComponent: &root,
			Dependencies:  sbom.DependencyNodes{Direct: []sbom.NodeConfig{node}},
		}
		require.NoError(t, c.Apply(&classifications), name)
		assert.Empty(t, classifications.RootComponent.ConcludedLicenseFile, name)
		assert.Empty(t, classifications.Dependencies.Direct[0].ConcludedLicenseFile, name)
	}
}

// Applying does not modify the root of the caller, and a loader can be reused
// for another SBOM: the strict match check is about each call.
func TestApplyDoesNotMutateRootAndResetsMatches(t *testing.T) {
	dir := t.TempDir()
	carried := write(t, dir, "carried.json", mitLicense)
	root := pkg(t, dir, "root", "1.0", mitLicense)
	root.ConcludedLicenseFile = carried
	lib := pkg(t, dir, "lib", "1.0", mitLicense)

	c, err := sbom.LoadConcludedLicenses(manifest(t, []conclusion{{purl: "pkg:generic/lib@1.0", license: mitLicense}}, false, true))
	require.NoError(t, err)

	first := sbom.Classifications{RootComponent: &root, Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{lib}}}
	require.NoError(t, c.Apply(&first))
	assert.Equal(t, carried, root.ConcludedLicenseFile)
	assert.Empty(t, first.RootComponent.ConcludedLicenseFile)

	second := sbom.Classifications{}
	err = c.Apply(&second)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "do not match any package")
}

// The declared license is only read when its choices have to be checked.
func TestApplyDoesNotReadDeclaredLicenseUnlessChecked(t *testing.T) {
	dir := t.TempDir()
	broken := pkg(t, dir, "broken", "1.0", `not json`)

	lenient := load(t, []conclusion{{purl: "pkg:generic/other@1", license: mitLicense}}, false)
	require.NoError(t, lenient.Apply(&sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{broken}}}))

	strict := load(t, []conclusion{{purl: "pkg:generic/other@1", license: mitLicense}}, true)
	err := strict.Apply(&sbom.Classifications{Dependencies: sbom.DependencyNodes{Direct: []sbom.NodeConfig{broken}}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reading license of //broken")
}
