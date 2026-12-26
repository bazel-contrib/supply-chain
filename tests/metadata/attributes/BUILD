load("@bazel_skylib//rules:diff_test.bzl", "diff_test")
load("@jq.bzl//jq:jq.bzl", "jq")
load("@package_metadata//attributes:ancestor.bzl", "ancestor")
load("@package_metadata//attributes:copyright_notice.bzl", "copyright_notice")
load("@package_metadata//attributes:cpe.bzl", "cpe")
load("@package_metadata//attributes:hash.bzl", "hash")
load("@package_metadata//attributes:integrity.bzl", "integrity")
load("@package_metadata//attributes:originator.bzl", "originator")
load("@package_metadata//attributes:patch.bzl", "patch")
load("@package_metadata//attributes:supplier.bzl", "supplier")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

[
    [
        copyright_notice(
            name = "copyright_notice.{}".format(name),
            text = text,
        ),
        diff_test(
            name = "copyright_notice.{}.test".format(name),
            file1 = ":copyright_notice.{}".format(name),
            file2 = "testdata/copyright_notice/{}.json".format(name),
        ),
    ]
    for name, text in {
        "valid-1": [
            "Copyright © 2026 The authors of this stuff.",
            "Copyright © 1999 A. Cöntributor",
        ],
        "valid-2": [
            "Copyright © 1999 A. Cöntributor",
        ],
        "valid-3": [
            "Copyright © 2026 The authors of this stuff.",
        ],
    }.items()
]

[
    [
        cpe(
            name = "cpe.{}".format(name),
            identifiers = identifiers,
        ),
        diff_test(
            name = "cpe.{}.test".format(name),
            file1 = ":cpe.{}".format(name),
            file2 = "testdata/cpe/{}.json".format(name),
        ),
    ]
    for name, identifiers in {
        "valid-1": [
            "cpe:2.3:a:ntp:ntp:4.2.8:p3:*:*:*:*:*:*",
        ],
    }.items()
]

[
    [
        hash(
            name = "hash.{}".format(name),
            algorithm = algorithm,
            digest = digest,
        ),
        diff_test(
            name = "hash.{}.test".format(name),
            file1 = ":hash.{}".format(name),
            file2 = "testdata/hash/{}.json".format(name),
        ),
    ]
    for name, (algorithm, digest) in {
        "valid-1": ("sha256", "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"),
        # The digest is written in lowercase.
        "valid-2": ("sha3_256", "ABCDEF0123456789abcdef0123456789ABCDEF0123456789abcdef0123456789"),
        # Neither the algorithm nor the size of the digest is checked against a list.
        "valid-3": ("whirlpool", "00"),
    }.items()
]

# The legacy `integrity` declares a `hash` per value, named after its algorithm.
[
    diff_test(
        name = "{}.test".format(target.removeprefix(":")),
        file1 = target,
        file2 = "testdata/integrity/{}.json".format(target.removeprefix(":integrity.")),
    )
    for target in integrity(
        name = "integrity.valid-1",
        values = [
            "sha384-/u6/iE9tq+bsqNaONz1r5IjNql63ZOiVKQM2/+n/lpaG8qnTYumou93257LhRV8t",
            "sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q=",
        ],
    )
]

# An uppercase algorithm is written in lowercase, the URL-safe alphabet and the
# SRI options are accepted, an algorithm that is not known is declared as well,
# and an algorithm listed twice with the same digest is declared once.
[
    diff_test(
        name = "{}.test".format(target.removeprefix(":")),
        file1 = target,
        file2 = "testdata/integrity/{}.json".format(target.removeprefix(":integrity.")),
    )
    for target in integrity(
        name = "integrity.valid-2",
        values = [
            "SHA256--_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_-_8=?opt=1",
            "sha256-+/+/+/+/+/+/+/+/+/+/+/+/+/+/+/+/+/+/+/+/+/8=",
            "blake3-AAECAwQFBgcICQoLDA0ODw==",
        ],
    )
]

patch(
    name = "patch.valid-1",
    description = "Fixes a buffer overflow in the parser.",
    integrity = ["sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q="],
    resolves = ["CVE-2024-12345"],
    type = "backport",
    url = "https://example.com/patches/fix_overflow.patch",
)

diff_test(
    name = "patch.valid-1.test",
    file1 = ":patch.valid-1",
    file2 = "testdata/patch/valid-1.json",
)

patch(
    name = "patch.valid-2",
    description = "Local tweak.",
    file = "testdata/patch/local_tweak.patch",
    integrity = ["sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q="],
    type = "unofficial",
)

diff_test(
    name = "patch.valid-2.test",
    file1 = ":patch.valid-2",
    file2 = "testdata/patch/valid-2.json",
)

# The path of a file of an external repository is relative to the root of that
# repository, without the `../<repo>/` prefix of its `short_path`.
patch(
    name = "patch.external",
    description = "Patch of an external repository.",
    file = "@rules_license//:LICENSE",
    integrity = ["sha256-EbbT7lVO7feSmZBamPm5oE5JghC1nxUJTJFskdFQ51Q="],
    type = "monkey",
)

diff_test(
    name = "patch.external.test",
    file1 = ":patch.external",
    file2 = "testdata/patch/external.json",
)

# A `patch` allows multiple attributes of its kind: both end up, in order, in
# the same `package_metadata`.
package_metadata(
    name = "patch.multiple.package_metadata",
    attributes = [
        ":patch.valid-1",
        ":patch.valid-2",
    ],
    purl = "pkg:generic/patched@1.0.0",
)

[
    [
        supplier(
            name = "supplier.{}".format(name),
            email = email,
            entity_name = entity_name,
            type = agent_type,
            url = url,
        ),
        diff_test(
            name = "supplier.{}.test".format(name),
            file1 = ":supplier.{}".format(name),
            file2 = "testdata/supplier/{}.json".format(name),
        ),
    ]
    for name, entity_name, agent_type, url, email in [
        ("valid-1", "ACME Corp", "organization", "https://acme.example", "oss@acme.example"),
        ("valid-2", "A. Creator", "person", None, "creator@example"),
    ]
]

[
    [
        originator(
            name = "originator.{}".format(name),
            email = email,
            entity_name = entity_name,
            type = agent_type,
            url = url,
        ),
        diff_test(
            name = "originator.{}.test".format(name),
            file1 = ":originator.{}".format(name),
            file2 = "testdata/originator/{}.json".format(name),
        ),
    ]
    for name, entity_name, agent_type, url, email in [
        ("valid-1", "ACME Corp", "organization", "https://acme.example", "oss@acme.example"),
        ("valid-2", "A. Creator", "person", None, "creator@example"),
    ]
]

# Keeps only the file names, since the paths contain the configuration.
jq(
    name = "patch.multiple.actual",
    srcs = [":patch.multiple.package_metadata"],
    out = "patch.multiple.actual.json",
    args = ["-S"],
    filter = '.attributes |= map_values(if type == "array" then map(split("/") | last) else split("/") | last end)',
)

diff_test(
    name = "patch.multiple.test",
    file1 = "testdata/patch/multiple.json",
    file2 = ":patch.multiple.actual",
)

package_metadata(
    name = "ancestor.upstream.package_metadata",
    attributes = [":ancestor.upstream.cpe"],
    purl = "pkg:generic/openjdk@21.0.8",
)

cpe(
    name = "ancestor.upstream.cpe",
    identifiers = ["cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*"],
)

ancestor(
    name = "ancestor.upstream",
    package_metadata = ":ancestor.upstream.package_metadata",
)

# The attribute holds the path of the metadata of the ancestor. Keeps only the
# file name, since the path contains the configuration.
jq(
    name = "ancestor.upstream.actual",
    srcs = [":ancestor.upstream"],
    out = "ancestor.upstream.actual.json",
    args = ["-S"],
    filter = '.package_metadata |= (split("/") | last)',
)

diff_test(
    name = "ancestor.upstream.test",
    file1 = "testdata/ancestor/upstream.json",
    file2 = ":ancestor.upstream.actual",
)
