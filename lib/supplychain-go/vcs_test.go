package supplychain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePackageVCS(t *testing.T) {
	vcs, err := parsePackageVCS(strings.NewReader(
		`{"url":"git+https://github.com/acmecorp/coyote.git@9c21e8229f8052c43d71313a07bb208b5db706f4"}`))
	require.NoError(t, err)
	assert.Equal(t, PackageVCS{
		URL: "git+https://github.com/acmecorp/coyote.git@9c21e8229f8052c43d71313a07bb208b5db706f4",
	}, *vcs)
}

func TestParsePackageVCSAllowed(t *testing.T) {
	for name, url := range map[string]string{
		"user name only":       "ssh://git@example.com/acmecorp/coyote.git",
		"scp-like":             "git@example.com:acmecorp/coyote.git",
		"colon after the host": "https://example.com?ref=release:v1@candidate",
		"colon in a fragment":  "https://example.com/repo#a:b@c",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parsePackageVCS(strings.NewReader(`{"url":"` + url + `"}`))
			assert.NoError(t, err)
		})
	}
}

func TestParsePackageVCSInvalid(t *testing.T) {
	for name, input := range map[string]string{
		"no url":        `{}`,
		"empty url":     `{"url":""}`,
		"unknown field": `{"url":"https://example.com/repo","type":"git"}`,
		"password":      `{"url":"https://user:secret@example.com/repo"}`,
		"not an object": `[]`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parsePackageVCS(strings.NewReader(input))
			assert.Error(t, err)
		})
	}
}
