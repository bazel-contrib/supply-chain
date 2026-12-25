"""Version schemes used to order the versions of a [vers](https://ecma-tc54.github.io/ECMA-436/) range.

Every scheme is a struct with two functions:

* `parse(version)` returns `(parsed, error)`.
* `compare(a, b)` takes two parsed versions and returns -1, 0 or 1.
"""

visibility([
    "//purl/...",
])

_DIGITS = "0123456789"
_SEMVER_IDENTIFIER_CHARS = _DIGITS + "-abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

def _cmp(a, b):
    if a < b:
        return -1
    if a > b:
        return 1
    return 0

def _is_digits(value):
    if not value:
        return False
    for c in value.elems():
        if c not in _DIGITS:
            return False
    return True

# lexicographic: the strings are compared byte-wise as unsigned bytes. Starlark
# strings hold UTF-8 bytes, so the built-in string ordering is that order.

def _lexicographic_parse(version):
    return version, None

# intdot: non-negative integers separated by dots. Parsing stops at the first
# character that is neither a digit nor a dot.

def _intdot_parse(version):
    end = len(version)
    for i in range(len(version)):
        if version[i] not in _DIGITS + ".":
            end = i
            break
    prefix = version[:end]
    if not prefix:
        return None, "intdot version '{}' does not start with a digit".format(version)

    segments = []
    for segment in prefix.split("."):
        if not _is_digits(segment):
            return None, "intdot version '{}' has an empty segment".format(version)
        segments.append(int(segment, 10))

    # A missing trailing segment is equivalent to zero.
    for _ in range(len(segments)):
        if segments[-1] != 0 or len(segments) == 1:
            break
        segments.pop()
    return segments, None

def _intdot_compare(a, b):
    for i in range(max(len(a), len(b))):
        result = _cmp(a[i] if i < len(a) else 0, b[i] if i < len(b) else 0)
        if result:
            return result
    return 0

# semver: https://semver.org/spec/v2.0.0.html. Build metadata is ignored for
# precedence.

def _semver_parse(version):
    core = version
    build = None
    if "+" in core:
        core, build = core.split("+", 1)
        if not build:
            return None, "semver version '{}' has empty build metadata".format(version)
        for identifier in build.split("."):
            if not identifier or not _is_semver_identifier(identifier):
                return None, "semver version '{}' has invalid build metadata".format(version)

    prerelease = []
    if "-" in core:
        core, pre = core.split("-", 1)
        for identifier in pre.split("."):
            if not identifier or not _is_semver_identifier(identifier):
                return None, "semver version '{}' has an invalid pre-release".format(version)
            if _is_digits(identifier):
                if len(identifier) > 1 and identifier[0] == "0":
                    return None, "semver version '{}' has a numeric pre-release identifier with a leading zero".format(version)
                prerelease.append((0, int(identifier, 10)))
            else:
                prerelease.append((1, identifier))

    numbers = []
    parts = core.split(".")
    if len(parts) != 3:
        return None, "semver version '{}' must have the form MAJOR.MINOR.PATCH".format(version)
    for part in parts:
        if not _is_digits(part) or (len(part) > 1 and part[0] == "0"):
            return None, "semver version '{}' has an invalid numeric component '{}'".format(version, part)
        numbers.append(int(part, 10))

    return struct(numbers = numbers, prerelease = prerelease), None

def _is_semver_identifier(identifier):
    for c in identifier.elems():
        if c not in _SEMVER_IDENTIFIER_CHARS:
            return False
    return True

def _semver_compare(a, b):
    result = _cmp(a.numbers, b.numbers)
    if result:
        return result

    # A version without a pre-release has higher precedence than one with.
    if not a.prerelease or not b.prerelease:
        return _cmp(len(b.prerelease), len(a.prerelease))

    for i in range(min(len(a.prerelease), len(b.prerelease))):
        result = _cmp(a.prerelease[i], b.prerelease[i])
        if result:
            return result
    return _cmp(len(a.prerelease), len(b.prerelease))

_LEXICOGRAPHIC = struct(parse = _lexicographic_parse, compare = lambda a, b: _cmp(a, b))
_INTDOT = struct(parse = _intdot_parse, compare = _intdot_compare)
_SEMVER = struct(parse = _semver_parse, compare = _semver_compare)

# Types whose versions can be ordered. Types that are registered but missing
# here are rejected by the parser, except for the `*` range, which needs no
# ordering.
schemes = {
    "intdot": _INTDOT,
    "lexicographic": _LEXICOGRAPHIC,
    "npm": _SEMVER,
    "semver": _SEMVER,
}
