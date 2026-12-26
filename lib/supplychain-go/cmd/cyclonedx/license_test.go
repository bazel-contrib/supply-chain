package main

import (
	"os"
	"path/filepath"
	"testing"

	supplychain "github.com/bazel-contrib/supply-chain/lib/supplychain-go"
)

func writeText(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func leaf(id string, text string) supplychain.LicenseExpression {
	return supplychain.LicenseExpression{Kind: &supplychain.LicenseKind{Identifier: id, Name: id, Text: text}}
}

func TestLicensesOf_ExpressionDetailsPerIdentifier(t *testing.T) {
	mit := writeText(t, "LICENSE-MIT", "MIT text")
	llvm := writeText(t, "LLVM", "LLVM exception text")
	// MIT OR (Apache-2.0 WITH LLVM-exception): Apache-2.0 has no text of its own.
	attribute := &supplychain.LicenseAttribute{Expression: &supplychain.LicenseExpression{
		Operator: supplychain.LicenseOr,
		Operands: []supplychain.LicenseExpression{
			leaf("MIT", mit),
			{
				Operator:  supplychain.LicenseWith,
				Operands:  []supplychain.LicenseExpression{leaf("Apache-2.0", "")},
				Exception: &supplychain.LicenseKind{Identifier: "LLVM-exception", Name: "LLVM", Text: llvm},
			},
		},
	}}

	licenses, err := licensesOf(attribute, "")
	if err != nil {
		t.Fatal(err)
	}
	choice := (*licenses)[0]
	if choice.Expression != "MIT OR Apache-2.0 WITH LLVM-exception" {
		t.Fatalf("Expression = %q", choice.Expression)
	}
	if choice.ExpressionDetails == nil || len(*choice.ExpressionDetails) != 3 {
		t.Fatalf("ExpressionDetails = %#v, want details for MIT, Apache-2.0 and LLVM-exception", choice.ExpressionDetails)
	}
	got := *choice.ExpressionDetails
	if got[0].LicenseIdentifier != "MIT" || got[0].Text.Content != "MIT text" {
		t.Errorf("first detail = %#v", got[0])
	}
	if got[1].LicenseIdentifier != "Apache-2.0" || got[1].Text != nil {
		t.Errorf("second detail = %#v, want no text", got[1])
	}
	if got[2].LicenseIdentifier != "LLVM-exception" || got[2].Text.Content != "LLVM exception text" {
		t.Errorf("third detail = %#v", got[2])
	}
}

func TestLicensesOf_DetailsWithoutTexts(t *testing.T) {
	attribute := &supplychain.LicenseAttribute{Expression: &supplychain.LicenseExpression{
		Operator: supplychain.LicenseOr,
		Operands: []supplychain.LicenseExpression{leaf("MIT", ""), leaf("Apache-2.0", "")},
	}}
	licenses, err := licensesOf(attribute, "")
	if err != nil {
		t.Fatal(err)
	}
	details := (*licenses)[0].ExpressionDetails
	if details == nil || len(*details) != 2 {
		t.Fatalf("ExpressionDetails = %#v, want MIT and Apache-2.0", details)
	}
	for _, d := range *details {
		if d.Text != nil {
			t.Fatalf("detail %#v has a text, want only the identifier", d)
		}
	}
}

func TestLicensesOf_MissingTextFileFails(t *testing.T) {
	attribute := &supplychain.LicenseAttribute{Expression: &supplychain.LicenseExpression{
		Operator: supplychain.LicenseOr,
		Operands: []supplychain.LicenseExpression{leaf("MIT", "/does/not/exist"), leaf("Apache-2.0", "")},
	}}
	if _, err := licensesOf(attribute, ""); err == nil {
		t.Fatal("expected an error for a missing license file")
	}
}

func TestLicensesOf_SingleLicenseText(t *testing.T) {
	own := writeText(t, "LICENSE-OWN", "own text")
	attributeText := writeText(t, "LICENSE", "attribute text")
	for name, tc := range map[string]struct {
		kind, attribute, want string
	}{
		"text of the kind":      {kind: own, want: "own text"},
		"text of the attribute": {attribute: attributeText, want: "attribute text"},
		"the kind wins":         {kind: own, attribute: attributeText, want: "own text"},
	} {
		t.Run(name, func(t *testing.T) {
			e := leaf("MIT", tc.kind)
			licenses, err := licensesOf(&supplychain.LicenseAttribute{Expression: &e, Text: tc.attribute}, "")
			if err != nil {
				t.Fatal(err)
			}
			license := (*licenses)[0].License
			if license == nil || license.ID != "MIT" || license.Text == nil || license.Text.Content != tc.want {
				t.Fatalf("License = %#v, want MIT with the text %q", license, tc.want)
			}
		})
	}
}

func TestLicensesOf_SingleLicenseWithoutTextKeepsItsEncoding(t *testing.T) {
	e := leaf("MIT", "")
	licenses, err := licensesOf(&supplychain.LicenseAttribute{Expression: &e}, "")
	if err != nil {
		t.Fatal(err)
	}
	if license := (*licenses)[0].License; license == nil || license.ID != "MIT" || license.Text != nil {
		t.Fatalf("License = %#v, want only the identifier", license)
	}
}

func TestLicensesOf_AttributeTextCoversIdentifiersWithoutOne(t *testing.T) {
	mit := writeText(t, "LICENSE-MIT", "MIT text")
	attributeText := writeText(t, "LICENSE", "attribute text")
	// MIT has a file of its own, Apache-2.0 has none: it gets the one of the attribute.
	attribute := &supplychain.LicenseAttribute{
		Expression: &supplychain.LicenseExpression{
			Operator: supplychain.LicenseOr,
			Operands: []supplychain.LicenseExpression{leaf("MIT", mit), leaf("Apache-2.0", "")},
		},
		Text: attributeText,
	}
	licenses, err := licensesOf(attribute, "")
	if err != nil {
		t.Fatal(err)
	}
	details := (*licenses)[0].ExpressionDetails
	if details == nil || len(*details) != 2 {
		t.Fatalf("ExpressionDetails = %#v, want MIT and Apache-2.0", details)
	}
	if got := (*details)[1]; got.LicenseIdentifier != "Apache-2.0" || got.Text.Content != "attribute text" {
		t.Errorf("second detail = %#v", got)
	}
}

func TestLicensesOf_LoneAttributeTextIsNotADetailText(t *testing.T) {
	attributeText := writeText(t, "LICENSE", "attribute text")
	attribute := &supplychain.LicenseAttribute{
		Expression: &supplychain.LicenseExpression{
			Operator: supplychain.LicenseOr,
			Operands: []supplychain.LicenseExpression{leaf("MIT", ""), leaf("Apache-2.0", "")},
		},
		Text: attributeText,
	}
	licenses, err := licensesOf(attribute, "")
	if err != nil {
		t.Fatal(err)
	}
	details := (*licenses)[0].ExpressionDetails
	if details == nil || len(*details) != 2 {
		t.Fatalf("ExpressionDetails = %#v, want MIT and Apache-2.0", details)
	}
	for _, d := range *details {
		if d.Text != nil {
			t.Fatalf("detail %#v has a text, want only the identifier", d)
		}
	}
}
