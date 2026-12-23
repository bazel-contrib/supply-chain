# Reports of graphs with unusual shapes, checked against goldens.
# See ../golden_test.bzl to update them.

load("@bazel_skylib//rules:build_test.bzl", "build_test")
load("@package_metadata//attributes:ancestor.bzl", "ancestor")
load("@package_metadata//attributes:copyright_notice.bzl", "copyright_notice")
load("@package_metadata//attributes:cpe.bzl", "cpe")
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")
load("@package_metadata//licenses/rules:license_exception.bzl", "license_exception")
load("@package_metadata//licenses/rules:license_exception_kind.bzl", "license_exception_kind")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")
load("@package_metadata//attributes:originator.bzl", "originator")
load("@package_metadata//attributes:supplier.bzl", "supplier")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")
load("@supply_chain_tools//sbom:cyclonedx.bzl", "cyclonedx")
load("@supply_chain_tools//sbom:sbom.bzl", "sbom")
load("@supply_chain_tools//sbom:spdx.bzl", "spdx")
load("//sbom:expected_failure.bzl", "cyclonedx_expected_failure", "spdx_expected_failure")
load("//sbom:golden_test.bzl", "sbom_golden_test")

package_metadata(
    name = "app_metadata",
    purl = "pkg:generic/app@1.0.0",
)

# A package url without a version, and with each of the download qualifiers.
package_metadata(
    name = "unversioned_metadata",
    purl = "pkg:generic/unversioned",
)

package_metadata(
    name = "download_url_metadata",
    purl = "pkg:generic/download_url@1.2.3?download_url=https://example.com/download_url.tar.gz",
)

package_metadata(
    name = "url_download_metadata",
    purl = "pkg:generic/url_download@1.2.3?url_download=https://example.com/url_download.tar.gz",
)

filegroup(
    name = "unversioned",
    applicable_licenses = [":unversioned_metadata"],
)

filegroup(
    name = "download_url",
    applicable_licenses = [":download_url_metadata"],
)

filegroup(
    name = "url_download",
    applicable_licenses = [":url_download_metadata"],
)

filegroup(
    name = "qualifiers",
    srcs = [
        ":download_url",
        ":unversioned",
        ":url_download",
    ],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "qualifiers_sbom",
    target = ":qualifiers",
)

spdx(
    name = "qualifiers_spdx",
    format = "json-ld",
    sbom = ":qualifiers_sbom",
)

sbom_golden_test(
    name = "qualifiers_spdx_golden_test",
    golden = "testdata/qualifiers_spdx.json",
    report = ":qualifiers_spdx",
)

# Targets without metadata between packages (wrappers) and a package reached
# by several paths: its dependency edges must be kept, once each.
package_metadata(
    name = "direct_metadata",
    purl = "pkg:generic/direct@1.0.0",
)

package_metadata(
    name = "indirect_metadata",
    purl = "pkg:generic/indirect@1.0.0",
)

filegroup(
    name = "indirect",
    applicable_licenses = [":indirect_metadata"],
)

filegroup(
    name = "wrapper_a",
    srcs = [":indirect"],
)

filegroup(
    name = "wrapper_b",
    srcs = [":indirect"],
)

filegroup(
    name = "direct",
    srcs = [
        ":wrapper_a",
        ":wrapper_b",
    ],
    applicable_licenses = [":direct_metadata"],
)

filegroup(
    name = "root_wrapper",
    srcs = [":direct"],
)

filegroup(
    name = "wrapped",
    srcs = [":root_wrapper"],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "wrapped_sbom",
    target = ":wrapped",
)

spdx(
    name = "wrapped_spdx",
    format = "json-ld",
    sbom = ":wrapped_sbom",
)

sbom_golden_test(
    name = "wrapped_spdx_golden_test",
    golden = "testdata/wrapped_spdx.json",
    report = ":wrapped_spdx",
)

# No metadata on the root: the document is named after the first package.
filegroup(
    name = "no_root",
    srcs = [":direct"],
)

sbom(
    name = "no_root_sbom",
    require_root_metadata = False,
    target = ":no_root",
)

spdx(
    name = "no_root_spdx",
    format = "json-ld",
    sbom = ":no_root_sbom",
)

sbom_golden_test(
    name = "no_root_spdx_golden_test",
    golden = "testdata/no_root_spdx.json",
    report = ":no_root_spdx",
)

# No metadata at all.
filegroup(
    name = "empty",
)

sbom(
    name = "empty_sbom",
    require_root_metadata = False,
    target = ":empty",
)

spdx(
    name = "empty_spdx",
    format = "json-ld",
    sbom = ":empty_sbom",
)

sbom_golden_test(
    name = "empty_spdx_golden_test",
    golden = "testdata/empty_spdx.json",
    report = ":empty_spdx",
)

# A dependency on a generated file: the target lists the output of a rule with
# package metadata (like a java_binary and its _deploy.jar), here two of them.
# The package must be reported as a dependency of the target, once, and not left
# out of its dependency graph.
package_metadata(
    name = "generated_metadata",
    purl = "pkg:generic/generated@1.0.0",
)

genrule(
    name = "generated",
    outs = [
        "generated.txt",
        "generated_other.txt",
    ],
    applicable_licenses = [":generated_metadata"],
    cmd = "echo generated > $(location generated.txt) && echo other > $(location generated_other.txt)",
)

filegroup(
    name = "generated_file_app",
    srcs = [
        ":generated.txt",
        ":generated_other.txt",
    ],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "generated_file_sbom",
    target = ":generated_file_app",
)

spdx(
    name = "generated_file_spdx",
    format = "json-ld",
    sbom = ":generated_file_sbom",
)

sbom_golden_test(
    name = "generated_file_spdx_golden_test",
    golden = "testdata/generated_file_spdx.json",
    report = ":generated_file_spdx",
)

# A root without dependencies, alone in the report: CycloneDX has to declare it
# with an empty dependency list, since a component absent from the dependency
# graph has unknown dependencies.
filegroup(
    name = "root_only",
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "root_only_sbom",
    target = ":root_only",
)

cyclonedx(
    name = "root_only_cyclonedx",
    sbom = ":root_only_sbom",
)

sbom_golden_test(
    name = "root_only_cyclonedx_golden_test",
    golden = "testdata/root_only_cyclonedx.json",
    report = ":root_only_cyclonedx",
)

# The CPEs of a package. SPDX reports every one of them, as an external
# identifier of the type of its CPE version. CycloneDX has room for a single
# CPE, so it reports the first one and keeps the others as properties.
cpe(
    name = "cpe_single",
    identifiers = ["cpe:2.3:a:acme:single:1.0.0:*:*:*:*:*:*:*"],
)

cpe(
    name = "cpe_many",
    identifiers = [
        "cpe:2.3:a:acme:many:1.0.0:*:*:*:*:*:*:*",
        "cpe:/a:acme:many:1.0.0",
        "cpe:2.3:a:acme_inc:many:1.0.0:*:*:*:*:*:*:*",
    ],
)

package_metadata(
    name = "single_cpe_metadata",
    attributes = [":cpe_single"],
    purl = "pkg:generic/single@1.0.0",
)

package_metadata(
    name = "many_cpes_metadata",
    attributes = [":cpe_many"],
    purl = "pkg:generic/many@1.0.0",
)

filegroup(
    name = "single_cpe",
    applicable_licenses = [":single_cpe_metadata"],
)

filegroup(
    name = "many_cpes",
    applicable_licenses = [":many_cpes_metadata"],
)

# A package without a CPE, next to the ones with.
filegroup(
    name = "cpe_app",
    srcs = [
        ":download_url",
        ":many_cpes",
        ":single_cpe",
    ],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "cpe_sbom",
    target = ":cpe_app",
)

spdx(
    name = "cpe_spdx",
    sbom = ":cpe_sbom",
)

sbom_golden_test(
    name = "cpe_spdx_golden_test",
    golden = "testdata/cpe_spdx.json",
    report = ":cpe_spdx",
)

cyclonedx(
    name = "cpe_cyclonedx",
    sbom = ":cpe_sbom",
)

sbom_golden_test(
    name = "cpe_cyclonedx_golden_test",
    golden = "testdata/cpe_cyclonedx.json",
    report = ":cpe_cyclonedx",
)

# A CPE that is neither a CPE 2.2 URI nor a CPE 2.3 formatted string is an error.
cpe(
    name = "cpe_malformed",
    identifiers = ["cpe:2.3:a:acme"],
)

package_metadata(
    name = "malformed_cpe_metadata",
    attributes = [":cpe_malformed"],
    purl = "pkg:generic/malformed@1.0.0",
)

filegroup(
    name = "malformed_cpe",
    applicable_licenses = [":malformed_cpe_metadata"],
)

sbom(
    name = "malformed_cpe_sbom",
    target = ":malformed_cpe",
)

spdx_expected_failure(
    name = "malformed_cpe_spdx",
    format = "json-ld",
    message = "is not a CPE 2.2 URI",
    sbom = ":malformed_cpe_sbom",
)

build_test(
    name = "malformed_cpe_spdx_test",
    targets = [":malformed_cpe_spdx"],
)

# The organization that originated a package is inferred from the namespace of
# its purl for the hosts where the namespace is the owner of the repository
# (github, gitlab, bitbucket), and for no other type: the namespace of a maven
# group or of an npm scope is not necessarily an organization.
package_metadata(
    name = "github_metadata",
    purl = "pkg:github/acmecorp/inferred@1.0.0",
)

package_metadata(
    name = "maven_metadata",
    purl = "pkg:maven/org.acme/not_inferred@1.0.0",
)

filegroup(
    name = "github",
    applicable_licenses = [":github_metadata"],
)

filegroup(
    name = "maven",
    applicable_licenses = [":maven_metadata"],
)

filegroup(
    name = "originated",
    srcs = [
        ":github",
        ":maven",
    ],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "originated_sbom",
    target = ":originated",
)

spdx(
    name = "originated_spdx",
    format = "json-ld",
    sbom = ":originated_sbom",
)

sbom_golden_test(
    name = "originated_spdx_golden_test",
    golden = "testdata/originated_spdx.json",
    report = ":originated_spdx",
)

# CycloneDX reads the attribute in its own generator, so it needs its own check
# that the error reaches the report.
cyclonedx_expected_failure(
    name = "malformed_cpe_cyclonedx",
    format = "json",
    message = "is not a CPE 2.2 URI",
    sbom = ":malformed_cpe_sbom",
)

build_test(
    name = "malformed_cpe_cyclonedx_test",
    targets = [":malformed_cpe_cyclonedx"],
)

# A license expression with a license file per identifier: `MIT` has its own
# text, `Apache-2.0` has none, and the custom `LicenseRef-acme` has its own.
license_kind(
    name = "acme_kind",
    full_name = "ACME License",
    identifier = "LicenseRef-acme",
)

license(
    name = "texts_license",
    expression = "MIT OR Apache-2.0 OR LicenseRef-acme",
    kinds = [":acme_kind"],
    texts = {
        "MIT": "testdata/licenses/LICENSE-MIT",
        "LicenseRef-acme": "testdata/licenses/LICENSE-ACME",
    },
)

package_metadata(
    name = "texts_metadata",
    attributes = [":texts_license"],
    purl = "pkg:generic/texts@1.0.0",
)

filegroup(
    name = "texts",
    applicable_licenses = [":texts_metadata"],
)

filegroup(
    name = "texts_app",
    srcs = [":texts"],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "texts_sbom",
    target = ":texts_app",
)

cyclonedx(
    name = "texts_cyclonedx",
    sbom = ":texts_sbom",
)

sbom_golden_test(
    name = "texts_cyclonedx_golden_test",
    golden = "testdata/texts_cyclonedx.json",
    report = ":texts_cyclonedx",
)

spdx(
    name = "texts_spdx",
    format = "json-ld",
    sbom = ":texts_sbom",
)

sbom_golden_test(
    name = "texts_spdx_golden_test",
    golden = "testdata/texts_spdx.json",
    report = ":texts_spdx",
)

# The expression of https://github.com/bazel-contrib/supply-chain/issues/298,
# as explicit targets, each with the text of its own license file.
#
#   (MIT WITH LLVM-exception) AND
#   (Apache-2.0 OR LicenseRef-acme WITH AdditionRef-acme-linking OR LicenseRef-noacme)
license_kind(
    name = "graph_acme_kind",
    full_name = "ACME License",
    identifier = "LicenseRef-acme",
)

license_kind(
    name = "graph_noacme_kind",
    full_name = "No-ACME License",
    identifier = "LicenseRef-noacme",
)

license_exception_kind(
    name = "graph_acme_linking_kind",
    full_name = "ACME linking exception",
    identifier = "AdditionRef-acme-linking",
)

license_exception(
    name = "graph_llvm",
    kind = "@package_metadata//licenses/spdx:llvm-exception",
    text = "testdata/licenses/EXCEPTION-LLVM",
)

license_exception(
    name = "graph_acme_linking",
    kind = ":graph_acme_linking_kind",
    text = "testdata/licenses/EXCEPTION-ACME-LINKING",
)

license(
    name = "graph_mit",
    exception = ":graph_llvm",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "testdata/licenses/LICENSE-MIT",
)

license(
    name = "graph_apache",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
)

license(
    name = "graph_acme",
    exception = ":graph_acme_linking",
    kind = ":graph_acme_kind",
    text = "testdata/licenses/LICENSE-ACME",
)

license(
    name = "graph_noacme",
    kind = ":graph_noacme_kind",
    text = "testdata/licenses/LICENSE-NOACME",
)

license_disjunction(
    name = "graph_choice",
    licenses = [
        ":graph_apache",
        ":graph_acme",
        ":graph_noacme",
    ],
)

license_conjunction(
    name = "graph_license",
    licenses = [
        ":graph_mit",
        ":graph_choice",
    ],
)

package_metadata(
    name = "graph_metadata",
    attributes = [":graph_license"],
    purl = "pkg:generic/graph@1.0.0",
)

filegroup(
    name = "graph",
    applicable_licenses = [":graph_metadata"],
)

filegroup(
    name = "graph_app",
    srcs = [":graph"],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "graph_sbom",
    target = ":graph_app",
)

cyclonedx(
    name = "graph_cyclonedx",
    sbom = ":graph_sbom",
)

sbom_golden_test(
    name = "graph_cyclonedx_golden_test",
    golden = "testdata/graph_cyclonedx.json",
    report = ":graph_cyclonedx",
)

spdx(
    name = "graph_spdx",
    format = "json-ld",
    sbom = ":graph_sbom",
)

sbom_golden_test(
    name = "graph_spdx_golden_test",
    golden = "testdata/graph_spdx.json",
    report = ":graph_spdx",
)

# A package derived from another one, such as a JDK distribution built from
# OpenJDK. The ancestor is described by a `package_metadata` of its own, and is
# reported as a CycloneDX `pedigree.ancestor` and as an SPDX package that the
# package is a descendant of. Its CPE lets a tool match the CVEs of the
# upstream project.
supplier(
    name = "azul_supplier",
    entity_name = "Azul Systems, Inc.",
)

originator(
    name = "azul_originator",
    entity_name = "Azul Systems, Inc.",
)

cpe(
    name = "openjdk_cpe",
    identifiers = ["cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*"],
)

supplier(
    name = "openjdk_supplier",
    entity_name = "Oracle Corporation",
)

originator(
    name = "openjdk_originator",
    entity_name = "OpenJDK Community",
)

package_metadata(
    name = "openjdk_metadata",
    attributes = [
        ":openjdk_cpe",
        ":openjdk_originator",
        ":openjdk_supplier",
    ],
    purl = "pkg:generic/openjdk@21.0.8",
)

ancestor(
    name = "openjdk_ancestor",
    package_metadata = ":openjdk_metadata",
)

package_metadata(
    name = "zulu_metadata",
    attributes = [
        ":azul_originator",
        ":azul_supplier",
        ":openjdk_ancestor",
    ],
    purl = "pkg:generic/zulu@Zulu21.44%2B17-CA",
)

filegroup(
    name = "zulu",
    applicable_licenses = [":zulu_metadata"],
)

filegroup(
    name = "ancestor_app",
    srcs = [":zulu"],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "ancestor_sbom",
    target = ":ancestor_app",
)

[
    [
        spdx(
            name = "ancestor_{}".format(name),
            format = format,
            sbom = ":ancestor_sbom",
        ),
        sbom_golden_test(
            name = "ancestor_{}_golden_test".format(name),
            golden = "testdata/ancestor_{}.json".format(name),
            report = ":ancestor_{}".format(name),
        ),
    ]
    for name, format in {
        "spdx": "json-ld",
    }.items()
]

cyclonedx(
    name = "ancestor_cyclonedx",
    sbom = ":ancestor_sbom",
)

sbom_golden_test(
    name = "ancestor_cyclonedx_golden_test",
    golden = "testdata/ancestor_cyclonedx.json",
    report = ":ancestor_cyclonedx",
)

# The CycloneDX `copyright` and the SPDX `copyrightText` aggregate the notices
# of the package and of its licenses, one per line. Each notice is also kept on
# its own: the notices of the package are component properties (CycloneDX) and
# SPDX annotations, and those of a license are properties of its license
# entry (CycloneDX) and SPDX annotations, as neither format has a copyright on
# a license.
license(
    name = "copyrighted_license",
    copyright_notices = {
        "MIT": ["Copyright © 2026 The authors of this stuff."],
        "Apache-2.0": ["Copyright © 2010 C. Cöntributor"],
    },
    expression = "MIT OR Apache-2.0",
)

copyright_notice(
    name = "copyrighted_notice",
    text = [
        "Copyright © 2026 The authors of this stuff.",
        "Copyright © 1999 A. Cöntributor",
    ],
)

package_metadata(
    name = "copyrighted_metadata",
    attributes = [
        ":copyrighted_license",
        ":copyrighted_notice",
    ],
    purl = "pkg:generic/copyrighted@1.0.0",
)

filegroup(
    name = "copyrighted",
    applicable_licenses = [":copyrighted_metadata"],
)

filegroup(
    name = "copyright_app",
    srcs = [":copyrighted"],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "copyright_sbom",
    target = ":copyright_app",
)

spdx(
    name = "copyright_spdx",
    format = "json-ld",
    sbom = ":copyright_sbom",
)

sbom_golden_test(
    name = "copyright_spdx_golden_test",
    golden = "testdata/copyright_spdx.json",
    report = ":copyright_spdx",
)

cyclonedx(
    name = "copyright_cyclonedx",
    sbom = ":copyright_sbom",
)

sbom_golden_test(
    name = "copyright_cyclonedx_golden_test",
    golden = "testdata/copyright_cyclonedx.json",
    report = ":copyright_cyclonedx",
)

# A notice declared both on the package and on its license is aggregated once,
# and stays on each of them.
copyright_notice(
    name = "overlap_notice",
    text = [
        "Copyright © 2026 The authors of this stuff.",
        "Copyright © 1999 A. Cöntributor",
    ],
)

license(
    name = "overlap_license",
    copyright_notices = ["Copyright © 1999 A. Cöntributor"],
    kind = "@package_metadata//licenses/spdx:MIT",
)

package_metadata(
    name = "overlap_metadata",
    attributes = [
        ":overlap_license",
        ":overlap_notice",
    ],
    purl = "pkg:generic/overlap@1.0.0",
)

filegroup(
    name = "overlap",
    applicable_licenses = [":overlap_metadata"],
)

filegroup(
    name = "overlap_app",
    srcs = [":overlap"],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "overlap_sbom",
    target = ":overlap_app",
)

spdx(
    name = "overlap_spdx",
    format = "json-ld",
    sbom = ":overlap_sbom",
)

sbom_golden_test(
    name = "overlap_spdx_golden_test",
    golden = "testdata/overlap_spdx.json",
    report = ":overlap_spdx",
)

cyclonedx(
    name = "overlap_cyclonedx",
    sbom = ":overlap_sbom",
)

sbom_golden_test(
    name = "overlap_cyclonedx_golden_test",
    golden = "testdata/overlap_cyclonedx.json",
    report = ":overlap_cyclonedx",
)
