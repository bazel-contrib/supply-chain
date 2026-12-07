<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Common utilities for creating package metadata.

These helpers are building blocks for rule authors who need to declare
`PackageMetadataInfo` from their own rules, rather than via the
`package_metadata` rule.

<a id="package_metadata_common.create_package_metadata"></a>

## package_metadata_common.create_package_metadata

<pre>
load("@package_metadata//common:common.bzl", "package_metadata_common")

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
load("@package_metadata//common:common.bzl", "package_metadata_common")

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
load("@package_metadata//common:common.bzl", "package_metadata_common")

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


