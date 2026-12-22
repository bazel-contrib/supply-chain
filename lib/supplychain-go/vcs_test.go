package supplychain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePackageVCS(t *testing.T) {
	vcs, err := parsePackageVCS(strings.NewReader(
		`{"revision":"9c21e8229f8052c43d71313a07bb208b5db706f4","type":"git","url":"https://github.com/acmecorp/coyote"}`))
	require.NoError(t, err)
	assert.Equal(t, PackageVCS{
		Type:     "git",
		URL:      "https://github.com/acmecorp/coyote",
		Revision: "9c21e8229f8052c43d71313a07bb208b5db706f4",
	}, *vcs)
}

func TestParsePackageVCSInvalid(t *testing.T) {
	for name, input := range map[string]string{
		"unknown type":  `{"type":"cvs","url":"https://example.com/repo"}`,
		"no type":       `{"url":"https://example.com/repo"}`,
		"no url":        `{"type":"git","url":""}`,
		"space":         `{"type":"git","url":"https://example.com/repo","revision":"a b"}`,
		"unknown field": `{"type":"git","url":"https://example.com/repo","branch":"main"}`,
		"not an object": `[]`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parsePackageVCS(strings.NewReader(input))
			assert.Error(t, err)
		})
	}
}

func TestPackageVCSLocator(t *testing.T) {
	for name, tc := range map[string]struct {
		vcs  PackageVCS
		want string
	}{
		"git at a commit":  {PackageVCS{"git", "https://github.com/acmecorp/coyote", "abc123"}, "git+https://github.com/acmecorp/coyote@abc123"},
		"no revision":      {PackageVCS{"git", "https://github.com/acmecorp/coyote", ""}, "git+https://github.com/acmecorp/coyote"},
		"already prefixed": {PackageVCS{"git", "git+https://github.com/acmecorp/coyote", "abc123"}, "git+https://github.com/acmecorp/coyote@abc123"},
		"scp-like remote":  {PackageVCS{"git", "git@github.com:acmecorp/coyote.git", "abc123"}, "git+git@github.com:acmecorp/coyote.git@abc123"},
		"subversion":       {PackageVCS{"svn", "https://svn.example.com/MyProject/trunk", "2019"}, "svn+https://svn.example.com/MyProject/trunk@2019"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.vcs.Locator())
		})
	}
}
