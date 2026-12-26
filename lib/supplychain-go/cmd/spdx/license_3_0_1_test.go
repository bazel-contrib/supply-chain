package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	supplychain "github.com/bazel-contrib/supply-chain/lib/supplychain-go"
	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

func TestDeclaredLicenses_VariantIDsAreNotDeclaredIdentifiers(t *testing.T) {
	dir := t.TempDir()
	declare := func(name, identifier, text string) *supplychain.LicenseAttribute {
		path := filepath.Join(dir, name+".txt")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		a, err := supplychain.LicenseAttributeDescriptor.Parser(strings.NewReader(
			`{"expression":{"kind":{"identifier":"` + identifier + `","name":"` + identifier + `","text":"` + path + `"}}}`))
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	// The second package declares the same reference with another text, which
	// makes a variant of it. The third declares, for its own license, the
	// identifier that variant would get.
	packages := []*spdx.Package{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	licenseOf := map[*spdx.Package]*supplychain.LicenseAttribute{
		packages[0]: declare("a", "LicenseRef-acme", "text of a"),
		packages[1]: declare("b", "LicenseRef-acme", "text of b"),
		packages[2]: declare("c", "LicenseRef-acme-1", "text of c"),
	}
	elements, _, _, err := packageLicenses(packages, licenseOf, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, element := range elements {
		license, ok := element.(*spdx.CustomLicense)
		if !ok {
			t.Fatalf("element = %#v, want a custom license", element)
		}
		if other, seen := ids[license.ID]; seen {
			t.Fatalf("id %q is used by the licenses with the texts %q and %q", license.ID, other, license.Text)
		}
		ids[license.ID] = license.Text
	}
	if len(ids) != 3 || ids["LicenseRef-acme"] != "text of a" || ids["LicenseRef-acme-1"] != "text of c" {
		t.Fatalf("ids = %q, want the declared identifiers kept and a variant of another id for the text of b", ids)
	}
}
