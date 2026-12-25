"""Providers for the sbom rules.

Warning: This is private to the aspect that walks the tree. The API is subject
to change at any release.
"""

SbomInfo = provider(
    doc = "A provider that contains the graph and classifications for generating an SBOM.",
    fields = {
        "graph": "File: The graph-only JSON from gather_metadata",
        "classifications": "File: The SBOM classifications JSON from cmd/sbom",
    },
)

LicenseConclusionInfo = provider(
    doc = "A license concluded for the packages that match a PURL and a vers range.",
    fields = {
        "label": "Label: The `license_conclusion` target.",
        "purl": "string: The PURL of the packages, without version and subpath.",
        "vers": "string: The vers range of the versions of the packages, or empty for any version.",
        "license": "string: The path of the license attribute file.",
        "files": "depset of File: The files that `license` refers to.",
    },
)
