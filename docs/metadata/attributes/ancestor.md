<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares rule `ancestor`.

<a id="ancestor"></a>

## ancestor

<pre>
load("@package_metadata//attributes:ancestor.bzl", "ancestor")

ancestor(*, <a href="#ancestor-name">name</a>, <a href="#ancestor-package_metadata">package_metadata</a>, <a href="#ancestor-tags">tags</a>, <a href="#ancestor-visibility">visibility</a>)
</pre>

Rule for declaring a package that this package is derived from.

Use it for a package that repackages, rebuilds or forks another one, such as
a JDK distribution built from OpenJDK, so that tools can relate the two. The
ancestor is not a dependency of the package: it is not part of its
dependency graph, and it needs no Bazel target besides its `package_metadata`.
This is typically passed to the `attributes` of a `package_metadata` target.

The ancestor is described by a `package_metadata` target of its own, so it
can carry every attribute a package can: its `purl` gives its name and
version, and attributes such as `cpe`, `supplier` or `originator` describe
it. Several of them can be passed to the `attributes` of the same
`package_metadata` target, since this attribute sets `allow_multiple`; they
are recorded in the order they are declared.

SBOM generators report it in CycloneDX as an entry of `pedigree.ancestors`
of the component, and in SPDX as an additional package that the package is a
`descendantOf` (`DESCENDANT_OF` in SPDX 2.3). They report the `purl`, `cpe`,
`supplier` and `originator` of the ancestor. If the package that declares
it carries a CPE, the ancestor's `cpe` is what lets a tool that matches
vulnerabilities by CPE find the CVEs of the upstream project.

Usage:

```starlark
load("@package_metadata//attributes:ancestor.bzl", "ancestor")
load("@package_metadata//attributes:cpe.bzl", "cpe")
load("@package_metadata//attributes:originator.bzl", "originator")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

cpe(
    name = "openjdk_cpe",
    identifiers = ["cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*"],
)

originator(
    name = "openjdk_originator",
    entity_name = "OpenJDK Community",
)

package_metadata(
    name = "openjdk_metadata",
    purl = "pkg:generic/openjdk@21.0.8",
    attributes = [
        ":openjdk_cpe",
        ":openjdk_originator",
    ],
)

ancestor(
    name = "openjdk",
    package_metadata = ":openjdk_metadata",
)
```

Format: the `PackageAttributeInfo` of this rule has `kind`
`build.bazel.attribute.ancestor`, and its `attributes` file holds a JSON
object written without insignificant whitespace, whose only key is the path
of the `metadata` file of the ancestor's `package_metadata`, relative to the
execution root. The `PackageAttributeInfo` carries the files of that
`package_metadata`, so the path can be read wherever the attribute is:

```json
{
    "package_metadata": "bazel-out/k8-fastbuild/bin/openjdk_metadata.package-metadata.json"
}
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="ancestor-name"></a>name |  A unique name for this target.   |  none |
| <a id="ancestor-package_metadata"></a>package_metadata |  Required. A `package_metadata` target describing the ancestor.   |  none |
| <a id="ancestor-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="ancestor-visibility"></a>visibility |  The visibility of this target.   |  `None` |


