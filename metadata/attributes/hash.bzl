"""Declares rule `hash`."""

load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `hash` targets.
KIND = "build.bazel.attribute.hash"

_HEX_DIGITS = "0123456789abcdef"

def _hash_impl(ctx):
    if not ctx.attr.digests:
        fail("digests must contain at least one entry")

    digests = {}
    for algorithm, digest in ctx.attr.digests.items():
        if not algorithm:
            fail("an algorithm must not be empty")
        if algorithm != algorithm.lower():
            fail("algorithm {} must be lowercase, e.g. sha256".format(repr(algorithm)))
        if not digest:
            fail("the {} digest must not be empty".format(algorithm))
        for char in digest.lower().elems():
            if char not in _HEX_DIGITS:
                fail("the {} digest {} is not hexadecimal".format(algorithm, repr(digest)))
        if len(digest) % 2 != 0:
            fail("the {} digest {} has an odd number of hexadecimal digits".format(algorithm, repr(digest)))
        digests[algorithm] = digest.lower()

    output = ctx.actions.declare_file("{}.package-attribute.json".format(ctx.attr.name))
    ctx.actions.write(
        output = output,
        content = json.encode(digests),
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

# Documentation lives on the public `hash` macro below: Stardoc renders the
# macro, not this private rule.
_hash = rule(
    implementation = _hash_impl,
    attrs = {
        "digests": attr.string_dict(
            mandatory = True,
        ),
    },
)

def hash(
        # Disallow unnamed attributes.
        *,
        # `_hash` attributes.
        name,
        digests,
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Rule for declaring the hashes of a package or target.

    This is typically passed to the `attributes` of a `package_metadata` target.
    A package has a single digest per algorithm, so the target takes a map of
    algorithm to digest, and a `package_metadata` accepts one `hash` target.

    Each algorithm is spelled as in the `HashAlgorithm` vocabulary of
    [SPDX 3.0.1](https://spdx.github.io/spdx-spec/v3.0.1/model/Core/Vocabularies/HashAlgorithm/):
    lowercase, with an underscore where SPDX has one (`sha256`, `sha3_256`,
    `blake2b256`, `md5`). It is not validated against a list, and neither is the
    size of its digest: the tools consuming the attribute map the algorithm to
    the name their format uses (CycloneDX spells `sha3_256` as `SHA3-256`), and
    drop the algorithms their format cannot represent.

    The algorithms to declare depend on the tools that consume the SBOM at the
    end. Some of them can only match the hashes a package repository publishes,
    which for some ecosystems are `md5` or `sha1`, algorithms that are weak
    against collisions. Declare those next to a stronger algorithm, not instead
    of it.

    Usage:

    ```starlark
    load("@package_metadata//attributes:hash.bzl", "hash")
    load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

    package_metadata(
        name = "package_metadata",
        attributes = [
            ":hashes",
        ],
        purl = "pkg:maven/org.apache.commons/commons-lang3@3.12.0",
        visibility = ["//visibility:public"],
    )

    hash(
        name = "hashes",
        digests = {
            "sha1": "a9993e364706816aba3e25717850c26c9cd0d89d",
            "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
        },
    )
    ```

    Format: the `PackageAttributeInfo` of this rule has `kind`
    `build.bazel.attribute.hash`, and its `attributes` file holds a JSON object
    mapping each algorithm to its digest (lowercase hexadecimal), encoded as
    UTF-8 and written without insignificant whitespace:

    ```json
    {"sha1":"a9993e364706816aba3e25717850c26c9cd0d89d","sha256":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"}
    ```

    Args:
      name: A unique name for this target.
      digests: Required. A map of hash algorithm to the digest of the package,
        e.g. `{"sha256": "<hex digest>"}`. Must contain at least one entry. Each
        algorithm is lowercase, spelled as in the SPDX 3.0.1 `HashAlgorithm`
        vocabulary. Each digest is hexadecimal; uppercase digits are written as
        lowercase.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """

    _hash(
        # `_hash` attributes.
        name = name,
        digests = digests,

        # Common attributes.
        tags = tags,
        visibility = visibility,
        # This should be package_metadata, but we use the legacy name
        # to support bazel 7.
        applicable_licenses = [],
    )
