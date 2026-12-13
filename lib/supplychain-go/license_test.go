package supplychain

import (
	"os"
	"path/filepath"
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
	a, err := LicenseAttributeDescriptor.Parser(strings.NewReader(`{
		"label": "//:l",
		"text": "` + pkg + `",
		"expression": {"operator": "OR", "operands": [
			{"kind": {"identifier": "MIT", "name": "MIT License", "text": "` + mit + `"}},
			{"kind": {"identifier": "Apache-2.0", "name": "Apache License 2.0"}}
		]}
	}`))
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
