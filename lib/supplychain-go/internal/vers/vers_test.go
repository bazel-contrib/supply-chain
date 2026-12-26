package vers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The cases mirror metadata/purl/private/vers/cases.bzl, which tests the
// Starlark implementation.

func TestParse(t *testing.T) {
	for _, c := range []struct{ vers, wantErr string }{
		{"vers:npm/>=1.0.0|<2.0.0", ""},
		{"vers:npm/1.0.0", ""},
		{"vers:NPM/1.0.0", ""},
		{"vers:semver/1.0.0-rc.1|1.0.0", ""},
		{"vers:semver/>=1.0.0|!=1.5.0|<2.0.0|3.5.0", ""},
		{"vers:semver/<1.0.0|>2.0.0|7.0.0", ""},
		{"vers:lexicographic/1%202", ""},
		{"vers:intdot/>=1.2|<2.0", ""},
		{"vers:deb/*", ""},
		{"vers:all/*", ""},
		{"vers:none/*", ""},
		{"vers:npm/>=1.0.0| <2.0.0", "whitespace"},
		{"vers:lexicographic/1 2", "whitespace"},
		{"vers:lexicographic/1%092", "whitespace"},
		{"vers:npm/", "must not be empty"},
		{"vers:npm/|>=1.0.0|<2.0.0", "leading pipe"},
		{"vers:npm/>=1.0.0|<2.0.0|", "trailing pipe"},
		{"vers:npm/>=1.0.0||<2.0.0", "consecutive pipes"},
		{"vers:npm/>=2.0.0|<1.0.0", "not sorted"},
		{"vers:npm/=1.0.0", "explicit equality"},
		{"vers:npm/==1.0.0", "explicit equality"},
		{"vers:npm/1.0%2G0", "percent-encoding"},
		{"vers:npm/>=1.0.0|*", "'*' must be the only"},
		{"vers:npm/*1.0.0", "percent-encoded"},
		{"vers:npm/>=", "no version"},
		{"vers:npm/1.0.0|1.0.0", "unique"},
		{"vers:intdot/1.2|1.2.0", "unique"},
		{"vers:semver/2.0.0|<3.0.0", "must be followed"},
		{"vers:semver/>1.0.0|>2.0.0", "alternate"},
		{"vers:semver/<1.0.0|<2.0.0", "alternate"},
		{"vers:semver/1.0", "MAJOR.MINOR.PATCH"},
		{"vers:all/1.0.0", "only accepts"},
		{"vers:maven/1.0", "unsupported type"},
		{"vers:1npm/1.0.0", "ASCII letter"},
		{"npm/1.0.0", "must start with"},
		{"vers:npm", "missing '/'"},
	} {
		t.Run(c.vers, func(t *testing.T) {
			_, err := Parse(c.vers)
			if c.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), c.wantErr)
		})
	}
}

func TestParseDecodesVersions(t *testing.T) {
	for _, c := range []struct {
		vers string
		want []Constraint
	}{
		{"vers:lexicographic/1.0%252F0", []Constraint{{Comparator: "=", Version: "1.0%2F0"}}},
		{"vers:lexicographic/1%202", []Constraint{{Comparator: "=", Version: "1 2"}}},
		{"vers:semver/>=1.0.0|<2.0.0", []Constraint{{Comparator: ">=", Version: "1.0.0"}, {Comparator: "<", Version: "2.0.0"}}},
	} {
		t.Run(c.vers, func(t *testing.T) {
			r, err := Parse(c.vers)
			require.NoError(t, err)
			assert.Equal(t, c.want, r.Constraints)
		})
	}
}

func TestVersionOrder(t *testing.T) {
	for _, c := range []struct{ typ, lower, higher string }{
		{"lexicographic", "A", "a"},
		{"lexicographic", "a", "aa"},
		{"lexicographic", "é", "é"},
		{"lexicographic", "z", "😀"},
		{"lexicographic", "ss", "ß"},
		{"intdot", "1.2", "1.10"},
		{"intdot", "1.2", "1.2.1"},
		{"intdot", "1.2.2", "1.0002.10"},
		{"intdot", "1.2beta", "1.3rc1"},
		{"semver", "1.0.0-alpha", "1.0.0-alpha.1"},
		{"semver", "1.0.0-alpha.1", "1.0.0-alpha.beta"},
		{"semver", "1.0.0-alpha.beta", "1.0.0-beta"},
		{"semver", "1.0.0-beta", "1.0.0-beta.2"},
		{"semver", "1.0.0-beta.2", "1.0.0-beta.11"},
		{"semver", "1.0.0-beta.11", "1.0.0-rc.1"},
		{"semver", "1.0.0-rc.1", "1.0.0"},
		{"semver", "1.0.0", "2.0.0"},
		{"semver", "2.0.0", "2.1.0"},
		{"semver", "2.1.0", "2.1.1"},
	} {
		t.Run(c.typ+" "+c.lower+" < "+c.higher, func(t *testing.T) {
			_, err := Parse("vers:" + c.typ + "/" + c.lower + "|" + c.higher)
			require.NoError(t, err)
			_, err = Parse("vers:" + c.typ + "/" + c.higher + "|" + c.lower)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "not sorted")
		})
	}
}

func TestContains(t *testing.T) {
	for _, c := range []struct {
		vers, version string
		want          bool
	}{
		{"vers:npm/*", "1.0.0", true},
		{"vers:all/*", "1.0.0", true},
		{"vers:none/*", "1.0.0", false},
		{"vers:deb/*", "1:1.0-1", true},
		{"vers:intdot/>=1.2|<2.0", "1.5.0", true},
		{"vers:intdot/>=1.2|<2.0", "1.2", true},
		{"vers:intdot/>=1.2|<2.0", "2.0", false},
		{"vers:intdot/>=1.2|<2.0", "1.1", false},
		{"vers:semver/>=1.0.0|<2.0.0", "1.5.0", true},
		{"vers:semver/>=1.0.0|<2.0.0", "1.0.0", true},
		{"vers:semver/>=1.0.0|<2.0.0", "2.0.0", false},
		{"vers:semver/>=1.0.0|<2.0.0", "2.0.0-rc.1", true},
		{"vers:semver/>1.0.0|<2.0.0", "1.0.0", false},
		{"vers:semver/<=2.0.0", "2.0.0", true},
		{"vers:semver/<2.0.0", "2.0.0", false},
		{"vers:semver/>2.0.0", "2.0.1", true},
		{"vers:semver/>2.0.0", "2.0.0", false},
		{"vers:semver/>=1.0.0|<2.0.0|>=3.0.0|<4.0.0", "2.5.0", false},
		{"vers:semver/>=1.0.0|<2.0.0|>=3.0.0|<4.0.0", "3.5.0", true},
		{"vers:semver/>=1.0.0|<2.0.0|>=3.0.0", "9.0.0", true},
		{"vers:semver/<1.0.0|>=2.0.0|<3.0.0", "0.5.0", true},
		{"vers:semver/<1.0.0|>=2.0.0|<3.0.0", "1.5.0", false},
		{"vers:semver/<1.0.0|>=2.0.0|<3.0.0", "2.5.0", true},
		{"vers:semver/<1.0.0|>=2.0.0|<3.0.0", "3.5.0", false},
		{"vers:semver/1.0.0|2.0.0", "2.0.0", true},
		{"vers:semver/1.0.0|2.0.0", "1.5.0", false},
		{"vers:semver/>=1.0.0|!=1.5.0|<2.0.0", "1.5.0", false},
		{"vers:semver/>=1.0.0|!=1.5.0|<2.0.0", "1.6.0", true},
		{"vers:semver/!=1.5.0", "1.6.0", true},
		{"vers:semver/!=1.5.0", "1.5.0", false},
		{"vers:semver/1.0.0|>=2.0.0|<3.0.0", "1.0.0", true},
		{"vers:semver/1.0.0|>=2.0.0|<3.0.0", "1.5.0", false},
		{"vers:semver/>=1.0.0|<2.0.0", "1.2.3+build.5", true},
		{"vers:npm/>=1.0.0|<2.0.0", "1.2.3", true},
		{"vers:intdot/1.2", "1.2.0", true},
	} {
		t.Run(c.vers+" "+c.version, func(t *testing.T) {
			r, err := Parse(c.vers)
			require.NoError(t, err)
			got, err := r.Contains(c.version)
			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}

func TestContainsErrors(t *testing.T) {
	for _, c := range []struct{ vers, version string }{
		{"vers:semver/>=1.0.0", "1.0"},
		{"vers:semver/>=1.0.0|<1.0.0", "1.0.0"},
		{"vers:maven/>=1.0", "1.0"},
	} {
		t.Run(c.vers+" "+c.version, func(t *testing.T) {
			r, err := Parse(c.vers)
			if err == nil {
				_, err = r.Contains(c.version)
			}
			assert.Error(t, err)
		})
	}
}
