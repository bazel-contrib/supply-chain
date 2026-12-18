<!-- Generated with Stardoc: http://skydoc.bazel.build -->

Declares rule `attribution_notice`.

<a id="attribution_notice"></a>

## attribution_notice

<pre>
load("@package_metadata//attributes:attribution_notice.bzl", "attribution_notice")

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


