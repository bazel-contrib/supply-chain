<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares rule `component_type`.

<a id="component_type"></a>

## component_type

<pre>
load("@package_metadata//attributes:component_type.bzl", "component_type")

component_type(*, <a href="#component_type-name">name</a>, <a href="#component_type-spdx">spdx</a>, <a href="#component_type-cyclonedx">cyclonedx</a>, <a href="#component_type-tags">tags</a>, <a href="#component_type-visibility">visibility</a>)
</pre>

Rule for declaring the component type of a package or target.

This is typically passed to the `attributes` of a `package_metadata` target.

The type tells SBOM consumers what kind of thing the package is. SPDX and
CycloneDX have different vocabularies, so each is declared on its own, with
the spelling of its specification. Tools for building SBOMs report `spdx` as
the SPDX 3.0.1 `software_primaryPurpose` and the SPDX 2.3
`primaryPackagePurpose`, and `cyclonedx` as the CycloneDX
`component.type`. A format whose type is not declared gets its fallback:
CycloneDX reports `library`, because it requires a type, and the SPDX formats
report no purpose, since it is optional there.

SPDX 2.3 only has the purposes `APPLICATION`, `ARCHIVE`, `CONTAINER`,
`DEVICE`, `FILE`, `FIRMWARE`, `FRAMEWORK`, `INSTALL`, `LIBRARY`,
`OPERATING-SYSTEM`, `OTHER` and `SOURCE`: the other `spdx` types are reported
as `OTHER` in SPDX 2.3.

Usage:

```starlark
load("@package_metadata//attributes:component_type.bzl", "component_type")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

package_metadata(
    name = "package_metadata",
    attributes = [
        ":component_type",
    ],
    purl = "pkg:generic/base-os@12.1",
    visibility = ["//visibility:public"],
)

component_type(
    name = "component_type",
    cyclonedx = "operating-system",
    spdx = "operatingSystem",
)
```

Format: the `PackageAttributeInfo` of this rule has `kind`
`build.bazel.attribute.component_type`, and its `attributes` file holds a JSON
object with the declared types, written without insignificant whitespace and
with the keys sorted:

```json
{"cyclonedx":"operating-system","spdx":"operatingSystem"}
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="component_type-name"></a>name |  A unique name for this target.   |  none |
| <a id="component_type-spdx"></a>spdx |  The SPDX 3.0.1 software purpose of the component, one of `application`, `archive`, `bom`, `configuration`, `container`, `data`, `device`, `deviceDriver`, `diskImage`, `documentation`, `evidence`, `executable`, `file`, `filesystemImage`, `firmware`, `framework`, `install`, `library`, `manifest`, `model`, `module`, `operatingSystem`, `other`, `patch`, `platform`, `requirement`, `source`, `specification` or `test`.   |  `None` |
| <a id="component_type-cyclonedx"></a>cyclonedx |  The CycloneDX 1.6 type of the component, one of `application`, `framework`, `library`, `container`, `platform`, `operating-system`, `device`, `device-driver`, `firmware`, `file`, `machine-learning-model`, `data` or `cryptographic-asset`.   |  `None` |
| <a id="component_type-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="component_type-visibility"></a>visibility |  The visibility of this target.   |  `None` |


