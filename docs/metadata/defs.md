<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Public API of `@package_metadata`.

<a id="PackageAttributeInfo"></a>

## PackageAttributeInfo

<pre>
load("@package_metadata//:defs.bzl", "PackageAttributeInfo")

PackageAttributeInfo(<a href="#PackageAttributeInfo-kind">kind</a>, <a href="#PackageAttributeInfo-attributes">attributes</a>, <a href="#PackageAttributeInfo-files">files</a>, <a href="#PackageAttributeInfo-allow_multiple">allow_multiple</a>)
</pre>

Provider for declaring a single attribute of a Bazel package (e.g., the license
it is available under or the copyright notice).

Attributes are attached to a package by passing targets providing this to the
`attributes` of a `package_metadata` target. Declaring one is the extension
point for organizations that need to inject metadata beyond the attributes
provided by `@package_metadata`.

**FIELDS**

| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="PackageAttributeInfo-kind"></a>kind | The identifier of the attribute.<br><br>This should generally be in reverse DNS format (e.g., `com.example.foo`). | none |
| <a id="PackageAttributeInfo-attributes"></a>attributes | The [File](https://bazel.build/rules/lib/builtins/File) containing the attributes.<br><br>The format of this file depends on the `kind` of attribute. Please consult the documentation of the attribute (e.g., `license` documents the JSON object it writes). | none |
| <a id="PackageAttributeInfo-files"></a>files | A [depset](https://bazel.build/rules/lib/builtins/depset) of [File](https://bazel.build/rules/lib/builtins/File)s containing information about this attribute. | `[]` |
| <a id="PackageAttributeInfo-allow_multiple"></a>allow_multiple | Whether a `package_metadata` target may declare more than one attribute of this `kind`. Defaults to `False`.<br><br>If `False`, declaring two attributes of this `kind` on the same `package_metadata` fails the build. If `True`, all of them are recorded, in the order they were declared, and consumers are expected to handle a list of `attributes` files for this `kind` (e.g., a `patch` attribute declared once per patch). | `False` |


<a id="PackageMetadataInfo"></a>

## PackageMetadataInfo

<pre>
load("@package_metadata//:defs.bzl", "PackageMetadataInfo")

PackageMetadataInfo(<a href="#PackageMetadataInfo-metadata">metadata</a>, <a href="#PackageMetadataInfo-files">files</a>)
</pre>

Provider for declaring metadata about a Bazel package.

**FIELDS**

| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="PackageMetadataInfo-metadata"></a>metadata | The [File](https://bazel.build/rules/lib/builtins/File) containing metadata about the package. | none |
| <a id="PackageMetadataInfo-files"></a>files | A [depset](https://bazel.build/rules/lib/builtins/depset) of [File](https://bazel.build/rules/lib/builtins/File)s with metadata about the package, including transitive files from all attributes of the package. | `[]` |


<a id="PackageMetadataOverrideInfo"></a>

## PackageMetadataOverrideInfo

<pre>
load("@package_metadata//:defs.bzl", "PackageMetadataOverrideInfo")

PackageMetadataOverrideInfo(*, <a href="#PackageMetadataOverrideInfo-packages">packages</a>, <a href="#PackageMetadataOverrideInfo-metadata">metadata</a>)
</pre>

Defines an override for `PackageMetadataInfo` for a set of packages.

This is typically used to attach metadata to a dependency that does not declare
any itself.

**FIELDS**

| Name  | Description |
| :------------- | :------------- |
| <a id="PackageMetadataOverrideInfo-packages"></a>packages | A [PackageSpecificationInfo](https://bazel.build/rules/lib/providers/PackageSpecificationInfo) provider declaring which packages the override applies to.<br><br>This is typically created by a [package_group](https://bazel.build/rules/lib/globals/build#package_group) target. |
| <a id="PackageMetadataOverrideInfo-metadata"></a>metadata | The `PackageMetadataInfo` provider to use instead of the provider declared by package itself. |


<a id="PackageMetadataToolchainInfo"></a>

## PackageMetadataToolchainInfo

<pre>
load("@package_metadata//:defs.bzl", "PackageMetadataToolchainInfo")

PackageMetadataToolchainInfo(<a href="#PackageMetadataToolchainInfo-metadata_overrides">metadata_overrides</a>)
</pre>

Toolchain for `package_metadata`.

**FIELDS**

| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="PackageMetadataToolchainInfo-metadata_overrides"></a>metadata_overrides | A sequence of `PackageMetadataOverrideInfo` providers. | `[]` |


<a id="ProvenanceInfo"></a>

## ProvenanceInfo

<pre>
load("@package_metadata//:defs.bzl", "ProvenanceInfo")

ProvenanceInfo(<a href="#ProvenanceInfo-provenance">provenance</a>, <a href="#ProvenanceInfo-files">files</a>)
</pre>

Provider for describing provenance info.

This is typically emitted by every target in the dependency graph of an artifact
and contains the `PackageMetadataInfo`s directly attached to the target as well
as `ProvenanceInfo` from dependencies of the target and their relationship to
the current `ProvenanceInfo`.

`ProvenanceInfo` provides information about a single node in the
(configured) target graph, including outgoing edges to its direct dependencies.

**FIELDS**

| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="ProvenanceInfo-provenance"></a>provenance | The [File](https://bazel.build/rules/lib/builtins/File) containing the provenance information. | none |
| <a id="ProvenanceInfo-files"></a>files | A [depset](https://bazel.build/rules/lib/builtins/depset) of [File](https://bazel.build/rules/lib/builtins/File)s with metadata about the target, including transitive files from all dependencies. | `[]` |


<a id="package_metadata"></a>

## package_metadata

<pre>
load("@package_metadata//:defs.bzl", "package_metadata")

package_metadata(*, <a href="#package_metadata-name">name</a>, <a href="#package_metadata-purl">purl</a>, <a href="#package_metadata-attributes">attributes</a>, <a href="#package_metadata-visibility">visibility</a>, <a href="#package_metadata-tags">tags</a>)
</pre>

Rule for declaring `PackageMetadataInfo`, typically of a `bzlmod` module.

A `package_metadata` target identifies a package and where it was retrieved
from. Additional metadata (e.g., the license the package is under) is
attached by passing `attributes`.

Targets are associated with a `package_metadata` target module-wide via
`repo(default_package_metadata = ...)` in `REPO.bazel`, package-wide via
`package(default_package_metadata = ...)`, or individually via the
`package_metadata` attribute of the target.

Usage:

```starlark
load("@package_metadata//purl:purl.bzl", "purl")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

package_metadata(
    name = "package_metadata",
    attributes = [
        ":license",
    ],
    purl = purl.bazel(module_name(), module_version()),
    visibility = ["//visibility:public"],
)
```

Format: the `metadata` file of the `PackageMetadataInfo` of this rule holds
a JSON object, encoded as UTF-8 and written without insignificant whitespace
(the example below is indented for readability):

```json
{
    "attributes": {
        "build.bazel.attribute.license": "bazel-out/k8-fastbuild/bin/license.package-attribute.json"
    },
    "label": "@@//:package_metadata",
    "purl": "pkg:bazel/package_metadata"
}
```

| Field | Description |
| :---- | :---------- |
| `attributes` | The declared `attributes`, keyed by the `kind` of their `PackageAttributeInfo`. Values are the paths of the `attributes` files, relative to the execution root, or an array of such paths for kinds with `allow_multiple`. |
| `label` | The label of this `package_metadata` target. |
| `purl` | The `purl` of this target, verbatim. |

Declaring two attributes of the same `kind` on one target fails the build,
unless the `PackageAttributeInfo` sets `allow_multiple`. In that case the
value for that `kind` is a JSON array of paths, in declaration order, instead
of a single string.


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="package_metadata-name"></a>name |  A unique name for this target.   |  none |
| <a id="package_metadata-purl"></a>purl |  Required. The [PURL](https://github.com/package-url/purl-spec) uniquely identifying this package.<br><br>For Bazel modules, this is typically constructed with `purl.bazel`.   |  none |
| <a id="package_metadata-attributes"></a>attributes |  A list of `attributes` of the package (e.g., source location, license, ...).<br><br>Each element must be a target providing `PackageAttributeInfo` (e.g., a `license` target).   |  `[]` |
| <a id="package_metadata-visibility"></a>visibility |  The visibility of this target.<br><br>`package_metadata` targets are typically `//visibility:public` so that consumers of the module can read the metadata.   |  `None` |
| <a id="package_metadata-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |


<a id="package_metadata_common.create_package_metadata"></a>

## package_metadata_common.create_package_metadata

<pre>
load("@package_metadata//:defs.bzl", "package_metadata_common")

package_metadata_common.create_package_metadata(*, <a href="#package_metadata_common.create_package_metadata-actions">actions</a>, <a href="#package_metadata_common.create_package_metadata-label">label</a>, <a href="#package_metadata_common.create_package_metadata-purl">purl</a>, <a href="#package_metadata_common.create_package_metadata-attributes">attributes</a>)
</pre>

Creates a `PackageMetadataInfo` provider with JSON metadata.

This function generates a JSON file containing metadata about a Bazel package,
including its PURL (Package URL), label, and attributes. The metadata is
structured for consumption by supply chain analysis tools.

Example:

```starlark
load("@package_metadata//common:common.bzl", "package_metadata_common")
load("@package_metadata//providers:package_attribute_info.bzl", "PackageAttributeInfo")
load("@package_metadata//purl:purl.bzl", "purl")

def _my_rule_impl(ctx):
    info = package_metadata_common.create_package_metadata(
        actions = ctx.actions,
        label = ctx.label,
        purl = purl.builder().type("npm").name("my-package").version("1.0.0").build(),
        attributes = [a[PackageAttributeInfo] for a in ctx.attr.attributes],
    )
    return [info]
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="package_metadata_common.create_package_metadata-actions"></a>actions |  The [actions](https://bazel.build/rules/lib/builtins/actions) object from the rule context, used to declare and write files.   |  none |
| <a id="package_metadata_common.create_package_metadata-label"></a>label |  The [Label](https://bazel.build/rules/lib/builtins/Label) of the target being processed.   |  none |
| <a id="package_metadata_common.create_package_metadata-purl"></a>purl |  A string containing the [PURL](https://github.com/package-url/purl-spec) uniquely identifying this package (e.g., "pkg:npm/lodash@4.17.21"). Typically constructed with `purl.builder` or `purl.bazel`.   |  none |
| <a id="package_metadata_common.create_package_metadata-attributes"></a>attributes |  A list of `PackageAttributeInfo` providers representing package attributes (e.g., source location, license). Defaults to an empty list. Attributes sharing a `kind` are only allowed if their `allow_multiple` is set; they are then emitted as a list of paths, otherwise the build fails.   |  `[]` |

**RETURNS**

A `PackageMetadataInfo` provider containing the generated metadata file and
  transitive files from all attributes.


<a id="package_metadata_common.create_provenance_info"></a>

## package_metadata_common.create_provenance_info

<pre>
load("@package_metadata//:defs.bzl", "package_metadata_common")

package_metadata_common.create_provenance_info(*, <a href="#package_metadata_common.create_provenance_info-actions">actions</a>, <a href="#package_metadata_common.create_provenance_info-label">label</a>, <a href="#package_metadata_common.create_provenance_info-type">type</a>, <a href="#package_metadata_common.create_provenance_info-package_metadata">package_metadata</a>,
                                               <a href="#package_metadata_common.create_provenance_info-depends_on">depends_on</a>, <a href="#package_metadata_common.create_provenance_info-contains">contains</a>, <a href="#package_metadata_common.create_provenance_info-static_link">static_link</a>, <a href="#package_metadata_common.create_provenance_info-dynamic_link">dynamic_link</a>,
                                               <a href="#package_metadata_common.create_provenance_info-test_dependency">test_dependency</a>, <a href="#package_metadata_common.create_provenance_info-dev_dependency">dev_dependency</a>)
</pre>

Creates a `ProvenanceInfo` provider with JSON provenance.

This function generates a JSON file describing a single node in the
(configured) target graph: the target's label, the kind of component it
produces, the paths of the metadata files of all `PackageMetadataInfo`
providers that apply to it, and its outgoing edges to the `ProvenanceInfo`
of its direct dependencies. The file is written to
`<label.name>.provenance.json` and is meant to be consumed by SBOM
generators and other supply chain analysis tools.

Each edge is typed by the argument the dependency is passed in
(`depends_on`, `contains`, `static_link`, `dynamic_link`,
`test_dependency` or `dev_dependency`). The types are modelled on the
[SPDX 2.3 relationship types](https://spdx.github.io/spdx-spec/v2.3/relationships-between-SPDX-elements/).
[CycloneDX](https://cyclonedx.org/docs/1.6/json/#dependencies) has no
typed dependency edges, so SBOM generators for it may report several types
the same way. Pass each dependency in at most one of these arguments.

The generated file has the following shape:

```json
{
    "label": "@@//foo:bar",
    "type": "application",
    "package_metadata": ["path/to/foo.package-metadata.json"],
    "dependencies": [
        {"type": "static_link", "provenance": "path/to/baz.provenance.json"}
    ]
}
```

Example:

```starlark
load("@package_metadata//common:common.bzl", "package_metadata_common")
load("@package_metadata//providers:package_metadata_info.bzl", "PackageMetadataInfo")

load("@package_metadata//providers:provenance_info.bzl", "ProvenanceInfo")

def _my_rule_impl(ctx):
    info = package_metadata_common.create_provenance_info(
        actions = ctx.actions,
        label = ctx.label,
        type = "application",
        package_metadata = package_metadata_common.get_package_metadata(
            toolchain = None,
            label = ctx.label,
            package_metadata = [m[PackageMetadataInfo] for m in ctx.attr.package_metadata],
        ),
        static_link = [d[ProvenanceInfo] for d in ctx.attr.deps],
        test_dependency = [d[ProvenanceInfo] for d in ctx.attr.test_deps],
    )
    return [info]
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="package_metadata_common.create_provenance_info-actions"></a>actions |  The [actions](https://bazel.build/rules/lib/builtins/actions) object from the rule context, used to declare and write files.   |  none |
| <a id="package_metadata_common.create_provenance_info-label"></a>label |  The [Label](https://bazel.build/rules/lib/builtins/Label) of the target being described. Its name determines the name of the generated file, so at most one `ProvenanceInfo` can be created per target.   |  none |
| <a id="package_metadata_common.create_provenance_info-type"></a>type |  A string describing the kind of component the target produces. Must be one of `application`, `container`, `device`, `file`, `firmware`, `framework`, `library`, `operating-system`, `platform`, or `source`. These are the CycloneDX `component.type` values that also exist as SPDX 3.0.1 `software_primaryPurpose` values, plus `source`. Any other value fails the build.   |  none |
| <a id="package_metadata_common.create_provenance_info-package_metadata"></a>package_metadata |  A list of `PackageMetadataInfo` providers that apply to the target, typically obtained from `get_package_metadata` so that overrides are respected. Defaults to an empty list.   |  `[]` |
| <a id="package_metadata_common.create_provenance_info-depends_on"></a>depends_on |  A list of `ProvenanceInfo` providers of dependencies the target depends on in a way not covered by a more specific argument. Defaults to an empty list.   |  `[]` |
| <a id="package_metadata_common.create_provenance_info-contains"></a>contains |  A list of `ProvenanceInfo` providers of dependencies that are included in the target's output, e.g. files packaged into an archive or container image. Defaults to an empty list.   |  `[]` |
| <a id="package_metadata_common.create_provenance_info-static_link"></a>static_link |  A list of `ProvenanceInfo` providers of dependencies that are statically linked into the target. Defaults to an empty list.   |  `[]` |
| <a id="package_metadata_common.create_provenance_info-dynamic_link"></a>dynamic_link |  A list of `ProvenanceInfo` providers of dependencies the target links against dynamically, i.e. that must be available at runtime. Defaults to an empty list.   |  `[]` |
| <a id="package_metadata_common.create_provenance_info-test_dependency"></a>test_dependency |  A list of `ProvenanceInfo` providers of dependencies that are only needed to test the target. Defaults to an empty list.   |  `[]` |
| <a id="package_metadata_common.create_provenance_info-dev_dependency"></a>dev_dependency |  A list of `ProvenanceInfo` providers of dependencies that are only needed during development or to build the target (e.g. tools or compilers) and are not part of its output. Defaults to an empty list.   |  `[]` |

**RETURNS**

A `ProvenanceInfo` provider containing the generated provenance file
  and the transitive files of all `package_metadata` and all
  dependencies.


<a id="package_metadata_common.get_package_metadata"></a>

## package_metadata_common.get_package_metadata

<pre>
load("@package_metadata//:defs.bzl", "package_metadata_common")

package_metadata_common.get_package_metadata(*, <a href="#package_metadata_common.get_package_metadata-toolchain">toolchain</a>, <a href="#package_metadata_common.get_package_metadata-label">label</a>, <a href="#package_metadata_common.get_package_metadata-package_metadata">package_metadata</a>)
</pre>

Returns the `PackageMetadataInfo` providers that apply to a target.

Metadata declared by a target (usually via its `package_metadata` attribute)
can be overridden by the consumer of a module, e.g., to attach metadata to a
dependency that does not declare any itself. Such overrides are registered as
`PackageMetadataOverrideInfo` providers on the `package_metadata` toolchain,
each of them declaring the set of packages it applies to.

This function resolves both sources into the metadata to use for `label`: if
any override on `toolchain` matches `label`, the metadata of all matching
overrides is returned and the metadata declared by the target itself is
ignored. Otherwise, `package_metadata` is returned unchanged.

Example:

```starlark
load("@package_metadata//common:common.bzl", "package_metadata_common")
load("@package_metadata//providers:package_metadata_info.bzl", "PackageMetadataInfo")

_TOOLCHAIN_TYPE = "@package_metadata//toolchains:toolchain_type"

def _my_rule_impl(ctx):
    metadata = package_metadata_common.get_package_metadata(
        toolchain = ctx.toolchains[_TOOLCHAIN_TYPE],
        label = ctx.label,
        package_metadata = [m[PackageMetadataInfo] for m in ctx.attr.package_metadata],
    )
    # ...

my_rule = rule(
    implementation = _my_rule_impl,
    attrs = {
        "package_metadata": attr.label_list(
            providers = [PackageMetadataInfo],
        ),
    },
    toolchains = [
        config_common.toolchain_type(_TOOLCHAIN_TYPE, mandatory = False),
    ],
)
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="package_metadata_common.get_package_metadata-toolchain"></a>toolchain |  The resolved `package_metadata` [toolchain](https://bazel.build/extending/toolchains), whose `package_metadata` field is a `PackageMetadataToolchainInfo` provider declaring the registered overrides. May be `None` if the toolchain is optional and was not resolved, in which case no overrides are applied.   |  none |
| <a id="package_metadata_common.get_package_metadata-label"></a>label |  The [Label](https://bazel.build/rules/lib/builtins/Label) of the target to look up metadata for. It is matched against the packages each override applies to.   |  none |
| <a id="package_metadata_common.get_package_metadata-package_metadata"></a>package_metadata |  A list of `PackageMetadataInfo` providers declared by the target itself, used if no override applies to `label`.   |  none |

**RETURNS**

A list of `PackageMetadataInfo` providers: the metadata of all overrides
  matching `label`, or `package_metadata` if there is no such override.


<a id="package_metadata_toolchain"></a>

## package_metadata_toolchain

<pre>
load("@package_metadata//:defs.bzl", "package_metadata_toolchain")

package_metadata_toolchain(*, <a href="#package_metadata_toolchain-name">name</a>, <a href="#package_metadata_toolchain-overrides">overrides</a>, <a href="#package_metadata_toolchain-visibility">visibility</a>, <a href="#package_metadata_toolchain-tags">tags</a>)
</pre>

Rule for declaring the `package_metadata` toolchain.

The toolchain carries the consumer-side configuration of
`package_metadata`: the `PackageMetadataOverrideInfo` providers of all
`overrides` that the consumer of a module wants to apply to the build.

Consumers do not read the toolchain directly. They declare it, register it
with `register_toolchains`, and rule implementations resolve the metadata of
a target with `package_metadata_common.get_package_metadata`, which consults
the registered `overrides` before falling back to the metadata a target
declares itself.

Usage:

```starlark
# metadata/overrides/BUILD.bazel
load("@package_metadata_extensions//rules:package_metadata_override.bzl", "package_metadata_override")

package_metadata_override(
    name = "legacy_dep_metadata",
    metadata = ":legacy_dep_package_metadata",
    targets = ["@legacy_dep//..."],
    visibility = ["//metadata:__pkg__"],
)
```

```starlark
# metadata/BUILD.bazel
load("@package_metadata//rules:package_metadata_toolchain.bzl", "package_metadata_toolchain")

package_metadata_toolchain(
    name = "package_metadata_toolchain",
    overrides = [
        "//metadata/overrides:legacy_dep_metadata",
    ],
)

toolchain(
    name = "toolchain",
    toolchain = ":package_metadata_toolchain",
    toolchain_type = "@package_metadata//toolchains:toolchain_type",
)
```

```starlark
# MODULE.bazel
register_toolchains("//metadata:toolchain")
```

The target provides `PackageMetadataToolchainInfo` as well as
[ToolchainInfo](https://bazel.build/rules/lib/providers/ToolchainInfo) with
the same provider in its `package_metadata` field, so it is usable both as
the `toolchain` of a
[toolchain](https://bazel.build/reference/be/platforms-and-toolchains#toolchain)
target and as a plain dependency.

Since the overrides of a build are a property of the build and not of the
configuration, this target is non-configurable: `overrides` does not accept
`select`.

Overrides are additive: if more than one override matches a target, the
metadata of all matching overrides applies to it, in the order they are
listed in `overrides`, and replaces the metadata the target declares itself.
No override takes precedence over another. For example, given

```starlark
package_metadata_override(
    name = "default",
    metadata = ":some_dep_package_metadata",
    targets = ["@some_dep//..."],
)

package_metadata_override(
    name = "single",
    metadata = ":unencumbered_lib_package_metadata",
    targets = ["@some_dep//lib:unencumbered_lib"],
)

package_metadata_toolchain(
    name = "package_metadata_toolchain",
    overrides = [":default", ":single"],
)
```

`@some_dep//lib:unencumbered_lib` has the metadata of both `:default` and
`:single`. To apply only `:single` to it, exclude it from `:default` with a
negative pattern:

```starlark
package_metadata_override(
    name = "default",
    metadata = ":some_dep_package_metadata",
    targets = [
        "@some_dep//...",
        "-@some_dep//lib:unencumbered_lib",
    ],
)
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="package_metadata_toolchain-name"></a>name |  A unique name for this target.   |  none |
| <a id="package_metadata_toolchain-overrides"></a>overrides |  A list of overrides to apply to the build.<br><br>Each element must be a target providing `PackageMetadataOverrideInfo` (e.g., a `package_metadata_override` target), declaring the metadata to use and the packages it applies to.<br><br>Overrides are additive: if more than one override matches a target, the metadata of all matching overrides applies to it, in the order they are listed here. See above for an example.<br><br>An empty list declares a toolchain that applies no overrides, i.e., all targets keep the metadata they declare themselves.   |  `[]` |
| <a id="package_metadata_toolchain-visibility"></a>visibility |  The visibility of this target.<br><br>Registering a toolchain does not require it to be visible to the packages it affects, so this is typically left at its default.   |  `None` |
| <a id="package_metadata_toolchain-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |


<a id="purl.bazel"></a>

## purl.bazel

<pre>
load("@package_metadata//:defs.bzl", "purl")

purl.bazel(<a href="#purl.bazel-name">name</a>, <a href="#purl.bazel-version">version</a>, <a href="#purl.bazel-registry">registry</a>)
</pre>

Defines a `purl` for a Bazel module.

This is typically used to construct `purl` for `package_metadata` targets in
Bazel modules.

This is **NOT** supported in `WORKSPACE` mode.

Example:

```starlark
load("@package_metadata//purl:purl.bzl", "purl")

package_metadata(
    name = "package_metadata",
    purl = purl.bazel(module_name(), module_version()),
    attributes = [
        # ...
    ],
    visibility = ["//visibility:public"],
)
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="purl.bazel-name"></a>name |  The name of the Bazel module. Typically [module_name()](https://bazel.build/rules/lib/globals/build#module_name).   |  none |
| <a id="purl.bazel-version"></a>version |  The version of the Bazel module. Typically [module_version()](https://bazel.build/rules/lib/globals/build#module_version). May be empty or `None`.   |  none |
| <a id="purl.bazel-registry"></a>registry |  The URL of the registry that hosts the Bazel module. Defaults to https://bcr.bazel.build.   |  `"https://bcr.bazel.build"` |

**RETURNS**

The `purl` for the Bazel module (e.g. `pkg:bazel/foo` or
  `pkg:bazel/bar@1.2.3`).


<a id="purl.builder"></a>

## purl.builder

<pre>
load("@package_metadata//:defs.bzl", "purl")

purl.builder()
</pre>

Creates a fluent builder for constructing Package URLs (PURLs).

The builder provides a chainable interface for constructing PURLs according to
the [Package URL specification](https://github.com/package-url/purl-spec).

The `type` and `name` fields are required. All components are validated and
normalized according to the PURL spec. Components are automatically percent-encoded
where necessary, and qualifiers are sorted lexicographically in the output.

For a list of supported PURL types and their specifications, see:
https://github.com/package-url/purl-spec/blob/main/purl-types-index.json

Example - Simple PURL:

```starlark
load("@package_metadata//purl:purl.bzl", "purl")

my_purl = (purl.builder()
    .type("npm")
    .name("foobar")
    .version("12.3.1")
    .build())
# Result: pkg:npm/foobar@12.3.1
```

Example - Maven with namespace and qualifiers:

```starlark
load("@package_metadata//purl:purl.bzl", "purl")

my_purl = (purl.builder()
    .type("maven")
    .namespace("org.apache.xmlgraphics")
    .name("batik-anim")
    .version("1.9.1")
    .add_qualifier("classifier", "sources")
    .add_qualifier("repository_url", "https://repo.spring.io/release")
    .build())
# Result: pkg:maven/org.apache.xmlgraphics/batik-anim@1.9.1?classifier=sources&repository_url=https:%2F%2Frepo.spring.io%2Frelease
```

Example - Golang with namespace and subpath:

```starlark
load("@package_metadata//purl:purl.bzl", "purl")

my_purl = (purl.builder()
    .type("golang")
    .namespace("google.golang.org")
    .name("genproto")
    .version("abcdedf")
    .subpath("googleapis/api/annotations")
    .build())
# Result: pkg:golang/google.golang.org/genproto@abcdedf#googleapis/api/annotations
```



**RETURNS**

A builder object with chainable methods:

  - `type(type_name)`: Sets the package type (required). Must be lowercase ASCII.
  - `namespace(namespace)`: Sets the namespace (optional). String with segments separated by '/'.
  - `name(name)`: Sets the package name (required).
  - `version(version)`: Sets the package version (optional).
  - `add_qualifier(name, value)`: Adds a qualifier (optional, repeatable).
    Key must start with ASCII letter and contain only lowercase letters,
    numbers, '.', '-', '_'.
  - `subpath(subpath)`: Sets the subpath (optional). String with segments separated by '/'.
  - `disable_checks()`: Disables validation and normalization of the PURL.
  - `build()`: Validates, normalizes, and constructs the final PURL string.
    Performs both general and type-specific validation and normalization.
    Fails if validation errors occur.


<a id="purl.parse"></a>

## purl.parse

<pre>
load("@package_metadata//:defs.bzl", "purl")

purl.parse(<a href="#purl.parse-value">value</a>)
</pre>

Parses a PURL string into normalized components.

The parsing flow implements ECMA-427 1st edition, December 2025,
§5.6 "Rules for each PURL component".

See https://ecma-international.org/wp-content/uploads/ECMA-427_1st_edition_december_2025.pdf

It parses the components in reverse order of their appearance in the PURL
string: parsing right to left avoids ambiguity between the separators of the
components.


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="purl.parse-value"></a>value |  The PURL string to parse.   |  none |

**RETURNS**

A tuple of (purl_components, error). On success, error is `None` and
  `purl_components` is a [dict](https://bazel.build/rules/lib/core/dict)
  with the normalized, percent-decoded components of the PURL:

  - `type`: The package type (e.g., `npm`). Always present.
  - `namespace`: The namespace, with segments joined by '/' (e.g.,
    `org.apache.xmlgraphics`), or `None`.
  - `name`: The package name. Always present.
  - `version`: The version (e.g., `1.9.1`), or `None`.
  - `qualifiers`: A dict of qualifier key-value pairs, or `None`.
  - `subpath`: The subpath, with segments joined by '/' (e.g.,
    `googleapis/api/annotations`), or `None`.

  On failure, `purl_components` is `None` and `error` is a message
  describing why `value` is not a valid PURL.


