"""Declares rule `ancestor`."""

load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `ancestor` targets.
KIND = "build.bazel.attribute.ancestor"

def _ancestor_impl(ctx):
    value = {"purl": ctx.attr.purl}
    if ctx.attr.cpe:
        value["cpe"] = ctx.attr.cpe

    output = ctx.actions.declare_file("{}.package-attribute.json".format(ctx.attr.name))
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
            allow_multiple = True,
        ),
    ]

# Documentation lives on the public `ancestor` macro below: Stardoc renders the
# macro, not this private rule.
_ancestor = rule(
    implementation = _ancestor_impl,
    attrs = {
        "purl": attr.string(
            mandatory = True,
        ),
        "cpe": attr.string_list(),
    },
)

def ancestor(
        # Disallow unnamed attributes.
        *,
        # `_ancestor` attributes.
        name,
        purl,
        cpe = None,
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Rule for declaring a package that this package is derived from.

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

    Args:
      name: A unique name for this target.
      purl: Required. The [PURL](https://github.com/package-url/purl-spec) of
        the ancestor.
      cpe: Optional. [CPE](https://en.wikipedia.org/wiki/Common_Platform_Enumeration)
        identifiers of the ancestor, each a CPE 2.2 URI or a CPE 2.3 formatted
        string. SBOM generators reject anything else.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """

    _ancestor(
        # `_ancestor` attributes.
        name = name,
        purl = purl,
        cpe = cpe,

        # Common attributes.
        tags = tags,
        visibility = visibility,
        # This should be package_metadata, but we use the legacy name
        # to support bazel 7.
        applicable_licenses = [],
    )
