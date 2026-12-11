<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares rule `ancestor`.

<a id="ancestor"></a>

## ancestor

<pre>
load("@package_metadata//attributes:ancestor.bzl", "ancestor")

ancestor(*, <a href="#ancestor-name">name</a>, <a href="#ancestor-purl">purl</a>, <a href="#ancestor-cpe">cpe</a>, <a href="#ancestor-tags">tags</a>, <a href="#ancestor-visibility">visibility</a>)
</pre>

Rule for declaring a package that this package is derived from.

Use it for a package that repackages, rebuilds or forks another one, such as
a JDK distribution built from OpenJDK, so that tools can relate the two. The
ancestor is not a dependency of the package: it is not part of its
dependency graph, and it needs no Bazel target. This is typically passed to
the `attributes` of a `package_metadata` target, including one attached from
the outside with a `package_metadata_override`, for a package that does not
declare its ancestors itself.

Several of them can be passed to the `attributes` of the same
`package_metadata` target, since this attribute sets `allow_multiple`; they
are recorded in the order they are declared.

The name and the version of the ancestor are those of its `purl`.
SBOM generators report it in CycloneDX as an entry of `pedigree.ancestors`
of the component, and in SPDX as an additional package that the package is a
`descendantOf` (`DESCENDANT_OF` in SPDX 2.3). If the package that declares
it carries a CPE, the ancestor's `cpe` is what lets a tool that matches
vulnerabilities by CPE find the CVEs of the upstream project.

Entries are assumed to be UTF-8 encoded.

Usage:

```starlark
load("@package_metadata//attributes:ancestor.bzl", "ancestor")

ancestor(
    name = "openjdk",
    purl = "pkg:generic/openjdk@21.0.8",
    cpe = ["cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*"],
)
```

Format: the `PackageAttributeInfo` of this rule has `kind`
`build.bazel.attribute.ancestor`, and its `attributes` file holds a JSON
object written without insignificant whitespace, with keys sorted. `cpe` is
omitted when unset:

```json
{
    "cpe": ["cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*"],
    "purl": "pkg:generic/openjdk@21.0.8"
}
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="ancestor-name"></a>name |  A unique name for this target.   |  none |
| <a id="ancestor-purl"></a>purl |  Required. The [PURL](https://github.com/package-url/purl-spec) of the ancestor.   |  none |
| <a id="ancestor-cpe"></a>cpe |  Optional. [CPE](https://en.wikipedia.org/wiki/Common_Platform_Enumeration) identifiers of the ancestor, each a CPE 2.2 URI or a CPE 2.3 formatted string. SBOM generators reject anything else.   |  `None` |
| <a id="ancestor-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="ancestor-visibility"></a>visibility |  The visibility of this target.   |  `None` |


