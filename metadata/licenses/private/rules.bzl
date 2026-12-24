"""Implementation of the rules that make up a license expression.

A license expression is a graph of targets: `license` leaves (a license kind,
with an optional exception and `+`), combined by `license_conjunction` and
`license_disjunction`, each with the text of its own license file. The
`license` macro can generate that graph from an SPDX expression string.
"""

load("//licenses/private:expression.bzl", "parse_license_expression")
load("//licenses/providers:license_exception_info.bzl", "LicenseExceptionInfo")
load("//licenses/providers:license_expression_info.bzl", "LicenseExpressionInfo")
load("//licenses/providers:license_kind_info.bzl", "LicenseKindInfo")
load("//licenses/spdx:licenses.bzl", "EXCEPTIONS", "LICENSES")
load("//providers:package_attribute_info.bzl", "PackageAttributeInfo")

visibility("//licenses/...")

# The `kind` of the `PackageAttributeInfo` provided by the nodes.
KIND = "build.bazel.attribute.license"

SPDX_IDS = {
    key: data["identifier"]
    for source in [LICENSES, EXCEPTIONS]
    for key, data in source.items()
}

LicenseNodeInfo = provider(
    doc = "The JSON and the files of a node of a license expression, to compose them.",
    fields = {
        "json": "The JSON of the node, as an operand of another node.",
        "root_json": "The JSON of the node, as the root of the license attribute.",
        "files": "A depset of the license files of the node and its operands.",
    },
)

def _identifier_json(info, text = None, copyright = None):
    """Returns the JSON of a license identifier, flagging non-SPDX identifiers as custom."""
    result = {"identifier": info.identifier, "name": info.name}
    if SPDX_IDS.get(info.identifier.lower()) != info.identifier:
        result["custom"] = True
    if text:
        result["text"] = text.path
    if copyright:
        result["copyright"] = copyright
    return result

def _find(identifier, kinds, exception):
    """Finds the license kind (or exception) of an identifier among `kinds`."""
    wanted = identifier.lower()
    found = None
    other = None
    for k in kinds:
        is_exception = LicenseExceptionInfo in k
        info = k[LicenseExceptionInfo] if is_exception else k[LicenseKindInfo]
        if info.identifier.lower() == wanted:
            if is_exception == exception:
                found = info
            else:
                other = info
    if found:
        return found
    if other and exception:
        fail("'{}' is not a license exception and cannot follow 'WITH'; declare it with `license_exception_kind`".format(other.identifier))
    if other:
        fail("'{}' is a license exception and can only follow 'WITH'".format(other.identifier))
    fail("no license kind for '{}'; pass it in `kinds`".format(identifier))

def _providers(ctx, info, node, text):
    """Returns the providers of a node: its graph and its license attribute."""
    root = node.root_json
    attribute = {
        "label": str(ctx.label),
        "expression": root,
        # Deprecated: `kind` is kept for tools that predate `expression`. It is
        # only set for a single license without `+`, which they can represent.
        "kind": root["kind"] if "kind" in root and not root.get("or_later") else None,
    }
    files = [node.files]
    if text:
        attribute["text"] = text.path
        files.append(depset([text]))

    output = ctx.actions.declare_file("{}.package-attribute.json".format(ctx.attr.name))
    ctx.actions.write(
        output = output,
        content = json.encode(attribute),
    )
    return [
        info,
        node,
        DefaultInfo(files = depset(direct = [output])),
        PackageAttributeInfo(
            kind = KIND,
            attributes = output,
            files = files,
        ),
    ]

def _license_impl(ctx):
    sources = [x for x in [ctx.attr.kind, ctx.attr.identifier, ctx.attr.expression] if x]
    if len(sources) != 1:
        fail("exactly one of `kind` and `expression` must be set")
    if ctx.attr.expression:
        # The `license` macro leaves a malformed expression to fail here.
        parse_license_expression(ctx.attr.expression)
        fail("the license expression '{}' was not expanded".format(ctx.attr.expression))

    if ctx.attr.kind:
        kind = ctx.attr.kind[LicenseKindInfo]
    else:
        kind = _find(ctx.attr.identifier, ctx.attr.kinds, False)
    if ctx.attr.or_later and SPDX_IDS.get(kind.identifier.lower()) != kind.identifier:
        fail("'+' is not allowed after the license reference '{}': only an SPDX license identifier can be followed by '+'".format(kind.identifier))
    text = ctx.file.text
    fallback = ctx.file.fallback_text
    leaf = LicenseExpressionInfo(kind = kind, or_later = ctx.attr.or_later, text = text)
    for notice in ctx.attr.copyright_notices:
        if not notice.strip():
            fail("`copyright_notices` must not have an empty notice")

    def leaf_json(with_text):
        result = {"kind": _identifier_json(kind, text if with_text else None, ctx.attr.copyright_notices)}
        if ctx.attr.or_later:
            result["or_later"] = True
        return result

    # The text of a root license is the one of the attribute, unless the
    # attribute has a text of its own: then the license keeps its text.
    json_ = leaf_json(True)
    root_json = leaf_json(bool(fallback))
    files = [f for f in [text, fallback] if f]
    info = leaf
    if ctx.attr.exception:
        exception = ctx.attr.exception[LicenseExceptionInfo]
        info = LicenseExpressionInfo(operator = "WITH", operands = [leaf], exception = exception)
        exception_json = _identifier_json(exception, exception.text)
        json_ = {"operator": "WITH", "operands": [json_], "exception": exception_json}
        root_json = {"operator": "WITH", "operands": [root_json], "exception": exception_json}
        if exception.text:
            files.append(exception.text)

    node = LicenseNodeInfo(json = json_, root_json = root_json, files = depset(files))
    return _providers(ctx, info, node, fallback or text)

license_rule = rule(
    implementation = _license_impl,
    attrs = {
        "copyright_notices": attr.string_list(),
        "exception": attr.label(providers = [LicenseExceptionInfo]),
        "expression": attr.string(),
        "identifier": attr.string(),
        "kind": attr.label(providers = [LicenseKindInfo]),
        "kinds": attr.label_list(providers = [[LicenseKindInfo], [LicenseExceptionInfo]]),
        "or_later": attr.bool(),
        "text": attr.label(allow_single_file = True),
        "fallback_text": attr.label(allow_single_file = True),
    },
    provides = [LicenseExpressionInfo, LicenseNodeInfo],
)

def _with_fallback(root, path):
    """Returns a copy of a node's JSON where every identifier without a text gets `path`."""

    # Starlark forbids recursion: the nodes are listed parents first, then
    # rebuilt children first.
    order = []
    stack = [(root, "r")]
    for _ in range(100000):
        if not stack:
            break
        node, key = stack.pop()
        order.append((node, key))
        for i, operand in enumerate(node.get("operands", [])):
            stack.append((operand, "{}.{}".format(key, i)))

    def with_text(identifier):
        if "text" in identifier:
            return identifier
        return dict(identifier, text = path)

    rebuilt = {}
    for node, key in reversed(order):
        copy = dict(node)
        if "operands" in node:
            copy["operands"] = [rebuilt["{}.{}".format(key, i)] for i in range(len(node["operands"]))]
        if "kind" in node:
            copy["kind"] = with_text(node["kind"])
        if "exception" in node:
            copy["exception"] = with_text(node["exception"])
        rebuilt[key] = copy
    return rebuilt["r"]

def _license_group_impl(ctx):
    nodes = [l[LicenseNodeInfo] for l in ctx.attr.licenses]
    if len(nodes) < 2:
        fail("a license {} needs at least two `licenses`".format("conjunction" if ctx.attr.operator == "AND" else "disjunction"))
    json_ = {"operator": ctx.attr.operator, "operands": [n.json for n in nodes]}
    root_json = json_
    files = [n.files for n in nodes]
    text = ctx.file.text
    if text:
        # As the root of an attribute, the group has its text in the attribute.
        # Used by another group, the text covers the identifiers without a file
        # of their own, which is all that remains of the group.
        json_ = _with_fallback(json_, text.path)
        files.append(depset([text]))
    node = LicenseNodeInfo(
        json = json_,
        root_json = root_json,
        files = depset(transitive = files),
    )
    info = LicenseExpressionInfo(
        operator = ctx.attr.operator,
        operands = [l[LicenseExpressionInfo] for l in ctx.attr.licenses],
    )
    return _providers(ctx, info, node, ctx.file.text)

license_group_rule = rule(
    implementation = _license_group_impl,
    attrs = {
        "licenses": attr.label_list(providers = [LicenseNodeInfo]),
        "operator": attr.string(mandatory = True, values = ["AND", "OR"]),
        "text": attr.label(allow_single_file = True),
    },
    provides = [LicenseExpressionInfo, LicenseNodeInfo],
)

def _license_exception_impl(ctx):
    if bool(ctx.attr.kind) == bool(ctx.attr.identifier):
        fail("exactly one of `kind` and `identifier` must be set")
    if ctx.attr.kind:
        info = ctx.attr.kind[LicenseExceptionInfo]
    else:
        info = _find(ctx.attr.identifier, ctx.attr.kinds, True)
    text = ctx.file.text or info.text
    return [
        LicenseExceptionInfo(
            identifier = info.identifier,
            name = info.name,
            deprecation = info.deprecation,
            text = text,
        ),
        DefaultInfo(files = depset([text] if text else [])),
    ]

license_exception_rule = rule(
    implementation = _license_exception_impl,
    attrs = {
        "identifier": attr.string(),
        "kind": attr.label(providers = [LicenseExceptionInfo]),
        "kinds": attr.label_list(providers = [[LicenseKindInfo], [LicenseExceptionInfo]]),
        "text": attr.label(allow_single_file = True),
    },
    provides = [LicenseExceptionInfo],
)
