package supplychain

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// VCSAttributeKind is the kind of the vcs attribute.
const VCSAttributeKind = "build.bazel.attribute.vcs"

// PackageVCS is the version control repository a package comes from.
type PackageVCS struct {
	// URL is the location of the repository, reported unchanged.
	URL string `json:"url"`
}

// VCSAttributeDescriptor describes the vcs attribute of a package.
var VCSAttributeDescriptor = PackageAttributeDescriptor[PackageVCS]{
	Kind:   VCSAttributeKind,
	Parser: parsePackageVCS,
}

func parsePackageVCS(r io.Reader) (*PackageVCS, error) {
	var vcs PackageVCS
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&vcs); err != nil {
		return nil, err
	}
	if vcs.URL == "" {
		return nil, fmt.Errorf("vcs url must not be empty")
	}
	if hasPassword(vcs.URL) {
		return nil, fmt.Errorf("vcs url must not embed credentials")
	}
	return &vcs, nil
}

// hasPassword reports whether the URL has a password in its authority, as in
// https://user:secret@host/path. A user name alone, as in ssh://git@host/path,
// is allowed.
func hasPassword(url string) bool {
	_, rest, found := strings.Cut(url, "://")
	if !found {
		return false
	}
	authority, _, _ := strings.Cut(rest, "/")
	authority, _, _ = strings.Cut(authority, "?")
	authority, _, _ = strings.Cut(authority, "#")
	// The userinfo ends at the last "@" of the authority.
	i := strings.LastIndex(authority, "@")
	return i >= 0 && strings.Contains(authority[:i], ":")
}

// GetVCSAttribute returns the repository the package comes from, or nil if it
// is not declared.
func GetVCSAttribute(m PackageMetadata) (*PackageVCS, error) {
	for _, kind := range m.ListAttributeKinds() {
		if kind == VCSAttributeKind {
			return GetPackageAttribute(m, VCSAttributeDescriptor)
		}
	}
	return nil, nil
}
