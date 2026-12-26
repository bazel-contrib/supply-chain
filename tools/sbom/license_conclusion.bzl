"""Rule declaring the license concluded for the packages matching a PURL and a vers range."""

load("@package_metadata//:defs.bzl", "PackageAttributeInfo")
load("@package_metadata//purl:purl.bzl", "purl")
load("providers.bzl", "LicenseConclusionInfo")

# The `kind` of the attributes written by `@package_metadata//licenses/rules:license.bzl`.
_LICENSE_KIND = "build.bazel.attribute.license"

def _license_conclusion_impl(ctx):
    label = ctx.label

    parsed, err = purl.parse(ctx.attr.purl)
    if err:
        fail("{}: `purl` '{}' is not valid: {}".format(label, ctx.attr.purl, err))
    if parsed["subpath"]:
        fail("{}: `purl` '{}' must not have a subpath".format(label, ctx.attr.purl))
    if ctx.attr.vers:
        if parsed["version"]:
            fail("{}: `purl` '{}' must not have a version when `vers` is set".format(label, ctx.attr.purl))
        _, err = purl.vers.parse(ctx.attr.vers)
        if err:
            fail("{}: `vers` '{}' is not valid: {}".format(label, ctx.attr.vers, err))

    info = ctx.attr.license[PackageAttributeInfo]
    if info.kind != _LICENSE_KIND:
        fail("{}: `license` {} must be a `license` target, got an attribute of kind '{}'".format(label, ctx.attr.license.label, info.kind))

    return [
        LicenseConclusionInfo(
            label = label,
            purl = ctx.attr.purl,
            vers = ctx.attr.vers,
            license = info.attributes.path,
            files = info.files,
        ),
    ]

license_conclusion = rule(
    implementation = _license_conclusion_impl,
    attrs = {
        "license": attr.label(
            mandatory = True,
            providers = [PackageAttributeInfo],
            doc = "The `license` target with the license to conclude for the matching packages.",
        ),
        "purl": attr.string(
            mandatory = True,
            doc = """The PURL of the packages the conclusion applies to.

`type`, `namespace` and `name` must be equal to those of the package. Leaving out the
namespace does not match any namespace: `pkg:npm/lib` and `pkg:npm/@scope/lib` are different
packages.

`qualifiers` are optional. Each qualifier of the PURL must be present with the same value on
the package, which may have more: `pkg:deb/debian/lib?arch=amd64` matches the amd64 package
whatever its other qualifiers, `pkg:deb/debian/lib` matches all architectures. The `subpath` of
the package is ignored, and the PURL must not have one.

`version` selects a single version, as in `pkg:maven/org.acme/lib@1.0`. It cannot be combined
with `vers`. Leaving out both matches every version of the package.""",
        ),
        "vers": attr.string(
            doc = """The versions of the packages the conclusion applies to, as a
[vers](https://ecma-tc54.github.io/ECMA-436/) range such as `vers:semver/>=1.0.0|<2.0.0`.

The range must be canonical: constraints are sorted by version, and versions are unique.
The versions of the range and of the packages are ordered by the type of the range, which can
be `semver`, `npm`, `intdot` or `lexicographic`; `*` is accepted for any type. A package without
version is only within `vers:<type>/*`, and a package version that the type cannot order (e.g.,
`1.2` for `semver`) fails the build.""",
        ),
    },
    doc = """The license concluded for the packages that match `purl` and `vers`.

Use it in the `concluded_licenses` of an `sbom` to replace the license declared by
dependencies without patching them:

```starlark
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@supply_chain_tools//sbom:license_conclusion.bzl", "license_conclusion")

license(
    name = "mit",
    kind = "@package_metadata//licenses/spdx:MIT",
)

license_conclusion(
    name = "dual_licensed_is_mit",
    license = ":mit",
    purl = "pkg:cargo/dual_licensed",
    vers = "vers:semver/>=1.0.0|<2.0.0",
)
```
""",
)
