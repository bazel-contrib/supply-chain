load(
    "@supply_chain_tools//gather_metadata:gather_metadata.bzl",
    "gather_metadata_info",
)
load(
    "@supply_chain_tools//gather_metadata:providers.bzl",
    "TransitiveMetadataInfo",
)
load(
    "@supply_chain_tools//gather_metadata:serialization.bzl",
    "metadata_info_to_json",
)
load("providers.bzl", "LicenseConclusionInfo", "SbomInfo")

def _concluded_licenses_manifest(ctx):
    """Writes the concluded licenses manifest; returns it with the files it refers to."""
    if not ctx.attr.concluded_licenses and not ctx.attr.require_resolved_choices and not ctx.attr.require_matched_concluded_licenses:
        return None, []

    conclusions = []
    files = []
    for target in ctx.attr.concluded_licenses:
        info = target[LicenseConclusionInfo]
        conclusion = {
            "label": str(info.label),
            "license": info.license,
            "purl": info.purl,
        }
        if info.vers:
            conclusion["vers"] = info.vers
        conclusions.append(conclusion)
        files.append(info.files)

    manifest = ctx.actions.declare_file("{name}.concluded-licenses.json".format(name = ctx.attr.name))
    ctx.actions.write(manifest, json.encode({
        "conclusions": conclusions,
        "require_resolved_choices": ctx.attr.require_resolved_choices,
        "require_matched_concluded_licenses": ctx.attr.require_matched_concluded_licenses,
    }))
    return manifest, files

def _sbom_impl(ctx):
    transitive_metadata_info = ctx.attr.target[TransitiveMetadataInfo]

    # Get graph-only format from gather_metadata
    json_strings = metadata_info_to_json(transitive_metadata_info)
    graph_json_content = json_strings[0] if json_strings else "{}"

    # Write graph JSON
    graph_json = ctx.actions.declare_file("{name}.graph.json".format(name = ctx.attr.name))
    ctx.actions.write(graph_json, graph_json_content)

    concluded_licenses, concluded_files = _concluded_licenses_manifest(ctx)

    # Collect all metadata files as transitive inputs
    transitive_inputs = []
    for transitive_metadata in transitive_metadata_info.transitive.to_list():
        for m in transitive_metadata.metadata.to_list():
            if hasattr(m, "files"):
                transitive_inputs.append(m.files)

    # Run cmd/sbom action to compute classifications. Concluded licenses are
    # applied here, so the report generators only see the resolved licenses.
    classifications_json = ctx.actions.declare_file("{name}.sbom-classifications.json".format(name = ctx.attr.name))

    args = [
        "--input",
        graph_json.path,
        "--output",
        classifications_json.path,
    ]

    if not ctx.attr.require_root_metadata:
        args.append("--allow_missing_root_metadata")

    if concluded_licenses:
        args += ["--concluded-licenses", concluded_licenses.path]

    ctx.actions.run(
        outputs = [classifications_json],
        inputs = depset(
            [graph_json] + ([concluded_licenses] if concluded_licenses else []),
            transitive = transitive_inputs + concluded_files,
        ),
        executable = ctx.attr._sbom_cmd[DefaultInfo].files_to_run,
        arguments = args,
        mnemonic = "SbomClassify",
    )

    return [
        DefaultInfo(files = depset(
            [graph_json, classifications_json] + ([concluded_licenses] if concluded_licenses else []),
            transitive = transitive_inputs + concluded_files,
        )),
        SbomInfo(
            graph = graph_json,
            classifications = classifications_json,
        ),
    ]

def sbom_rule(gathering_aspect):
    return rule(
        _sbom_impl,
        attrs = {
            "target": attr.label(aspects = [gathering_aspect], doc = "The target for which to generate an SBOM."),
            "require_root_metadata": attr.bool(
                default = True,
                doc = "If True, fail if the root target has no package metadata. If False, generate an SBOM without a root component.",
            ),
            "concluded_licenses": attr.label_list(
                providers = [LicenseConclusionInfo],
                doc = """Overrides the license of packages in the reports with the license concluded for them.

The values are `license_conclusion` targets. Each one concludes a license for the packages that
match its `purl` and its `vers` range, see `license_conclusion`.

A package matched by several conclusions fails the build, so that the ranges of conclusions for
the same package must not overlap. A package that no conclusion matches keeps its declared
license.

Take care with conclusions that match many versions: they conclude the license of versions that
may not have been reviewed. Use `require_matched_concluded_licenses` to detect conclusions that
no longer match.

The declared license of the package is kept as is: SPDX reports it as the declared
license and the override as the concluded license, and CycloneDX reports the override
as the license of the component and the declared license as evidence. SPDX has no
concluded license for the packages that are not overridden, and CycloneDX reports their
declared license as the license of the component.

Conclusions that do not match any package of the SBOM are ignored, so that one list can be
shared by many SBOMs. See `require_matched_concluded_licenses`.""",
            ),
            "require_matched_concluded_licenses": attr.bool(
                default = False,
                doc = "If True, fail if a conclusion of `concluded_licenses` does not match any package of the SBOM, which catches stale or mistyped PURLs and vers ranges.",
            ),
            "require_resolved_choices": attr.bool(
                default = False,
                doc = "If True, fail if the concluded license of a package still offers a choice (`OR`), so that each choice must be resolved by `concluded_licenses`.",
            ),
            "_sbom_cmd": attr.label(
                default = "@supply-chain-go//cmd/sbom",
                executable = True,
                cfg = "exec",
            ),
        },
    )

sbom = sbom_rule(gathering_aspect = gather_metadata_info)
