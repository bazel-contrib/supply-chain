package supplychain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// LicenseAttributeKind is the kind of the license attribute written by the
// `license` rule of `@package_metadata//licenses/rules:license.bzl`.
const LicenseAttributeKind = "build.bazel.attribute.license"

// LicenseAttributeDescriptor describes the license attribute of a `PackageMetadata`.
var LicenseAttributeDescriptor = PackageAttributeDescriptor[LicenseAttribute]{
	Kind: LicenseAttributeKind,
	Parser: func(r io.Reader) (*LicenseAttribute, error) {
		var raw struct {
			LicenseAttribute
			// Kind is the deprecated representation of a single license,
			// only used when there is no expression.
			Kind *LicenseKind `json:"kind"`
		}
		if err := json.NewDecoder(r).Decode(&raw); err != nil {
			return nil, err
		}
		a := raw.LicenseAttribute
		switch {
		case a.Expression != nil:
		case raw.Kind != nil:
			a.Expression = &LicenseExpression{Kind: raw.Kind}
		default:
			return nil, fmt.Errorf("license attribute must have an expression")
		}
		if err := a.Expression.validate(); err != nil {
			return nil, err
		}
		for _, kind := range a.Expression.Kinds() {
			if err := kind.validate(); err != nil {
				return nil, err
			}
		}
		if err := a.Expression.checkConsistent(a.Text); err != nil {
			return nil, err
		}
		return &a, nil
	},
}

// GetLicenseAttribute returns the license attribute of the `PackageMetadata`,
// or nil if it does not declare one.
func GetLicenseAttribute(m PackageMetadata) (*LicenseAttribute, error) {
	for _, kind := range m.ListAttributeKinds() {
		if kind == LicenseAttributeKind {
			return GetPackageAttribute(m, LicenseAttributeDescriptor)
		}
	}
	return nil, nil
}

// LicenseKind identifies a license or a license exception.
type LicenseKind struct {
	Identifier string `json:"identifier"`
	Name       string `json:"name"`
	// Custom is set by the rule if the identifier is not on the SPDX list.
	Custom bool `json:"custom,omitempty"`
	// Text is the path of the license file of this identifier, set by the
	// rule when the identifier has an entry in `texts`.
	Text string `json:"text,omitempty"`
	// Copyright holds the copyright notices that apply to this license of the
	// package, set by the rule from `copyright_notices`.
	Copyright []string `json:"copyright,omitempty"`
}

// IsCustom returns whether the kind is not part of the SPDX license list.
func (k LicenseKind) IsCustom() bool {
	return k.Custom || strings.HasPrefix(k.Identifier, "LicenseRef-") || strings.HasPrefix(k.Identifier, "AdditionRef-")
}

// RefID returns the identifier to use in an SPDX expression: the identifier
// itself for SPDX kinds and for kinds already named `LicenseRef-`/`AdditionRef-`,
// otherwise the identifier with the reference prefix.
func (k LicenseKind) RefID(exception bool) string {
	if !k.IsCustom() || strings.HasPrefix(k.Identifier, "LicenseRef-") || strings.HasPrefix(k.Identifier, "AdditionRef-") {
		return k.Identifier
	}
	if exception {
		return "AdditionRef-" + k.Identifier
	}
	return "LicenseRef-" + k.Identifier
}

// validate checks that custom identifiers only use the characters of an SPDX
// idstring (letters, digits, `.` and `-`) after their optional prefix.
func (k LicenseKind) validate() error {
	for _, notice := range k.Copyright {
		if strings.TrimSpace(notice) == "" {
			return fmt.Errorf("invalid copyright notice of license %q: notices must not be empty", k.Identifier)
		}
	}
	if !k.IsCustom() {
		return nil
	}
	id := strings.TrimPrefix(strings.TrimPrefix(k.Identifier, "LicenseRef-"), "AdditionRef-")
	valid := id != ""
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-':
		default:
			valid = false
		}
	}
	if !valid {
		return fmt.Errorf("invalid custom license identifier %q: only letters, digits, '.' and '-' are allowed", k.Identifier)
	}
	return nil
}

// LicenseOperator is the operator of a compound node of a `LicenseExpression`.
type LicenseOperator string

const (
	LicenseAnd  LicenseOperator = "AND"
	LicenseOr   LicenseOperator = "OR"
	LicenseWith LicenseOperator = "WITH"
)

// LicenseExpression is a node of a parsed SPDX license expression.
//
// A leaf has a Kind. A compound node has an Operator and Operands; `WITH`
// nodes have exactly one operand (the licensed leaf) and an Exception.
type LicenseExpression struct {
	Kind      *LicenseKind        `json:"kind,omitempty"`
	Operator  LicenseOperator     `json:"operator,omitempty"`
	Operands  []LicenseExpression `json:"operands,omitempty"`
	Exception *LicenseKind        `json:"exception,omitempty"`
	// OrLater is set on a leaf written as `<id>+`.
	OrLater bool `json:"or_later,omitempty"`
}

// validate checks the shape of the expression: a leaf has a kind, `WITH` has
// one leaf operand and an exception, and `AND`/`OR` have at least two operands.
func (e LicenseExpression) validate() error {
	switch {
	case e.Kind != nil:
		if e.Operator != "" || len(e.Operands) != 0 || e.Exception != nil {
			return fmt.Errorf("invalid license expression: a license cannot also have an operator, operands or an exception")
		}
		if e.OrLater && e.Kind.IsCustom() {
			return fmt.Errorf("invalid license expression: '+' is not allowed after the license reference %q", e.Kind.RefID(false))
		}
	case e.Operator == LicenseWith:
		if len(e.Operands) != 1 || e.Operands[0].Kind == nil || e.Exception == nil {
			return fmt.Errorf("invalid license expression: WITH needs exactly one license and an exception")
		}
	case e.Operator == LicenseAnd || e.Operator == LicenseOr:
		if len(e.Operands) < 2 {
			return fmt.Errorf("invalid license expression: %s needs at least two operands", e.Operator)
		}
	default:
		return fmt.Errorf("invalid license expression: a node needs a license or a known operator, got %q", e.Operator)
	}
	for _, o := range e.Operands {
		if err := o.validate(); err != nil {
			return err
		}
	}
	return nil
}

// checkConsistent fails if the expression uses one license, or one exception,
// more than once with different attributes: another name, other copyright
// notices, or a license file of another content. A license without a file of its own
// has the license file of the attribute, `fallback`. What is reported for an
// identifier would depend on which occurrence is read first.
func (e LicenseExpression) checkConsistent(fallback string) error {
	type key struct {
		id        string
		exception bool
	}
	seen := map[key]LicenseKind{}
	var err error
	check := func(kind LicenseKind, exception bool) {
		if err != nil {
			return
		}
		k := key{kind.RefID(exception), exception}
		first, ok := seen[k]
		if !ok {
			seen[k] = kind
			return
		}
		if why := differences(first, kind, fallback); why != "" {
			err = fmt.Errorf("invalid license expression: %q is used more than once with different %s", k.id, why)
		}
	}
	var walk func(LicenseExpression)
	walk = func(n LicenseExpression) {
		if n.Kind != nil {
			check(*n.Kind, false)
		}
		for _, o := range n.Operands {
			walk(o)
		}
		if n.Exception != nil {
			check(*n.Exception, true)
		}
	}
	walk(e)
	return err
}

// differences names what differs between two uses of the same identifier, or
// returns the empty string if they are the same.
func differences(a, b LicenseKind, fallback string) string {
	switch {
	case a.Name != b.Name:
		return "names"
	case !slices.Equal(a.Copyright, b.Copyright):
		return "copyright notices"
	case !sameFile(effectiveText(a, fallback), effectiveText(b, fallback)):
		return "license files"
	}
	return ""
}

// effectiveText is the license file of the kind: its own, or else the license
// file of the attribute, as `Texts` resolves it.
func effectiveText(k LicenseKind, fallback string) string {
	if k.Text != "" {
		return k.Text
	}
	return fallback
}

// sameFile returns whether two license file paths hold the same content. Two
// paths are the same file when they are equal; otherwise their content is
// compared, and a file that cannot be read is a different one.
func sameFile(a, b string) bool {
	if a == b {
		return true
	}
	if a == "" || b == "" {
		return false
	}
	contentA, errA := os.ReadFile(a)
	contentB, errB := os.ReadFile(b)
	return errA == nil && errB == nil && bytes.Equal(contentA, contentB)
}

// LicenseAttribute is the license attribute of a package. Its Expression is
// the root of the license AST; a single license is a leaf node.
type LicenseAttribute struct {
	Expression *LicenseExpression `json:"expression"`
	Label      string             `json:"label"`
	Text       string             `json:"text,omitempty"`
}

// Texts returns the content of the license file of every license and exception
// of the expression, by identifier. An identifier with a license file of its
// own uses it, the others use the license file of the whole attribute, if any.
func (a *LicenseAttribute) Texts() (map[string]string, error) {
	texts := make(map[string]string)
	contents := make(map[string]string)
	for _, kind := range a.Expression.Kinds() {
		path := kind.Text
		if path == "" {
			path = a.Text
		}
		if path == "" {
			continue
		}
		content, ok := contents[path]
		if !ok {
			b, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			content = string(b)
			contents[path] = content
		}
		texts[kind.Identifier] = content
	}
	return texts, nil
}

// HasOwnText returns whether the kind has a license file of its own.
func (k LicenseKind) HasOwnText() bool {
	return k.Text != ""
}

// Root returns the root node of the license expression.
func (a *LicenseAttribute) Root() LicenseExpression {
	return *a.Expression
}

// String renders the expression as an SPDX license expression.
func (e LicenseExpression) String() string {
	switch {
	case e.Kind != nil:
		return e.LeafID()
	case e.Operator == LicenseWith:
		return e.Operands[0].String() + " WITH " + e.Exception.RefID(true)
	default:
		parts := make([]string, len(e.Operands))
		for i, o := range e.Operands {
			parts[i] = o.String()
			if (o.Operator == LicenseAnd || o.Operator == LicenseOr) && o.Operator != e.Operator {
				parts[i] = "(" + parts[i] + ")"
			}
		}
		return strings.Join(parts, " "+string(e.Operator)+" ")
	}
}

// LeafID returns the SPDX identifier of a leaf, followed by `+` for an "or
// later" term.
func (e LicenseExpression) LeafID() string {
	id := e.Kind.RefID(false)
	if e.OrLater {
		return id + "+"
	}
	return id
}

// IsSingle returns whether the expression is a single license without any
// operator.
func (e LicenseExpression) IsSingle() bool {
	return e.Kind != nil
}

// HasChoice returns whether the expression offers a choice between licenses,
// i.e. contains an `OR` anywhere.
func (e LicenseExpression) HasChoice() bool {
	if e.Operator == LicenseOr {
		return true
	}
	for _, o := range e.Operands {
		if o.HasChoice() {
			return true
		}
	}
	return false
}

// Kinds returns all license kinds and exceptions referenced by the
// expression, in order of appearance and without duplicates.
func (e LicenseExpression) Kinds() []LicenseKind {
	type key struct {
		id        string
		exception bool
	}
	var kinds []LicenseKind
	seen := map[key]bool{}
	var walk func(LicenseExpression)
	walk = func(n LicenseExpression) {
		if n.Kind != nil && !seen[key{n.Kind.Identifier, false}] {
			seen[key{n.Kind.Identifier, false}] = true
			kinds = append(kinds, *n.Kind)
		}
		for _, o := range n.Operands {
			walk(o)
		}
		if n.Exception != nil && !seen[key{n.Exception.Identifier, true}] {
			seen[key{n.Exception.Identifier, true}] = true
			kinds = append(kinds, *n.Exception)
		}
	}
	walk(e)
	return kinds
}

// LicenseCopyright is a copyright notice that applies to one license of a
// package.
type LicenseCopyright struct {
	// License is the identifier of the license as written in the SPDX
	// expression of the package, e.g. `MIT` or `LicenseRef-acme`.
	License string
	// Notice is the copyright notice.
	Notice string
}

// CopyrightNotices returns the copyright notices declared on the licenses of
// the expression, in order of appearance and without duplicates.
func (a *LicenseAttribute) CopyrightNotices() []LicenseCopyright {
	var notices []LicenseCopyright
	seen := map[LicenseCopyright]bool{}
	for _, kind := range a.Expression.Kinds() {
		for _, notice := range kind.Copyright {
			c := LicenseCopyright{License: kind.RefID(false), Notice: notice}
			// `acme` and `LicenseRef-acme` are one license: a notice
			// they share is reported once.
			if !seen[c] {
				seen[c] = true
				notices = append(notices, c)
			}
		}
	}
	return notices
}
