package sbom

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	supplychain "github.com/bazel-contrib/supply-chain/lib/supplychain-go"
	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/vers"
	"github.com/package-url/packageurl-go"
)

// ConcludedLicenses holds the license conclusions that override the declared
// license of packages. Each conclusion applies to the packages that its PURL
// and its vers range match.
//
// A nil *ConcludedLicenses is valid and overrides nothing.
type ConcludedLicenses struct {
	conclusions            []*conclusion
	used                   map[string]bool
	requireResolvedChoices bool
	requireMatched         bool
}

type conclusion struct {
	label     string
	purl      packageurl.PackageURL
	versions  *vers.Range
	path      string
	attribute *supplychain.LicenseAttribute
}

// concludedLicensesFile is written by the `sbom` rule.
type concludedLicensesFile struct {
	Conclusions            []conclusionFile `json:"conclusions"`
	RequireResolvedChoices bool             `json:"require_resolved_choices"`
	RequireMatched         bool             `json:"require_matched_concluded_licenses"`
}

// conclusionFile is a `license_conclusion` target. License is the path of a
// license attribute file.
type conclusionFile struct {
	Label   string `json:"label"`
	PURL    string `json:"purl"`
	Vers    string `json:"vers,omitempty"`
	License string `json:"license"`
}

// LoadConcludedLicenses reads the concluded licenses manifest at path. An
// empty path yields no overrides, and no package metadata is read when they
// are applied.
func LoadConcludedLicenses(path string) (*ConcludedLicenses, error) {
	if path == "" {
		return nil, nil
	}
	c := &ConcludedLicenses{used: map[string]bool{}}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading concluded licenses: %w", err)
	}
	var file concludedLicensesFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parsing concluded licenses: %w", err)
	}
	c.requireResolvedChoices = file.RequireResolvedChoices
	c.requireMatched = file.RequireMatched

	labels := map[string]bool{}
	for _, entry := range file.Conclusions {
		if labels[entry.Label] {
			return nil, fmt.Errorf("the label %s is used by more than one license conclusion", entry.Label)
		}
		labels[entry.Label] = true
		purl, versions, err := ParseConclusionTarget(entry.PURL, entry.Vers)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Label, err)
		}
		attribute, err := ReadLicenseAttribute(entry.License)
		if err != nil {
			return nil, fmt.Errorf("reading concluded license of %s: %w", entry.Label, err)
		}
		c.conclusions = append(c.conclusions, &conclusion{
			label:     entry.Label,
			purl:      purl,
			versions:  versions,
			path:      entry.License,
			attribute: attribute,
		})
	}
	return c, nil
}

// ReadLicenseAttribute reads a license attribute file.
func ReadLicenseAttribute(path string) (*supplychain.LicenseAttribute, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return supplychain.LicenseAttributeDescriptor.Parser(f)
}

// ParseConclusionTarget validates the PURL and the optional vers range of a
// license conclusion. The version and the qualifiers of the PURL are optional
// and match any value when left out. Subpaths are rejected, and so is a
// version together with a vers range, which would say the same thing twice.
func ParseConclusionTarget(rawPURL, rawVers string) (packageurl.PackageURL, *vers.Range, error) {
	purl, err := packageurl.FromString(rawPURL)
	if err != nil {
		return packageurl.PackageURL{}, nil, fmt.Errorf("invalid PURL '%s': %w", rawPURL, err)
	}
	if purl.Subpath != "" {
		return packageurl.PackageURL{}, nil, fmt.Errorf("PURL '%s' must not have a subpath", rawPURL)
	}
	if err := purl.Qualifiers.Normalize(); err != nil {
		return packageurl.PackageURL{}, nil, fmt.Errorf("invalid PURL '%s': %w", rawPURL, err)
	}
	if rawVers == "" {
		return purl, nil, nil
	}
	if purl.Version != "" {
		return packageurl.PackageURL{}, nil, fmt.Errorf("PURL '%s' must not have a version when `vers` is set", rawPURL)
	}
	versions, err := vers.Parse(rawVers)
	if err != nil {
		return packageurl.PackageURL{}, nil, fmt.Errorf("invalid vers '%s': %w", rawVers, err)
	}
	return purl, versions, nil
}

// matches reports whether the conclusion applies to the package: type,
// namespace and name are equal, the qualifiers of the PURL, if any, are those
// of the package, and its version is the version of the PURL or within the
// vers range. A package without a version is only within a range of all versions.
func (l *conclusion) matches(pkg packageurl.PackageURL) (bool, error) {
	if l.purl.Type != pkg.Type || l.purl.Namespace != pkg.Namespace || l.purl.Name != pkg.Name {
		return false, nil
	}
	have := pkg.Qualifiers.Map()
	for _, q := range l.purl.Qualifiers {
		if v, ok := have[q.Key]; !ok || v != q.Value {
			return false, nil
		}
	}
	if l.versions != nil {
		if pkg.Version == "" {
			return l.versions.MatchesAnyVersion(), nil
		}
		ok, err := l.versions.Contains(pkg.Version)
		if err != nil {
			return false, fmt.Errorf("version '%s' of '%s' cannot be matched against the vers range of %s: %w", pkg.Version, pkg.ToString(), l.label, err)
		}
		return ok, nil
	}
	return l.purl.Version == "" || l.purl.Version == pkg.Version, nil
}

// find returns the conclusion matching the package. Several matching
// conclusions are ambiguous.
func (c *ConcludedLicenses) find(pkg packageurl.PackageURL) (*conclusion, error) {
	var matching []*conclusion
	for _, l := range c.conclusions {
		ok, err := l.matches(pkg)
		if err != nil {
			return nil, err
		}
		if ok {
			matching = append(matching, l)
		}
	}
	switch len(matching) {
	case 0:
		return nil, nil
	case 1:
		return matching[0], nil
	}
	labels := make([]string, len(matching))
	for i, l := range matching {
		labels[i] = l.label
	}
	sort.Strings(labels)
	return nil, fmt.Errorf("license conclusions %s all match '%s'", strings.Join(labels, ", "), pkg.ToString())
}

// Apply sets `ConcludedLicenseFile` on the nodes of the classifications whose
// PURL has a concluded license, so that SBOM generators only have to prefer it
// over the declared license. It fails on overrides that match no node, and on
// choices left unresolved when the manifest requires them to be resolved.
//
// Only the conclusions of the manifest are applied: a conclusion that the graph
// already carries is dropped, and so is any when there is no manifest.
func (c *ConcludedLicenses) Apply(classifications *Classifications) error {
	if classifications.RootComponent != nil {
		root := *classifications.RootComponent
		root.ConcludedLicenseFile = ""
		classifications.RootComponent = &root
	}
	for _, nodes := range [][]NodeConfig{classifications.Dependencies.Direct, classifications.Dependencies.Transitive} {
		for i := range nodes {
			nodes[i].ConcludedLicenseFile = ""
		}
	}
	if c == nil {
		return nil
	}
	c.used = map[string]bool{}
	if classifications.RootComponent != nil {
		root := *classifications.RootComponent
		if err := c.apply(&root); err != nil {
			return err
		}
		classifications.RootComponent = &root
	}
	for _, nodes := range [][]NodeConfig{classifications.Dependencies.Direct, classifications.Dependencies.Transitive} {
		for i := range nodes {
			if err := c.apply(&nodes[i]); err != nil {
				return err
			}
		}
	}
	return c.unused()
}

func (c *ConcludedLicenses) apply(node *NodeConfig) error {
	if node.MetadataFile == "" {
		return nil
	}
	metadata, err := supplychain.ReadPackageMetadataFromFile(node.MetadataFile)
	if err != nil {
		return err
	}

	override, err := c.find(metadata.GetPURL())
	if err != nil {
		return fmt.Errorf("%s: %w", node.Label, err)
	}
	if override != nil {
		c.used[override.label] = true
		node.ConcludedLicenseFile = override.path
		return c.checkResolved(node.Label, override.attribute)
	}
	if !c.requireResolvedChoices {
		// The declared license is only read when it has to be checked.
		return nil
	}
	declared, err := supplychain.GetLicenseAttribute(metadata)
	if err != nil {
		return fmt.Errorf("reading license of %s: %w", node.Label, err)
	}
	return c.checkResolved(node.Label, declared)
}

// unused fails if the manifest requires every concluded license to match a
// package of the SBOM and some did not, which typically means a stale or
// mistyped PURL or vers. Otherwise they are ignored, so that one list of concluded
// licenses can be shared by many SBOMs.
func (c *ConcludedLicenses) unused() error {
	if !c.requireMatched {
		return nil
	}
	var unused []string
	for _, l := range c.conclusions {
		if !c.used[l.label] {
			unused = append(unused, l.label)
		}
	}
	if len(unused) == 0 {
		return nil
	}
	sort.Strings(unused)
	return fmt.Errorf("license conclusions do not match any package of the SBOM: %v", unused)
}

// checkResolved fails if the concluded license of a package still offers a
// choice (`OR`) while the SBOM requires every choice to be resolved.
func (c *ConcludedLicenses) checkResolved(label string, concluded *supplychain.LicenseAttribute) error {
	if !c.requireResolvedChoices || concluded == nil {
		return nil
	}
	if root := concluded.Root(); root.HasChoice() {
		return fmt.Errorf("%s is licensed under '%s', which offers a choice; conclude a single license for it with `concluded_licenses`", label, root.String())
	}
	return nil
}
