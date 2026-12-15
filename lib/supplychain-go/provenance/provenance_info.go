package provenance

import (
	"encoding/json"
	"errors"
	"io"
	"iter"

	"github.com/google/uuid"

	"github.com/bazel-contrib/supply-chain/lib/supplychain-go"
	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/jsonfile"
	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/label"
)

var (
	// provenanceIDNamespace is the UUID to use for the UUIDv5 namespace for auto-generating IDs of [ProvenanceInfo].
	//
	// Randomly chosen. Do not change.
	provenanceIDNamespace = uuid.MustParse("a909974b-2671-4286-ac7a-947f7be9a031")
)

// ProvenanceInfo describes a single node in Bazel's configured target graph.
//
// It records the label of the [Target], the [ComponentType] the target
// produces, the package metadata directly attached to it, and its outgoing
// edges to its direct dependencies (see [DependencyInfo]). Transitive
// dependencies are reached by following those edges; each target has its own
// ProvenanceInfo.
//
// ProvenanceInfo cannot be implemented outside this package. Obtain instances
// with [ReadProvenanceInfo] or [ReadProvenanceInfoFromFile].
//
// [Target]: https://bazel.build/rules/lib/builtins/Target
type ProvenanceInfo interface {
	// provenanceInfoPrivate acts as marker to prevent other packages to
	// implement the interface.
	//
	// See also https://medium.com/@johnsiilver/writing-an-interface-that-only-sub-packages-can-implement-fe36e7511449
	provenanceInfoPrivate()

	// GetID returns a UUID identifying this provenance.
	//
	// If the provenance file has an `id` field, its value is returned.
	// Otherwise, the ID is derived from the file's content as a version 5
	// (SHA-1) UUID, so reading the same file always yields the same ID.
	//
	// A derived ID depends on the exact bytes of the JSON object, including
	// key order and whitespace within it, so semantically equal files that
	// are formatted differently get different IDs. Writing a provenance with
	// [WriteProvenanceInfo] or [WriteProvenanceInfoToFile] records its ID in
	// the `id` field, which keeps it stable from then on.
	GetID() uuid.UUID

	// GetLabel returns the label of the target this provenance is for.
	//
	// See https://bazel.build/rules/lib/builtins/Label.
	GetLabel() label.Label

	// GetType returns the [ComponentType] of the target this provenance is
	// for.
	GetType() ComponentType

	// GetPackageMetadata returns the [supplychain.PackageMetadata] directly
	// attached to the target this provenance is for.
	//
	// The metadata is stored as paths to package metadata files, which are
	// read on every call. If any file cannot be read, GetPackageMetadata
	// returns nil and an error joining all read failures.
	GetPackageMetadata() ([]supplychain.PackageMetadata, error)

	// GetDependencies returns the edges from the target this provenance is
	// for to its direct dependencies, in the order they were recorded.
	GetDependencies() iter.Seq[DependencyInfo]
}

// ReadProvenanceInfo deserializes a JSON-encoded [ProvenanceInfo] from r.
func ReadProvenanceInfo(r io.Reader) (ProvenanceInfo, error) {
	return jsonfile.Read[provenanceInfo](r)
}

// ReadProvenanceInfoFromFile deserializes a JSON-encoded [ProvenanceInfo] from
// the file at path.
func ReadProvenanceInfoFromFile(path string) (ProvenanceInfo, error) {
	return jsonfile.ReadFromFile[provenanceInfo](path)
}

// WriteProvenanceInfo serializes provenance as JSON to w.
func WriteProvenanceInfo(w io.Writer, provenance ProvenanceInfo) error {
	return jsonfile.Write(w, provenance)
}

// WriteProvenanceInfoToFile serializes provenance as JSON into the file at
// path.
func WriteProvenanceInfoToFile(path string, provenance ProvenanceInfo) error {
	return jsonfile.WriteToFile(path, provenance)
}

type provenanceInfo struct {
	ID              uuid.UUID
	Label           label.Label
	Type            ComponentType
	PackageMetadata []string
	Dependencies    []*dependencyInfo
}

/*
 * ProvenanceInfo implementation
 */
var _ ProvenanceInfo = (*provenanceInfo)(nil)

func (p *provenanceInfo) provenanceInfoPrivate() {}

func (p *provenanceInfo) GetID() uuid.UUID {
	return p.ID
}

func (p *provenanceInfo) GetLabel() label.Label {
	return p.Label
}

func (p *provenanceInfo) GetType() ComponentType {
	return p.Type
}

func (p *provenanceInfo) GetPackageMetadata() ([]supplychain.PackageMetadata, error) {
	metadata := make([]supplychain.PackageMetadata, 0, len(p.PackageMetadata))
	errs := make([]error, 0, len(p.PackageMetadata))
	for _, path := range p.PackageMetadata {
		m, err := supplychain.ReadPackageMetadataFromFile(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}

		metadata = append(metadata, m)
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return metadata, nil
}

func (p *provenanceInfo) GetDependencies() iter.Seq[DependencyInfo] {
	return func(yield func(DependencyInfo) bool) {
		for _, d := range p.Dependencies {
			if !yield(d) {
				return
			}
		}
	}
}

/*
 * JSON implementation.
 */
var _ json.Marshaler = (*provenanceInfo)(nil)
var _ json.Unmarshaler = (*provenanceInfo)(nil)

type rawProvenanceInfo struct {
	ID              *uuid.UUID        `json:"id,omitempty"`
	Label           string            `json:"label"`
	Type            ComponentType     `json:"type"`
	PackageMetadata []string          `json:"package_metadata"`
	Dependencies    []*dependencyInfo `json:"dependencies"`
}

func (p *provenanceInfo) UnmarshalJSON(data []byte) error {
	var raw rawProvenanceInfo
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if raw.ID != nil {
		p.ID = *raw.ID
	} else {
		p.ID = uuid.NewSHA1(provenanceIDNamespace, data)
	}

	l, err := label.Parse(raw.Label)
	if err != nil {
		return err
	}
	p.Label = l

	p.Type = raw.Type
	p.PackageMetadata = raw.PackageMetadata
	p.Dependencies = raw.Dependencies

	return nil
}

func (p *provenanceInfo) MarshalJSON() ([]byte, error) {
	raw := &rawProvenanceInfo{
		Label:           p.Label.String(),
		Type:            p.Type,
		PackageMetadata: p.PackageMetadata,
		Dependencies:    p.Dependencies,
	}
	if p.ID.Version() != 0 {
		raw.ID = &p.ID
	}

	return json.Marshal(raw)
}
