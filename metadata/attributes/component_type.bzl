"""Declares rule `component_type`."""

load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `component_type` targets.
KIND = "build.bazel.attribute.component_type"

# The SPDX 3.0.1 `SoftwarePurpose` entries, see
# https://spdx.github.io/spdx-spec/v3.0.1/model/Software/Vocabularies/SoftwarePurpose/
SPDX_TYPES = [
    "application",
    "archive",
    "bom",
    "configuration",
    "container",
    "data",
    "device",
    "deviceDriver",
    "diskImage",
    "documentation",
    "evidence",
    "executable",
    "file",
    "filesystemImage",
    "firmware",
    "framework",
    "install",
    "library",
    "manifest",
    "model",
    "module",
    "operatingSystem",
    "other",
    "patch",
    "platform",
    "requirement",
    "source",
    "specification",
    "test",
]

# The CycloneDX 1.6 `component.type` values, see
# https://github.com/CycloneDX/specification/blob/master/schema/bom-1.6.schema.json
CYCLONEDX_TYPES = [
    "application",
    "framework",
    "library",
    "container",
    "platform",
    "operating-system",
    "device",
    "device-driver",
    "firmware",
    "file",
    "machine-learning-model",
    "data",
    "cryptographic-asset",
]

def _component_type_impl(ctx):
    output = ctx.actions.declare_file("{}.package-attribute.json".format(ctx.attr.name))
    value = {}
    if ctx.attr.spdx:
        value["spdx"] = ctx.attr.spdx
    if ctx.attr.cyclonedx:
        value["cyclonedx"] = ctx.attr.cyclonedx
    ctx.actions.write(
        output = output,
        content = json.encode(value),
    )
    return [
        DefaultInfo(
            files = depset(direct = [output]),
        ),
        PackageAttributeInfo(
            kind = KIND,
            attributes = output,
        ),
    ]

# Documentation lives on the public `component_type` macro below: Stardoc renders
# the macro, not this private rule.
_component_type = rule(
    implementation = _component_type_impl,
    attrs = {
        "spdx": attr.string(values = SPDX_TYPES),
        "cyclonedx": attr.string(values = CYCLONEDX_TYPES),
    },
)

def component_type(
        # Disallow unnamed attributes.
        *,
        # `_component_type` attributes.
        name,
        spdx = None,
        cyclonedx = None,
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Rule for declaring the component type of a package or target.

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

    Args:
      name: A unique name for this target.
      spdx: The SPDX 3.0.1 software purpose of the component, one of `application`, `archive`, `bom`, `configuration`, `container`, `data`, `device`, `deviceDriver`, `diskImage`, `documentation`, `evidence`, `executable`, `file`, `filesystemImage`, `firmware`, `framework`, `install`, `library`, `manifest`, `model`, `module`, `operatingSystem`, `other`, `patch`, `platform`, `requirement`, `source`, `specification` or `test`.
      cyclonedx: The CycloneDX 1.6 type of the component, one of `application`, `framework`, `library`, `container`, `platform`, `operating-system`, `device`, `device-driver`, `firmware`, `file`, `machine-learning-model`, `data` or `cryptographic-asset`.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """

    if not spdx and not cyclonedx:
        fail("component_type {} must declare an spdx or a cyclonedx type".format(name))

    _component_type(
        # `_component_type` attributes.
        name = name,
        spdx = spdx,
        cyclonedx = cyclonedx,

        # Common attributes.
        tags = tags,
        visibility = visibility,
        # This should be package_metadata, but we use the legacy name
        # to support bazel 7.
        applicable_licenses = [],
    )
