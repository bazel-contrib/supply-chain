"""Analysis tests for `hash` targets with invalid values."""

load("@package_metadata//attributes:hash.bzl", "hash")
load("@rules_testing//lib:analysis_test.bzl", "analysis_test")
load("@rules_testing//lib:truth.bzl", "matching")

def hash_failure_test(*, name, algorithm, digest, message):
    """Asserts that analyzing a `hash` with `algorithm` and `digest` fails with `message`."""
    hash(
        name = name + "_hash",
        algorithm = algorithm,
        digest = digest,
        tags = ["manual"],
    )
    analysis_test(
        name = name,
        impl = lambda env, target: _failure_impl(env, target, message),
        target = name + "_hash",
        expect_failure = True,
    )

def _failure_impl(env, target, message):
    env.expect.that_target(target).failures().contains_predicate(
        matching.str_matches("*" + message + "*"),
    )
