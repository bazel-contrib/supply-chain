package main

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"strings"

	cdx "github.com/CycloneDX/cyclonedx-go"
	supplychain "github.com/bazel-contrib/supply-chain/lib/supplychain-go"
)

// pedigreeOf converts the patches of a package to a CycloneDX pedigree.
//
// CycloneDX has no description or checksum on a patch. The checksums are not
// reported; the content of a patch file is attached to its diff, and the
// descriptions go to the notes of the pedigree, the place for commentary about
// it, each prefixed by the name of its patch. The path of a patch file goes to
// the notes too. With embedFiles false the content of the patch files is left
// out, as a patch file can be large or not meant to leave the repository.
func pedigreeOf(patches []*supplychain.PatchAttribute, embedFiles bool) (*cdx.Pedigree, error) {
	if len(patches) == 0 {
		return nil, nil
	}

	var notes []string
	cdxPatches := make([]cdx.Patch, 0, len(patches))
	for _, p := range patches {
		patch := cdx.Patch{Type: cdx.PatchType(p.Type)}
		if p.URL != "" {
			patch.Diff = &cdx.Diff{URL: p.URL}
		} else if embedFiles {
			content, err := os.ReadFile(p.FileExecPath)
			if err != nil {
				return nil, fmt.Errorf("reading patch file %s: %w", p.File, err)
			}
			// Base64 keeps a patch that is not valid UTF-8 intact.
			patch.Diff = &cdx.Diff{Text: &cdx.AttachedText{
				Content:     base64.StdEncoding.EncodeToString(content),
				ContentType: "text/x-patch",
				Encoding:    "base64",
			}}
		}
		if len(p.Resolves) > 0 {
			issues := make([]cdx.Issue, 0, len(p.Resolves))
			for _, id := range p.Resolves {
				issues = append(issues, issueOf(id))
			}
			patch.Resolves = &issues
		}
		cdxPatches = append(cdxPatches, patch)
		if note := strings.TrimSpace(p.Description + " " + p.FileComment()); note != "" {
			notes = append(notes, p.Name()+": "+note)
		}
	}
	return &cdx.Pedigree{
		Patches: &cdxPatches,
		Notes:   strings.Join(notes, "\n"),
	}, nil
}

// issueOf converts an identifier of a resolved issue to a CycloneDX issue.
// The kind of an issue is not declared, so vulnerability identifiers (CVE and
// GitHub advisory ids) are reported as security issues and anything else as a
// defect.
func issueOf(id string) cdx.Issue {
	issue := cdx.Issue{ID: id, Type: cdx.IssueTypeDefect}
	if upper := strings.ToUpper(id); strings.HasPrefix(upper, "CVE-") || strings.HasPrefix(upper, "GHSA-") {
		issue.Type = cdx.IssueTypeSecurity
	}
	if u, err := url.Parse(id); err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https") {
		issue.References = &[]string{id}
	}
	return issue
}

// ancestorComponentsOf converts the ancestors of a package to the components
// of a CycloneDX `pedigree.ancestors`.
//
// An ancestor has a name, a version and a package url, the CPEs, supplier and
// originator its `package_metadata` declares: like for a component, the first
// CPE is the `cpe` and the others are properties, the supplier is the
// `supplier` and the originator is the `publisher`. It has no bom-ref, as it
// is not in the dependency graph.
func ancestorComponentsOf(ancestors []*supplychain.AncestorAttribute) ([]cdx.Component, error) {
	components := make([]cdx.Component, 0, len(ancestors))
	for _, a := range ancestors {
		purl, err := a.ParsedPURL()
		if err != nil {
			return nil, err
		}
		name := purl.Name
		if purl.Namespace != "" {
			name = purl.Namespace + "/" + name
		}
		component := cdx.Component{
			Type:       cdx.ComponentTypeLibrary,
			Name:       name,
			Version:    purl.Version,
			PackageURL: purl.String(),
			Supplier:   supplierEntityOf(a.Supplier),
			Publisher:  publisherOf(a.Originator),
		}
		if len(a.CPE) > 0 {
			component.CPE = a.CPE[0]
			for _, cpe := range a.CPE[1:] {
				properties := append(valueOrEmpty(component.Properties), cdx.Property{Name: "bazel:cpe", Value: cpe})
				component.Properties = &properties
			}
		}
		if len(a.Ancestors) > 0 {
			nested, err := ancestorComponentsOf(a.Ancestors)
			if err != nil {
				return nil, err
			}
			component.Pedigree = &cdx.Pedigree{Ancestors: &nested}
		}
		components = append(components, component)
	}
	return components, nil
}
