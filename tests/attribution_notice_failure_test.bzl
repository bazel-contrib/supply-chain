"""Analysis tests for `attribution_notice` targets with invalid values."""

load("@package_metadata//attributes:attribution_notice.bzl", "attribution_notice")
load("@rules_testing//lib:analysis_test.bzl", "analysis_test")
load("@rules_testing//lib:truth.bzl", "matching")

def attribution_notice_failure_test(*, name, message, files = None, text = None):
    """Asserts that analyzing an `attribution_notice` fails with `message`."""
    attribution_notice(
        name = name + "_attribution_notice",
        files = files,
        text = text,
        tags = ["manual"],
    )
    analysis_test(
        name = name,
        impl = lambda env, target: _failure_impl(env, target, message),
        target = name + "_attribution_notice",
        expect_failure = True,
    )

def _failure_impl(env, target, message):
    env.expect.that_target(target).failures().contains_predicate(
        matching.str_matches("*" + message + "*"),
    )
