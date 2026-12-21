<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Public API of `@package_metadata//attributes`.

<a id="ancestor"></a>

## ancestor

<pre>
load("@package_metadata//attributes:defs.bzl", "ancestor")

ancestor(*, <a href="#ancestor-name">name</a>, <a href="#ancestor-package_metadata">package_metadata</a>, <a href="#ancestor-tags">tags</a>, <a href="#ancestor-visibility">visibility</a>)
</pre>

Rule for declaring a package that this package is derived from.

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


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="ancestor-name"></a>name |  A unique name for this target.   |  none |
| <a id="ancestor-package_metadata"></a>package_metadata |  Required. A `package_metadata` target describing the ancestor.   |  none |
| <a id="ancestor-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="ancestor-visibility"></a>visibility |  The visibility of this target.   |  `None` |


<a id="attribution_notice"></a>

## attribution_notice

<pre>
load("@package_metadata//attributes:defs.bzl", "attribution_notice")

attribution_notice(*, <a href="#attribution_notice-name">name</a>, <a href="#attribution_notice-files">files</a>, <a href="#attribution_notice-text">text</a>, <a href="#attribution_notice-tags">tags</a>, <a href="#attribution_notice-visibility">visibility</a>)
</pre>

Rule for declaring attribution notices (such as `NOTICE` or `THIRD-PARTY-NOTICES` files) of a package or target.

This is typically passed to the `attributes` of a `package_metadata` target.

Unlike `license` (which declares legal permissions and obligations) or
`copyright_notice` (which declares copyright holder lines), an attribution
notice carries acknowledgement or attribution prose that must be reproduced
alongside a package—such as an Apache-2.0 Section 4(d) `NOTICE` file or a
bundled `THIRD-PARTY-NOTICES` file.

Both `files` and `text` entries are assumed to be UTF-8 encoded. At least
one of `files` or `text` must be provided. SBOM generators report each file
content (followed by any inline `text` entries, in declaration order) as
`software_attributionText` in SPDX 3.0.1 and as `bazel:attribution_notice`
component properties in CycloneDX 1.7.

Usage:

```starlark
load("@package_metadata//attributes:attribution_notice.bzl", "attribution_notice")
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//purl:purl.bzl", "purl")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

package_metadata(
    name = "package_metadata",
    attributes = [
        ":license",
        ":attribution_notice",
    ],
    purl = purl.builder().type("golang").namespace("github.com/example").name("foo").version("v1.2.3").build(),
    visibility = ["//visibility:public"],
)

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE",
)

attribution_notice(
    name = "attribution_notice",
    files = ["NOTICE"],
)
```

Format: the `PackageAttributeInfo` of this rule has `kind`
`build.bazel.attribute.attribution_notice`, and its `attributes` file holds
a JSON object written without insignificant whitespace, with keys sorted.
`files` and `text` are omitted when unset. Each entry of `files` records
`file` (the path relative to the root of the repository that holds it) and
`file_exec_path` (the execution path for tools that read its content), and
referenced files are added to the `files` depset of `PackageAttributeInfo`:

```json
{
    "files": [
        {
            "file": "NOTICE",
            "file_exec_path": "NOTICE"
        }
    ],
    "text": [
        "This product includes software developed at The Apache Software Foundation (https://www.apache.org/)."
    ]
}
```


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="attribution_notice-name"></a>name |  A unique name for this target.   |  none |
| <a id="attribution_notice-files"></a>files |  Optional. Notice files (e.g., `["NOTICE", "THIRD-PARTY-NOTICES"]`) in the workspace or external repository. UTF-8 encoding. At least one of `files` or `text` must be non-empty.   |  `None` |
| <a id="attribution_notice-text"></a>text |  Optional. Inline attribution notice strings. UTF-8 encoding. At least one of `files` or `text` must be non-empty.   |  `None` |
| <a id="attribution_notice-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="attribution_notice-visibility"></a>visibility |  The visibility of this target.   |  `None` |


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
reject anything else. They report every identifier: in SPDX 3.0.1 as an
external identifier of the type `cpe22` or `cpe23`. A CycloneDX component
has a single `cpe`, so it gets the first identifier, and the other ones are properties named `bazel:cpe`.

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


<a id="originator"></a>

## originator

<pre>
load("@package_metadata//attributes:defs.bzl", "originator")

originator(*, <a href="#originator-name">name</a>, <a href="#originator-entity_name">entity_name</a>, <a href="#originator-type">type</a>, <a href="#originator-url">url</a>, <a href="#originator-email">email</a>, <a href="#originator-tags">tags</a>, <a href="#originator-visibility">visibility</a>)
</pre>

Declares who originally created a package.

The originator is the entity that originally created the package; it may
differ from the supplier that distributes it. This is typically passed to
the `attributes` of a `package_metadata` target.

Usage:

```starlark
load("@package_metadata//attributes:originator.bzl", "originator")

originator(
    name = "originator",
    entity_name = "A. Creator",
    type = "person",
    email = "creator@example",
)
```

Format: the `PackageAttributeInfo` kind is
`build.bazel.attribute.originator`; its JSON object has `name` and `type`,
and includes `url` and `email` only when set. CycloneDX maps this to the
component publisher string, so type, URL, and email are not represented.
SPDX 3.0.1 maps it to a `Person` or
`Organization` referenced by the package's `originatedBy`, preserving
email as an email external identifier and URL as an `altWebPage` external
reference.


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="originator-name"></a>name |  A unique name for this target.   |  none |
| <a id="originator-entity_name"></a>entity_name |  Required. UTF-8 name of the original creator.   |  none |
| <a id="originator-type"></a>type |  `organization` or `person`; defaults to `organization`.   |  `"organization"` |
| <a id="originator-url"></a>url |  Optional URL for the originator.   |  `None` |
| <a id="originator-email"></a>email |  Optional email address for the originator.   |  `None` |
| <a id="originator-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="originator-visibility"></a>visibility |  The visibility of this target.   |  `None` |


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


<a id="supplier"></a>

## supplier

<pre>
load("@package_metadata//attributes:defs.bzl", "supplier")

supplier(*, <a href="#supplier-name">name</a>, <a href="#supplier-entity_name">entity_name</a>, <a href="#supplier-type">type</a>, <a href="#supplier-url">url</a>, <a href="#supplier-email">email</a>, <a href="#supplier-tags">tags</a>, <a href="#supplier-visibility">visibility</a>)
</pre>

Declares who distributes a package.

The supplier is the entity that distributes the package, which can differ
from the entity that originally created it. This is typically passed to
the `attributes` of a `package_metadata` target.

Usage:

```starlark
load("@package_metadata//attributes:supplier.bzl", "supplier")

supplier(
    name = "supplier",
    entity_name = "ACME Corp",
    url = "https://acme.example",
    email = "oss@acme.example",
)
```

Format: the `PackageAttributeInfo` kind is
`build.bazel.attribute.supplier`; its JSON object has `name` and `type`,
and includes `url` and `email` only when set. CycloneDX maps this to the
component supplier entity, always as an organization even when `type` is
`person`; URL and email are preserved. SPDX 3.0.1 maps it to a
`Person` or `Organization` referenced by the
package's `suppliedBy`, preserving email as an email external identifier
and URL as an `altWebPage` external reference.


**PARAMETERS**


| Name  | Description | Default Value |
| :------------- | :------------- | :------------- |
| <a id="supplier-name"></a>name |  A unique name for this target.   |  none |
| <a id="supplier-entity_name"></a>entity_name |  Required. UTF-8 name of the package distributor.   |  none |
| <a id="supplier-type"></a>type |  `organization` or `person`; defaults to `organization`.   |  `"organization"` |
| <a id="supplier-url"></a>url |  Optional URL for the supplier.   |  `None` |
| <a id="supplier-email"></a>email |  Optional email address for the supplier.   |  `None` |
| <a id="supplier-tags"></a>tags |  A list of arbitrary tags to apply to this target.   |  `None` |
| <a id="supplier-visibility"></a>visibility |  The visibility of this target.   |  `None` |


