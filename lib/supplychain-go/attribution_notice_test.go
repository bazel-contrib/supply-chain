package supplychain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttributionNoticeAttributeParser(t *testing.T) {
	parse := func(s string) (*AttributionNoticeAttribute, error) {
		return AttributionNoticeAttributeDescriptor.Parser(strings.NewReader(s))
	}

	t.Run("files and text", func(t *testing.T) {
		got, err := parse(`{"files":[{"file":"NOTICE","file_exec_path":"external/foo+/NOTICE"}],"text":["Inline notice."]}`)
		require.NoError(t, err)
		assert.Equal(t, &AttributionNoticeAttribute{
			Files: []AttributionNoticeFile{{File: "NOTICE", FileExecPath: "external/foo+/NOTICE"}},
			Text:  []string{"Inline notice."},
		}, got)
	})

	t.Run("files only", func(t *testing.T) {
		got, err := parse(`{"files":[{"file":"NOTICE","file_exec_path":"NOTICE"}]}`)
		require.NoError(t, err)
		assert.Equal(t, &AttributionNoticeAttribute{
			Files: []AttributionNoticeFile{{File: "NOTICE", FileExecPath: "NOTICE"}},
		}, got)
	})

	t.Run("text only", func(t *testing.T) {
		got, err := parse(`{"text":["Notice A","Notice B"]}`)
		require.NoError(t, err)
		assert.Equal(t, &AttributionNoticeAttribute{
			Text: []string{"Notice A", "Notice B"},
		}, got)
	})

	for name, input := range map[string]string{
		"empty object":      `{}`,
		"empty arrays":      `{"files":[],"text":[]}`,
		"missing file":      `{"files":[{"file_exec_path":"NOTICE"}]}`,
		"missing exec path": `{"files":[{"file":"NOTICE"}]}`,
		"empty text entry":  `{"text":[""]}`,
		"unknown field":     `{"text":["ok"],"extra":true}`,
		"malformed json":    `{"text":`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parse(input)
			assert.Error(t, err)
		})
	}
}

func TestAttributionNoticeAttributeTexts(t *testing.T) {
	var nilAttr *AttributionNoticeAttribute
	texts, err := nilAttr.Texts()
	require.NoError(t, err)
	assert.Nil(t, texts)

	dir := t.TempDir()
	noticePath := filepath.Join(dir, "NOTICE")
	thirdPartyPath := filepath.Join(dir, "THIRD-PARTY-NOTICES")
	require.NoError(t, os.WriteFile(noticePath, []byte("Example Product\nCopyright 2026 Example Corp.\n"), 0o644))
	require.NoError(t, os.WriteFile(thirdPartyPath, []byte("Includes Foo 1.2.\n"), 0o644))

	attr := &AttributionNoticeAttribute{
		Files: []AttributionNoticeFile{
			{File: "NOTICE", FileExecPath: noticePath},
			{File: "THIRD-PARTY-NOTICES", FileExecPath: thirdPartyPath},
		},
		Text: []string{"Additional inline notice."},
	}
	texts, err = attr.Texts()
	require.NoError(t, err)
	assert.Equal(t, []string{
		"Example Product\nCopyright 2026 Example Corp.\n",
		"Includes Foo 1.2.\n",
		"Additional inline notice.",
	}, texts)

	missing := &AttributionNoticeAttribute{
		Files: []AttributionNoticeFile{{File: "MISSING", FileExecPath: filepath.Join(dir, "MISSING")}},
	}
	_, err = missing.Texts()
	assert.Error(t, err)
}

func TestGetAttributionNoticeAttribute(t *testing.T) {
	dir := t.TempDir()
	attrPath := filepath.Join(dir, "attribution_notice.json")
	require.NoError(t, os.WriteFile(attrPath, []byte(`{"text":["Notice text."]}`), 0o644))

	rawMeta, err := json.Marshal(map[string]any{
		"label": "//:pkg",
		"purl":  "pkg:generic/pkg@1",
		"attributes": map[string]string{
			AttributionNoticeAttributeKind: attrPath,
		},
	})
	require.NoError(t, err)

	m, err := ReadPackageMetadata(strings.NewReader(string(rawMeta)))
	require.NoError(t, err)
	got, err := GetAttributionNoticeAttribute(m)
	require.NoError(t, err)
	assert.Equal(t, &AttributionNoticeAttribute{Text: []string{"Notice text."}}, got)

	none, err := ReadPackageMetadata(strings.NewReader(`{"label":"//:pkg","purl":"pkg:generic/pkg@1","attributes":{}}`))
	require.NoError(t, err)
	got, err = GetAttributionNoticeAttribute(none)
	require.NoError(t, err)
	assert.Nil(t, got)
}
