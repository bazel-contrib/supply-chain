"""Declares rule `license`."""

load("//licenses/private:expression.bzl", "canonical_id", "license_expression_ids", "try_parse_license_expression")
load("//licenses/private:rules.bzl", _KIND = "KIND", "SPDX_IDS", "license_exception_rule", "license_group_rule", "license_rule")

visibility("public")

# The `kind` of the `PackageAttributeInfo` provided by `license` targets.
KIND = _KIND

_SPDX_PACKAGE = "//licenses/spdx"

def _allocate(used, counts, base, numbered):
    """Returns the first unused name of `base`, `base.2`, ... and reserves it.

    With `numbered`, the names are `base.1`, `base.2`, ... instead.
    """
    n = counts.get(base, 0)
    for _ in range(100000):
        n += 1
        candidate = base if n == 1 and not numbered else "{}.{}".format(base, n)
        if candidate not in used:
            counts[base] = n
            used[candidate] = True
            return candidate
    fail("no free target name for '{}'".format(base))

def license(
        # Disallow unnamed attributes.
        *,
        # `_license` attributes.
        name,
        kind = None,
        expression = None,
        kinds = None,
        texts = None,
        copyright_notices = None,
        exception = None,
        or_later = False,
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

    A `license` target declares exactly one license kind, optionally with a
    license `exception` (`WITH`) and `or_later` (`+`). Since the `attributes` of
    a `package_metadata` target are keyed by `kind`, at most one `license`
    attribute per `package_metadata` target is meaningful; declare separate
    `package_metadata` targets for parts of a package that are under a
    different license.

    Packages available under several licenses (e.g., `MIT OR Apache-2.0`) are
    declared by combining `license` targets with `license_conjunction`
    (`AND`) and `license_disjunction` (`OR`), which nest as the parentheses of
    an SPDX license expression. Each `license` and `license_exception` has the
    text of its own license file:

    ```starlark
    license_conjunction(
        name = "license",  # MIT AND (Apache-2.0 WITH LLVM-exception)
        licenses = [":mit", ":apache_2_0"],
    )

    license(
        name = "mit",
        kind = "@package_metadata//licenses/spdx:MIT",
        text = "LICENSE-MIT",
    )

    license(
        name = "apache_2_0",
        kind = "@package_metadata//licenses/spdx:Apache-2.0",
        exception = ":llvm_exception",
        text = "LICENSE-APACHE",
    )

    license_exception(
        name = "llvm_exception",
        kind = "@package_metadata//licenses/spdx:llvm-exception",
        text = "LICENSE-LLVM-EXCEPTION",
    )
    ```

    As a shorthand, `expression` declares the same graph from an SPDX license
    expression, and this macro generates the targets: one `license` per
    license of the expression, named `<name>.<identifier>` (suffixed with `+`
    for `+`, and with `.with.<exception>` for `WITH`), one `license_exception`
    per exception, named `<name>.<exception>`, and one `license_conjunction` or
    `license_disjunction` per operator, named `<name>.and.<n>` or
    `<name>.or.<n>`. The target `<name>` is the root of the graph. `texts` gives
    the license file of each identifier. The graph of `LicenseKindInfo` and
    `LicenseExceptionInfo` providers is exposed through the `LicenseExpressionInfo`
    provider of the target. For a single `kind`, that provider is a leaf node
    holding the `LicenseKindInfo`.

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
    | `*.exception.identifier` | The `identifier` of a `license_exception_kind`, in its canonical spelling for SPDX identifiers. |
    | `*.exception.name` | The `full_name` of a `license_exception_kind`. |
    | `*.kind.text`, `*.exception.text` | The path of the license file of this identifier, relative to the execution root, the `text` of its `license` or `license_exception`, or its entry in `texts`. Absent if the identifier has none, in which case tools fall back to the top-level `text`: SPDX reports it for each such identifier, CycloneDX only when another identifier has a text of its own. A `license` that is the root of the attribute has its text in the top-level `text` instead, unless the declaration has both a `text` and a `texts` entry for it: then the entry stays on the license. A `text` on a `license_conjunction` or `license_disjunction` used by another group is the text of its identifiers that have none. |
    | `*.kind.copyright` | The copyright notices that apply to this license of the package, a JSON array of strings: the `copyright_notices` of its `license`, or its entry in `copyright_notices`. Absent if it has none. Not available on exceptions. |
    | `*.kind.custom` | `true` if the identifier is not on the SPDX license list. Absent otherwise. |
    | `*.or_later` | `true` on a leaf that was followed by `+` in the `expression` (e.g., `GPL-3.0+`), meaning that the license or any later version applies. Absent otherwise. |
    | `kind` | Deprecated, for tools that predate `expression`. The `{"identifier", "name"}` kind when the license is a single license without `+`, otherwise `null`. Tools should read `expression` instead. |
    | `label` | The label of this `license` target. |
    | `text` | The path of the license `text` file, relative to the execution root. Absent if no `text` was declared. |

    Args:
      name: A unique name for this target.
      kind: The kind of license this license is classified as. Exactly one of
        `kind` and `expression` is required (a `license_conjunction` or
        `license_disjunction` declares several).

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
      kinds: EXPERIMENTAL: this attribute may change or be removed without
        notice.

        Additional `license_kind` and `license_exception_kind` targets
        referenced by `expression`. Custom licenses (`LicenseRef-...`) require
        a `license_kind`; custom exceptions (`AdditionRef-...`) require a
        `license_exception_kind`. SPDX identifiers are resolved automatically from
        `@package_metadata//licenses/spdx`.
      texts: EXPERIMENTAL: this attribute may change or be removed without
        notice.

        A dictionary from an identifier of `expression` (a license or an
        exception) to the license file of that identifier. Requires
        `expression`; use `text` for a single `kind`. Identifiers are matched
        case-insensitively, and an entry applies to every spelling of the
        identifier in the expression. An entry for an identifier that is not in
        the expression fails the build. Identifiers without an entry fall back
        to `text`.
      copyright_notices: The copyright notices that apply to this license of
        the package, e.g. `["Copyright © 2026 The authors"]`. For a single
        `kind`, a list of strings. For an `expression`, a dictionary from an
        identifier of the expression (a license, not an exception) to a list of
        strings, matched like `texts`; an entry for an identifier that is not a
        license of the expression fails the build. The notices of the package
        as a whole are declared with the `copyright_notice` attribute. SBOM
        generators add these notices to the aggregated copyright of the
        package, and report them one by one on the license.
      text: The [File](https://bazel.build/rules/lib/builtins/File) with the
        text of the license.

        This is typically the `LICENSE` or `COPYING` file of the package. It is
        propagated to consumers so that it can be shipped alongside built
        artifacts.
      tags: A list of arbitrary tags to apply to this target.
      visibility: The visibility of this target.
    """

    if texts and not expression:
        fail("`texts` requires an `expression`; use `text` for a single `kind`")
    if type(copyright_notices) == "dict" and not expression:
        fail("a dictionary of `copyright_notices` requires an `expression`; use a list for a single `kind`")
    if type(copyright_notices) == "list" and expression and not kind:
        fail("`copyright_notices` of an `expression` is a dictionary from an identifier to a list of notices")
    parsed = try_parse_license_expression(expression) if expression else None
    if not expression or kind or "error" in parsed:
        # A single license; or something the rule reports when it is
        # analyzed: both `kind` and `expression`, or a malformed expression.
        license_rule(
            name = name,
            kind = kind,
            expression = expression,
            kinds = kinds,
            exception = exception,
            or_later = or_later,
            copyright_notices = copyright_notices if type(copyright_notices) == "list" else None,
            text = text,
            tags = tags,
            visibility = visibility,
            applicable_licenses = [],
        )
        return
    if exception or or_later:
        fail("`exception` and `or_later` apply to a `kind`; an `expression` writes `WITH` and `+` itself")

    # Every SPDX identifier resolves to its predeclared target; `kinds`
    # supplies custom `LicenseRef-` and `AdditionRef-` identifiers. Labels
    # given as strings are resolved before being compared.
    extra = {native.package_relative_label(k): True for k in (kinds or [])}
    ids = license_expression_ids(parsed, SPDX_IDS)
    predeclared = [
        Label(_SPDX_PACKAGE + ":" + i.lower())
        for i in ids
        if SPDX_IDS.get(i.lower()) == i
    ]
    all_kinds = list(kinds or []) + [k for k in predeclared if k not in extra]

    id_texts = {}
    for key, label in (texts or {}).items():
        matches = [i for i in ids if i.lower() == canonical_id(key, SPDX_IDS).lower()]
        if not matches:
            fail("`texts` has an entry for '{}', which is not in the expression '{}'; it has {}".format(key, expression, ", ".join(ids)))

        # A custom identifier can appear in several spellings, all of them the
        # same license.
        for match in matches:
            id_texts[match] = label

    id_copyright = {}
    license_ids = {}
    stack = [parsed]
    for _ in range(100000):
        if not stack:
            break
        node = stack.pop()
        if "operands" in node:
            stack.extend(node["operands"])
        elif node.get("operator") == "WITH":
            stack.append(node["license"])
        else:
            license_ids[canonical_id(node["id"], SPDX_IDS).lower()] = True
    for key, notices in (copyright_notices or {}).items():
        wanted = canonical_id(key, SPDX_IDS).lower()
        matches = [i for i in ids if i.lower() == wanted]
        if not matches or wanted not in license_ids:
            fail("`copyright_notices` has an entry for '{}', which is not a license of the expression '{}'; it has {}".format(key, expression, ", ".join([i for i in ids if i.lower() in license_ids])))
        for match in matches:
            id_copyright[match] = notices

    # The nodes of the expression, in order of appearance. Starlark forbids
    # recursion, so this is an explicit traversal.
    order = []
    stack = [(parsed, "r")]
    for _ in range(100000):
        if not stack:
            break
        node, key = stack.pop()
        order.append((node, key))
        for i, operand in enumerate(node.get("operands", [])):
            stack.append((operand, "{}.{}".format(key, i)))

    # Name the targets after what they hold. A generated name never repeats
    # another one, whatever the identifiers look like: `LicenseRef-x.2` is a
    # valid identifier and also the name of the second `LicenseRef-x`.
    names = {}
    used = {name: True}
    counts = {}
    for node, key in order:
        if key == "r":
            names[key] = name
            continue
        if "operands" in node:
            names[key] = _allocate(used, counts, "{}.{}".format(name, node["operator"].lower()), True)
            continue
        leaf = node["license"] if node.get("operator") == "WITH" else node
        base = "{}.{}{}".format(name, canonical_id(leaf["id"], SPDX_IDS), "+" if leaf["or_later"] else "")
        if node.get("operator") == "WITH":
            base += ".with." + canonical_id(node["exception"], SPDX_IDS)
            used["{}.{}".format(name, canonical_id(node["exception"], SPDX_IDS))] = True
        names[key] = _allocate(used, counts, base, False)

    common = {"tags": tags, "visibility": visibility, "applicable_licenses": []}
    exceptions = {}
    for node, key in order:
        is_root = key == "r"
        if "operands" in node:
            license_group_rule(
                name = names[key],
                operator = node["operator"],
                licenses = [":" + names["{}.{}".format(key, i)] for i in range(len(node["operands"]))],
                text = text if is_root else None,
                **common
            )
            continue

        exception_target = None
        leaf = node
        if node.get("operator") == "WITH":
            leaf = node["license"]
            exception_id = canonical_id(node["exception"], SPDX_IDS)
            exception_target = "{}.{}".format(name, exception_id)
            if exception_id not in exceptions:
                exceptions[exception_id] = True
                license_exception_rule(
                    name = exception_target,
                    identifier = exception_id,
                    kinds = all_kinds,
                    text = id_texts.get(exception_id),
                    **common
                )
        license_id = canonical_id(leaf["id"], SPDX_IDS)

        # The license file of a root license is also the one of the package. When
        # the identifier has a file of its own, `text` stays the fallback of the
        # package, for the identifiers (an exception, for one) without a file.
        own_text = id_texts.get(license_id)
        license_rule(
            name = names[key],
            identifier = license_id,
            kinds = all_kinds,
            or_later = leaf["or_later"],
            exception = ":" + exception_target if exception_target else None,
            copyright_notices = id_copyright.get(license_id),
            text = own_text or (text if is_root else None),
            fallback_text = text if is_root and own_text else None,
            **common
        )
