"""Declares provider `LicenseExpressionInfo`."""

visibility("public")

def _init(*, operator = None, operands = [], kind = None, or_later = False, exception = None, text = None):
    return {
        "operator": operator,
        "operands": operands,
        "kind": kind,
        "or_later": or_later,
        "exception": exception,
        "text": text,
    }

LicenseExpressionInfo, _create = provider(
    doc = """
A node in the graph of a parsed
[SPDX license expression](https://spdx.github.io/spdx-spec/v3.0.1/annexes/spdx-license-expressions/).

Leaf nodes reference a `LicenseKindInfo`; inner nodes combine other nodes with
`AND`, `OR` or `WITH`.
""".strip(),
    fields = {
        "operator": """
`None` for a leaf node, otherwise the string `AND`, `OR` or `WITH`.
""".strip(),
        "operands": """
A [list](https://bazel.build/rules/lib/core/list) of `LicenseExpressionInfo`:
at least two for `AND`/`OR`, exactly one (the licensed leaf) for `WITH`, empty
for a leaf node.
""".strip(),
        "kind": """
The `LicenseKindInfo` of a leaf node, otherwise `None`.
""".strip(),
        "or_later": """
For a leaf node, a [bool](https://bazel.build/rules/lib/core/bool) indicating
that the license was followed by `+` in the expression (e.g., `GPL-3.0+`),
meaning that the license or any later version applies. `kind` is the license
as written, not a resolved `-or-later` identifier.
""".strip(),
        "exception": """
For `WITH` nodes, the `LicenseExceptionInfo` of the license exception (e.g.,
`Classpath-exception-2.0`); otherwise `None`. Its `text` is the license file of
the exception, if it has one.
""".strip(),
        "text": """
For a leaf node, the [File](https://bazel.build/rules/lib/builtins/File) with
the text of its license, or `None` if it has no license file of its own.
""".strip(),
    },
    init = _init,
)
