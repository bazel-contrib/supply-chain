"""Declares the package version control attribute."""

load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `vcs` targets.
KIND = "build.bazel.attribute.vcs"

_TYPES = ["git", "hg", "svn", "bzr"]

def _has_credentials(url):
    if "://" not in url:
        return False
    authority = url.split("://", 1)[1].split("/", 1)[0]
    return "@" in authority and ":" in authority.rsplit("@", 1)[0]

def _vcs_impl(ctx):
    if not ctx.attr.url:
        fail("url must not be empty")
    if _has_credentials(ctx.attr.url):
        fail("url must not embed credentials: {}://…".format(ctx.attr.url.split("://", 1)[0]))
    if " " in ctx.attr.revision:
        fail("revision must not contain spaces, got {!r}".format(ctx.attr.revision))

    attributes = {
        "type": ctx.attr.type,
        "url": ctx.attr.url,
    }
    if ctx.attr.revision:
        attributes["revision"] = ctx.attr.revision

    output = ctx.actions.declare_file("{}.package-attribute.json".format(ctx.attr.name))
    ctx.actions.write(output = output, content = json.encode(attributes))
    return [
        DefaultInfo(files = depset(direct = [output])),
        PackageAttributeInfo(kind = KIND, attributes = output),
    ]

_vcs = rule(
    implementation = _vcs_impl,
    attrs = {
        "revision": attr.string(),
        "type": attr.string(
            default = "git",
            values = _TYPES,
        ),
        "url": attr.string(mandatory = True),
    },
)

def vcs(
        # Disallow unnamed attributes.
        *,
        # `_vcs` attributes.
        name,
        url,
        revision = None,
        type = "git",
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Declares the version control repository a package comes from.

    The repository is where the source code of the package is, and `revision`
    is the commit it was taken at. Use it for a dependency fetched from a
    repository, such as the one given to `git_repository`, and also for a
    component built from sources of your own organization: it needs no `purl`
    qualifier, so it works whatever the package URL is. This is typically
    passed to the `attributes` of a `package_metadata` target.

    Usage:

    ```starlark
    load("@package_metadata//attributes:vcs.bzl", "vcs")

    vcs(
        name = "vcs",
        url = "https://github.com/acmecorp/coyote",
        revision = "9c21e8229f8052c43d71313a07bb208b5db706f4",
    )
    ```

    Format: the `PackageAttributeInfo` kind is `build.bazel.attribute.vcs`;
    its JSON object has `type` and `url`, and includes `revision` only when
    set. SBOM generators report it as a `vcs` external reference (CycloneDX
    `externalReferences`, SPDX 3.0.1 `externalRef`) whose location is
    `<type>+<url>@<revision>`, the syntax pip uses for VCS URLs. The `<type>+`
    prefix is left out when the URL already has it, and `@<revision>` when no
    revision is set. Neither format has a field for the revision, so it is part
    of that location.

    Args:
      name: A unique name for this target.
      url: Required. Location of the repository, such as the `remote` of
        `git_repository`. It must not embed a password.
      revision: Optional. The commit (or the revision, for the other types) the
        package was taken at.
      type: The version control system: `git` (the default), `hg`, `svn` or
        `bzr`.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """
    if revision != None and not revision:
        fail("revision must not be empty when set")
    _vcs(
        name = name,
        url = url,
        revision = revision or "",
        type = type,
        tags = tags,
        visibility = visibility,
        applicable_licenses = [],
    )
