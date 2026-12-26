package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bazel-contrib/supply-chain/lib/supplychain-go/internal/sbom"
	spdx "github.com/spdx/tools-golang/spdx/v3/v3_0"
)

func TestGeneratorTool(t *testing.T) {
	want := "pkg:bazel/supply-chain-go@1.2.3"
	released := generatorTool(want)
	if len(released.ExternalIdentifiers) != 1 {
		t.Fatalf("released tool has %d external identifiers, want 1", len(released.ExternalIdentifiers))
	}
	if got := released.ExternalIdentifiers[0].(interface{ GetIdentifier() string }).GetIdentifier(); got != want {
		t.Errorf("purl = %q, want %q", got, want)
	}

	if got := generatorTool("").ExternalIdentifiers; len(got) != 0 {
		t.Errorf("tool without a purl has identifiers %v, want none", got)
	}
}

func TestOriginatedBy(t *testing.T) {
	got := originatedBy("github", "acmecorp")
	if len(got) != 1 || got[0].(*spdx.Organization).Name != "acmecorp" {
		t.Errorf("originatedBy(github, acmecorp) = %v, want organization acmecorp", got)
	}
	for _, tc := range [][2]string{{"github", ""}, {"maven", "org.acme"}, {"bazel", ""}} {
		if got := originatedBy(tc[0], tc[1]); got != nil {
			t.Errorf("originatedBy(%q, %q) = %v, want none", tc[0], tc[1], got)
		}
	}
}

func TestGenerateDocument301_MapsSupplierAndOriginator(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, map[string]string{
		"build.bazel.attribute.supplier":   `{"name":"ACME Corp","type":"organization","url":"https://acme.example","email":"oss@acme.example"}`,
		"build.bazel.attribute.originator": `{"name":"A. Creator","type":"person","email":"creator@example"}`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)

	supplier, ok := pkg.SuppliedBy.(*spdx.Organization)
	if !ok || supplier.Name != "ACME Corp" {
		t.Fatalf("SuppliedBy = %#v, want ACME Corp organization", pkg.SuppliedBy)
	}
	if len(supplier.ExternalIdentifiers) != 1 || supplier.ExternalIdentifiers[0].(*spdx.ExternalIdentifier).Identifier != "oss@acme.example" {
		t.Fatalf("supplier email = %#v", supplier.ExternalIdentifiers)
	}
	if len(supplier.ExternalRefs) != 1 || supplier.ExternalRefs[0].(*spdx.ExternalRef).Locators[0] != "https://acme.example" {
		t.Fatalf("supplier URL = %#v", supplier.ExternalRefs)
	}

	if len(pkg.OriginatedBy) != 1 {
		t.Fatalf("OriginatedBy = %#v, want one agent", pkg.OriginatedBy)
	}
	originator, ok := pkg.OriginatedBy[0].(*spdx.Person)
	if !ok || originator.Name != "A. Creator" {
		t.Fatalf("OriginatedBy = %#v, want A. Creator person", pkg.OriginatedBy[0])
	}
	if len(originator.ExternalIdentifiers) != 1 || originator.ExternalIdentifiers[0].(*spdx.ExternalIdentifier).Identifier != "creator@example" {
		t.Fatalf("originator email = %#v", originator.ExternalIdentifiers)
	}

	element := doc.RootElements[0].(*spdx.SBOM)
	if len(element.Elements) != 3 {
		t.Fatalf("SBOM Elements = %d, want package plus two agents", len(element.Elements))
	}
}

func TestGenerateDocument301_AbsentAgentsAreOmitted(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, nil)
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	if pkg.SuppliedBy != nil || len(pkg.OriginatedBy) != 0 {
		t.Fatalf("package agent fields are populated: supplied=%#v originated=%#v", pkg.SuppliedBy, pkg.OriginatedBy)
	}
	if got := len(doc.RootElements[0].(*spdx.SBOM).Elements); got != 1 {
		t.Fatalf("SBOM Elements = %d, want only the package", got)
	}
}

func TestGenerateDocument301_MapsPersonSupplier(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, map[string]string{
		"build.bazel.attribute.supplier": `{"name":"A. Supplier","type":"person","email":"supplier@example"}`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	supplier, ok := pkg.SuppliedBy.(*spdx.Person)
	if !ok || supplier.Name != "A. Supplier" {
		t.Fatalf("SuppliedBy = %#v, want A. Supplier person", pkg.SuppliedBy)
	}
	if len(supplier.ExternalIdentifiers) != 1 || supplier.ExternalIdentifiers[0].(*spdx.ExternalIdentifier).Identifier != "supplier@example" {
		t.Fatalf("supplier email = %#v", supplier.ExternalIdentifiers)
	}
	if len(pkg.OriginatedBy) != 0 {
		t.Fatalf("OriginatedBy = %#v, want empty", pkg.OriginatedBy)
	}
}

func TestGenerateDocument301_DeduplicatesIdenticalAgents(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, map[string]string{
		"build.bazel.attribute.supplier":   `{"name":"Same Entity","type":"organization"}`,
		"build.bazel.attribute.originator": `{"name":"Same Entity","type":"organization"}`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	if len(pkg.OriginatedBy) != 1 || pkg.SuppliedBy != pkg.OriginatedBy[0] {
		t.Fatalf("agent references differ: supplier=%#v originator=%#v", pkg.SuppliedBy, pkg.OriginatedBy)
	}
	if got := len(doc.RootElements[0].(*spdx.SBOM).Elements); got != 2 {
		t.Fatalf("SBOM Elements = %d, want package plus one deduplicated agent", got)
	}
}

func generateAgentDocument301(t *testing.T, metadata string) *spdx.Document {
	t.Helper()
	doc, err := GenerateDocument301(
		sbom.GraphConfig{},
		sbom.Classifications{Dependencies: sbom.DependencyNodes{
			Direct: []sbom.NodeConfig{{Label: "//lib:dep", MetadataFile: metadata}},
		}},
		time.Unix(0, 0).UTC(),
	)
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func agentPackage301(t *testing.T, doc *spdx.Document) *spdx.Package {
	t.Helper()
	element, ok := doc.RootElements[0].(*spdx.SBOM)
	if !ok || len(element.RootElements) != 0 || len(element.Elements) == 0 {
		t.Fatalf("unexpected SBOM root: %#v", doc.RootElements)
	}
	for _, entry := range element.Elements {
		if pkg, ok := entry.(*spdx.Package); ok {
			return pkg
		}
	}
	t.Fatal("package element not found")
	return nil
}

func writeAgentMetadata301(t *testing.T, dir string, agents map[string]string) string {
	t.Helper()
	attributes := make(map[string]string, len(agents))
	for kind, content := range agents {
		path := filepath.Join(dir, strings.TrimPrefix(kind, "build.bazel.attribute.")+".json")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		attributes[kind] = path
	}
	data, err := json.Marshal(map[string]any{
		"label":      "//lib:dep",
		"purl":       "pkg:generic/dep@1.0",
		"attributes": attributes,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "metadata.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestGenerateDocument301_MapsCopyrightNotice(t *testing.T) {
	dir := t.TempDir()
	metadata := writeAgentMetadata301(t, dir, map[string]string{
		"build.bazel.attribute.copyright_notice": `["Copyright © 2026 The authors","Copyright © 1999 A. Cöntributor"]`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	if want := "Copyright © 2026 The authors\nCopyright © 1999 A. Cöntributor"; pkg.CopyrightText != want {
		t.Fatalf("CopyrightText = %q, want %q", pkg.CopyrightText, want)
	}
	var got []string
	for _, element := range doc.RootElements[0].(*spdx.SBOM).Elements {
		if a, ok := element.(*spdx.Annotation); ok {
			got = append(got, a.ID+" "+a.Statement)
		}
	}
	want := []string{
		"copyright-dep-0-1 Copyright © 2026 The authors",
		"copyright-dep-0-2 Copyright © 1999 A. Cöntributor",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("annotations = %q, want %q", got, want)
	}
}

func TestGenerateDocument301_AbsentCopyrightNoticeIsOmitted(t *testing.T) {
	dir := t.TempDir()
	pkg := agentPackage301(t, generateAgentDocument301(t, writeAgentMetadata301(t, dir, nil)))
	if pkg.CopyrightText != "" {
		t.Fatalf("CopyrightText = %q, want empty", pkg.CopyrightText)
	}
}

func TestGenerateDocument301_AnnotatesLicenseCopyrightNotices(t *testing.T) {
	metadata := writeAgentMetadata301(t, t.TempDir(), map[string]string{
		"build.bazel.attribute.license": `{"label":"//:l","expression":{"operator":"OR","operands":[{"kind":{"identifier":"MIT","name":"MIT License","copyright":["Copyright © 2026 The authors"]}},{"kind":{"identifier":"Apache-2.0","name":"Apache License 2.0","copyright":["Copyright © 2019 A. Cöntributor","Copyright © 2020 B. Cöntributor"]}}]}}`,
	})
	doc := generateAgentDocument301(t, metadata)
	pkg := agentPackage301(t, doc)
	if want := "Copyright © 2026 The authors\nCopyright © 2019 A. Cöntributor\nCopyright © 2020 B. Cöntributor"; pkg.CopyrightText != want {
		t.Fatalf("CopyrightText = %q, want the aggregate of the license notices %q", pkg.CopyrightText, want)
	}
	var got []string
	for _, element := range doc.RootElements[0].(*spdx.SBOM).Elements {
		if a, ok := element.(*spdx.Annotation); ok {
			if a.Subject != spdx.AnyElement(pkg) || a.Type != spdx.AnnotationType_Other {
				t.Fatalf("annotation = %#v, want an annotation of the package", a)
			}
			got = append(got, a.ID+" "+a.Statement)
		}
	}
	want := []string{
		"copyright-dep-0-MIT-1 Copyright © 2026 The authors",
		"copyright-dep-0-Apache-2.0-1 Copyright © 2019 A. Cöntributor",
		"copyright-dep-0-Apache-2.0-2 Copyright © 2020 B. Cöntributor",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("annotations = %q, want %q", got, want)
	}
	// Each license notice is related to the element of its license.
	related := map[string]string{}
	for _, element := range doc.RootElements[0].(*spdx.SBOM).Elements {
		r, ok := element.(*spdx.Relationship)
		if !ok || r.Type != spdx.RelationshipType_Other {
			continue
		}
		a, ok := r.From.(*spdx.Annotation)
		if !ok || len(r.To) != 1 {
			t.Fatalf("relationship = %#v, want from an annotation to one element", r)
		}
		related[a.ID] = r.To[0].GetID()
	}
	wantRelated := map[string]string{
		"copyright-dep-0-MIT-1":        "https://spdx.org/licenses/MIT",
		"copyright-dep-0-Apache-2.0-1": "https://spdx.org/licenses/Apache-2.0",
		"copyright-dep-0-Apache-2.0-2": "https://spdx.org/licenses/Apache-2.0",
	}
	if !reflect.DeepEqual(related, wantRelated) {
		t.Fatalf("annotation relationships = %q, want %q", related, wantRelated)
	}
}

func TestGenerateDocument301_MapsHashes(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	sha1 := write("sha1.json", `{"algorithm":"sha1","digest":"a9993e364706816aba3e25717850c26c9cd0d89d"}`)
	sha3 := write("sha3.json", `{"algorithm":"sha3_256","digest":"`+strings.Repeat("01", 32)+`"}`)
	adler := write("adler32.json", `{"algorithm":"adler32","digest":"00000001"}`)
	unknown := write("unknown.json", `{"algorithm":"whirlpool","digest":"00"}`)
	legacy := write("integrity.json", `["sha256-`+strings.Repeat("A", 43)+`="]`)
	data, err := json.Marshal(map[string]any{
		"label": "//lib:dep",
		"purl":  "pkg:generic/dep@1.0",
		"attributes": map[string]any{
			"build.bazel.attribute.hash":      []string{sha1, sha3, adler, unknown},
			"build.bazel.attribute.integrity": legacy,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	pkg := agentPackage301(t, generateAgentDocument301(t, write("metadata.json", string(data))))

	type hash struct {
		algorithm spdx.HashAlgorithm
		value     string
	}
	var got []hash
	for _, method := range pkg.VerifiedUsing {
		h := method.(*spdx.Hash)
		got = append(got, hash{h.Algorithm, h.Value})
	}
	// The algorithm SPDX has no name for is left out.
	want := []hash{
		{spdx.HashAlgorithm_Sha1, "a9993e364706816aba3e25717850c26c9cd0d89d"},
		{spdx.HashAlgorithm_Sha3_256, strings.Repeat("01", 32)},
		{spdx.HashAlgorithm_Adler32, "00000001"},
		{spdx.HashAlgorithm_Sha256, strings.Repeat("00", 32)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("VerifiedUsing = %v, want %v", got, want)
	}
}

func TestHashAlgorithmsAreSPDXAlgorithms(t *testing.T) {
	// The HashAlgorithm vocabulary of SPDX 3.0.1 has 22 entries.
	if len(hashAlgorithms) != 22 {
		t.Errorf("hashAlgorithms has %d entries, want 22", len(hashAlgorithms))
	}
	// Each name is the one of the SPDX algorithm, in lowercase.
	for name, algorithm := range hashAlgorithms {
		id := strings.TrimSuffix(fmt.Sprintf("%#v", algorithm), `"}`)
		if got := id[strings.LastIndex(id, "/")+1:]; strings.ToLower(got) != name {
			t.Errorf("hashAlgorithms[%q] is the SPDX algorithm %q", name, got)
		}
	}
}
