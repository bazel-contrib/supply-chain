package supplychain

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
)

// AttributionNoticeAttributeKind is the kind of the attribution notice
// attribute written by the `attribution_notice` rule of
// `@package_metadata//attributes:attribution_notice.bzl`.
const AttributionNoticeAttributeKind = "build.bazel.attribute.attribution_notice"

// AttributionNoticeFile is a notice file declared on an
// `AttributionNoticeAttribute`.
type AttributionNoticeFile struct {
	// File is the path of the notice file, relative to the root of the
	// repository that holds it.
	File string `json:"file"`
	// FileExecPath is where to read the content of File from.
	FileExecPath string `json:"file_exec_path"`
}

// AttributionNoticeAttribute holds the attribution notices (such as `NOTICE` or
// `THIRD-PARTY-NOTICES` files) declared for a package.
type AttributionNoticeAttribute struct {
	// Files are the notice files of the package, in declaration order.
	Files []AttributionNoticeFile `json:"files,omitempty"`
	// Text are the inline attribution notice strings of the package, in
	// declaration order.
	Text []string `json:"text,omitempty"`
}

// Texts returns all attribution notice strings of the attribute: first the
// contents of `Files` read from `FileExecPath` in declaration order, followed
// by `Text` in declaration order.
func (a *AttributionNoticeAttribute) Texts() ([]string, error) {
	if a == nil {
		return nil, nil
	}
	texts := make([]string, 0, len(a.Files)+len(a.Text))
	read := map[string]string{}
	for _, f := range a.Files {
		content, ok := read[f.FileExecPath]
		if !ok {
			data, err := os.ReadFile(f.FileExecPath)
			if err != nil {
				return nil, fmt.Errorf("reading attribution notice file %s: %w", f.File, err)
			}
			content = string(data)
			read[f.FileExecPath] = content
		}
		texts = append(texts, content)
	}
	texts = append(texts, a.Text...)
	return texts, nil
}

// AttributionNoticeAttributeDescriptor describes the attribution notice
// attribute of a `PackageMetadata`.
var AttributionNoticeAttributeDescriptor = PackageAttributeDescriptor[AttributionNoticeAttribute]{
	Kind: AttributionNoticeAttributeKind,
	Parser: func(r io.Reader) (*AttributionNoticeAttribute, error) {
		var a AttributionNoticeAttribute
		decoder := json.NewDecoder(r)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&a); err != nil {
			return nil, err
		}
		if len(a.Files) == 0 && len(a.Text) == 0 {
			return nil, fmt.Errorf("invalid attribution_notice attribute: at least one of files or text must be set")
		}
		for _, f := range a.Files {
			if f.File == "" || f.FileExecPath == "" {
				return nil, fmt.Errorf("invalid attribution_notice attribute: file and file_exec_path must not be empty")
			}
		}
		for _, t := range a.Text {
			if t == "" {
				return nil, fmt.Errorf("invalid attribution_notice attribute: text entries must not be empty")
			}
		}
		return &a, nil
	},
}

// GetAttributionNoticeAttribute returns the attribution notice attribute of the
// `PackageMetadata`, or nil if it does not declare one.
func GetAttributionNoticeAttribute(m PackageMetadata) (*AttributionNoticeAttribute, error) {
	if !slices.Contains(m.ListAttributeKinds(), AttributionNoticeAttributeKind) {
		return nil, nil
	}
	return GetPackageAttribute(m, AttributionNoticeAttributeDescriptor)
}
