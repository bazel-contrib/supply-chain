"""Utilities for creating provenance."""

load("//providers:provenance_info.bzl", "ProvenanceInfo")

visibility([
    "//common/...",
])

# The CycloneDX `component.type` values that also exist as SPDX 3.0.1
# `software_primaryPurpose` values, and `source`, which CycloneDX does not have.
# The formats that lack one of them report it differently; see `component_type`.
_TYPES = {
    "application": True,
    "container": True,
    "device": True,
    "file": True,
    "firmware": True,
    "framework": True,
    "library": True,
    "operating-system": True,
    "platform": True,
    "source": True,
}

def create_provenance_info(*, actions, label, type, package_metadata = []):
    """Creates a `ProvenanceInfo` provider with JSON provenance.

    This function generates a JSON file describing a single node in the
    (configured) target graph: the target's label, the kind of component it
    produces, and the paths of the metadata files of all `PackageMetadataInfo`
    providers that apply to it. The file is written to
    `<label.name>.provenance.json` and is meant to be consumed by SBOM
    generators and other supply chain analysis tools.

    Example:

    ```starlark
    load("@package_metadata//common:common.bzl", "package_metadata_common")
    load("@package_metadata//providers:package_metadata_info.bzl", "PackageMetadataInfo")

    def _my_rule_impl(ctx):
        info = package_metadata_common.create_provenance_info(
            actions = ctx.actions,
            label = ctx.label,
            type = "application",
            package_metadata = package_metadata_common.get_package_metadata(
                toolchain = None,
                label = ctx.label,
                package_metadata = [m[PackageMetadataInfo] for m in ctx.attr.package_metadata],
            ),
        )
        return [info]
    ```

    Args:
        actions: The [actions](https://bazel.build/rules/lib/builtins/actions)
            object from the rule context, used to declare and write files.
        label: The [Label](https://bazel.build/rules/lib/builtins/Label) of the
            target being described. Its name determines the name of the
            generated file, so at most one `ProvenanceInfo` can be created per
            target.
        type: A string describing the kind of component the target produces.
            Must be one of `application`, `container`, `device`, `file`,
            `firmware`, `framework`, `library`, `operating-system`, `platform`,
            or `source`. These are the CycloneDX `component.type` values that
            also exist as SPDX 3.0.1 `software_primaryPurpose` values, plus
            `source`. Any other value fails the build.
        package_metadata: A list of `PackageMetadataInfo` providers that apply
            to the target, typically obtained from `get_package_metadata` so
            that overrides are respected. Defaults to an empty list.

    Returns:
        A `ProvenanceInfo` provider containing the generated provenance file
        and the transitive files of all `package_metadata`.
    """

    # TODO(yannic): Add args for dependencies by dependency type (runtime, tool, ...).

    if not _TYPES.get(type, False):
        fail("Unknown type {}. Allowed types: {}", type, sorted(_TYPES.keys()))

    content = {
        "label": str(label),
        "package_metadata": [],
        "type": type,
    }
    files = []

    content["package_metadata"].extend([m.metadata.path for m in package_metadata])
    files.extend([m.files for m in package_metadata])

    provenance = actions.declare_file("{}.provenance.json".format(label.name))
    actions.write(
        output = provenance,
        content = json.encode(content),
    )

    print(json.encode(content))

    return ProvenanceInfo(
        provenance = provenance,
        files = files,
    )
