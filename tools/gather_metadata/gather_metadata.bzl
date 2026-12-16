"""Rules and macros for collecting metadata providers."""

load(
    "@package_metadata//:defs.bzl",
    "PackageAttributeInfo",
    "PackageMetadataInfo",
    "ProvenanceInfo",
    "package_metadata_common",
)
load(
    "@package_metadata//licenses/providers:license_kind_info.bzl",
    "LicenseKindInfo",
)
load(
    ":core.bzl",
    "gather_metadata_info_common",
    "should_traverse",
)
load(":providers.bzl", "TransitiveMetadataInfo", "null_transitive_metadata_info")
load(
    ":serialization.bzl",
    "metadata_info_to_json",
    "write_metadata_info",
)

_RULE_TO_COMPONENT_TYPE = {
    "cc_binary": "application",
    "cc_test": "application",
    "java_binary": "application",
    "java_test": "application",
    "go_binary": "application",
    "go_test": "application",
    "py_binary": "application",
    "py_test": "application",
    "filegroup": "file",
}

def _gather_metadata_info_impl(target, ctx):
    outputs = gather_metadata_info_common(
        target,
        ctx,
        want_providers = [PackageAttributeInfo, PackageMetadataInfo, LicenseKindInfo],
        provider_factory = TransitiveMetadataInfo,
        null_provider_instance = null_transitive_metadata_info,
        filter_func = should_traverse,
        enable_intermediate_pruning = False,
    )

    if ProvenanceInfo in target:
        return outputs
    
    provenance_info = package_metadata_common.create_provenance_info(
        actions = ctx.actions,
        label = target.label,
        type = _RULE_TO_COMPONENT_TYPE.get(ctx.rule.kind, "library"),
        package_metadata = package_metadata_common.get_package_metadata(
            # TODO(yannic): Add when toolchain type is defined.
            toolchain = None,
            label = target.label,
            package_metadata = [m[PackageMetadataInfo] for m in getattr(ctx.rule.attr, "package_metadata" if hasattr(ctx.rule.attr, "package_metadata") else "applicable_licenses")],
        ),
    )
    outputs.append(provenance_info)

    return outputs


gather_metadata_info = aspect(
    doc = """Collects metadata providers into a single TransitiveMetadataInfo provider.""",
    implementation = _gather_metadata_info_impl,
    attr_aspects = ["*"],
    provides = [TransitiveMetadataInfo],
    apply_to_generating_rules = True,
)

def _write_metadata_info_impl(target, ctx):
    """Write transitive metadata info into a JSON file.

    Args:
      target: The target of the aspect.
      ctx: The aspect evaluation context.

    Returns:
      OutputGroupInfo with metadata files
    """

    if not TransitiveMetadataInfo in target:
        return [OutputGroupInfo(licenses = depset())]
    info = target[TransitiveMetadataInfo]

    # Write the output file for the target
    name = "%s_metadata_info.json" % ctx.label.name
    json_strings = metadata_info_to_json(info)
    content = json_strings[0] if json_strings else "{}"
    out = ctx.actions.declare_file(name)
    ctx.actions.write(
        output = out,
        content = content,
    )

    return [OutputGroupInfo(metadata = depset([out]))]

gather_metadata_info_and_write = aspect(
    doc = """Collects TransitiveMetadataInfo providers and writes JSON representation to a file.

    Usage:
      bazel build //some:target \
          --aspects=@supply_chain_tools//gather_metadata:gather_metadata.bzl%gather_metadata_info_and_write \
          --output_groups=metadata

    Output format:
      Graph-only JSON with the structure:
      {
        "schema_version": "1.0",
        "root_target": "//some:target",
        "nodes": [
          {
            "label": "//some:target",
            "metadata_file": "bazel-bin/some/target.package-metadata.json"
          }
        ],
        "edges": [
          {
            "from": "//some:target",
            "to": "//dep:target",
            "type": "depends_on"
          }
        ]
      }
    """,
    implementation = _write_metadata_info_impl,
    attr_aspects = ["*"],
    provides = [OutputGroupInfo],
    requires = [gather_metadata_info],
    apply_to_generating_rules = True,
)
