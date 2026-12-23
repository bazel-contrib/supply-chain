package supplychain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCopyrightNoticeAttribute(t *testing.T) {
	path := filepath.Join(t.TempDir(), "copyright.json")
	require.NoError(t, os.WriteFile(path, []byte(`["Copyright © 2026 The authors","Copyright © 1999 A. Cöntributor"]`), 0o644))
	metadata := &packageMetadata{
		Attributes: map[string][]string{CopyrightNoticeAttributeKind: {path}},
	}

	notices, err := GetCopyrightNoticeAttribute(metadata)
	require.NoError(t, err)
	assert.Equal(t, &CopyrightNoticeAttribute{"Copyright © 2026 The authors", "Copyright © 1999 A. Cöntributor"}, notices)
	assert.Equal(t, "Copyright © 2026 The authors\nCopyright © 1999 A. Cöntributor", notices.Text())
}

func TestCopyrightNoticeAttributeAbsent(t *testing.T) {
	notices, err := GetCopyrightNoticeAttribute(&packageMetadata{})
	require.NoError(t, err)
	assert.Nil(t, notices)
	assert.Equal(t, "", notices.Text())
}

func TestCopyrightNoticeAttributeInvalid(t *testing.T) {
	for _, input := range []string{
		`"Copyright 2026"`,
		`[1]`,
		`[""]`,
		`["  "]`,
	} {
		t.Run(input, func(t *testing.T) {
			_, err := CopyrightNoticeAttributeDescriptor.Parser(strings.NewReader(input))
			assert.Error(t, err)
		})
	}
}

func TestAggregateCopyrightText(t *testing.T) {
	notices := &CopyrightNoticeAttribute{"A", "B"}
	licenses := &LicenseAttribute{Expression: &LicenseExpression{
		Operator: LicenseOr,
		Operands: []LicenseExpression{
			{Kind: &LicenseKind{Identifier: "MIT", Copyright: []string{"B", "C"}}},
			{Kind: &LicenseKind{Identifier: "Apache-2.0", Copyright: []string{"D"}}},
		},
	}}
	assert.Equal(t, "A\nB\nC\nD", AggregateCopyrightText(notices, licenses))
	assert.Equal(t, "A\nB", AggregateCopyrightText(notices, nil))
	assert.Equal(t, "B\nC\nD", AggregateCopyrightText(nil, licenses))
	assert.Equal(t, "", AggregateCopyrightText(nil, nil))
}
