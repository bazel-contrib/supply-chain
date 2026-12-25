// Package vers parses canonical version ranges of the vers specification
// (https://ecma-tc54.github.io/ECMA-436/) and tells whether a version is within
// one. It mirrors the Starlark implementation in `metadata/purl/private/vers`,
// and supports the same version types: semver, npm, intdot and lexicographic.
package vers

import (
	"fmt"
	"net/url"
	"strings"
)

// Comparator of a constraint.
type Comparator string

const (
	Equal          Comparator = "="
	NotEqual       Comparator = "!="
	Less           Comparator = "<"
	LessOrEqual    Comparator = "<="
	Greater        Comparator = ">"
	GreaterOrEqual Comparator = ">="
	Any            Comparator = "*"
)

// Constraint is a comparator and a percent-decoded version.
type Constraint struct {
	Comparator Comparator
	Version    string
}

// Range is a parsed vers range.
type Range struct {
	Type        string
	Constraints []Constraint

	scheme scheme
	keys   []any
}

const (
	typeStart  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	typeChars  = typeStart + "0123456789.-"
	whitespace = " \t\n\r\f\v"
	mustEncode = "<>=!*|"
)

var comparators = []Comparator{NotEqual, LessOrEqual, GreaterOrEqual, Less, Greater}

func (c Comparator) isBound() bool {
	return c == Less || c == LessOrEqual || c == Greater || c == GreaterOrEqual
}

func (c Comparator) isLower() bool {
	return c == Greater || c == GreaterOrEqual
}

func splitConstraint(raw string) (Comparator, string, error) {
	if raw == "*" {
		return Any, "", nil
	}
	if strings.HasPrefix(raw, "=") {
		return "", "", fmt.Errorf("explicit equality comparator is not permitted in '%s'", raw)
	}
	for _, c := range comparators {
		if strings.HasPrefix(raw, string(c)) {
			return c, raw[len(c):], nil
		}
	}
	return Equal, raw, nil
}

// Parse parses and validates a canonical vers range: constraints are sorted by
// version, versions are unique, and no whitespace or explicit '=' is present.
//
// Only the rules of clause 5.4 of ECMA-436 are enforced on the sequence of
// comparators. The vers-spec `how-to-parse.md` also calls a '>' or '>='
// followed by '>', '>=' or an equality "redundant and invalid", and the
// "required" cases of `pypi_range_validate_test.json` contradict clause 5.4.
// Both are open upstream (https://github.com/package-url/vers-spec/issues/157
// and https://github.com/package-url/vers-spec/issues/159), so the stricter
// rule is not applied here.
func Parse(s string) (*Range, error) {
	rest, ok := strings.CutPrefix(s, "vers:")
	if !ok {
		return nil, fmt.Errorf("'%s' must start with 'vers:'", s)
	}
	typ, body, ok := strings.Cut(rest, "/")
	if !ok {
		return nil, fmt.Errorf("'%s' is missing '/' between type and constraints", s)
	}
	if typ == "" || !strings.ContainsRune(typeStart, rune(typ[0])) {
		return nil, fmt.Errorf("type '%s' must start with an ASCII letter", typ)
	}
	for _, c := range typ {
		if !strings.ContainsRune(typeChars, c) {
			return nil, fmt.Errorf("type '%s' contains invalid character '%c'", typ, c)
		}
	}
	typ = strings.ToLower(typ)

	if strings.ContainsAny(body, whitespace) {
		return nil, fmt.Errorf("whitespace is not permitted")
	}
	switch {
	case body == "":
		return nil, fmt.Errorf("constraints must not be empty")
	case strings.HasPrefix(body, "|"):
		return nil, fmt.Errorf("leading pipe is not permitted")
	case strings.HasSuffix(body, "|"):
		return nil, fmt.Errorf("trailing pipe is not permitted")
	case strings.Contains(body, "||"):
		return nil, fmt.Errorf("consecutive pipes are not permitted")
	}

	r := &Range{Type: typ}
	for _, raw := range strings.Split(body, "|") {
		comparator, rawVersion, err := splitConstraint(raw)
		if err != nil {
			return nil, err
		}
		if comparator == Any {
			r.Constraints = append(r.Constraints, Constraint{Comparator: Any})
			continue
		}
		if rawVersion == "" {
			return nil, fmt.Errorf("constraint '%s' has no version", raw)
		}
		if i := strings.IndexAny(rawVersion, mustEncode); i >= 0 {
			return nil, fmt.Errorf("'%c' must be percent-encoded in '%s'", rawVersion[i], raw)
		}
		version, err := url.PathUnescape(rawVersion)
		if err != nil {
			return nil, fmt.Errorf("invalid percent-encoding in '%s'", raw)
		}
		if strings.ContainsAny(strings.ReplaceAll(version, " ", ""), whitespace) {
			return nil, fmt.Errorf("whitespace is not permitted")
		}
		r.Constraints = append(r.Constraints, Constraint{Comparator: comparator, Version: version})
	}

	for _, c := range r.Constraints {
		if c.Comparator != Any {
			continue
		}
		if len(r.Constraints) != 1 {
			return nil, fmt.Errorf("'*' must be the only constraint")
		}
		return r, nil
	}
	if typ == "all" || typ == "none" {
		return nil, fmt.Errorf("type '%s' only accepts '*'", typ)
	}

	r.scheme = schemes[typ]
	if r.scheme == nil {
		return nil, fmt.Errorf("unsupported type '%s'", typ)
	}
	for _, c := range r.Constraints {
		key, err := r.scheme.parse(c.Version)
		if err != nil {
			return nil, err
		}
		r.keys = append(r.keys, key)
	}
	for i := 0; i+1 < len(r.keys); i++ {
		switch order := r.scheme.compare(r.keys[i], r.keys[i+1]); {
		case order == 0:
			return nil, fmt.Errorf("versions must be unique: '%s'", r.Constraints[i+1].Version)
		case order > 0:
			return nil, fmt.Errorf("constraints are not sorted by version")
		}
	}
	if err := checkSequence(r.Constraints); err != nil {
		return nil, err
	}
	return r, nil
}

// checkSequence checks the segment rules of ECMA-436 5.4 on sorted, unique constraints.
func checkSequence(constraints []Constraint) error {
	var withoutNotEqual []Constraint
	for _, c := range constraints {
		if c.Comparator != NotEqual {
			withoutNotEqual = append(withoutNotEqual, c)
		}
	}

	// An equality is followed only by another equality, '>' or '>='.
	for i := 0; i+1 < len(withoutNotEqual); i++ {
		next := withoutNotEqual[i+1].Comparator
		if withoutNotEqual[i].Comparator == Equal && next != Equal && next != Greater && next != GreaterOrEqual {
			return fmt.Errorf("equality '%s' must be followed by '=', '>' or '>='", withoutNotEqual[i].Version)
		}
	}

	// Without '!=' and '=', lower and upper bounds alternate.
	var bounds []Comparator
	for _, c := range withoutNotEqual {
		if c.Comparator != Equal {
			bounds = append(bounds, c.Comparator)
		}
	}
	for i := 0; i+1 < len(bounds); i++ {
		if bounds[i].isLower() == bounds[i+1].isLower() {
			return fmt.Errorf("bounds must alternate between '<'/'<=' and '>'/'>='")
		}
	}
	return nil
}

// MatchesAnyVersion tells whether the range is '*' and so contains every
// version, even the absence of one.
func (r *Range) MatchesAnyVersion() bool {
	return r.Constraints[0].Comparator == Any && r.Type != "none"
}

// Contains tells whether the version is within the range. It fails if the
// version is not valid for the type of the range.
func (r *Range) Contains(version string) (bool, error) {
	if r.Constraints[0].Comparator == Any {
		return r.MatchesAnyVersion(), nil
	}
	target, err := r.scheme.parse(version)
	if err != nil {
		return false, err
	}

	orders := make([]int, len(r.keys))
	for i, key := range r.keys {
		orders[i] = r.scheme.compare(target, key)
	}

	// Exact exclusions win, then exact matches.
	for i, c := range r.Constraints {
		if c.Comparator == NotEqual && orders[i] == 0 {
			return false, nil
		}
	}
	for i, c := range r.Constraints {
		if c.Comparator == Equal && orders[i] == 0 {
			return true, nil
		}
	}

	var bounds []bound
	onlyNotEqual := true
	for i, c := range r.Constraints {
		if c.Comparator.isBound() {
			bounds = append(bounds, bound{c.Comparator, orders[i]})
		}
		if c.Comparator != NotEqual {
			onlyNotEqual = false
		}
	}
	if len(bounds) == 0 {
		// Only '!=' and '=' remain. A range of exclusions alone matches every
		// other version. The vers-spec `how-to-parse.md` procedure would report
		// such a version as not in the range; clause 5.3.3.1 only says that the
		// excluded versions are excluded from the range.
		return onlyNotEqual, nil
	}

	// A range with a single bound, such as '>=1.0.0', is open-ended. The
	// vers-spec procedure only compares pairs of bounds; handling this case is
	// proposed in https://github.com/package-url/vers-spec/pull/154.
	//
	// Each lower bound opens a segment that the next upper bound closes. An
	// upper bound with no lower bound before it opens at the beginning.
	var lower *bound
	for i, b := range bounds {
		if b.comparator.isLower() {
			b := b
			lower = &b
			if i == len(bounds)-1 && b.satisfiesLower() {
				return true, nil
			}
			continue
		}
		if (lower == nil || lower.satisfiesLower()) && b.satisfiesUpper() {
			return true, nil
		}
		lower = nil
	}
	return false, nil
}

// bound is a '<', '<=', '>' or '>=' constraint, with the order of the tested
// version relative to its version.
type bound struct {
	comparator Comparator
	order      int
}

func (b bound) satisfiesLower() bool {
	return b.order > 0 || (b.comparator == GreaterOrEqual && b.order == 0)
}

func (b bound) satisfiesUpper() bool {
	return b.order < 0 || (b.comparator == LessOrEqual && b.order == 0)
}
