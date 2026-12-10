// Package provenance reads and writes provenance information for nodes of
// Bazel's configured target graph.
//
// A [ProvenanceInfo] describes a single [Target]: its label, the kind of
// component it produces (see [ComponentType]) and the [supplychain.PackageMetadata]
// directly attached to it. Provenance files are produced by the
// `gather_metadata_info` aspect and serialized as JSON; use
// [ReadProvenanceInfo] or [ReadProvenanceInfoFromFile] to load them.
//
// [Target]: https://bazel.build/rules/lib/builtins/Target
package provenance
