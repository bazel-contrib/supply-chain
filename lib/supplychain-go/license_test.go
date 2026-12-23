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
