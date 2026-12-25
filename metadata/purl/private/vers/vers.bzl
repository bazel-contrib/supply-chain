"""Parser and matcher for [vers](https://ecma-tc54.github.io/ECMA-436/) version ranges."""

load("//purl/private/percent_encoding:percent_encoding.bzl", "percent_decode")
load("//purl/private/vers:schemes.bzl", "schemes")

visibility([
    "//purl/...",
])

_TYPE_START = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
_TYPE_CHARS = _TYPE_START + "0123456789.-"
_WHITESPACE = " \t\n\r\f\v"
_COMPARATORS = ["!=", "<=", ">=", "<", ">"]
_MUST_ENCODE = "<>=!*|"

# Types for which `*` is the only valid constraint.
_STAR_ONLY_TYPES = ["all", "none"]

def _is_bound(comparator):
    return comparator in ["<", "<=", ">", ">="]

def _is_lower(comparator):
    return comparator in [">", ">="]

def _split_constraint(raw):
    """Returns (comparator, raw_version, error) for one constraint."""
    if raw == "*":
        return "*", "", None

    # Clause 5.3.3.1 makes a leading '=' an error. The `=7.0.0` example in the
    # vers-spec type definition schema still uses one. Dropping the explicit
    # comparator from the vers-spec documents is tracked in
    # https://github.com/package-url/vers-spec/issues/128.
    if raw.startswith("="):
        return None, None, "explicit equality comparator is not permitted in '{}'".format(raw)
    for comparator in _COMPARATORS:
        if raw.startswith(comparator):
            return comparator, raw[len(comparator):], None
    return "=", raw, None

def _parse_type(value):
    if not value:
        return None, "type must not be empty"
    if value[0] not in _TYPE_START:
        return None, "type '{}' must start with an ASCII letter".format(value)
    for c in value.elems():
        if c not in _TYPE_CHARS:
            return None, "type '{}' contains invalid character '{}'".format(value, c)
    return value.lower(), None

def _check_sequence(constraints):
    """Checks the segment rules of ECMA-436 5.4 on sorted, unique constraints.

    Only the rules of clause 5.4 are enforced. The vers-spec `how-to-parse.md`
    also calls a '>' or '>=' followed by '>', '>=' or an equality "redundant
    and invalid", and the "required" cases of `pypi_range_validate_test.json`
    contradict clause 5.4. Both are open upstream
    (https://github.com/package-url/vers-spec/issues/157 and
    https://github.com/package-url/vers-spec/issues/159), so the stricter
    rule is not applied here.
    """
    comparators = [c for c, _ in constraints if c != "!="]

    # An equality is followed only by another equality, '>' or '>='.
    for i in range(len(comparators) - 1):
        if comparators[i] == "=" and comparators[i + 1] not in ["=", ">", ">="]:
            return "equality '{}' must be followed by '=', '>' or '>='".format(constraints[i][1])

    # Without '!=' and '=', lower and upper bounds alternate.
    bounds = [c for c in comparators if c != "="]
    for i in range(len(bounds) - 1):
        if _is_lower(bounds[i]) == _is_lower(bounds[i + 1]):
            return "bounds must alternate between '<'/'<=' and '>'/'>='"
    return None

def parse(vers):
    """Parses and validates a vers range.

    The range must be canonical: constraints are sorted by version, versions are
    unique, and no whitespace or explicit '=' is present.

    Args:
        vers (string): The range, e.g. `vers:semver/>=1.0.0|<2.0.0`.

    Returns:
        A tuple of (range, error). On success, error is None and range is a
        struct with `type` and `constraints`, a list of `(comparator, version)`
        tuples where the comparator is one of `=`, `!=`, `<`, `<=`, `>`, `>=`
        or `*`, and the version is percent-decoded.
    """
    if not vers.startswith("vers:"):
        return None, "must start with 'vers:'"
    rest = vers[len("vers:"):]
    slash = rest.find("/")
    if slash < 0:
        return None, "missing '/' between type and constraints"

    type, err = _parse_type(rest[:slash])
    if err:
        return None, err

    body = rest[slash + 1:]
    for c in body.elems():
        if c in _WHITESPACE:
            return None, "whitespace is not permitted"
    if not body:
        return None, "constraints must not be empty"
    if body.startswith("|"):
        return None, "leading pipe is not permitted"
    if body.endswith("|"):
        return None, "trailing pipe is not permitted"
    if "||" in body:
        return None, "consecutive pipes are not permitted"

    constraints = []
    for raw in body.split("|"):
        comparator, raw_version, err = _split_constraint(raw)
        if err:
            return None, err
        if comparator == "*":
            constraints.append(("*", ""))
            continue
        if not raw_version:
            return None, "constraint '{}' has no version".format(raw)
        for c in raw_version.elems():
            if c in _MUST_ENCODE:
                return None, "'{}' must be percent-encoded in '{}'".format(c, raw)
        version, err = percent_decode(raw_version)
        if err:
            return None, "invalid percent-encoding in '{}'".format(raw)
        for c in version.elems():
            if c in _WHITESPACE and c != " ":
                return None, "whitespace is not permitted"
        constraints.append((comparator, version))

    if any([c == "*" for c, _ in constraints]):
        if len(constraints) != 1:
            return None, "'*' must be the only constraint"
        return struct(type = type, constraints = constraints), None
    if type in _STAR_ONLY_TYPES:
        return None, "type '{}' only accepts '*'".format(type)

    scheme = schemes.get(type)
    if not scheme:
        return None, "unsupported type '{}'".format(type)

    keys = []
    for _, version in constraints:
        key, err = scheme.parse(version)
        if err:
            return None, err
        keys.append(key)
    for i in range(len(keys) - 1):
        order = scheme.compare(keys[i], keys[i + 1])
        if order == 0:
            return None, "versions must be unique: '{}'".format(constraints[i + 1][1])
        if order > 0:
            return None, "constraints are not sorted by version"

    err = _check_sequence(constraints)
    if err:
        return None, err
    return struct(type = type, constraints = constraints), None

def contains(vers, version):
    """Tells whether a version is within a vers range.

    Args:
        vers (string): The range, see `parse`.
        version (string): The version to test, as it appears in a purl (decoded).

    Returns:
        A tuple of (matches, error). On success, error is None.
    """
    parsed, err = parse(vers)
    if err:
        return None, err

    constraints = parsed.constraints
    if constraints[0][0] == "*":
        return parsed.type != "none", None

    scheme = schemes[parsed.type]
    target, err = scheme.parse(version)
    if err:
        return None, err

    entries = []
    for comparator, constraint_version in constraints:
        key, _ = scheme.parse(constraint_version)
        entries.append((comparator, scheme.compare(target, key)))

    # Exact exclusions win, then exact matches.
    for comparator, order in entries:
        if comparator == "!=" and order == 0:
            return False, None
    for comparator, order in entries:
        if comparator == "=" and order == 0:
            return True, None

    bounds = [(c, o) for c, o in entries if _is_bound(c)]
    if not bounds:
        # Only '!=' and '=' remain. A range of exclusions alone matches every
        # other version. The vers-spec `how-to-parse.md` procedure would report
        # such a version as not in the range; clause 5.3.3.1 only says that the
        # excluded versions are excluded from the range.
        return all([c == "!=" for c, _ in entries]), None

    # A range with a single bound, such as '>=1.0.0', is open-ended. The
    # vers-spec procedure only compares pairs of bounds; handling this case is
    # proposed in https://github.com/package-url/vers-spec/pull/154.
    #
    # Each lower bound opens a segment that the next upper bound closes. An
    # upper bound with no lower bound before it opens at the beginning.
    lower = None
    for i in range(len(bounds)):
        comparator, order = bounds[i]
        if _is_lower(comparator):
            lower = bounds[i]
            if i == len(bounds) - 1 and _satisfies_lower(comparator, order):
                return True, None
        else:
            above_lower = lower == None or _satisfies_lower(lower[0], lower[1])
            if above_lower and _satisfies_upper(comparator, order):
                return True, None
            lower = None
    return False, None

def _satisfies_lower(comparator, order):
    return order > 0 or (comparator == ">=" and order == 0)

def _satisfies_upper(comparator, order):
    return order < 0 or (comparator == "<=" and order == 0)

vers = struct(
    parse = parse,
    contains = contains,
)
