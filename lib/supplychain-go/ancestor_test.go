package supplychain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAncestorAttributeParser(t *testing.T) {
	valid := map[string]AncestorAttribute{
		`{"purl":"pkg:generic/openjdk@21.0.8"}`: {
			PURL: "pkg:generic/openjdk@21.0.8",
		},
		`{"cpe":["cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*","cpe:/a:oracle:openjdk:21.0.8"],"purl":"pkg:generic/openjdk@21.0.8"}`: {
			PURL: "pkg:generic/openjdk@21.0.8",
			CPE:  []string{"cpe:2.3:a:oracle:openjdk:21.0.8:*:*:*:*:*:*:*", "cpe:/a:oracle:openjdk:21.0.8"},
		},
	}
	for input, expected := range valid {
		t.Run(input, func(t *testing.T) {
			got, err := AncestorAttributeDescriptor.Parser(strings.NewReader(input))
			require.NoError(t, err)
			assert.Equal(t, &expected, got)

			purl, err := got.ParsedPURL()
			require.NoError(t, err)
			assert.Equal(t, "openjdk", purl.Name)
			assert.Equal(t, "21.0.8", purl.Version)
		})
	}

	for _, input := range []string{
		`{}`,
		`{"purl":"not-a-purl"}`,
		`{"purl":"pkg:generic/openjdk@21.0.8","cpe":["not-a-cpe"]}`,
		`{"purl":"pkg:generic/openjdk@21.0.8","unknown":"field"}`,
	} {
		t.Run(input, func(t *testing.T) {
			_, err := AncestorAttributeDescriptor.Parser(strings.NewReader(input))
			assert.Error(t, err)
		})
	}
}
