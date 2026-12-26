"""Analysis tests for `license_conclusion` and the `concluded_licenses` of `sbom` targets."""

load("@package_metadata//licenses/rules:license.bzl", "license")
load("@rules_testing//lib:analysis_test.bzl", "analysis_test")
load("@rules_testing//lib:truth.bzl", "matching")
load("@supply_chain_tools//sbom:license_conclusion.bzl", "license_conclusion")
load("@supply_chain_tools//sbom:sbom.bzl", "sbom")

def license_conclusion_failure_test(*, name, message, purl, vers = ""):
    """Asserts that an `sbom` concluding a license for `purl` and `vers` fails with `message`."""
    native.filegroup(
        name = name + "_subject",
        tags = ["manual"],
    )
    license(
        name = name + "_license",
        kind = "@package_metadata//licenses/spdx:MIT",
        tags = ["manual"],
    )
    license_conclusion(
        name = name + "_conclusion",
        license = ":" + name + "_license",
        purl = purl,
        tags = ["manual"],
        vers = vers,
    )
    sbom(
        name = name + "_sbom",
        concluded_licenses = [":" + name + "_conclusion"],
        target = ":" + name + "_subject",
        require_root_metadata = False,
        tags = ["manual"],
    )
    analysis_test(
        name = name,
        impl = lambda env, target: env.expect.that_target(target).failures().contains_predicate(
            matching.str_matches("*" + message + "*"),
        ),
        target = name + "_sbom",
        expect_failure = True,
    )
