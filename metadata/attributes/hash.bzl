"""Declares rule `hash`."""

load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `hash` targets.
KIND = "build.bazel.attribute.hash"

_HEX_DIGITS = "0123456789abcdef"

def _hash_impl(ctx):
    algorithm = ctx.attr.algorithm
    if not algorithm:
        fail("algorithm must not be empty")
    if algorithm != algorithm.lower():
        fail("algorithm {} must be lowercase, e.g. sha256".format(repr(algorithm)))

    digest = ctx.attr.digest.lower()
    if not digest:
        fail("digest must not be empty")
    for char in digest.elems():
        if char not in _HEX_DIGITS:
            fail("digest {} is not hexadecimal".format(repr(ctx.attr.digest)))
    if len(digest) % 2 != 0:
        fail("digest {} has an odd number of hexadecimal digits".format(repr(ctx.attr.digest)))

    output = ctx.actions.declare_file("{}.package-attribute.json".format(ctx.attr.name))
    ctx.actions.write(
        output = output,
        content = json.encode({
            "algorithm": algorithm,
            "digest": digest,
        }),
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

# Documentation lives on the public `hash` macro below: Stardoc renders the
# macro, not this private rule.
_hash = rule(
    implementation = _hash_impl,
    attrs = {
        "algorithm": attr.string(
            mandatory = True,
        ),
        "digest": attr.string(
            mandatory = True,
        ),
    },
)

def hash(
        # Disallow unnamed attributes.
        *,
        # `_hash` attributes.
        name,
        algorithm,
        digest,
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Rule for declaring a hash of a package or target.

    This is typically passed to the `attributes` of a `package_metadata` target.
    A hash is declared as its own target. Several of them can be passed to the
    `attributes` of the same `package_metadata` target, since this attribute
    sets `allow_multiple`; they are recorded in the order they are declared.

    The `algorithm` is spelled as in the `HashAlgorithm` vocabulary of
    [SPDX 3.0.1](https://spdx.github.io/spdx-spec/v3.0.1/model/Core/Vocabularies/HashAlgorithm/):
    lowercase, with an underscore where SPDX has one (`sha256`, `sha3_256`,
    `blake2b256`, `md5`). It is not validated against a list, and neither is the
    size of the `digest`: the tools consuming the attribute map the algorithm to
    the name their format uses (CycloneDX spells `sha3_256` as `SHA3-256`), and
    drop the algorithms their format cannot represent.

    The algorithm to declare depends on the tool that consumes the SBOM at the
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
            ":sha1",
            ":sha256",
        ],
        purl = "pkg:maven/org.apache.commons/commons-lang3@3.12.0",
        visibility = ["//visibility:public"],
    )

    hash(
        name = "sha1",
        algorithm = "sha1",
        digest = "a9993e364706816aba3e25717850c26c9cd0d89d",
    )

    hash(
        name = "sha256",
        algorithm = "sha256",
        digest = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
    )
    ```

    Format: the `PackageAttributeInfo` of this rule has `kind`
    `build.bazel.attribute.hash`, and its `attributes` file holds a JSON object
    with the `algorithm` and the `digest` (lowercase hexadecimal), encoded as
    UTF-8 and written without insignificant whitespace:

    ```json
    {"algorithm":"sha256","digest":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"}
    ```

    Args:
      name: A unique name for this target.
      algorithm: Required. The hash algorithm, lowercase, spelled as in the
        SPDX 3.0.1 `HashAlgorithm` vocabulary, e.g. `sha256`.
      digest: Required. The digest of the package, hexadecimal. Uppercase digits
        are written as lowercase.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """

    _hash(
        # `_hash` attributes.
        name = name,
        algorithm = algorithm,
        digest = digest,

        # Common attributes.
        tags = tags,
        visibility = visibility,
        # This should be package_metadata, but we use the legacy name
        # to support bazel 7.
        applicable_licenses = [],
    )
