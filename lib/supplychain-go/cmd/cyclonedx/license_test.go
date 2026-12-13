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

	licenses, err := licensesOf(attribute)
	if err != nil {
		t.Fatal(err)
	}
	choice := (*licenses)[0]
	if choice.Expression != "MIT OR Apache-2.0 WITH LLVM-exception" {
		t.Fatalf("Expression = %q", choice.Expression)
	}
	if choice.ExpressionDetails == nil || len(*choice.ExpressionDetails) != 2 {
		t.Fatalf("ExpressionDetails = %#v, want details for MIT and LLVM-exception only", choice.ExpressionDetails)
	}
	got := *choice.ExpressionDetails
	if got[0].LicenseIdentifier != "MIT" || got[0].Text.Content != "MIT text" {
		t.Errorf("first detail = %#v", got[0])
	}
	if got[1].LicenseIdentifier != "LLVM-exception" || got[1].Text.Content != "LLVM exception text" {
		t.Errorf("second detail = %#v", got[1])
	}
}

func TestLicensesOf_NoDetailsWithoutOwnTexts(t *testing.T) {
	attribute := &supplychain.LicenseAttribute{Expression: &supplychain.LicenseExpression{
		Operator: supplychain.LicenseOr,
		Operands: []supplychain.LicenseExpression{leaf("MIT", ""), leaf("Apache-2.0", "")},
	}}
	licenses, err := licensesOf(attribute)
	if err != nil {
		t.Fatal(err)
	}
	if details := (*licenses)[0].ExpressionDetails; details != nil {
		t.Fatalf("ExpressionDetails = %#v, want nil", *details)
	}
}

func TestLicensesOf_MissingTextFileFails(t *testing.T) {
	attribute := &supplychain.LicenseAttribute{Expression: &supplychain.LicenseExpression{
		Operator: supplychain.LicenseOr,
		Operands: []supplychain.LicenseExpression{leaf("MIT", "/does/not/exist"), leaf("Apache-2.0", "")},
	}}
	if _, err := licensesOf(attribute); err == nil {
		t.Fatal("expected an error for a missing license file")
	}
}
