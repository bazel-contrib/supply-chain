"""Declares rule `attribution_notice`."""

load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `attribution_notice`
# targets.
KIND = "build.bazel.attribute.attribution_notice"

def _repo_relative_path(file):
    """Returns the path of the file relative to the root of its repository."""
    path = file.short_path

    # The `short_path` of a file of an external repository is `../<repo>/<path>`.
    if path.startswith("../"):
        return path[len("../"):].partition("/")[2]
    return path

def _attribution_notice_impl(ctx):
    if not ctx.files.files and not ctx.attr.text:
        fail("at least one of files or text must be set")
    for entry in ctx.attr.text:
        if not entry:
            fail("text entries must not be empty")

    value = {}
    if ctx.files.files:
        value["files"] = [
            {
                "file": _repo_relative_path(file),
                # Where tools running in the action find the file, to read its content.
                "file_exec_path": file.path,
            }
            for file in ctx.files.files
        ]
    if ctx.attr.text:
        value["text"] = ctx.attr.text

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
            files = [depset(direct = ctx.files.files)] if ctx.files.files else [],
        ),
    ]

# Documentation lives on the public `attribution_notice` macro below: Stardoc
# renders the macro, not this private rule.
_attribution_notice = rule(
    implementation = _attribution_notice_impl,
    attrs = {
        "files": attr.label_list(
            allow_files = True,
        ),
        "text": attr.string_list(),
    },
)

def attribution_notice(
        # Disallow unnamed attributes.
        *,
        # `_attribution_notice` attributes.
        name,
        files = None,
        text = None,
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Rule for declaring attribution notices (such as `NOTICE` or `THIRD-PARTY-NOTICES` files) of a package or target.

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

    Args:
      name: A unique name for this target.
      files: Optional. Notice files (e.g., `["NOTICE", "THIRD-PARTY-NOTICES"]`)
        in the workspace or external repository. UTF-8 encoding. At least one of
        `files` or `text` must be non-empty.
      text: Optional. Inline attribution notice strings. UTF-8 encoding. At
        least one of `files` or `text` must be non-empty.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """

    _attribution_notice(
        # `_attribution_notice` attributes.
        name = name,
        files = files,
        text = text,

        # Common attributes.
        tags = tags,
        visibility = visibility,
        # This should be package_metadata, but we use the legacy name
        # to support bazel 7.
        applicable_licenses = [],
    )
