<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares macro `integrity`, the legacy form of `hash`.

<a id="integrity"></a>

## integrity

<pre>
load("@package_metadata//attributes:integrity.bzl", "integrity")

integrity(*, <a href="#integrity-name">name</a>, <a href="#integrity-values">values</a>, <a href="#integrity-tags">tags</a>, <a href="#integrity-visibility">visibility</a>)
</pre>

Legacy macro for declaring the integrity of a package or target. Use `hash`.

Each integrity is a Subresource Integrity (SRI) string: the hash algorithm
name, a dash, then the base64-encoded digest, e.g. `sha256-<base64 digest>`.
The macro splits each of them into the algorithm and the digest, and declares
the `digests` of a single [hash](hash.md) target named `name`, with the
digests converted to hexadecimal. An algorithm listed twice with the same
digest is declared once; with different digests, the build fails, since a
package has a single digest per algorithm.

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
    attributes = [
        ":integrity",
    ],
    purl = "pkg:maven/org.apache.commons/commons-lang3@3.12.0",
    visibility = ["//visibility:public"],
)

integrity(
    name = "integrity",
    values = [
        "sha384-/u6/iE9tq+bsqNaONz1r5IjNql63ZOiVKQM2/+n/lpaG8qnTYumou93257LhRV8t",
        "sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q=",
    ],
)
```

This is the same as declaring the `hash` with the `sha384` and `sha256`
digests in hexadecimal.


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="integrity-name"></a>name |  A unique name for this target.   |  none |
| <a id="integrity-values"></a>values |  Required. A list of SRI strings (`<algorithm>-<base64 digest>`) for the package, e.g. `["sha256-<base64 digest>"]`. Must contain at least one entry. UTF-8 encoding.   |  none |
| <a id="integrity-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="integrity-visibility"></a>visibility |  The visibility of this target.   |  `None` |


