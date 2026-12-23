"""Analysis tests for `copyright_notice` targets with invalid values."""

load("@package_metadata//attributes:copyright_notice.bzl", "copyright_notice")
load("@rules_testing//lib:analysis_test.bzl", "analysis_test")
load("@rules_testing//lib:truth.bzl", "matching")

def copyright_notice_failure_test(*, name, text, message):
    """Asserts that analyzing a `copyright_notice` with `text` fails with `message`."""
    copyright_notice(
        name = name + "_copyright_notice",
        text = text,
        tags = ["manual"],
    )
    analysis_test(
        name = name,
        impl = lambda env, target: _failure_impl(env, target, message),
        target = name + "_copyright_notice",
        expect_failure = True,
    )

def _failure_impl(env, target, message):
    env.expect.that_target(target).failures().contains_predicate(
        matching.str_matches("*" + message + "*"),
    )
