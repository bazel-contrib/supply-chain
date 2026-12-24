"""Declares the package version control attribute."""

load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `vcs` targets.
KIND = "build.bazel.attribute.vcs"

def _has_credentials(url):
    if "://" not in url:
        return False
    authority = url.split("://", 1)[1]
    for delimiter in ["/", "?", "#"]:
        authority = authority.split(delimiter, 1)[0]
    return "@" in authority and ":" in authority.rsplit("@", 1)[0]

def _vcs_impl(ctx):
    if not ctx.attr.url:
        fail("url must not be empty")
    if _has_credentials(ctx.attr.url):
        fail("url must not embed credentials: {}://…".format(ctx.attr.url.split("://", 1)[0]))

    attributes = {"url": ctx.attr.url}

    output = ctx.actions.declare_file("{}.package-attribute.json".format(ctx.attr.name))
    ctx.actions.write(output = output, content = json.encode(attributes))
    return [
        DefaultInfo(files = depset(direct = [output])),
        PackageAttributeInfo(kind = KIND, attributes = output),
    ]

_vcs = rule(
    implementation = _vcs_impl,
    attrs = {
        "url": attr.string(mandatory = True),
    },
)

def vcs(
        # Disallow unnamed attributes.
        *,
        # `_vcs` attributes.
        name,
        url,
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Declares the version control repository a package comes from.

    Use it for a dependency fetched from a repository, and also for a
    component built from sources of your own organization: it needs no `purl`
    qualifier, so it works whatever the package URL is. This is typically
    passed to the `attributes` of a `package_metadata` target.

    Usage:

    ```starlark
    load("@package_metadata//attributes:vcs.bzl", "vcs")

    vcs(
        name = "vcs",
        url = "git+https://github.com/acmecorp/coyote.git@9c21e8229f8052c43d71313a07bb208b5db706f4",
    )
    ```

    Format: the `PackageAttributeInfo` kind is `build.bazel.attribute.vcs`;
    its JSON object has a single `url` field. SBOM generators report it as is,
    as a `vcs` external reference (CycloneDX `externalReferences`, SPDX 3.0.1
    `externalRef`).

    Args:
      name: A unique name for this target.
      url: Required. Location of the repository. It is reported unchanged, so
        it can carry the version control system and the revision the package
        was taken at, for example `git+https://host/org/repo.git@<commit>`
        (the syntax pip uses for VCS URLs). It must not embed a password.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """
    _vcs(
        name = name,
        url = url,
        tags = tags,
        visibility = visibility,
        applicable_licenses = [],
    )
