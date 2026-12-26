"""Declares macro `integrity`, the legacy form of `hash`."""

load("//attributes:hash.bzl", _hash = "hash")

visibility("public")

# Digest sizes, in bytes, of the algorithms tools are known to report.
_DIGEST_SIZES = {
    "sha256": 32,
    "sha384": 48,
    "sha512": 64,
}

_BASE64_ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/-_"

_HEX_DIGITS = "0123456789abcdef"

def _parse(sri):
    """Returns the lowercase algorithm and the unpadded base64 digest of `sri`.

    Fails if `sri` is not `<algorithm>-<base64 digest>` or its digest has the
    wrong size.
    """
    algorithm, separator, digest = sri.partition("-")
    if not algorithm or not separator:
        fail("integrity {} is not of the form <algorithm>-<base64 digest>".format(repr(sri)))

    # The SRI spec (https://www.w3.org/TR/sri/, section 3.5) reserves
    # `?<options>` after the digest but defines no options, and consumers must
    # ignore the ones they do not recognize.
    digest = digest.partition("?")[0]
    unpadded = digest.rstrip("=")
    if not unpadded:
        fail("integrity {} has no digest".format(repr(sri)))
    for char in unpadded.elems():
        if char not in _BASE64_ALPHABET:
            fail("integrity {}: the digest is not base64".format(repr(sri)))

    # Base64 has at most two padding characters, which complete the digest to a
    # multiple of 4 characters, and no digest has 1 character left over.
    padding = len(digest) - len(unpadded)
    if padding > 2 or (padding > 0 and len(digest) % 4 != 0) or len(unpadded) % 4 == 1:
        fail("integrity {}: the digest is not base64".format(repr(sri)))

    algorithm = algorithm.lower()

    # Algorithms that are not known are passed through, and tools may drop them.
    size = _DIGEST_SIZES.get(algorithm)
    if size != None and len(unpadded) * 6 // 8 != size:
        fail("integrity {}: a {} digest has {} bytes".format(repr(sri), algorithm, size))
    return algorithm, unpadded

def _to_hex(digest):
    """Returns the lowercase hexadecimal form of an unpadded base64 digest.

    Both the standard and the URL-safe alphabets are accepted.
    """
    accumulator = 0
    bits = 0
    digits = []
    for char in digest.elems():
        if char == "-":
            char = "+"
        elif char == "_":
            char = "/"
        accumulator = ((accumulator << 6) | _BASE64_ALPHABET.index(char)) & 0xffff
        bits += 6
        if bits >= 8:
            bits -= 8
            byte = (accumulator >> bits) & 0xff
            digits.append(_HEX_DIGITS[byte >> 4] + _HEX_DIGITS[byte & 0xf])
    return "".join(digits)

def integrity(
        # Disallow unnamed attributes.
        *,
        name,
        values,
        # Common attributes (subset since the targets are non-configurable).
        tags = None,
        visibility = None):
    """Legacy macro for declaring the integrity of a package or target. Use `hash`.

    Each integrity is a Subresource Integrity (SRI) string: the hash algorithm
    name, a dash, then the base64-encoded digest, e.g. `sha256-<base64 digest>`.
    The macro splits each of them into the algorithm and the digest, and declares
    a [hash](hash.md) target for it, named `<name>.<algorithm>`. The digest is
    converted to hexadecimal. An algorithm listed twice with the same digest is
    declared once; with different digests, the build fails, since a package has a
    single digest per algorithm.

    There is no target named `name`. The macro returns the labels of the `hash`
    targets it declares, to pass to the `attributes` of a `package_metadata`
    target.

    The form and base64 encoding of each value are validated, and so is the size
    of the digest of `sha256`, `sha384` and `sha512`. The failure happens when
    the `BUILD` file is loaded. Values of other algorithms are passed through:
    tools consuming the attribute map them to the format they produce, and may
    drop algorithms they do not support. `hash` accepts the algorithms SRI does
    not define (e.g. `sha1` and `md5`), which SRI strings cannot carry.

    Entries are assumed to be UTF-8 encoded. Tools for building SBOMs presume
    that.

    Usage:

    ```starlark
    load("@package_metadata//attributes:integrity.bzl", "integrity")
    load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

    package_metadata(
        name = "package_metadata",
        attributes = integrity(
            name = "integrity",
            values = [
                "sha384-/u6/iE9tq+bsqNaONz1r5IjNql63ZOiVKQM2/+n/lpaG8qnTYumou93257LhRV8t",
                "sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q=",
            ],
        ),
        purl = "pkg:maven/org.apache.commons/commons-lang3@3.12.0",
        visibility = ["//visibility:public"],
    )
    ```

    This declares the targets `:integrity.sha384` and `:integrity.sha256`, and
    is the same as declaring them with `hash` and passing them to
    `attributes`.

    Args:
      name: A prefix for the names of the `hash` targets.
      values: Required. A list of SRI strings (`<algorithm>-<base64 digest>`)
        for the package, e.g. `["sha256-<base64 digest>"]`. Must contain at
        least one entry. UTF-8 encoding.
      tags: A list of arbitrary tags to apply to the targets.
      visibility: The visibility of the targets.

    Returns:
      The labels of the `hash` targets, in the order of `values`.
    """

    if not values:
        fail("values must contain at least one entry")

    labels = []
    digests = {}
    for value in values:
        algorithm, digest = _parse(value)
        digest = _to_hex(digest)
        if algorithm in digests:
            if digests[algorithm] != digest:
                fail("integrity lists {} with different digests: {} and {}".format(algorithm, digests[algorithm], digest))
            continue
        digests[algorithm] = digest
        target = "{}.{}".format(name, algorithm)
        _hash(
            name = target,
            algorithm = algorithm,
            digest = digest,
            tags = tags,
            visibility = visibility,
        )
        labels.append(":" + target)
    return labels
