package supplychain

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// CopyrightNoticeAttributeKind is the kind of the copyright notice attribute
// written by the `copyright_notice` rule of
// `@package_metadata//attributes:copyright_notice.bzl`.
const CopyrightNoticeAttributeKind = "build.bazel.attribute.copyright_notice"

// CopyrightNoticeAttribute holds the copyright notices of a package, in
// declaration order.
type CopyrightNoticeAttribute []string

// CopyrightNoticeAttributeDescriptor describes the copyright notice attribute
// of a `PackageMetadata`.
var CopyrightNoticeAttributeDescriptor = PackageAttributeDescriptor[CopyrightNoticeAttribute]{
	Kind: CopyrightNoticeAttributeKind,
	Parser: func(r io.Reader) (*CopyrightNoticeAttribute, error) {
		var a CopyrightNoticeAttribute
		decoder := json.NewDecoder(r)
		if err := decoder.Decode(&a); err != nil {
			return nil, err
		}
		for _, notice := range a {
			if strings.TrimSpace(notice) == "" {
				return nil, fmt.Errorf("invalid copyright_notice attribute: notices must not be empty")
			}
		}
		return &a, nil
	},
}

// GetCopyrightNoticeAttribute returns the copyright notice attribute of the
// `PackageMetadata`, or nil if it does not declare one.
func GetCopyrightNoticeAttribute(m PackageMetadata) (*CopyrightNoticeAttribute, error) {
	if !slices.Contains(m.ListAttributeKinds(), CopyrightNoticeAttributeKind) {
		return nil, nil
	}
	return GetPackageAttribute(m, CopyrightNoticeAttributeDescriptor)
}

// Text returns the notices as a single text, one notice per line, or the empty
// string if there is none. This is the form of the CycloneDX `copyright` and
// of the SPDX `copyrightText`, which both hold a single string.
func (a *CopyrightNoticeAttribute) Text() string {
	if a == nil {
		return ""
	}
	return strings.Join(*a, "\n")
}

// AggregateCopyrightText returns the text of the spec-level copyright of a
// package: its own notices followed by the notices of its licenses, without
// duplicates, one per line. The notices and the licenses may be nil. The notices stay
// available one by one on the attributes.
func AggregateCopyrightText(notices *CopyrightNoticeAttribute, licenses ...*LicenseAttribute) string {
	var all []string
	seen := map[string]bool{}
	add := func(notice string) {
		if !seen[notice] {
			seen[notice] = true
			all = append(all, notice)
		}
	}
	if notices != nil {
		for _, notice := range *notices {
			add(notice)
		}
	}
	for _, license := range licenses {
		if license == nil {
			continue
		}
		for _, c := range license.CopyrightNotices() {
			add(c.Notice)
		}
	}
	return strings.Join(all, "\n")
}
