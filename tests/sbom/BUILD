load("@bazel_skylib//rules:build_test.bzl", "build_test")
load("@bazel_skylib//rules:write_file.bzl", "write_file")
load("@jq.bzl//jq:jq.bzl", "jq_test")
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_exception_kind.bzl", "license_exception_kind")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")
load("@rules_shell//shell:sh_test.bzl", "sh_test")
load("@supply_chain_tools//sbom:cyclonedx.bzl", "cyclonedx")
load("@supply_chain_tools//sbom:license_conclusion.bzl", "license_conclusion")
load("@supply_chain_tools//sbom:sbom.bzl", "sbom")
load("@supply_chain_tools//sbom:spdx.bzl", "spdx")
load(":expected_failure.bzl", "cyclonedx_expected_failure", "spdx_expected_failure")
load(":golden_test.bzl", "sbom_golden_test", "sbom_timestamp_test")
load(":manifest.bzl", "concluded_licenses_manifest")
load(":strict_validations_test.bzl", "strict_validations_test_suite")

license(
    name = "app_license",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
)

package_metadata(
    name = "app_metadata",
    attributes = [":app_license"],
    purl = "pkg:generic/app@1.0.0",
)

# Not on the SPDX list: reported by name.
license_kind(
    name = "acme_kind",
    full_name = "ACME License",
    identifier = "LicenseRef-acme",
)

license(
    name = "custom_license",
    kind = ":acme_kind",
)

package_metadata(
    name = "custom_metadata",
    attributes = [":custom_license"],
    purl = "pkg:generic/custom@1.0.0",
)

license_exception_kind(
    name = "acme_linking_kind",
    full_name = "ACME linking exception",
    identifier = "AdditionRef-acme-linking",
)

license(
    name = "choice_license",
    expression = "MIT OR (Apache-2.0 AND LicenseRef-acme)",
    kinds = [":acme_kind"],
)

package_metadata(
    name = "choice_metadata",
    attributes = [":choice_license"],
    purl = "pkg:generic/choice@1.0.0",
)

license(
    name = "exception_license",
    expression = "GPL-2.0-only WITH Classpath-exception-2.0 OR LicenseRef-acme WITH AdditionRef-acme-linking",
    kinds = [
        ":acme_kind",
        ":acme_linking_kind",
    ],
)

package_metadata(
    name = "exception_metadata",
    attributes = [":exception_license"],
    purl = "pkg:generic/with_exception@1.0.0",
)

license(
    name = "or_later_license",
    expression = "GPL-3.0+",
)

package_metadata(
    name = "or_later_metadata",
    attributes = [":or_later_license"],
    purl = "pkg:generic/or_later@1.0.0",
)

package_metadata(
    name = "unlicensed_metadata",
    purl = "pkg:generic/unlicensed@1.0.0",
)

filegroup(
    name = "app",
    srcs = [
        ":choice",
        ":custom",
        ":or_later",
        ":unlicensed",
        ":with_exception",
    ],
    applicable_licenses = [":app_metadata"],
)

filegroup(
    name = "choice",
    applicable_licenses = [":choice_metadata"],
)

filegroup(
    name = "with_exception",
    applicable_licenses = [":exception_metadata"],
)

filegroup(
    name = "or_later",
    applicable_licenses = [":or_later_metadata"],
)

filegroup(
    name = "custom",
    applicable_licenses = [":custom_metadata"],
)

filegroup(
    name = "unlicensed",
    applicable_licenses = [":unlicensed_metadata"],
)

sbom(
    name = "app_sbom",
    target = ":app",
)

spdx(
    name = "app_spdx",
    format = "json-ld",
    sbom = ":app_sbom",
)

cyclonedx(
    name = "app_cyclonedx",
    sbom = ":app_sbom",
)

# The serial number and the document namespace of a report come from a file, so
# that a build can produce them, for example from its workspace status.
write_file(
    name = "serial_number",
    out = "serial_number.txt",
    content = ["urn:uuid:7c9e6679-7425-40de-944b-e07fc1f90ae7"],
)

write_file(
    name = "document_namespace",
    out = "document_namespace.txt",
    content = ["https://example.com/spdxdocs/app-1.0.0-4d3c2b1a"],
)

cyclonedx(
    name = "app_cyclonedx_serial_number",
    sbom = ":app_sbom",
    serial_number = ":serial_number",
)

spdx(
    name = "app_spdx_document_namespace",
    document_namespace = ":document_namespace",
    format = "json-ld",
    sbom = ":app_sbom",
)

sbom_golden_test(
    name = "app_spdx_golden_test",
    golden = "testdata/app_spdx.json",
    report = ":app_spdx",
)

sbom_golden_test(
    name = "app_cyclonedx_golden_test",
    golden = "testdata/app_cyclonedx.json",
    report = ":app_cyclonedx",
)

sbom_golden_test(
    name = "app_cyclonedx_serial_number_golden_test",
    golden = "testdata/app_cyclonedx_serial_number.json",
    report = ":app_cyclonedx_serial_number",
)

sbom_golden_test(
    name = "app_spdx_document_namespace_golden_test",
    golden = "testdata/app_spdx_document_namespace.json",
    report = ":app_spdx_document_namespace",
)

# License files. A single license reports the text of its file; in an
# expression, an identifier without a file of its own gets the one of the
# attribute, when another identifier has a file of its own.
license(
    name = "single_text_license",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "testdata/LICENSE-PACKAGE",
)

package_metadata(
    name = "single_text_metadata",
    attributes = [":single_text_license"],
    purl = "pkg:generic/single_text@1.0.0",
)

license(
    name = "fallback_text_license",
    expression = "MIT OR LicenseRef-acme",
    kinds = [":acme_kind"],
    text = "testdata/LICENSE-PACKAGE",
    texts = {"LicenseRef-acme": "testdata/LICENSE-ACME"},
)

package_metadata(
    name = "fallback_text_metadata",
    attributes = [":fallback_text_license"],
    purl = "pkg:generic/fallback_text@1.0.0",
)

filegroup(
    name = "single_text",
    applicable_licenses = [":single_text_metadata"],
)

filegroup(
    name = "fallback_text",
    applicable_licenses = [":fallback_text_metadata"],
)

filegroup(
    name = "texts_app",
    srcs = [
        ":fallback_text",
        ":single_text",
    ],
    applicable_licenses = [":app_metadata"],
)

sbom(
    name = "texts_app_sbom",
    target = ":texts_app",
)

cyclonedx(
    name = "texts_app_cyclonedx",
    sbom = ":texts_app_sbom",
)

spdx(
    name = "texts_app_spdx",
    format = "json-ld",
    sbom = ":texts_app_sbom",
)

sbom_golden_test(
    name = "texts_app_cyclonedx_golden_test",
    golden = "testdata/texts_app_cyclonedx.json",
    report = ":texts_app_cyclonedx",
)

sbom_golden_test(
    name = "texts_app_spdx_golden_test",
    golden = "testdata/texts_app_spdx.json",
    report = ":texts_app_spdx",
)

strict_validations_test_suite(
    name = "strict_validations_tests",
    cyclonedx = ":app_cyclonedx",
    spdx = ":app_spdx",
)

# The time of a report is the Unix epoch unless the build is stamped. The golden
# tests pin it, so these look at the reports as they are generated.
sbom_timestamp_test(
    name = "app_cyclonedx_timestamp_test",
    path = ".metadata.timestamp",
    report = ":app_cyclonedx",
)

sbom_timestamp_test(
    name = "app_spdx_timestamp_test",
    path = '[.. | objects | select(has("created")) | .created] | first',
    report = ":app_spdx",
)

# A serial number or a document namespace that is not valid is an error, and
# nothing is written.
[
    [
        write_file(
            name = "{}_serial_number".format(case),
            out = "{}_serial_number.txt".format(case),
            content = [content],
        ),
        cyclonedx_expected_failure(
            name = "{}_serial_number_cyclonedx".format(case),
            format = "json",
            message = "must contain a serial number in lowercase urn:uuid form",
            sbom = ":app_sbom",
            serial_number = ":{}_serial_number".format(case),
        ),
        build_test(
            name = "{}_serial_number_test".format(case),
            targets = [":{}_serial_number_cyclonedx".format(case)],
        ),
    ]
    for case, content in [
        ("malformed", "not-a-serial-number"),
        # The CycloneDX schema only accepts lowercase hexadecimal digits.
        ("uppercase", "urn:uuid:7C9E6679-7425-40DE-944B-E07FC1F90AE7"),
    ]
]

[
    [
        write_file(
            name = "{}_document_namespace".format(case),
            out = "{}_document_namespace.txt".format(case),
            content = content,
        ),
        spdx_expected_failure(
            name = "{}_document_namespace_spdx".format(case),
            document_namespace = ":{}_document_namespace".format(case),
            format = "json-ld",
            message = message,
            sbom = ":app_sbom",
        ),
        build_test(
            name = "{}_document_namespace_test".format(case),
            targets = [":{}_document_namespace_spdx".format(case)],
        ),
    ]
    for case, content, message in [
        ("empty", [], "must not be empty"),
        ("relative", ["example/spdxdocs/app"], "absolute URI"),
        ("fragment", ["https://example.com/spdxdocs/app#document"], "fragment"),
    ]
]

# The examples: a graph mixing every kind of license declaration.
[
    sbom_golden_test(
        name = "examples_{}_golden_test".format(report),
        golden = "testdata/examples_{}.json".format(report),
        report = "@supply_chain_examples//sbom:{}".format(report),
    )
    for report in [
        "app_cyclonedx",
        "app_spdx_jsonld",
        "lib_with_third_party_deps_cyclonedx",
        "lib_with_third_party_deps_cyclonedx_no_patch_files",
        "lib_with_third_party_deps_spdx_jsonld",
    ]
]

# The declared and concluded license of each package, as an SPDX license
# expression, from the hasDeclaredLicense and hasConcludedLicense relationships.
# A package without a conclusion has a null one.
SPDX_LICENSES = """
.["@graph"] as $g
| def expression($id):
    ($g | map(select(.spdxId == $id))[0]) as $node
    | if $node.type == "expandedlicensing_ListedLicense" or $node.type == "expandedlicensing_ListedLicenseException" then $node.name
      elif $node.type == "expandedlicensing_DisjunctiveLicenseSet" then $node.expandedlicensing_member | map(expression(.)) | join(" OR ")
      elif $node.type == "expandedlicensing_ConjunctiveLicenseSet" then $node.expandedlicensing_member | map(expression(.)) | join(" AND ")
      elif $node.type == "expandedlicensing_WithAdditionOperator" then expression($node.expandedlicensing_subjectExtendableLicense) + " WITH " + expression($node.expandedlicensing_subjectAddition)
      else error("unexpected license node " + $id) end;
  def related($package; $type):
    [$g[] | select(.type == "Relationship" and .from == $package and .relationshipType == $type)][0].to[0] | if . == null then null else expression(.) end;
  [$g[] | select(.type == "software_Package")
    | {purl: .software_packageUrl, declared: related(.spdxId; "hasDeclaredLicense"), concluded: related(.spdxId; "hasConcludedLicense")}]
  | sort_by(.purl)
"""

CYCLONEDX_LICENSES = "[.metadata.component, .components[]] | map({purl, licenses, evidence: .evidence.licenses}) | sort_by(.purl)"

# Fixture graph for the end-to-end tests of `concluded_licenses`:
#
#   root                MIT
#   |- dual             MIT OR Apache-2.0      concluded to MIT
#   |  `- transitive    GPL-2.0-only OR MIT    concluded to Apache-2.0 WITH LLVM-exception
#   |- untouched        BSD-3-Clause           not overridden
#   |- libfoo_amd64     LGPL-2.1-only OR MIT   pkg:deb/debian/libfoo@1.0?arch=amd64
#   `- libfoo_arm64     LGPL-2.1-only OR MIT   pkg:deb/debian/libfoo@1.0?arch=arm64
#
# The two libfoo packages only differ by their qualifiers, so one conclusion
# for pkg:deb/debian/libfoo applies to both.

[
    [
        package_metadata(
            name = name + "_metadata",
            attributes = [":" + name + "_license"],
            purl = purl,
            tags = ["manual"],
        ),
        license(
            name = name + "_license",
            expression = expression,
            tags = ["manual"],
        ),
        filegroup(
            name = name,
            applicable_licenses = [":" + name + "_metadata"],
            srcs = srcs,
            tags = ["manual"],
        ),
    ]
    for name, purl, expression, srcs in [
        ("root", "pkg:generic/root@1.0.0", "MIT", [":dual", ":untouched", ":libfoo_amd64", ":libfoo_arm64"]),
        ("dual", "pkg:generic/dual@1.0.0", "MIT OR Apache-2.0", [":transitive"]),
        ("transitive", "pkg:generic/transitive@1.0.0", "GPL-2.0-only OR MIT", []),
        ("untouched", "pkg:generic/untouched@1.0.0", "BSD-3-Clause", []),
        ("libfoo_amd64", "pkg:deb/debian/libfoo@1.0?arch=amd64", "LGPL-2.1-only OR MIT", []),
        ("libfoo_arm64", "pkg:deb/debian/libfoo@1.0?arch=arm64", "LGPL-2.1-only OR MIT", []),
    ]
]

license(
    name = "mit",
    kind = "@package_metadata//licenses/spdx:MIT",
    tags = ["manual"],
)

license(
    name = "apache_llvm",
    expression = "Apache-2.0 WITH LLVM-exception",
    tags = ["manual"],
)

# By range of versions.
license_conclusion(
    name = "dual_conclusion",
    license = ":mit",
    purl = "pkg:generic/dual",
    tags = ["manual"],
    vers = "vers:semver/>=1.0.0|<2.0.0",
)

# By exact version.
license_conclusion(
    name = "transitive_conclusion",
    license = ":apache_llvm",
    purl = "pkg:generic/transitive@1.0.0",
    tags = ["manual"],
)

# Applies to the packages of every arch.
license_conclusion(
    name = "libfoo_conclusion",
    license = ":mit",
    purl = "pkg:deb/debian/libfoo",
    tags = ["manual"],
    vers = "vers:intdot/>=1.0|<2.0",
)

# Shared lists may have conclusions for packages that are not in this SBOM, or
# for versions that this SBOM does not have.
license_conclusion(
    name = "not_in_this_sbom_conclusion",
    license = ":mit",
    purl = "pkg:generic/not_in_this_sbom",
    tags = ["manual"],
)

license_conclusion(
    name = "untouched_other_versions_conclusion",
    license = ":mit",
    purl = "pkg:generic/untouched",
    tags = ["manual"],
    vers = "vers:semver/<1.0.0|>=2.0.0",
)

sbom(
    name = "concluded_sbom",
    concluded_licenses = [
        ":dual_conclusion",
        ":transitive_conclusion",
        ":libfoo_conclusion",
        ":not_in_this_sbom_conclusion",
        ":untouched_other_versions_conclusion",
    ],
    tags = ["manual"],
    target = ":root",
)

spdx(
    name = "concluded_spdx",
    sbom = ":concluded_sbom",
    tags = ["manual"],
)

cyclonedx(
    name = "concluded_cyclonedx",
    sbom = ":concluded_sbom",
    tags = ["manual"],
)

# Without `concluded_licenses`, the concluded license is the declared one.
sbom(
    name = "declared_sbom",
    tags = ["manual"],
    target = ":root",
)

spdx(
    name = "declared_spdx",
    sbom = ":declared_sbom",
    tags = ["manual"],
)

cyclonedx(
    name = "declared_cyclonedx",
    sbom = ":declared_sbom",
    tags = ["manual"],
)

# The reports generated by the rules, from `concluded_licenses` to the files,
# must have the declared and concluded licenses of //sbom/expected.
[
    jq_test(
        name = report + "_test",
        file1 = ":" + report,
        file2 = "expected/" + report + ".json",
        filter1 = filter,
    )
    for report, filter in {
        "concluded_spdx": SPDX_LICENSES,
        "declared_spdx": SPDX_LICENSES,
        "concluded_cyclonedx": CYCLONEDX_LICENSES,
        "declared_cyclonedx": CYCLONEDX_LICENSES,
    }.items()
]

# The `require_*` attributes must reach `cmd/sbom` (see concluded_licenses_cmd_test
# for what it does with them). Building these also checks that satisfied
# requirements do not fail the build.
sbom(
    name = "strict_sbom",
    concluded_licenses = [
        ":dual_conclusion",
        ":libfoo_conclusion",
        ":transitive_conclusion",
    ],
    require_matched_concluded_licenses = True,
    require_resolved_choices = True,
    tags = ["manual"],
    target = ":root",
)

concluded_licenses_manifest(
    name = "strict_manifest",
    sbom = ":strict_sbom",
    tags = ["manual"],
)

concluded_licenses_manifest(
    name = "lenient_manifest",
    sbom = ":concluded_sbom",
    tags = ["manual"],
)

build_test(
    name = "strict_sbom_test",
    targets = [":strict_sbom"],
)

jq_test(
    name = "strict_manifest_test",
    file1 = ":strict_manifest",
    file2 = "expected/strict_manifest.json",
    filter1 = "{require_resolved_choices, require_matched_concluded_licenses}",
)

jq_test(
    name = "lenient_manifest_test",
    file1 = ":lenient_manifest",
    file2 = "expected/lenient_manifest.json",
    filter1 = "{require_resolved_choices, require_matched_concluded_licenses}",
)

# Runs the `cmd/sbom` binary used by the `sbom` rule, to check the concluded
# licenses it puts in the classifications and the errors it fails with.
sh_test(
    name = "concluded_licenses_cmd_test",
    srcs = ["concluded_licenses_cmd_test.sh"],
    args = ["$(rootpath @supply-chain-go//cmd/sbom)"],
    data = ["@supply-chain-go//cmd/sbom"],
)
