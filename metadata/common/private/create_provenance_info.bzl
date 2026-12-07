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

def create_provenance_info(
        *,
        actions,
        label,
        type,
        package_metadata = [],
        depends_on = [],
        contains = [],
        static_link = [],
        dynamic_link = [],
        test_dependency = [],
        dev_dependency = []):
    """Creates a `ProvenanceInfo` provider with JSON provenance.

    This function generates a JSON file describing a single node in the
    (configured) target graph: the target's label, the kind of component it
    produces, the paths of the metadata files of all `PackageMetadataInfo`
    providers that apply to it, and its outgoing edges to the `ProvenanceInfo`
    of its direct dependencies. The file is written to
    `<label.name>.provenance.json` and is meant to be consumed by SBOM
    generators and other supply chain analysis tools.

    Each edge is typed by the argument the dependency is passed in
    (`depends_on`, `contains`, `static_link`, `dynamic_link`,
    `test_dependency` or `dev_dependency`). The types are modelled on the
    [SPDX 2.3 relationship types](https://spdx.github.io/spdx-spec/v2.3/relationships-between-SPDX-elements/).
    [CycloneDX](https://cyclonedx.org/docs/1.6/json/#dependencies) has no
    typed dependency edges, so SBOM generators for it may report several types
    the same way. Pass each dependency in at most one of these arguments.

    The generated file has the following shape:

    ```json
    {
        "label": "@@//foo:bar",
        "type": "application",
        "package_metadata": ["path/to/foo.package-metadata.json"],
        "dependencies": [
            {"type": "static_link", "provenance": "path/to/baz.provenance.json"}
        ]
    }
    ```

    Example:

    ```starlark
    load("@package_metadata//common:common.bzl", "package_metadata_common")
    load("@package_metadata//providers:package_metadata_info.bzl", "PackageMetadataInfo")

    load("@package_metadata//providers:provenance_info.bzl", "ProvenanceInfo")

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
            static_link = [d[ProvenanceInfo] for d in ctx.attr.deps],
            test_dependency = [d[ProvenanceInfo] for d in ctx.attr.test_deps],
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
        depends_on: A list of `ProvenanceInfo` providers of dependencies the
            target depends on in a way not covered by a more specific argument.
            Defaults to an empty list.
        contains: A list of `ProvenanceInfo` providers of dependencies that are
            included in the target's output, e.g. files packaged into an
            archive or container image. Defaults to an empty list.
        static_link: A list of `ProvenanceInfo` providers of dependencies that
            are statically linked into the target. Defaults to an empty list.
        dynamic_link: A list of `ProvenanceInfo` providers of dependencies the
            target links against dynamically, i.e. that must be available at
            runtime. Defaults to an empty list.
        test_dependency: A list of `ProvenanceInfo` providers of dependencies
            that are only needed to test the target. Defaults to an empty list.
        dev_dependency: A list of `ProvenanceInfo` providers of dependencies
            that are only needed during development or to build the target
            (e.g. tools or compilers) and are not part of its output. Defaults
            to an empty list.

    Returns:
        A `ProvenanceInfo` provider containing the generated provenance file
        and the transitive files of all `package_metadata` and all
        dependencies.
    """

    if not _TYPES.get(type, False):
        fail("Unknown type {}. Allowed types: {}".format(type, sorted(_TYPES.keys())))

    content = {
        "label": str(label),
        "package_metadata": [],
        "type": type,
        "dependencies": [],
    }
    files = []

    content["package_metadata"].extend([m.metadata.path for m in package_metadata])
    files.extend([m.files for m in package_metadata])

    for provenance in depends_on:
        content["dependencies"].append({
            "type": "depends_on",
            "provenance": provenance.provenance.path,
        })
        files.append(provenance.files)

    for provenance in contains:
        content["dependencies"].append({
            "type": "contains",
            "provenance": provenance.provenance.path,
        })
        files.append(provenance.files)

    for provenance in static_link:
        content["dependencies"].append({
            "type": "static_link",
            "provenance": provenance.provenance.path,
        })
        files.append(provenance.files)

    for provenance in dynamic_link:
        content["dependencies"].append({
            "type": "dynamic_link",
            "provenance": provenance.provenance.path,
        })
        files.append(provenance.files)

    for provenance in test_dependency:
        content["dependencies"].append({
            "type": "test_dependency",
            "provenance": provenance.provenance.path,
        })
        files.append(provenance.files)

    for provenance in dev_dependency:
        content["dependencies"].append({
            "type": "dev_dependency",
            "provenance": provenance.provenance.path,
        })
        files.append(provenance.files)

    provenance = actions.declare_file("{}.provenance.json".format(label.name))
    actions.write(
        output = provenance,
        content = json.encode(content),
    )

    return ProvenanceInfo(
        provenance = provenance,
        files = files,
    )
