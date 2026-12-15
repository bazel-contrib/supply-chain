package provenance

// DependencyType describes how a Bazel target relates to one of its
// dependencies, i.e. the kind of an edge in the configured target graph.
//
// The values are modelled on the [SPDX 2.3 relationship types] (e.g.
// `DEPENDS_ON`, `STATIC_LINK`, `TEST_DEPENDENCY_OF`).
//
// [CycloneDX] has no typed dependency edges, so the distinction is partly
// lost when generating a CycloneDX SBOM. The closest equivalents are:
//
//   - [DependencyTypeDependsOn], [DependencyTypeStaticLink] and
//     [DependencyTypeDynamicLink]: an entry in the [dependencies] graph
//     (`dependsOn`).
//   - [DependencyTypeContains]: a nested component in the containing
//     component's [components] (an assembly).
//   - [DependencyTypeTestDepdendecy] and [DependencyTypeDevDependency]: a
//     dependency whose component has [scope] `excluded`, i.e. one that is not
//     needed at runtime.
//
// [SPDX 2.3 relationship types]: https://spdx.github.io/spdx-spec/v2.3/relationships-between-SPDX-elements/
// [CycloneDX]: https://cyclonedx.org/docs/1.6/json/
// [dependencies]: https://cyclonedx.org/docs/1.6/json/#dependencies
// [components]: https://cyclonedx.org/docs/1.6/json/#components_items_components
// [scope]: https://cyclonedx.org/docs/1.6/json/#components_items_scope
type DependencyType string

const (
	// DependencyTypeDependsOn is a generic dependency. Use it when none of the
	// more specific types apply.
	DependencyTypeDependsOn DependencyType = "depends_on"

	// DependencyTypeContains means the dependency is included in the
	// target's output, e.g. a file packaged into an archive or container
	// image.
	DependencyTypeContains DependencyType = "contains"

	// DependencyTypeStaticLink means the dependency is statically linked into
	// the target.
	DependencyTypeStaticLink DependencyType = "static_link"

	// DependencyTypeDynamicLink means the target links against the dependency
	// dynamically, so the dependency must be available at runtime.
	DependencyTypeDynamicLink DependencyType = "dynamic_link"

	// DependencyTypeTestDepdendecy means the dependency is only needed to test
	// the target.
	DependencyTypeTestDepdendecy DependencyType = "test_dependency"

	// DependencyTypeDevDependency means the dependency is only needed during
	// development or to build the target (e.g. a tool or compiler), and is not
	// part of the target's output.
	DependencyTypeDevDependency DependencyType = "dev_dependency"
)
