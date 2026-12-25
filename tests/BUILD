load("//:copyright_notice_failure_test.bzl", "copyright_notice_failure_test")
load("@package_metadata//licenses/rules:license.bzl", "license")
load("@package_metadata//licenses/rules:license_conjunction.bzl", "license_conjunction")
load("@package_metadata//licenses/rules:license_disjunction.bzl", "license_disjunction")
load("@package_metadata//licenses/rules:license_exception.bzl", "license_exception")
load("@package_metadata//licenses/rules:license_exception_kind.bzl", "license_exception_kind")
load("@package_metadata//licenses/rules:license_kind.bzl", "license_kind")
load("@package_metadata//purl:purl.bzl", "purl")
load("@package_metadata//rules:package_metadata.bzl", "package_metadata")
load("//:custom_attribute_test.bzl", "custom_attribute_test")
load("//:integrity_failure_test.bzl", "integrity_failure_test")
load("//:license_exception_test.bzl", "license_exception_test")
load("//:license_expression_analysis_test.bzl", "license_expression_case_test", "license_group_failure_test", "license_expression_custom_kinds_test", "license_expression_failure_test", "license_expression_graph_test", "license_expression_or_later_test", "license_expression_parsing_tests")
load("//:license_json_test.bzl", "license_json_test")
load("//:license_kind_test.bzl", "license_kind_test")
load("//:multiple_attributes_test.bzl", "multiple_attributes_tests")
load("//:purl_test.bzl", "purl_bazel_registry_test")
load("//:sbom_concluded_licenses_test.bzl", "license_conclusion_failure_test")
load("//:spdx_alias_test.bzl", "spdx_alias_test")

package_metadata(
    name = "package_metadata",
    attributes = [
        ":license",
    ],
    purl = purl.bazel(
        module_name(),
        module_version(),
    ),
    visibility = ["//visibility:public"],
)

license(
    name = "license",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
    text = "LICENSE",
)

purl_bazel_registry_test(
    name = "purl_bazel_registry_test",
)

license_kind_test(
    name = "license_kind_info_plain_test",
    kind = "@package_metadata//licenses/spdx:MIT",
)

license_kind_test(
    name = "license_kind_info_deprecated_test",
    deprecation = "Deprecated since SPDX license list 3.0; use GPL-2.0-only or GPL-2.0-or-later (GPL-2.0+) instead.",
    kind = "@package_metadata//licenses/spdx:GPL-2.0",
)

spdx_alias_test(
    name = "spdx_license_alias_test",
    identifier = "MIT",
    lowercase = "@package_metadata//licenses/spdx:mit",
    official = "@package_metadata//licenses/spdx:MIT",
)

license_exception_kind(
    name = "test_exception",
    full_name = "Test exception",
    identifier = "AdditionRef-test-exception",
)

license_exception_test(
    name = "license_exception_info_test",
    exception = ":test_exception",
    exception_name = "Test exception",
    identifier = "AdditionRef-test-exception",
)

license(
    name = "single_license",
    kind = "@package_metadata//licenses/spdx:MIT",
    tags = ["manual"],
)

license_json_test(
    name = "license_json_single_test",
    expected = "testdata/single.license.json",
    license = ":single_license",
)

# Not on the SPDX list, and without the LicenseRef- prefix.
license_kind(
    name = "unprefixed_kind",
    full_name = "ACME License",
    identifier = "acme",
    tags = ["manual"],
)

license_kind(
    name = "acme_kind",
    full_name = "ACME",
    identifier = "LicenseRef-acme",
)

license(
    name = "custom_license",
    kind = ":unprefixed_kind",
    tags = ["manual"],
)

license_json_test(
    name = "license_json_custom_test",
    expected = "testdata/custom.license.json",
    license = ":custom_license",
)

license(
    name = "expression_license",
    expression = "MIT OR (Apache-2.0 AND GPL-2.0-only WITH Classpath-exception-2.0) OR LicenseRef-acme",
    kinds = [":acme_kind"],
    tags = ["manual"],
)

license(
    name = "texts_license",
    expression = "MIT OR Apache-2.0",
    texts = {
        "MIT": "testdata/LICENSE-MIT",
        "apache-2.0": "testdata/LICENSE-APACHE",
    },
)

license_json_test(
    name = "license_json_texts_test",
    expected = "testdata/texts.license.json",
    license = ":texts_license",
)

license(
    name = "copyright_notices_license",
    copyright_notices = {
        "MIT": ["Copyright © 2026 The authors"],
        "apache-2.0": [
            "Copyright © 2019 A. Cöntributor",
            "Copyright © 2020 B. Cöntributor",
        ],
    },
    expression = "MIT OR Apache-2.0 WITH LLVM-exception",
)

license_json_test(
    name = "license_json_copyright_notices_test",
    expected = "testdata/copyright_notices.license.json",
    license = ":copyright_notices_license",
)

license(
    name = "copyright_notices_single_license",
    copyright_notices = ["Copyright © 2026 The authors"],
    kind = "@package_metadata//licenses/spdx:MIT",
)

license_json_test(
    name = "license_json_copyright_notices_single_test",
    expected = "testdata/copyright_notices_single.license.json",
    license = ":copyright_notices_single_license",
)

license_expression_parsing_tests(
    name = "license_expression_parsing_tests",
    kinds = [
        ":acme_kind",
        ":custom_exception",
    ],
)

license_expression_graph_test(
    name = "license_expression_graph_test",
    expression = "MIT OR GPL-2.0-only WITH Classpath-exception-2.0",
)

license_expression_failure_test(
    name = "license_expression_with_non_exception_test",
    expression = "MIT WITH Apache-2.0",
    message = "'Apache-2.0' is not a license exception and cannot follow 'WITH'",
)

license_expression_failure_test(
    name = "license_expression_exception_as_license_test",
    expression = "Classpath-exception-2.0 OR MIT",
    message = "'Classpath-exception-2.0' is a license exception and can only follow 'WITH'",
)

license_expression_failure_test(
    name = "license_expression_missing_kind_test",
    expression = "MIT OR LicenseRef-unknown",
    message = "no license kind for 'LicenseRef-unknown'",
)

license_expression_failure_test(
    name = "license_expression_unknown_spdx_id_test",
    expression = "MIT OR Foo-1.0",
    message = "no license kind for 'Foo-1.0'",
)

license_exception_kind(
    name = "custom_exception",
    full_name = "ACME linking exception",
    identifier = "AdditionRef-acme-linking",
)

license_expression_custom_kinds_test(
    name = "license_expression_custom_kinds_test",
    expression = "MIT OR (LicenseRef-acme WITH AdditionRef-acme-linking)",
    kinds = [
        ":acme_kind",
        ":custom_exception",
    ],
)

license_expression_custom_kinds_test(
    name = "license_expression_references_case_insensitive_test",
    expression = "MIT OR (LicenseRef-ACME WITH AdditionRef-ACME-Linking)",
    kinds = [
        ":acme_kind",
        ":custom_exception",
    ],
)

license_expression_or_later_test(
    name = "license_expression_or_later_test",
    expression = "GPL-3.0+ OR LGPL-3.0-or-later OR CDDL-1.0+",
)

license_expression_case_test(
    name = "license_expression_case_test",
    expression = "mit OR gpl-2.0-ONLY WITH classpath-exception-2.0",
)

# All three operators, nested: AND inside OR, OR inside AND, WITH inside OR.
license(
    name = "all_operators_license",
    expression = "MIT OR (Apache-2.0 AND (LicenseRef-acme OR GPL-2.0-only WITH Classpath-exception-2.0)) OR (BSD-3-Clause AND LicenseRef-acme WITH AdditionRef-acme-linking)",
    kinds = [
        ":acme_kind",
        ":custom_exception",
    ],
    tags = ["manual"],
)

license_json_test(
    name = "license_json_all_operators_test",
    expected = "testdata/all_operators.license.json",
    license = ":all_operators_license",
)

license(
    name = "or_later_license",
    expression = "GPL-3.0+",
    tags = ["manual"],
)

license_json_test(
    name = "license_json_or_later_test",
    expected = "testdata/or_later.license.json",
    license = ":or_later_license",
)

license_kind(
    name = "invalid_identifier_kind",
    full_name = "Identifier with a character SPDX does not allow",
    identifier = "LicenseRef-acme_internal",
    tags = ["manual"],
)

license_kind(
    name = "addition_ref_kind",
    full_name = "Exception declared as a license",
    identifier = "AdditionRef-acme-exception",
    tags = ["manual"],
)

license_expression_failure_test(
    name = "license_kind_invalid_identifier_test",
    kind = ":invalid_identifier_kind",
    message = "invalid license identifier 'LicenseRef-acme_internal'*found '_'",
)

license_expression_failure_test(
    name = "license_kind_custom_or_later_test",
    kind = ":acme_kind",
    message = "'+' is not allowed after the license reference 'LicenseRef-acme'",
    or_later = True,
)

license_expression_failure_test(
    name = "license_kind_addition_ref_identifier_test",
    kind = ":addition_ref_kind",
    message = "invalid license identifier 'AdditionRef-acme-exception'*license_exception",
)

license_exception_kind(
    name = "invalid_identifier_exception",
    full_name = "Exception with a character SPDX does not allow",
    identifier = "AdditionRef-acme_internal",
    tags = ["manual"],
)

license_expression_failure_test(
    name = "license_exception_invalid_identifier_test",
    expression = "MIT WITH AdditionRef-acme_internal",
    kinds = [":invalid_identifier_exception"],
    message = "invalid license exception identifier 'AdditionRef-acme_internal'*found '_'",
)

multiple_attributes_tests(name = "multiple_attributes")

custom_attribute_test(
    name = "custom_attribute_test",
    golden = "testdata/custom_attribute_metadata.json",
)

copyright_notice_failure_test(
    name = "copyright_notice_blank_test",
    message = "`text` must not have an empty copyright notice",
    text = ["Copyright © 2026 The authors", "  "],
)

integrity_failure_test(
    name = "integrity_without_digest_test",
    message = "is not of the form <algorithm>-<base64 digest>",
    values = ["sha256"],
)

integrity_failure_test(
    name = "integrity_not_base64_test",
    message = "the digest is not base64",
    values = ["sha256-not base64!"],
)

integrity_failure_test(
    name = "integrity_impossible_length_test",
    message = "the digest is not base64",
    values = ["sha384-" + "A" * 65],
)

integrity_failure_test(
    name = "integrity_excess_padding_test",
    message = "the digest is not base64",
    values = ["sha256-" + "A" * 43 + "===="],
)

integrity_failure_test(
    name = "integrity_misplaced_padding_test",
    message = "the digest is not base64",
    values = ["sha256-" + "A" * 42 + "="],
)

integrity_failure_test(
    name = "integrity_wrong_size_test",
    message = "a sha256 digest has 32 bytes",
    values = ["sha256-AAAA"],
)

# The expression of https://github.com/bazel-contrib/supply-chain/issues/298,
# declared as explicit targets (a graph of licenses, exceptions, conjunctions
# and disjunctions), each with the text of its own license file:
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

license_conjunction(
    name = "graph_license",
    licenses = [
        ":graph_mit",
        ":graph_choice",
    ],
)

license_disjunction(
    name = "graph_choice",
    licenses = [
        ":graph_apache",
        ":graph_acme",
        ":graph_noacme",
    ],
)

license(
    name = "graph_mit",
    exception = ":graph_llvm",
    kind = "@package_metadata//licenses/spdx:MIT",
    text = "testdata/LICENSE-MIT",
)

license_exception(
    name = "graph_llvm",
    kind = "@package_metadata//licenses/spdx:llvm-exception",
    text = "testdata/EXCEPTION-LLVM",
)

# No text: the text of Apache-2.0 is the one of the SPDX list.
license(
    name = "graph_apache",
    kind = "@package_metadata//licenses/spdx:Apache-2.0",
)

license(
    name = "graph_acme",
    exception = ":graph_acme_linking",
    kind = ":graph_acme_kind",
    text = "testdata/LICENSE-ACME",
)

license_exception(
    name = "graph_acme_linking",
    kind = ":graph_acme_linking_kind",
    text = "testdata/EXCEPTION-ACME-LINKING",
)

license(
    name = "graph_noacme",
    kind = ":graph_noacme_kind",
    text = "testdata/LICENSE-NOACME",
)

license_json_test(
    name = "license_json_graph_test",
    expected = "testdata/graph.license.json",
    license = ":graph_license",
)

# The same expression, from its string: the macro generates the graph above.
license(
    name = "graph_macro_license",
    expression = "(MIT WITH LLVM-exception) AND (Apache-2.0 OR LicenseRef-acme WITH AdditionRef-acme-linking OR LicenseRef-noacme)",
    kinds = [
        ":graph_acme_kind",
        ":graph_acme_linking_kind",
        ":graph_noacme_kind",
    ],
    texts = {
        "MIT": "testdata/LICENSE-MIT",
        "LLVM-exception": "testdata/EXCEPTION-LLVM",
        "LicenseRef-acme": "testdata/LICENSE-ACME",
        "AdditionRef-acme-linking": "testdata/EXCEPTION-ACME-LINKING",
        "LicenseRef-noacme": "testdata/LICENSE-NOACME",
    },
)

license_json_test(
    name = "license_json_graph_macro_test",
    expected = "testdata/graph_macro.license.json",
    license = ":graph_macro_license",
)

# The generated targets are independent: a node of the graph is a license too.
license_json_test(
    name = "license_json_graph_macro_node_test",
    expected = "testdata/graph_macro_node.license.json",
    license = ":graph_macro_license.or.1",
)

license_group_failure_test(
    name = "license_conjunction_one_license_test",
    licenses = [":graph_mit"],
    message = "a license conjunction needs at least two `licenses`",
)

# A generated name never repeats another one: the second `LicenseRef-dup` of the
# expression is `.LicenseRef-dup.2`, which is also the literal name of the
# identifier `LicenseRef-dup.2`.
license_kind(
    name = "dup_kind",
    full_name = "Duplicate",
    identifier = "LicenseRef-dup",
)

license_kind(
    name = "dup_2_kind",
    full_name = "Duplicate 2",
    identifier = "LicenseRef-dup.2",
)

license(
    name = "colliding_names_license",
    expression = "LicenseRef-dup OR LicenseRef-dup OR LicenseRef-dup.2",
    kinds = [
        ":dup_kind",
        ":dup_2_kind",
    ],
)

license_json_test(
    name = "license_json_colliding_names_test",
    expected = "testdata/colliding_names.license.json",
    license = ":colliding_names_license",
)

# The text of a root license with an exception stays the text of the whole
# attribute, next to the file of the license itself.
license(
    name = "root_text_license",
    expression = "LicenseRef-acme WITH AdditionRef-acme-linking",
    kinds = [
        ":graph_acme_kind",
        ":graph_acme_linking_kind",
    ],
    text = "testdata/LICENSE-NOACME",
    texts = {"LicenseRef-acme": "testdata/LICENSE-ACME"},
)

license_json_test(
    name = "license_json_root_text_test",
    expected = "testdata/root_text.license.json",
    license = ":root_text_license",
)

# One kind, spelled two ways: the file of `texts` goes to both operands.
license(
    name = "spellings_license",
    expression = "LicenseRef-acme OR LicenseRef-ACME",
    kinds = [":graph_acme_kind"],
    texts = {"LicenseRef-ACME": "testdata/LICENSE-ACME"},
)

license_json_test(
    name = "license_json_spellings_test",
    expected = "testdata/spellings.license.json",
    license = ":spellings_license",
)

# The text of a group used by another group covers its licenses without a text.
license(
    name = "nested_text_acme",
    kind = ":graph_acme_kind",
    text = "testdata/LICENSE-ACME",
)

license(
    name = "nested_text_noacme",
    kind = ":graph_noacme_kind",
)

license(
    name = "nested_text_mit",
    kind = "@package_metadata//licenses/spdx:MIT",
)

license_disjunction(
    name = "nested_text_child",
    licenses = [
        ":nested_text_acme",
        ":nested_text_noacme",
    ],
    text = "testdata/LICENSE-NOACME",
)

license_conjunction(
    name = "nested_text_parent",
    licenses = [
        ":nested_text_child",
        ":nested_text_mit",
    ],
)

license_json_test(
    name = "license_json_nested_group_text_child_test",
    expected = "testdata/nested_text_child.license.json",
    license = ":nested_text_child",
)

license_json_test(
    name = "license_json_nested_group_text_test",
    expected = "testdata/nested_text_parent.license.json",
    license = ":nested_text_parent",
)

license_conclusion_failure_test(
    name = "license_conclusion_not_a_purl_test",
    message = "`purl` 'acme/lib@1.0.0' is not valid",
    purl = "acme/lib@1.0.0",
)

license_conclusion_failure_test(
    name = "license_conclusion_subpath_test",
    message = "`purl` 'pkg:maven/org.acme/lib@1.0.0#sub' must not have a subpath",
    purl = "pkg:maven/org.acme/lib@1.0.0#sub",
)

license_conclusion_failure_test(
    name = "license_conclusion_version_and_vers_test",
    message = "`purl` 'pkg:maven/org.acme/lib@1.0.0' must not have a version when `vers` is set",
    purl = "pkg:maven/org.acme/lib@1.0.0",
    vers = "vers:semver/>=1.0.0",
)

license_conclusion_failure_test(
    name = "license_conclusion_invalid_vers_test",
    message = "`vers` 'vers:semver/>=2.0.0|<1.0.0' is not valid: constraints are not sorted by version",
    purl = "pkg:maven/org.acme/lib",
    vers = "vers:semver/>=2.0.0|<1.0.0",
)

license_conclusion_failure_test(
    name = "license_conclusion_unsupported_vers_type_test",
    message = "`vers` 'vers:maven/>=1.0' is not valid: unsupported type 'maven'",
    purl = "pkg:maven/org.acme/lib",
    vers = "vers:maven/>=1.0",
)
