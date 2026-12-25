package vers

import (
	"fmt"
	"math/big"
	"strings"
)

// scheme orders the versions of a vers type.
type scheme interface {
	// parse returns a comparable representation of the version.
	parse(version string) (any, error)
	// compare returns -1, 0 or 1 for two values returned by parse.
	compare(a, b any) int
}

// schemes are the types whose versions can be ordered. Ranges of other types
// are rejected, except for '*', which needs no ordering.
var schemes = map[string]scheme{
	"intdot":        intdot{},
	"lexicographic": lexicographic{},
	"npm":           semver{},
	"semver":        semver{},
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func cmpInt(a, b *big.Int) int { return a.Cmp(b) }

// lexicographic compares the bytes of the strings as unsigned bytes.
type lexicographic struct{}

func (lexicographic) parse(v string) (any, error) { return v, nil }
func (lexicographic) compare(a, b any) int        { return strings.Compare(a.(string), b.(string)) }

// intdot: non-negative integers separated by dots. Parsing stops at the first
// character that is neither a digit nor a dot.
type intdot struct{}

func (intdot) parse(version string) (any, error) {
	end := len(version)
	for i := 0; i < len(version); i++ {
		if c := version[i]; (c < '0' || c > '9') && c != '.' {
			end = i
			break
		}
	}
	prefix := version[:end]
	if prefix == "" {
		return nil, fmt.Errorf("intdot version '%s' does not start with a digit", version)
	}
	var segments []*big.Int
	for _, segment := range strings.Split(prefix, ".") {
		if !isDigits(segment) {
			return nil, fmt.Errorf("intdot version '%s' has an empty segment", version)
		}
		n, _ := new(big.Int).SetString(segment, 10)
		segments = append(segments, n)
	}
	// A missing trailing segment is equivalent to zero.
	for len(segments) > 1 && segments[len(segments)-1].Sign() == 0 {
		segments = segments[:len(segments)-1]
	}
	return segments, nil
}

func (intdot) compare(a, b any) int {
	x, y := a.([]*big.Int), b.([]*big.Int)
	zero := new(big.Int)
	for i := 0; i < max(len(x), len(y)); i++ {
		xi, yi := zero, zero
		if i < len(x) {
			xi = x[i]
		}
		if i < len(y) {
			yi = y[i]
		}
		if c := cmpInt(xi, yi); c != 0 {
			return c
		}
	}
	return 0
}

// semver: https://semver.org/spec/v2.0.0.html. Build metadata is ignored for
// precedence.
type semver struct{}

type semverVersion struct {
	numbers    [3]*big.Int
	prerelease []semverIdentifier
}

type semverIdentifier struct {
	numeric bool
	number  *big.Int
	text    string
}

const semverIdentifierChars = "0123456789-abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func validIdentifier(id string) bool {
	if id == "" {
		return false
	}
	for _, c := range id {
		if !strings.ContainsRune(semverIdentifierChars, c) {
			return false
		}
	}
	return true
}

func (semver) parse(version string) (any, error) {
	core := version
	if c, build, ok := strings.Cut(core, "+"); ok {
		core = c
		for _, id := range strings.Split(build, ".") {
			if !validIdentifier(id) {
				return nil, fmt.Errorf("semver version '%s' has invalid build metadata", version)
			}
		}
	}

	var v semverVersion
	if c, pre, ok := strings.Cut(core, "-"); ok {
		core = c
		for _, id := range strings.Split(pre, ".") {
			if !validIdentifier(id) {
				return nil, fmt.Errorf("semver version '%s' has an invalid pre-release", version)
			}
			if isDigits(id) {
				if len(id) > 1 && id[0] == '0' {
					return nil, fmt.Errorf("semver version '%s' has a numeric pre-release identifier with a leading zero", version)
				}
				n, _ := new(big.Int).SetString(id, 10)
				v.prerelease = append(v.prerelease, semverIdentifier{numeric: true, number: n})
			} else {
				v.prerelease = append(v.prerelease, semverIdentifier{text: id})
			}
		}
	}

	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("semver version '%s' must have the form MAJOR.MINOR.PATCH", version)
	}
	for i, part := range parts {
		if !isDigits(part) || (len(part) > 1 && part[0] == '0') {
			return nil, fmt.Errorf("semver version '%s' has an invalid numeric component '%s'", version, part)
		}
		v.numbers[i], _ = new(big.Int).SetString(part, 10)
	}
	return v, nil
}

func (semver) compare(a, b any) int {
	x, y := a.(semverVersion), b.(semverVersion)
	for i := range x.numbers {
		if c := cmpInt(x.numbers[i], y.numbers[i]); c != 0 {
			return c
		}
	}
	// A version without a pre-release has higher precedence than one with.
	if len(x.prerelease) == 0 || len(y.prerelease) == 0 {
		return cmpLen(len(y.prerelease), len(x.prerelease))
	}
	for i := 0; i < min(len(x.prerelease), len(y.prerelease)); i++ {
		p, q := x.prerelease[i], y.prerelease[i]
		switch {
		case p.numeric && q.numeric:
			if c := cmpInt(p.number, q.number); c != 0 {
				return c
			}
		case p.numeric:
			return -1
		case q.numeric:
			return 1
		default:
			if c := strings.Compare(p.text, q.text); c != 0 {
				return c
			}
		}
	}
	return cmpLen(len(x.prerelease), len(y.prerelease))
}

func cmpLen(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
