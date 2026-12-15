package provenance_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/provenance"
)

// testdata is the directory with the test data, relative to the module root.
// Paths inside the files are relative to the module root as well.
const testdata = "provenance/testdata"

// root is the provenance of the top-level target in testdata. See
// testdata/README.md for the shape of the graph.
const root = testdata + "/image.provenance.json"

// chdirModuleRoot changes the working directory to the module root for the
// duration of the test, so that the paths in testdata resolve.
//
// `bazel test` already runs from the module root (see `rundir` in BUILD),
// while `go test` runs from the package directory.
func chdirModuleRoot(t *testing.T) {
	t.Helper()

	if _, err := os.Stat(testdata); err == nil {
		return
	}
	if _, err := os.Stat(filepath.Join("..", testdata)); err == nil {
		t.Chdir("..")
		return
	}
	t.Fatalf("cannot find %s; is it in the test's data?", testdata)
}

// visit reads everything Traverse exposes about p so that broken references
// anywhere in the graph surface as errors.
func visit(p provenance.ProvenanceInfo) error {
	_, err := p.GetPackageMetadata()
	return err
}

func TestIntegrationTraverse(t *testing.T) {
	chdirModuleRoot(t)

	p, err := provenance.ReadProvenanceInfoFromFile(root)
	require.NoError(t, err)

	var visited []string
	err = provenance.Traverse(p, func(p provenance.ProvenanceInfo) error {
		visited = append(visited, p.GetLabel().String())
		return visit(p)
	})
	require.NoError(t, err)

	assert.Equal(t, []string{
		"@@gazelle++go_deps+in_gopkg_yaml_v3//:yaml_v3",
		"@@//pkg/config:defaults",
		"@@//pkg/config:config",
		"@@gazelle++go_deps+com_github_google_uuid//:uuid",
		"@@gazelle++go_deps+com_github_stretchr_testify//assert:assert",
		"@@//pkg/server:server",
		"@@zlib+//:zlib",
		"@@rules_go++go_sdk+go_sdk//:go",
		"@@//cmd/app:app",
		"@@//cmd/app:image",
	}, visited)
}

func TestIntegrationTraverseReachesAllFiles(t *testing.T) {
	chdirModuleRoot(t)

	files, err := filepath.Glob(testdata + "/*.provenance.json")
	require.NoError(t, err)
	require.NotEmpty(t, files, "testdata is missing; is it in the test's data?")

	want := map[string]bool{}
	for _, file := range files {
		p, err := provenance.ReadProvenanceInfoFromFile(file)
		require.NoError(t, err, file)
		want[p.GetLabel().String()] = true
	}

	p, err := provenance.ReadProvenanceInfoFromFile(root)
	require.NoError(t, err)

	got := map[string]bool{}
	require.NoError(t, provenance.Traverse(p, func(p provenance.ProvenanceInfo) error {
		got[p.GetLabel().String()] = true
		return nil
	}))

	assert.Equal(t, want, got, "every provenance file in testdata is reachable from %s", root)
}

func TestIntegrationTraverseFromEveryNode(t *testing.T) {
	chdirModuleRoot(t)

	files, err := filepath.Glob(testdata + "/*.provenance.json")
	require.NoError(t, err)
	require.NotEmpty(t, files, "testdata is missing; is it in the test's data?")

	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			p, err := provenance.ReadProvenanceInfoFromFile(file)
			require.NoError(t, err)

			n := 0
			err = provenance.Traverse(p, func(p provenance.ProvenanceInfo) error {
				n++
				return visit(p)
			})
			require.NoError(t, err)
			assert.Positive(t, n, "the root itself is always visited")
		})
	}
}
