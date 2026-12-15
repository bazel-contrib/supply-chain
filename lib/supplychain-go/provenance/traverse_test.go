package provenance

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// graph builds provenance files for a dependency graph in a temporary
// directory. Nodes are named by their target name; their labels are
// `@//:<name>`.
type graph struct {
	t   *testing.T
	dir string
}

func newGraph(t *testing.T) *graph {
	t.Helper()
	return &graph{t: t, dir: t.TempDir()}
}

// path returns the path of the provenance file of node name.
func (g *graph) path(name string) string {
	return filepath.Join(g.dir, name+".provenance.json")
}

// node writes the provenance file of node name with depends_on edges to deps
// and returns its path. deps do not need to exist yet.
func (g *graph) node(name string, deps ...string) string {
	g.t.Helper()

	dependencies := make([]map[string]string, 0, len(deps))
	for _, dep := range deps {
		dependencies = append(dependencies, map[string]string{
			"type": string(DependencyTypeDependsOn),
			"path": g.path(dep),
		})
	}

	data, err := json.Marshal(map[string]any{
		"label":            "@//:" + name,
		"type":             ComponentTypeLibrary,
		"package_metadata": []string{},
		"dependencies":     dependencies,
	})
	require.NoError(g.t, err)

	path := g.path(name)
	require.NoError(g.t, os.WriteFile(path, data, 0o644))
	return path
}

// read reads the provenance file of node name.
func (g *graph) read(name string) ProvenanceInfo {
	g.t.Helper()

	p, err := ReadProvenanceInfoFromFile(g.path(name))
	require.NoError(g.t, err)
	return p
}

// traverse traverses the graph from root and returns the labels in visit
// order.
func traverse(t *testing.T, root ProvenanceInfo) ([]string, error) {
	t.Helper()

	var visited []string
	err := Traverse(root, func(p ProvenanceInfo) error {
		visited = append(visited, p.GetLabel().String())
		return nil
	})
	return visited, err
}

func TestTraverseSingleNode(t *testing.T) {
	g := newGraph(t)
	g.node("a")

	visited, err := traverse(t, g.read("a"))
	require.NoError(t, err)
	assert.Equal(t, []string{"@//:a"}, visited)
}

func TestTraverseChain(t *testing.T) {
	g := newGraph(t)
	g.node("c")
	g.node("b", "c")
	g.node("a", "b")

	visited, err := traverse(t, g.read("a"))
	require.NoError(t, err)
	assert.Equal(t, []string{"@//:c", "@//:b", "@//:a"}, visited)
}

func TestTraverseDependencyOrder(t *testing.T) {
	g := newGraph(t)
	g.node("b")
	g.node("c")
	g.node("d")
	g.node("a", "c", "b", "d")

	visited, err := traverse(t, g.read("a"))
	require.NoError(t, err)
	assert.Equal(t, []string{"@//:c", "@//:b", "@//:d", "@//:a"}, visited)
}

func TestTraverseDiamondVisitsSharedDependencyOnce(t *testing.T) {
	//     a
	//    / \
	//   b   c
	//    \ /
	//     d
	g := newGraph(t)
	g.node("d")
	g.node("b", "d")
	g.node("c", "d")
	g.node("a", "b", "c")

	visited, err := traverse(t, g.read("a"))
	require.NoError(t, err)
	assert.Equal(t, []string{"@//:d", "@//:b", "@//:c", "@//:a"}, visited)
}

func TestTraversePostOrder(t *testing.T) {
	// A larger graph with shared dependencies at multiple levels.
	deps := map[string][]string{
		"a": {"b", "c", "d"},
		"b": {"e", "f"},
		"c": {"f", "g"},
		"d": {"g", "e"},
		"e": {"h"},
		"f": {"h", "i"},
		"g": {"i"},
		"h": {},
		"i": {},
	}

	g := newGraph(t)
	for name, d := range deps {
		g.node(name, d...)
	}

	position := map[string]int{}
	err := Traverse(g.read("a"), func(p ProvenanceInfo) error {
		label := p.GetLabel().String()
		_, seen := position[label]
		assert.False(t, seen, "%s visited more than once", label)
		position[label] = len(position)
		return nil
	})
	require.NoError(t, err)

	require.Len(t, position, len(deps), "every node is visited")
	for name, d := range deps {
		for _, dep := range d {
			assert.Less(t, position["@//:"+dep], position["@//:"+name], "%s visited before its dependency %s", name, dep)
		}
	}
	assert.Equal(t, len(deps)-1, position["@//:a"], "root is visited last")
}

func TestTraverseOnlyReachableNodes(t *testing.T) {
	g := newGraph(t)
	g.node("c")
	g.node("b")
	g.node("a", "b")

	visited, err := traverse(t, g.read("a"))
	require.NoError(t, err)
	assert.Equal(t, []string{"@//:b", "@//:a"}, visited)
}

func TestTraverseDeepChain(t *testing.T) {
	// Deep enough that the stack is reallocated many times while frames are
	// being modified in place.
	const depth = 2000

	g := newGraph(t)
	g.node("n0")
	for i := 1; i < depth; i++ {
		g.node(nodeName(i), nodeName(i-1))
	}

	visited, err := traverse(t, g.read(nodeName(depth-1)))
	require.NoError(t, err)
	require.Len(t, visited, depth)
	assert.Equal(t, "@//:n0", visited[0])
	assert.Equal(t, "@//:"+nodeName(depth-1), visited[depth-1])
}

func nodeName(i int) string {
	return "n" + strconv.Itoa(i)
}

func TestTraverseCallbackError(t *testing.T) {
	g := newGraph(t)
	g.node("c")
	g.node("b")
	g.node("a", "b", "c")

	errStop := errors.New("stop")
	var visited []string
	err := Traverse(g.read("a"), func(p ProvenanceInfo) error {
		visited = append(visited, p.GetLabel().String())
		if p.GetLabel().String() == "@//:b" {
			return errStop
		}
		return nil
	})

	assert.Same(t, errStop, err, "errors from f are returned unchanged")
	assert.Equal(t, []string{"@//:b"}, visited, "traversal stops at the first error")
}

func TestTraverseMissingDependency(t *testing.T) {
	g := newGraph(t)
	g.node("a", "missing")

	visited, err := traverse(t, g.read("a"))
	assert.ErrorIs(t, err, os.ErrNotExist)
	assert.Contains(t, err.Error(), "@//:a")
	assert.Empty(t, visited, "nodes with unreadable dependencies are not visited")
}

func TestTraverseInvalidDependency(t *testing.T) {
	g := newGraph(t)
	require.NoError(t, os.WriteFile(g.path("b"), []byte("not json"), 0o644))
	g.node("a", "b")

	visited, err := traverse(t, g.read("a"))
	assert.Error(t, err)
	assert.Empty(t, visited)
}

func TestTraverseCycle(t *testing.T) {
	g := newGraph(t)
	g.node("a", "b")
	g.node("b", "c")
	g.node("c", "a")

	visited, err := traverse(t, g.read("a"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cycle")
	assert.Empty(t, visited)
}

func TestTraverseSelfLoop(t *testing.T) {
	g := newGraph(t)
	g.node("a", "a")

	visited, err := traverse(t, g.read("a"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cycle")
	assert.Empty(t, visited)
}

func TestTraverseCycleBelowSharedDependency(t *testing.T) {
	// The cycle is only reachable through the second dependency, after a
	// shared node has already been visited.
	g := newGraph(t)
	g.node("d")
	g.node("b", "d")
	g.node("c", "d", "e")
	g.node("e", "c")
	g.node("a", "b", "c")

	visited, err := traverse(t, g.read("a"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cycle")
	assert.Equal(t, []string{"@//:d", "@//:b"}, visited)
}
