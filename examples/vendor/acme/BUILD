# A package with a commercial license.

load("@package_metadata//:defs.bzl", "package_metadata")
load("@package_metadata//attributes:integrity.bzl", "integrity")
load("@package_metadata//attributes:originator.bzl", "originator")
load("@package_metadata//attributes:patch.bzl", "patch")
load("@package_metadata//attributes:supplier.bzl", "supplier")
load("@package_metadata//attributes:vcs.bzl", "vcs")
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@rules_cc//cc:cc_library.bzl", "cc_library")

package(
    default_package_metadata = [":package_data"],
    default_visibility = ["//visibility:public"],
)

package_metadata(
    name = "package_data",
    attributes = [
        ":integrity",
        ":license",
        ":fix_coyote",
        ":fix_cve",
        ":supplier",
        ":originator",
        ":vcs",
    ],
    purl = "pkg:github/acmecorp/coyote@3.1.4?download_url=https://github.com/acmecorp/coyote/archive/refs/tags/3.1.4.tar.gz",
)

# Illustrative digest: this example does not fetch an actual source archive.
integrity(
    name = "integrity",
    values = ["sha256-U5OHFmw/vsc7vJ9Wen/cAyR7Qgk0b+TC88c/Xjn8uKY="],
)

supplier(
    name = "supplier",
    email = "oss@acme.example",
    entity_name = "ACME Corp",
    url = "https://acme.example",
)

originator(
    name = "originator",
    email = "coyote@acme.example",
    entity_name = "A. Coyote",
    type = "person",
)

# Where the source code comes from. A dependency fetched with
#
#     git_repository(
#         name = "coyote",
#         remote = "https://github.com/acmecorp/coyote.git",
#         commit = "9c21e8229f8052c43d71313a07bb208b5db706f4",
#         patches = [":fix_coyote.patch"],
#     )
#
# is described by a `vcs` with the `remote` and the `commit` (the `patch`
# targets below describe the `patches`). Reports list it as a `vcs` external
# reference, `git+<url>@<revision>`. The `vcs` needs no purl qualifier, so a
# component built from sources of your own organization can declare one too.
# Illustrative commit: this example does not fetch the repository.
vcs(
    name = "vcs",
    revision = "9c21e8229f8052c43d71313a07bb208b5db706f4",
    url = "https://github.com/acmecorp/coyote.git",
)

# The default license for an entire package is typically named "license".
license(
    name = "license",
    kind = "//my_org/licenses:acme_corp_paid",
    text = "ACME_LICENSE",
)

patch(
    name = "fix_coyote",
    description = "Fixes an off-by-one in the coyote parser.",
    file = "fix_coyote.patch",
    integrity = ["sha256-ctb+vLu9gd8hOWuyikCrcmpVsvR8rBzQ5oTddWri88A="],
    type = "unofficial",
)

patch(
    name = "fix_cve",
    description = "Backport of the upstream fix.",
    integrity = ["sha256-47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU="],
    resolves = ["CVE-2024-0001"],
    type = "backport",
    url = "https://example.com/coyote/cve-2024-0001.patch",
)

cc_library(
    name = "acme",
    srcs = ["coyote.cc"],
)
