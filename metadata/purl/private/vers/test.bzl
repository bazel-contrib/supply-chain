"""Rule for testing the vers parser and matcher."""

load("//purl/private/vers:cases.bzl", "contains_cases", "contains_error_cases", "decode_cases", "order_cases", "parse_cases")
load("//purl/private/vers:vers.bzl", "contains", "parse")

visibility([
    "//purl/private/vers/...",
])

_bash_executable = """
#!/usr/bin/env bash

echo "All tests passed"
""".strip()

_bat_executable = """
echo "All tests passed"
""".strip()

def _failures():
    failures = []

    for vers, expected_error in parse_cases:
        _, err = parse(vers)
        if expected_error == None:
            if err:
                failures.append("parse({}): expected success, got '{}'".format(vers, err))
        elif not err:
            failures.append("parse({}): expected error containing '{}'".format(vers, expected_error))
        elif expected_error not in err:
            failures.append("parse({}): expected error containing '{}', got '{}'".format(vers, expected_error, err))

    for vers, expected in decode_cases:
        parsed, err = parse(vers)
        if err:
            failures.append("parse({}): unexpected error '{}'".format(vers, err))
        elif list(parsed.constraints) != expected:
            failures.append("parse({}): expected {}, got {}".format(vers, expected, parsed.constraints))

    for type, lower, higher in order_cases:
        _, err = parse("vers:{}/{}|{}".format(type, _encode(lower), _encode(higher)))
        if err:
            failures.append("order {}: '{}' < '{}' rejected: {}".format(type, lower, higher, err))
        _, err = parse("vers:{}/{}|{}".format(type, _encode(higher), _encode(lower)))
        if not err or "not sorted" not in err:
            failures.append("order {}: '{}' > '{}' accepted".format(type, higher, lower))

    for vers, version, expected in contains_cases:
        actual, err = contains(vers, version)
        if err:
            failures.append("contains({}, {}): unexpected error '{}'".format(vers, version, err))
        elif actual != expected:
            failures.append("contains({}, {}): expected {}, got {}".format(vers, version, expected, actual))

    for vers, version in contains_error_cases:
        _, err = contains(vers, version)
        if not err:
            failures.append("contains({}, {}): expected an error".format(vers, version))

    return failures

def _encode(version):
    # Only what a version of these test cases needs.
    return version.replace("%", "%25")

def _vers_test_impl(ctx):
    failures = _failures()

    executable = ctx.actions.declare_file("{}.bat".format(ctx.attr.name))
    ctx.actions.write(
        output = executable,
        content = _bash_executable if (ctx.configuration.host_path_separator == ":") else _bat_executable,
        is_executable = True,
    )
    if failures:
        fail("\n".join(failures))

    return [
        DefaultInfo(
            files = depset(direct = [executable]),
            executable = executable,
        ),
    ]

vers_test = rule(
    implementation = _vers_test_impl,
    test = True,
)
