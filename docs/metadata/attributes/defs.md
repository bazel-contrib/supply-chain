<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Public API of `@package_metadata//attributes`.

<a id="component_type"></a>

## component_type

<pre>
load("@package_metadata//attributes:defs.bzl", "component_type")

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


<a id="copyright_notice"></a>

## copyright_notice

<pre>
load("@package_metadata//attributes:defs.bzl", "copyright_notice")

copyright_notice(*, <a href="#copyright_notice-name">name</a>, <a href="#copyright_notice-text">text</a>, <a href="#copyright_notice-tags">tags</a>, <a href="#copyright_notice-visibility">visibility</a>)
</pre>

Rule for declaring the copyright notice of a package or target.

This is typically passed to the `attributes` of a `package_metadata` target.

Copyright `text` entries are assumed to be UTF-8 encoded. Tools for building
SBOMs presume that.

Usage:

```starlark
load("@package_metadata//attributes:copyright_notice.bzl", "copyright_notice")
load("@package_metadata//purl:purl.bzl", "purl")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

package_metadata(
    name = "package_metadata",
    attributes = [
        ":copyright_notice",
    ],
    purl = purl.builder().type("generic").name("example").version("1.0.0").build(),
    visibility = ["//visibility:public"],
)

copyright_notice(
    name = "copyright_notice",
    text = [
        "Copyright © 2026 The authors of this stuff.",
        "Copyright © 1999 A. Cöntributor",
    ],
)
```

Format: the `PackageAttributeInfo` of this rule has `kind`
`build.bazel.attribute.copyright_notice`, and its `attributes` file holds
the `text` entries as a JSON array of strings, encoded as UTF-8 and written
without insignificant whitespace:

```json
[
    "Copyright © 2026 The authors of this stuff.",
    "Copyright © 1999 A. Cöntributor"
]
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="copyright_notice-name"></a>name |  A unique name for this target.   |  none |
| <a id="copyright_notice-text"></a>text |  Required. One or more copyright notices. UTF-8 encoding.   |  none |
| <a id="copyright_notice-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="copyright_notice-visibility"></a>visibility |  The visibility of this target.   |  `None` |


<a id="cpe"></a>

## cpe

<pre>
load("@package_metadata//attributes:defs.bzl", "cpe")

cpe(*, <a href="#cpe-name">name</a>, <a href="#cpe-identifiers">identifiers</a>, <a href="#cpe-tags">tags</a>, <a href="#cpe-visibility">visibility</a>)
</pre>

Rule for declaring the CPEs of a package or target.

This is typically passed to the `attributes` of a `package_metadata` target.

`identifiers` entries are assumed to be UTF-8 encoded. Tools for building SBOMs
presume that.

Each identifier is a CPE 2.2 URI (`cpe:/a:acme:widget:1.0`) or a CPE 2.3
formatted string (`cpe:2.3:a:acme:widget:1.0:*:*:*:*:*:*:*`). SBOM generators
reject anything else. They report every identifier: in SPDX 2.3 as an
external reference of the `SECURITY` category, of the type `cpe22Type` or
`cpe23Type`, and in SPDX 3.0.1 as an external identifier of the type `cpe22` or
`cpe23`. A CycloneDX component has a single `cpe`, so it gets the first
identifier, and the other ones are properties named `bazel:cpe`.

Note: a tool that only reads the `cpe` of a CycloneDX component, such as
Dependency-Track, never sees the `bazel:cpe` properties, so it matches a
component against a single CPE. Vulnerability reports can then under-report.
The NVD may list the CVEs of one product under several CPEs, for example
under different vendor names (`cpe:2.3:a:teluu:pjsip` and
`cpe:2.3:a:pjsip:pjsip` for PJSIP), and a component that carries only one of
them misses the CVEs listed under the others. Listing the same component
several times in the report, each time with one of the CPEs, lets such a
tool match all of them. The cost is that the component appears several
times, and that a CVE listed under more than one of those CPEs can be
reported more than once.

Usage:

```starlark
load("@package_metadata//attributes:cpe.bzl", "cpe")
load("@package_metadata//purl:purl.bzl", "purl")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

package_metadata(
    name = "package_metadata",
    attributes = [
        ":cpe",
    ],
    purl = purl.builder().type("generic").name("ntp").version("4.2.8").build(),
    visibility = ["//visibility:public"],
)

cpe(
    name = "cpe",
    identifiers = [
        "cpe:2.3:a:ntp:ntp:4.2.8:p3:*:*:*:*:*:*",
    ],
)
```

Format: the `PackageAttributeInfo` of this rule has `kind`
`build.bazel.attribute.cpe`, and its `attributes` file holds the `identifiers`
entries as a JSON array of strings, encoded as UTF-8 and written without
insignificant whitespace:

```json
[
    "cpe:2.3:a:ntp:ntp:4.2.8:p3:*:*:*:*:*:*"
]
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="cpe-name"></a>name |  A unique name for this target.   |  none |
| <a id="cpe-identifiers"></a>identifiers |  Required. One or more [CPE](https://en.wikipedia.org/wiki/Common_Platform_Enumeration) identifiers of the package. UTF-8 encoding.   |  none |
| <a id="cpe-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="cpe-visibility"></a>visibility |  The visibility of this target.   |  `None` |


<a id="integrity"></a>

## integrity

<pre>
load("@package_metadata//attributes:defs.bzl", "integrity")

integrity(*, <a href="#integrity-name">name</a>, <a href="#integrity-values">values</a>, <a href="#integrity-tags">tags</a>, <a href="#integrity-visibility">visibility</a>)
</pre>

Rule for declaring the integrity of a package or target.

This is typically passed to the `attributes` of a `package_metadata` target.

Each integrity is a Subresource Integrity (SRI) string: the hash algorithm
name, a dash, then the base64-encoded digest, e.g. `sha256-<base64 digest>`.
The form and base64 encoding of each value are validated, and so is the size
of the digest of `sha256`, `sha384` and `sha512`. Values of other
algorithms are passed through as-is: tools consuming the attribute map them
to the format they produce, and may drop algorithms they do not support.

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

Format: the `PackageAttributeInfo` of this rule has `kind`
`build.bazel.attribute.integrity`, and its `attributes` file holds the
`values` entries as a JSON array of strings, encoded as UTF-8 and
written without insignificant whitespace:

```json
[
    "sha384-/u6/iE9tq+bsqNaONz1r5IjNql63ZOiVKQM2/+n/lpaG8qnTYumou93257LhRV8t",
    "sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q="
]
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="integrity-name"></a>name |  A unique name for this target.   |  none |
| <a id="integrity-values"></a>values |  Required. A list of SRI strings (`<algorithm>-<base64 digest>`) for the package, e.g. `["sha256-<base64 digest>"]`. Must contain at least one entry. UTF-8 encoding.   |  none |
| <a id="integrity-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="integrity-visibility"></a>visibility |  The visibility of this target.   |  `None` |


<a id="patch"></a>

## patch

<pre>
load("@package_metadata//attributes:defs.bzl", "patch")

patch(*, <a href="#patch-name">name</a>, <a href="#patch-description">description</a>, <a href="#patch-integrity">integrity</a>, <a href="#patch-type">type</a>, <a href="#patch-url">url</a>, <a href="#patch-file">file</a>, <a href="#patch-resolves">resolves</a>, <a href="#patch-tags">tags</a>, <a href="#patch-visibility">visibility</a>)
</pre>

Rule for declaring a single patch applied to a package.

A patch is declared as its own target. Several of them can be passed to the
`attributes` of the same `package_metadata` target, since this attribute
sets `allow_multiple`; they are recorded in the order they are declared.

Values are passed through as-is: tools consuming the
attribute are responsible for mapping them to the format they produce.
Entries are assumed to be UTF-8 encoded.

SBOM generators report the `integrity` as checksums of the patch, for the
algorithms they support (`sha1`, `sha256`, `sha384` and `sha512`), and warn
when none of the entries uses one. The CycloneDX report attaches the content
of a patch `file`, base64 encoded, to the pedigree of the patched package.
That makes the report larger and discloses the patch to whoever receives
it: set `embed_patch_files = False` on the `cyclonedx` rule to leave the
content out. The patch is then still reported, with the path of its file in
the notes.

Usage:

```starlark
load("@package_metadata//attributes:patch.bzl", "patch")

patch(
    name = "fix_overflow",
    description = "Fixes a buffer overflow in the parser.",
    integrity = ["sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q="],
    resolves = ["CVE-2024-12345"],
    type = "backport",
    url = "https://example.com/patches/fix_overflow.patch",
)

patch(
    name = "local_tweak",
    description = "Local tweak.",
    file = "patches/local_tweak.patch",
    integrity = ["sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q="],
    type = "unofficial",
)
```

Format: the `PackageAttributeInfo` of this rule has `kind`
`build.bazel.attribute.patch`, and its `attributes` file holds a JSON object
written without insignificant whitespace, with keys sorted. `url`, `file`,
`file_exec_path` and `resolves` are omitted when unset. `file_exec_path` is
the path of `file` for tools that read its content:

```json
{
    "description": "Fixes a buffer overflow in the parser.",
    "integrity": ["sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q="],
    "resolves": ["CVE-2024-12345"],
    "type": "backport",
    "url": "https://example.com/patches/fix_overflow.patch"
}
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="patch-name"></a>name |  A unique name for this target.   |  none |
| <a id="patch-description"></a>description |  Required. Human-readable description of what the patch does.   |  none |
| <a id="patch-integrity"></a>integrity |  Required. Checksums of the patch file as SRI strings (`<algorithm>-<base64 digest>`), e.g. `["sha256-<base64 digest>"]`. Must contain at least one entry.   |  none |
| <a id="patch-type"></a>type |  Required. The nature of the patch, one of `unofficial`, `monkey`, `backport` or `cherry-pick` (CycloneDX `pedigree.patches[].type`).   |  none |
| <a id="patch-url"></a>url |  Where the patch can be retrieved from. Exactly one of `url` or `file` must be set.   |  `None` |
| <a id="patch-file"></a>file |  A patch file in the workspace. Exactly one of `url` or `file` must be set. The JSON holds the path of the file relative to the root of the repository it belongs to, and the file is added to the `files` of the `PackageAttributeInfo`. `file_exec_path` holds its execution path.   |  `None` |
| <a id="patch-resolves"></a>resolves |  Optional. Identifiers (e.g., CVE ids, issue URLs) of the issues the patch resolves.   |  `None` |
| <a id="patch-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="patch-visibility"></a>visibility |  The visibility of this target.   |  `None` |


