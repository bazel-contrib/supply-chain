"""Declares rule `license`."""

load("//licenses/private:expression.bzl", "canonical_id", "license_expression_ids", "parse_license_expression", "try_parse_license_expression")
load("//licenses/providers:license_exception_info.bzl", "LicenseExceptionInfo")
load("//licenses/providers:license_expression_info.bzl", "LicenseExpressionInfo")
load("//licenses/providers:license_kind_info.bzl", "LicenseKindInfo")
load("//licenses/spdx:licenses.bzl", "EXCEPTIONS", "LICENSES")
load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `license` targets.
KIND = "build.bazel.attribute.license"

_SPDX_IDS = {
    key: data["identifier"]
    for source in [LICENSES, EXCEPTIONS]
    for key, data in source.items()
}

_SPDX_PACKAGE = "//licenses/spdx"

_LicensePartInfo = provider(
    doc = "A license or exception of an expression, with its own license text.",
    fields = {
        "kind": "The `LicenseKindInfo` or `LicenseExceptionInfo` of the part.",
        "text": "The `File` with the text of the part, or `None`.",
    },
)

def _license_part_impl(ctx):
    wanted = ctx.attr.identifier.lower()
    for k in ctx.attr.kinds:
        info = k[LicenseKindInfo] if LicenseKindInfo in k else k[LicenseExceptionInfo]
        if info.identifier.lower() == wanted:
            return [
                _LicensePartInfo(kind = info, text = ctx.file.text),
                DefaultInfo(files = depset([ctx.file.text] if ctx.file.text else [])),
            ]
    fail("no license kind for '{}'; pass it in `kinds`".format(ctx.attr.identifier))

# A part is one license or exception of the `expression` of a `license`, with
# the text of its own license file. The `license` macro declares one per
# identifier of the expression and the `license` rule recomposes them.
_license_part = rule(
    implementation = _license_part_impl,
    attrs = {
        "identifier": attr.string(mandatory = True),
        "kinds": attr.label_list(
            providers = [
                [LicenseKindInfo],
                [LicenseExceptionInfo],
            ],
        ),
        "text": attr.label(
            allow_single_file = True,
        ),
    },
    provides = [_LicensePartInfo],
)

def _identifier_json(info, texts = {}):
    """Returns the JSON of a license identifier, flagging non-SPDX identifiers as custom."""
    result = {"identifier": info.identifier, "name": info.name}
    if _SPDX_IDS.get(info.identifier.lower()) != info.identifier:
        result["custom"] = True
    text = texts.get(info.identifier.lower())
    if text:
        result["text"] = text.path
    return result

def _children(node, key):
    """Returns `(child, key)` pairs; keys are paths, as dicts aren't hashable."""
    if "operands" in node:
        return [(o, "{}.{}".format(key, i)) for i, o in enumerate(node["operands"])]
    if node.get("operator") == "WITH":
        return [(node["license"], key + ".w")]
    return []

def _build_graph(tree, kinds, exceptions, texts):
    """Converts a parsed expression into `LicenseExpressionInfo`s.

    Starlark forbids recursion, so this builds bottom-up over an explicit
    traversal.
    """
    order = []
    stack = [(tree, "r")]
    for _ in range(100000):
        if not stack:
            break
        item = stack.pop()
        order.append(item)
        stack.extend(_children(item[0], item[1]))

    built = {}
    jsons = {}
    for node, key in reversed(order):
        child_keys = [k for _, k in _children(node, key)]
        children = [built[k] for k in child_keys]
        child_jsons = [jsons[k] for k in child_keys]
        if "operands" in node:
            info = LicenseExpressionInfo(operator = node["operator"], operands = children)
            jsons[key] = {"operator": node["operator"], "operands": child_jsons}
        elif node.get("operator") == "WITH":
            exception_id = canonical_id(node["exception"], _SPDX_IDS).lower()
            if exception_id not in exceptions:
                kind = kinds[exception_id]
                fail("'{}' is not a license exception and cannot follow 'WITH'; declare it with `license_exception`".format(kind.identifier))
            exception = exceptions[exception_id]
            info = LicenseExpressionInfo(
                operator = "WITH",
                operands = children,
                exception = exception,
            )
            jsons[key] = {
                "operator": "WITH",
                "operands": child_jsons,
                "exception": _identifier_json(exception, texts),
            }
        else:
            kind_id = canonical_id(node["id"], _SPDX_IDS).lower()
            if kind_id not in kinds:
                exception = exceptions[kind_id]
                fail("'{}' is a license exception and can only follow 'WITH'".format(exception.identifier))
            kind = kinds[kind_id]
            info = LicenseExpressionInfo(kind = kind, or_later = node["or_later"])
            jsons[key] = {"kind": _identifier_json(kind, texts)}
            if node["or_later"]:
                jsons[key]["or_later"] = True
        built[key] = info
    return built["r"], jsons["r"]

def _license_impl(ctx):
    if bool(ctx.attr.kind) == bool(ctx.attr.expression):
        fail("exactly one of `kind` and `expression` must be set")

    attribute = {
        "label": str(ctx.label),
    }
    parts = [p[_LicensePartInfo] for p in ctx.attr.parts]
    texts = {p.kind.identifier.lower(): p.text for p in parts if p.text}
    if ctx.attr.kind:
        kind = ctx.attr.kind[LicenseKindInfo]
        attribute["expression"] = {"kind": _identifier_json(kind)}
        expression = LicenseExpressionInfo(kind = kind)
    else:
        tree = parse_license_expression(ctx.attr.expression)
        kinds = {}
        exceptions = {}
        for k in ctx.attr.kinds:
            if LicenseKindInfo in k:
                info = k[LicenseKindInfo]
                kinds[info.identifier.lower()] = info
            else:
                info = k[LicenseExceptionInfo]
                exceptions[info.identifier.lower()] = info
        for kind_id in license_expression_ids(tree, _SPDX_IDS):
            if kind_id.lower() not in kinds and kind_id.lower() not in exceptions:
                fail("no license kind for '{}' in expression '{}'; pass it in `kinds`".format(kind_id, ctx.attr.expression))
        expression, attribute["expression"] = _build_graph(tree, kinds, exceptions, texts)

    # Deprecated: `kind` is kept for tools that predate `expression`. It is
    # only set for a single license without `+`, which they can represent.
    root = attribute["expression"]
    attribute["kind"] = root["kind"] if "kind" in root and not root.get("or_later") else None
    providers = [expression]
    files = []

    if ctx.attr.text:
        attribute["text"] = ctx.file.text.path
        files.append(ctx.attr.text[DefaultInfo].files)
    files.extend([depset([t]) for t in texts.values()])

    output = ctx.actions.declare_file("{}.package-attribute.json".format(ctx.attr.name))
    ctx.actions.write(
        output = output,
        content = json.encode(attribute),
    )

    return providers + [
        DefaultInfo(
            files = depset(
                direct = [
                    output,
                ],
            ),
        ),
        PackageAttributeInfo(
            kind = KIND,
            attributes = output,
            files = files,
        ),
    ]

# Documentation lives on the public `license` macro below: Stardoc renders the
# macro, not this private rule.
_license = rule(
    implementation = _license_impl,
    attrs = {
        "expression": attr.string(),
        "kind": attr.label(
            providers = [
                LicenseKindInfo,
            ],
        ),
        "kinds": attr.label_list(
            providers = [
                [LicenseKindInfo],
                [LicenseExceptionInfo],
            ],
        ),
        "parts": attr.label_list(
            providers = [_LicensePartInfo],
        ),
        "text": attr.label(
            mandatory = False,
            allow_single_file = True,
        ),
    },
)

def license(
        # Disallow unnamed attributes.
        *,
        # `_license` attributes.
        name,
        kind = None,
        expression = None,
        kinds = None,
        texts = None,
        text = None,
        # Common attributes (subset since this target is non-configurable).
        tags = None,
        visibility = None):
    """Rule for declaring the license of a package or target.

    This is typically passed to the `attributes` of a `package_metadata` target.

    Usage:

    ```starlark
    load("@package_metadata//licenses/rules:license.bzl", "license")
    load("@package_metadata//purl:purl.bzl", "purl")
    load("@package_metadata//rules:package_metadata.bzl", "package_metadata")

    package_metadata(
        name = "package_metadata",
        attributes = [
            ":license",
        ],
        purl = purl.builder().type("generic").name("example").version("1.0.0").build(),
        visibility = ["//visibility:public"],
    )

    license(
        name = "license",
        kind = "@package_metadata//licenses/spdx:GPL-3.0-or-later",
        text = "COPYING",
    )
    ```

    A `license` target declares exactly one license kind. Since the
    `attributes` of a `package_metadata` target are keyed by `kind`, at most one
    `license` attribute per `package_metadata` target is meaningful; declare
    separate `package_metadata` targets for parts of a package that are under a
    different license. Packages available under a choice of licenses (e.g.,
    `MIT OR Apache-2.0`) and SPDX license exceptions can be declared with
    `expression` instead of `kind`. The parsed expression is a graph of
    `    `LicenseKindInfo` and `LicenseExceptionInfo` providers, also exposed through the `LicenseExpressionInfo`
    provider of the `license` target. For a single `kind`, that provider is a
    leaf node holding the `LicenseKindInfo`.

    Format: the `PackageAttributeInfo` of this rule has `kind`
    `build.bazel.attribute.license`, and its `attributes` file holds a JSON
    object, encoded as UTF-8 and written without insignificant whitespace (the
    example below is indented for readability):

    A single license, e.g. `kind = "@package_metadata//licenses/spdx:GPL-3.0-or-later"`,
    is a leaf node of `expression`. For backward compatibility with tools that
    predate `expression`, the same kind is also written to the deprecated
    top-level `kind`:

    ```json
    {
        "expression": {
            "kind": {
                "identifier": "GPL-3.0-or-later",
                "name": "GNU General Public License v3.0 or later"
            }
        },
        "kind": {
            "identifier": "GPL-3.0-or-later",
            "name": "GNU General Public License v3.0 or later"
        },
        "label": "@@//:license",
        "text": "COPYING"
    }
    ```

    An `expression` such as `MIT OR (GPL-2.0+ AND Apache-2.0 WITH LLVM-exception)`
    is written as a tree of operator nodes whose operands are nodes. A leaf can
    carry `or_later` (from `+`), and a `WITH` node has a single leaf operand
    and an `exception`. As older tools cannot represent this, the deprecated
    top-level `kind` is `null` (it is also `null` for a single license followed
    by `+`):

    ```json
    {
        "expression": {
            "operator": "OR",
            "operands": [
                {
                    "kind": {"identifier": "MIT", "name": "MIT License"}
                },
                {
                    "operator": "AND",
                    "operands": [
                        {
                            "kind": {"identifier": "GPL-2.0-only", "name": "GNU General Public License v2.0 only"},
                            "or_later": true
                        },
                        {
                            "operator": "WITH",
                            "operands": [
                                {"kind": {"identifier": "Apache-2.0", "name": "Apache License 2.0"}}
                            ],
                            "exception": {"identifier": "LLVM-exception", "name": "LLVM Exception"}
                        }
                    ]
                }
            ]
        },
        "kind": null,
        "label": "@@//:license"
    }
    ```

    Grammar of the `expression` string, from the [SPDX 3.0.1 license expressions specification](https://spdx.github.io/spdx-spec/v3.0.1/annexes/spdx-license-expressions/) (ABNF, RFC 5234 and RFC 7405):

    ```
    idstring = 1*(ALPHA / DIGIT / "-" / "." )
    license-id = <short form license identifier from SPDX License List>
    license-exception-id = <short form license exception identifier from SPDX License List>
    license-ref = [%s"DocumentRef-"(idstring)":"]%s"LicenseRef-"(idstring)
    addition-ref = [%s"DocumentRef-"(idstring)":"]%s"AdditionRef-"(idstring)
    simple-expression = license-id / license-id"+" / license-ref
    addition-expression = license-exception-id / addition-ref
    compound-expression = (simple-expression /
      simple-expression ( %s"WITH" / %s"with" ) addition-expression /
      compound-expression ( %s"AND" / %s"and" ) compound-expression /
      compound-expression ( %s"OR" / %s"or" ) compound-expression /
      "(" compound-expression ")" )
    license-expression = (simple-expression / compound-expression)
    ```

    As in SPDX, `+` binds tighter than `WITH`, which binds tighter than `AND`,
    which binds tighter than `OR`. There must be no whitespace between a
    license id and `+`, and whitespace around `WITH`. `AND` and `OR` need
    whitespace and/or parentheses around them. In addition, this parser:

    * matches `license-id` and `license-exception-id` case-insensitively, as
      SPDX recommends, and the part of a reference after `LicenseRef-` or
      `AdditionRef-` as well;
    * accepts the operators in all upper case or all lower case, as SPDX does
      (`AND`/`and`, `OR`/`or`, `WITH`/`with`), but not in mixed case, and
      normalizes them to upper case;
    * accepts the `DocumentRef-` prefix of a `license-ref` and an
      `addition-ref`, but ignores it: `DocumentRef-d:LicenseRef-x` is the same
      as `LicenseRef-x`. Resolving references to licenses defined in other
      documents is still to be done
      (https://github.com/bazel-contrib/supply-chain/issues/42);
    * requires every `license-ref` to be declared as a `license_kind` and
      every `addition-ref` as a `license_exception`, both passed in `kinds`.

    The shape of `expression`, in ABNF-like notation (the ids are SPDX
    license ids, see the [SPDX specification](https://spdx.github.io/spdx-spec/v3.0.1/annexes/spdx-license-expressions/)):

    ```
    node     = leaf / with / compound
    leaf     = { "kind": kind [, "or_later": true] }
    with     = { "operator": "WITH", "operands": [ leaf ], "exception": exception }
    compound = { "operator": "AND" / "OR", "operands": 2*node }
    kind     = { "identifier": string, "name": string [, "custom": true] [, "text": string] }
    exception = { "identifier": string, "name": string [, "custom": true] [, "text": string] }
    ```

    `WITH` binds tighter than `AND`, which binds tighter than `OR`. Nested
    nodes with the same operator are flattened into one node with more
    operands, and operands are not de-duplicated.

    | Field | Description |
    | :---- | :---------- |
    | `expression` | The root node of the AST of the license. Always present: a single `kind` is a leaf node, and an SPDX license `expression` is parsed into a tree. A node is either a leaf `{"kind": {"identifier", "name", "custom"}, "or_later"}` or `{"operator": "AND" or "OR" or "WITH", "operands": [...], "exception"}` (`exception`, a `{"identifier", "name", "custom"}` kind, only for `WITH`). |
    | `*.kind.identifier` | The `identifier` of a `license_kind`, in its canonical spelling for SPDX identifiers. |
    | `*.kind.name` | The `full_name` of a `license_kind`. |
    | `*.exception.identifier` | The `identifier` of a `license_exception`, in its canonical spelling for SPDX identifiers. |
    | `*.exception.name` | The `full_name` of a `license_exception`. |
    | `*.kind.text`, `*.exception.text` | The path of the license file of this identifier, relative to the execution root, from `texts`. Absent if the identifier has no entry in `texts`, in which case tools fall back to the top-level `text`. |
    | `*.kind.custom` | `true` if the identifier is not on the SPDX license list. Absent otherwise. |
    | `*.or_later` | `true` on a leaf that was followed by `+` in the `expression` (e.g., `GPL-3.0+`), meaning that the license or any later version applies. Absent otherwise. |
    | `kind` | Deprecated, for tools that predate `expression`. The `{"identifier", "name"}` kind when the license is a single license without `+`, otherwise `null`. Tools should read `expression` instead. |
    | `label` | The label of this `license` target. |
    | `text` | The path of the license `text` file, relative to the execution root. Absent if no `text` was declared. |

    Args:
      name: A unique name for this target.
      kind: The kind of license this license is classified as. Exactly one of
        `kind` and `expression` is required.

        This is typically a `license_kind` target. Targets for all SPDX
        licenses are predeclared in `@package_metadata//licenses/spdx`.
      expression: An [SPDX license expression](https://spdx.github.io/spdx-spec/v3.0.1/annexes/spdx-license-expressions/)
        (e.g., `MIT OR (Apache-2.0 AND BSD-3-Clause)`, `GPL-2.0-only WITH
        Classpath-exception-2.0`). Parsed at analysis time; malformed
        expressions fail the build. Standard SPDX identifiers are matched
        case-insensitively and reported with their canonical spelling, while
        the operators `AND`, `OR` and `WITH` are all upper case or all lower case. A trailing `+`
        (e.g., `GPL-3.0+`) is kept as a flag on the license, not resolved to
        another identifier.
      kinds: Additional `license_kind` and `license_exception` targets
        referenced by `expression`. Custom licenses (`LicenseRef-...`) require
        a `license_kind`; custom exceptions (`AdditionRef-...`) require a
        `license_exception`. SPDX identifiers are resolved automatically from
        `@package_metadata//licenses/spdx`.
      text: The [File](https://bazel.build/rules/lib/builtins/File) with the
        text of the license.

        This is typically the `LICENSE` or `COPYING` file of the package. It is
        propagated to consumers so that it can be shipped alongside built
        artifacts.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """

    parts = []
    if texts and not expression:
        fail("`texts` requires an `expression`; use `text` for a single `kind`")
    if expression:
        # Every SPDX identifier resolves to its predeclared license target;
        # `kinds` supplies custom `LicenseRef-` and `AdditionRef-` identifiers.
        # Labels given as strings are resolved before being compared.
        # A malformed expression is reported when the rule is analyzed.
        extra = {native.package_relative_label(k): True for k in (kinds or [])}
        parsed = try_parse_license_expression(expression)
        predeclared = [] if "error" in parsed else [
            Label(_SPDX_PACKAGE + ":" + i.lower())
            for i in license_expression_ids(parsed, _SPDX_IDS)
            if _SPDX_IDS.get(i.lower()) == i
        ]
        all_kinds = list(kinds or []) + [k for k in predeclared if k not in extra]

        # The expression is split into independent targets, one per license or
        # exception, each with the text of its own license file. The
        # `_license` rule recomposes them.
        if "error" not in parsed:
            ids = license_expression_ids(parsed, _SPDX_IDS)
            by_id = {canonical_id(i, _SPDX_IDS).lower(): i for i in ids}
            part_texts = {}
            for key, label in (texts or {}).items():
                canonical = by_id.get(key.lower())
                if not canonical:
                    fail("`texts` has an entry for '{}', which is not in the expression '{}'; it has {}".format(key, expression, ", ".join(ids)))
                part_texts[canonical] = label
            for i in ids:
                part_name = "{}.{}".format(name, i)
                _license_part(
                    name = part_name,
                    identifier = i,
                    kinds = all_kinds,
                    text = part_texts.get(i),
                    tags = tags,
                    visibility = visibility,
                    applicable_licenses = [],
                )
                parts.append(part_name)
        kinds = all_kinds

    _license(
        # `_license` attributes.
        name = name,
        kind = kind,
        expression = expression,
        kinds = kinds,
        parts = parts,
        text = text,

        # Common attributes.
        tags = tags,
        visibility = visibility,
        applicable_licenses = [],
    )
