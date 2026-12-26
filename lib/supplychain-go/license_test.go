package supplychain

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLicenseAttributeTexts(t *testing.T) {
	dir := t.TempDir()
	mit := filepath.Join(dir, "MIT")
	pkg := filepath.Join(dir, "COPYING")
	if err := os.WriteFile(mit, []byte("mit"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pkg, []byte("whole package"), 0o644); err != nil {
		t.Fatal(err)
	}
	fixture, err := json.Marshal(map[string]any{
		"label": "//:l",
		"text":  pkg,
		"expression": map[string]any{
			"operator": "OR",
			"operands": []any{
				map[string]any{"kind": map[string]any{"identifier": "MIT", "name": "MIT License", "text": mit}},
				map[string]any{"kind": map[string]any{"identifier": "Apache-2.0", "name": "Apache License 2.0"}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	a, err := LicenseAttributeDescriptor.Parser(bytes.NewReader(fixture))
	if err != nil {
		t.Fatal(err)
	}
	texts, err := a.Texts()
	if err != nil {
		t.Fatal(err)
	}
	if texts["MIT"] != "mit" {
		t.Errorf("MIT = %q, want its own text", texts["MIT"])
	}
	if texts["Apache-2.0"] != "whole package" {
		t.Errorf("Apache-2.0 = %q, want the text of the package", texts["Apache-2.0"])
	}
}

func TestLicenseCopyrightNotices(t *testing.T) {
	a, err := LicenseAttributeDescriptor.Parser(strings.NewReader(`{"label":"//:l","expression":{"operator":"AND","operands":[{"kind":{"identifier":"MIT","name":"MIT","copyright":["A"]}},{"kind":{"identifier":"acme","name":"ACME","custom":true,"copyright":["B","C"]}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []LicenseCopyright{{"MIT", "A"}, {"LicenseRef-acme", "B"}, {"LicenseRef-acme", "C"}}
	if got := a.CopyrightNotices(); !reflect.DeepEqual(got, want) {
		t.Fatalf("CopyrightNotices() = %#v, want %#v", got, want)
	}

	_, err = LicenseAttributeDescriptor.Parser(strings.NewReader(`{"expression":{"kind":{"identifier":"MIT","name":"MIT","copyright":[" "]}}}`))
	if err == nil {
		t.Fatal("an empty copyright notice must fail")
	}
}

func TestLicenseAttributeRejectsSameLicenseWithDifferentAttributes(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	a := write("a.txt", "Copyright A\nMIT")
	b := write("b.txt", "Copyright B\nMIT")
	aCopy := write("a-copy.txt", "Copyright A\nMIT")

	and := func(left, right string) string {
		return `{"expression":{"operator":"AND","operands":[{"kind":` + left + `},{"kind":` + right + `}]}}`
	}
	tests := []struct {
		name        string
		json        string
		wantFailure string
	}{
		{"same", and(`{"identifier":"MIT","name":"MIT","copyright":["A"],"text":"`+a+`"}`, `{"identifier":"MIT","name":"MIT","copyright":["A"],"text":"`+a+`"}`), ""},
		{"same content in other files", and(`{"identifier":"MIT","name":"MIT","text":"`+a+`"}`, `{"identifier":"MIT","name":"MIT","text":"`+aCopy+`"}`), ""},
		{"other notices", and(`{"identifier":"MIT","name":"MIT","copyright":["A"]}`, `{"identifier":"MIT","name":"MIT","copyright":["B"]}`), "copyright notices"},
		{"notices on one use", and(`{"identifier":"MIT","name":"MIT"}`, `{"identifier":"MIT","name":"MIT","copyright":["B"]}`), "copyright notices"},
		{"other files", and(`{"identifier":"MIT","name":"MIT","text":"`+a+`"}`, `{"identifier":"MIT","name":"MIT","text":"`+b+`"}`), "license files"},
		{"file on one use", and(`{"identifier":"MIT","name":"MIT"}`, `{"identifier":"MIT","name":"MIT","text":"`+a+`"}`), "license files"},
		{"custom spelled with and without the prefix", and(`{"identifier":"acme","name":"ACME","custom":true,"copyright":["A"]}`, `{"identifier":"LicenseRef-acme","name":"ACME","copyright":["B"]}`), "copyright notices"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LicenseAttributeDescriptor.Parser(strings.NewReader(tt.json))
			switch {
			case tt.wantFailure == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tt.wantFailure != "" && (err == nil || !strings.Contains(err.Error(), tt.wantFailure)):
				t.Fatalf("error = %v, want one about %s", err, tt.wantFailure)
			}
		})
	}
}

func TestLicenseAttributeRejectsOrLaterOnCustomLicense(t *testing.T) {
	for _, kind := range []string{
		`{"identifier":"LicenseRef-acme","name":"ACME"}`,
		`{"identifier":"acme","name":"ACME","custom":true}`,
	} {
		_, err := LicenseAttributeDescriptor.Parser(strings.NewReader(`{"expression":{"kind":` + kind + `,"or_later":true}}`))
		if err == nil || !strings.Contains(err.Error(), "'+' is not allowed after the license reference") {
			t.Fatalf("or_later on %s: error = %v, want '+' rejected", kind, err)
		}
	}
	if _, err := LicenseAttributeDescriptor.Parser(strings.NewReader(`{"expression":{"kind":{"identifier":"GPL-3.0","name":"GPL"},"or_later":true}}`)); err != nil {
		t.Fatalf("or_later on an SPDX license: %v", err)
	}
}

func TestLicenseAttributeComparesEffectiveTexts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "LICENSE")
	if err := os.WriteFile(path, []byte("MIT"), 0o644); err != nil {
		t.Fatal(err)
	}
	// One MIT names the license file of the attribute, the other inherits it.
	json := `{"text":"` + path + `","expression":{"operator":"AND","operands":[{"kind":{"identifier":"MIT","name":"MIT","text":"` + path + `"}},{"kind":{"identifier":"MIT","name":"MIT"}}]}}`
	if _, err := LicenseAttributeDescriptor.Parser(strings.NewReader(json)); err != nil {
		t.Fatalf("a license inheriting the file of the attribute is the same as naming it: %v", err)
	}
}

func TestLicenseKindsKeepsExceptionAndLicenseOfOneIdentifier(t *testing.T) {
	var e LicenseExpression
	j := `{"operator":"WITH","operands":[{"kind":{"identifier":"LicenseRef-x","name":"X license"}}],"exception":{"identifier":"LicenseRef-x","name":"X exception"}}`
	if err := json.Unmarshal([]byte(j), &e); err != nil {
		t.Fatal(err)
	}
	kinds := e.Kinds()
	if len(kinds) != 2 || kinds[0].Name != "X license" || kinds[1].Name != "X exception" {
		t.Fatalf("Kinds() = %#v, want the license then the exception", kinds)
	}
}

func TestLicenseCopyrightNoticesWithoutDuplicates(t *testing.T) {
	a, err := LicenseAttributeDescriptor.Parser(strings.NewReader(`{"expression":{"operator":"AND","operands":[{"kind":{"identifier":"acme","name":"ACME","custom":true,"copyright":["A","B"]}},{"kind":{"identifier":"LicenseRef-acme","name":"ACME","copyright":["A","B"]}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []LicenseCopyright{{"LicenseRef-acme", "A"}, {"LicenseRef-acme", "B"}}
	if got := a.CopyrightNotices(); !reflect.DeepEqual(got, want) {
		t.Fatalf("CopyrightNotices() = %#v, want %#v", got, want)
	}
}

func TestLicenseExpressionHasChoice(t *testing.T) {
	cases := map[string]bool{
		`{"kind":{"identifier":"MIT","name":"m"},"label":"//:l"}`: false,
		`{"expression":{"operator":"AND","operands":[
			{"kind":{"identifier":"MIT","name":"m"}},
			{"kind":{"identifier":"Apache-2.0","name":"a"}}]},"label":"//:l"}`: false,
		`{"expression":{"operator":"OR","operands":[
			{"kind":{"identifier":"MIT","name":"m"}},
			{"kind":{"identifier":"Apache-2.0","name":"a"}}]},"label":"//:l"}`: true,
		`{"expression":{"operator":"AND","operands":[
			{"kind":{"identifier":"GPL-3.0-only","name":"g"}},
			{"operator":"OR","operands":[
				{"kind":{"identifier":"MIT","name":"m"}},
				{"kind":{"identifier":"Apache-2.0","name":"a"}}]}]},"label":"//:l"}`: true,
	}
	for input, expected := range cases {
		a, err := LicenseAttributeDescriptor.Parser(strings.NewReader(input))
		if err != nil {
			t.Fatalf("%s: %v", input, err)
		}
		if got := a.Root().HasChoice(); got != expected {
			t.Errorf("HasChoice() = %v, want %v for %s", got, expected, input)
		}
	}
}
