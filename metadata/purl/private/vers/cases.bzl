"""Test cases for the vers parser and matcher."""

visibility([
    "//purl/private/vers/...",
])

# (vers, expected error substring or None)
parse_cases = [
    ("vers:npm/>=1.0.0|<2.0.0", None),
    ("vers:npm/1.0.0", None),
    ("vers:NPM/1.0.0", None),
    ("vers:semver/1.0.0-rc.1|1.0.0", None),
    ("vers:semver/>=1.0.0|!=1.5.0|<2.0.0|3.5.0", None),
    ("vers:semver/<1.0.0|>2.0.0|7.0.0", None),
    ("vers:lexicographic/1%202", None),
    ("vers:intdot/>=1.2|<2.0", None),
    ("vers:deb/*", None),
    ("vers:all/*", None),
    ("vers:none/*", None),
    ("vers:npm/>=1.0.0| <2.0.0", "whitespace"),
    ("vers:lexicographic/1 2", "whitespace"),
    ("vers:lexicographic/1%092", "whitespace"),
    ("vers:npm/", "must not be empty"),
    ("vers:npm/|>=1.0.0|<2.0.0", "leading pipe"),
    ("vers:npm/>=1.0.0|<2.0.0|", "trailing pipe"),
    ("vers:npm/>=1.0.0||<2.0.0", "consecutive pipes"),
    ("vers:npm/>=2.0.0|<1.0.0", "not sorted"),
    ("vers:npm/=1.0.0", "explicit equality"),
    ("vers:npm/==1.0.0", "explicit equality"),
    ("vers:npm/1.0%2G0", "percent-encoding"),
    ("vers:npm/>=1.0.0|*", "'*' must be the only"),
    ("vers:npm/*1.0.0", "percent-encoded"),
    ("vers:npm/>=", "no version"),
    ("vers:npm/1.0.0|1.0.0", "unique"),
    ("vers:intdot/1.2|1.2.0", "unique"),
    ("vers:semver/2.0.0|<3.0.0", "must be followed"),
    ("vers:semver/>1.0.0|>2.0.0", "alternate"),
    ("vers:semver/<1.0.0|<2.0.0", "alternate"),
    ("vers:semver/1.0", "MAJOR.MINOR.PATCH"),
    ("vers:all/1.0.0", "only accepts"),
    ("vers:maven/1.0", "unsupported type"),
    ("vers:1npm/1.0.0", "ASCII letter"),
    ("npm/1.0.0", "must start with"),
    ("vers:npm", "missing '/'"),
]

# (type, constraints) the parser must produce, with decoding applied.
decode_cases = [
    ("vers:lexicographic/1.0%252F0", [("=", "1.0%2F0")]),
    ("vers:lexicographic/1%202", [("=", "1 2")]),
    ("vers:semver/>=1.0.0|<2.0.0", [(">=", "1.0.0"), ("<", "2.0.0")]),
]

# Ordering by lexicographic, using the parser's sort check: (a, b) must be accepted in this order.
order_cases = [
    ("lexicographic", "A", "a"),
    ("lexicographic", "a", "aa"),
    ("lexicographic", "é", "é"),
    ("lexicographic", "z", "😀"),
    ("lexicographic", "ss", "ß"),
    ("intdot", "1.2", "1.10"),
    ("intdot", "1.2", "1.2.1"),
    ("intdot", "1.2.2", "1.0002.10"),
    ("intdot", "1.2beta", "1.3rc1"),
    ("semver", "1.0.0-alpha", "1.0.0-alpha.1"),
    ("semver", "1.0.0-alpha.1", "1.0.0-alpha.beta"),
    ("semver", "1.0.0-alpha.beta", "1.0.0-beta"),
    ("semver", "1.0.0-beta", "1.0.0-beta.2"),
    ("semver", "1.0.0-beta.2", "1.0.0-beta.11"),
    ("semver", "1.0.0-beta.11", "1.0.0-rc.1"),
    ("semver", "1.0.0-rc.1", "1.0.0"),
    ("semver", "1.0.0", "2.0.0"),
    ("semver", "2.0.0", "2.1.0"),
    ("semver", "2.1.0", "2.1.1"),
]

# (vers, version, expected)
contains_cases = [
    ("vers:npm/*", "1.0.0", True),
    ("vers:all/*", "1.0.0", True),
    ("vers:none/*", "1.0.0", False),
    ("vers:deb/*", "1:1.0-1", True),
    ("vers:intdot/>=1.2|<2.0", "1.5.0", True),
    ("vers:intdot/>=1.2|<2.0", "1.2", True),
    ("vers:intdot/>=1.2|<2.0", "2.0", False),
    ("vers:intdot/>=1.2|<2.0", "1.1", False),
    ("vers:semver/>=1.0.0|<2.0.0", "1.5.0", True),
    ("vers:semver/>=1.0.0|<2.0.0", "1.0.0", True),
    ("vers:semver/>=1.0.0|<2.0.0", "2.0.0", False),
    ("vers:semver/>=1.0.0|<2.0.0", "2.0.0-rc.1", True),
    ("vers:semver/>1.0.0|<2.0.0", "1.0.0", False),
    ("vers:semver/<=2.0.0", "2.0.0", True),
    ("vers:semver/<2.0.0", "2.0.0", False),
    ("vers:semver/>2.0.0", "2.0.1", True),
    ("vers:semver/>2.0.0", "2.0.0", False),
    ("vers:semver/>=1.0.0|<2.0.0|>=3.0.0|<4.0.0", "2.5.0", False),
    ("vers:semver/>=1.0.0|<2.0.0|>=3.0.0|<4.0.0", "3.5.0", True),
    ("vers:semver/>=1.0.0|<2.0.0|>=3.0.0", "9.0.0", True),
    ("vers:semver/<1.0.0|>=2.0.0|<3.0.0", "0.5.0", True),
    ("vers:semver/<1.0.0|>=2.0.0|<3.0.0", "1.5.0", False),
    ("vers:semver/<1.0.0|>=2.0.0|<3.0.0", "2.5.0", True),
    ("vers:semver/<1.0.0|>=2.0.0|<3.0.0", "3.5.0", False),
    ("vers:semver/1.0.0|2.0.0", "2.0.0", True),
    ("vers:semver/1.0.0|2.0.0", "1.5.0", False),
    ("vers:semver/>=1.0.0|!=1.5.0|<2.0.0", "1.5.0", False),
    ("vers:semver/>=1.0.0|!=1.5.0|<2.0.0", "1.6.0", True),
    ("vers:semver/!=1.5.0", "1.6.0", True),
    ("vers:semver/!=1.5.0", "1.5.0", False),
    ("vers:semver/1.0.0|>=2.0.0|<3.0.0", "1.0.0", True),
    ("vers:semver/1.0.0|>=2.0.0|<3.0.0", "1.5.0", False),
    ("vers:semver/>=1.0.0|<2.0.0", "1.2.3+build.5", True),
    ("vers:npm/>=1.0.0|<2.0.0", "1.2.3", True),
    ("vers:intdot/1.2", "1.2.0", True),
]

# (vers, version): matching must fail with an error.
contains_error_cases = [
    ("vers:semver/>=1.0.0", "1.0"),
    ("vers:semver/>=1.0.0|<1.0.0", "1.0.0"),
    ("vers:maven/>=1.0", "1.0"),
]
