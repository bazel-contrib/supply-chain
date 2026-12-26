<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares rule `hash`.

<a id="hash"></a>

## hash

<pre>
load("@package_metadata//attributes:hash.bzl", "hash")

hash(*, <a href="#hash-name">name</a>, <a href="#hash-algorithm">algorithm</a>, <a href="#hash-digest">digest</a>, <a href="#hash-tags">tags</a>, <a href="#hash-visibility">visibility</a>)
</pre>

Rule for declaring a hash of a package or target.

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


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="hash-name"></a>name |  A unique name for this target.   |  none |
| <a id="hash-algorithm"></a>algorithm |  Required. The hash algorithm, lowercase, spelled as in the SPDX 3.0.1 `HashAlgorithm` vocabulary, e.g. `sha256`.   |  none |
| <a id="hash-digest"></a>digest |  Required. The digest of the package, hexadecimal. Uppercase digits are written as lowercase.   |  none |
| <a id="hash-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="hash-visibility"></a>visibility |  The visibility of this target.   |  `None` |


