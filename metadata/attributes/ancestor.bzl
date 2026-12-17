"""Declares rule `ancestor`."""

load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")
load("//providers:package_metadata_info.bzl", "PackageMetadataInfo")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `ancestor` targets.
KIND = "build.bazel.attribute.ancestor"

def _ancestor_impl(ctx):
    info = ctx.attr.ancestor_metadata[PackageMetadataInfo]

    output = ctx.actions.declare_file("{}.package-attribute.json".format(ctx.attr.name))
    ctx.actions.write(
        output = output,
        content = json.encode({"package_metadata": info.metadata.path}),
    )
    return [
        DefaultInfo(
            files = depset(direct = [output]),
        ),
        PackageAttributeInfo(
            kind = KIND,
            attributes = output,
            # The metadata of the ancestor, and the files of its attributes,
            # have to be available wherever the attribute is read.
            files = [info.files],
            allow_multiple = True,
        ),
    ]

# Documentation lives on the public `ancestor` macro below: Stardoc renders the
# macro, not this private rule.
_ancestor = rule(
    implementation = _ancestor_impl,
    attrs = {
        "ancestor_metadata": attr.label(
            mandatory = True,
            providers = [PackageMetadataInfo],
        ),
    },
)

def ancestor(
        # Disallow unnamed attributes.
        *,
        # `_ancestor` attributes.
        name,
        package_metadata,
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Rule for declaring a package that this package is derived from.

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

    Args:
      name: A unique name for this target.
      package_metadata: Required. A `package_metadata` target describing the
        ancestor.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """

    _ancestor(
        # `_ancestor` attributes.
        name = name,
        ancestor_metadata = package_metadata,

        # Common attributes.
        tags = tags,
        visibility = visibility,
        # This should be package_metadata, but we use the legacy name
        # to support bazel 7.
        applicable_licenses = [],
    )
