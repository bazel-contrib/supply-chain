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
	// Type is the version control system: git, hg, svn or bzr.
	Type string `json:"type"`
	// URL is the location of the repository.
	URL string `json:"url"`
	// Revision is the commit the package was taken at. It may be empty.
	Revision string `json:"revision,omitempty"`
}

var vcsTypes = []string{"git", "hg", "svn", "bzr"}

// Locator returns the location of the package in its repository, in the
// syntax pip uses for VCS URLs: <type>+<url>@<revision>. The type is not added
// when the URL already starts with it, and the revision is left out when
// there is none.
func (v PackageVCS) Locator() string {
	locator := v.URL
	if !strings.HasPrefix(locator, v.Type+"+") {
		locator = v.Type + "+" + locator
	}
	if v.Revision != "" {
		locator += "@" + v.Revision
	}
	return locator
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
	valid := false
	for _, t := range vcsTypes {
		valid = valid || vcs.Type == t
	}
	if !valid {
		return nil, fmt.Errorf("invalid vcs type %q: want one of %s", vcs.Type, strings.Join(vcsTypes, ", "))
	}
	if vcs.URL == "" {
		return nil, fmt.Errorf("vcs url must not be empty")
	}
	if strings.ContainsAny(vcs.Revision, " \t\r\n") {
		return nil, fmt.Errorf("vcs revision %q must not contain whitespace", vcs.Revision)
	}
	return &vcs, nil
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
