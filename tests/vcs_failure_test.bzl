"""Analysis tests for `vcs` targets with invalid values."""

load("@package_metadata//attributes:vcs.bzl", "vcs")
load("@rules_testing//lib:analysis_test.bzl", "analysis_test")
load("@rules_testing//lib:truth.bzl", "matching")

def vcs_failure_test(*, name, message, **kwargs):
    """Asserts that analyzing a `vcs` with `kwargs` fails with `message`."""
    vcs(
        name = name + "_vcs",
        tags = ["manual"],
        **kwargs
    )
    analysis_test(
        name = name,
        impl = lambda env, target: _failure_impl(env, target, message),
        target = name + "_vcs",
        expect_failure = True,
    )

def _failure_impl(env, target, message):
    env.expect.that_target(target).failures().contains_predicate(
        matching.str_matches("*" + message + "*"),
    )
