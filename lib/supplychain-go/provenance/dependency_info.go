package provenance

import (
	"encoding/json"
)

// DependencyInfo describes an outgoing edge from a target to one of its
// direct dependencies in Bazel's configured target graph.
//
// It records how the target depends on the dependency (see [DependencyType])
// and where to find the dependency's own [ProvenanceInfo].
//
// DependencyInfo cannot be implemented outside this package.
type DependencyInfo interface {
	// dependencyInfoPrivate acts as marker to prevent other packages to
	// implement the interface.
	//
	// See also https://medium.com/@johnsiilver/writing-an-interface-that-only-sub-packages-can-implement-fe36e7511449
	dependencyInfoPrivate()

	// GetType returns how the target depends on the dependency.
	GetType() DependencyType

	// GetProvenanceInfo returns the [ProvenanceInfo] of the dependency.
	//
	// The provenance is read from its file on every call, so callers walking
	// a large graph should cache the result. It returns an error if the file
	// cannot be read or parsed.
	GetProvenanceInfo() (ProvenanceInfo, error)
}

type dependencyInfo struct {
	Type DependencyType
	Path string
}

/*
 * DependencyInfo implementation
 */
var _ DependencyInfo = (*dependencyInfo)(nil)

func (d *dependencyInfo) dependencyInfoPrivate() {}

func (d *dependencyInfo) GetType() DependencyType {
	return d.Type
}

func (d *dependencyInfo) GetProvenanceInfo() (ProvenanceInfo, error) {
	return ReadProvenanceInfoFromFile(d.Path)
}

/*
 * JSON implementation.
 */
var _ json.Marshaler = (*dependencyInfo)(nil)
var _ json.Unmarshaler = (*dependencyInfo)(nil)

type rawDependencyInfo struct {
	Type DependencyType `json:"type"`
	Path string         `json:"path"`
}

func (d *dependencyInfo) UnmarshalJSON(data []byte) error {
	var raw rawDependencyInfo
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	d.Type = raw.Type
	d.Path = raw.Path

	return nil
}

func (d *dependencyInfo) MarshalJSON() ([]byte, error) {
	return json.Marshal(&rawDependencyInfo{
		Type: d.Type,
		Path: d.Path,
	})
}
