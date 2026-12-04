package jsonfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type record struct {
	Name  string   `json:"name"`
	Count int      `json:"count"`
	Tags  []string `json:"tags,omitempty"`
}

// upper is a type with custom JSON (un)marshaling, used to check that Read and
// Write go through json.Marshaler and json.Unmarshaler.
type upper struct {
	Value string
}

var _ json.Marshaler = (*upper)(nil)
var _ json.Unmarshaler = (*upper)(nil)

func (u *upper) MarshalJSON() ([]byte, error) {
	return json.Marshal(strings.ToUpper(u.Value))
}

func (u *upper) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	u.Value = strings.ToLower(s)
	return nil
}

// failingWriter is an io.Writer that always fails.
type failingWriter struct{}

var errWrite = errors.New("write failed")

func (failingWriter) Write([]byte) (int, error) {
	return 0, errWrite
}

func TestRead(t *testing.T) {
	got, err := Read[record](strings.NewReader(`{"name": "foo", "count": 3, "tags": ["a", "b"]}`))
	require.NoError(t, err)
	assert.Equal(t, &record{Name: "foo", Count: 3, Tags: []string{"a", "b"}}, got)
}

func TestReadUnknownFieldsIgnored(t *testing.T) {
	got, err := Read[record](strings.NewReader(`{"name": "foo", "unknown": true}`))
	require.NoError(t, err)
	assert.Equal(t, &record{Name: "foo"}, got)
}

func TestReadOnlyFirstValue(t *testing.T) {
	r := strings.NewReader(`{"name": "first"} {"name": "second"}`)

	got, err := Read[record](r)
	require.NoError(t, err)
	assert.Equal(t, &record{Name: "first"}, got)
}

func TestReadUsesUnmarshaler(t *testing.T) {
	got, err := Read[upper](strings.NewReader(`"HELLO"`))
	require.NoError(t, err)
	assert.Equal(t, "hello", got.Value)
}

func TestReadInvalid(t *testing.T) {
	cases := []struct {
		Name  string
		Input string
	}{
		{Name: "empty", Input: ""},
		{Name: "malformed", Input: `{"name": "foo",`},
		{Name: "wrong-field-type", Input: `{"name": 42}`},
		{Name: "wrong-top-level-type", Input: `["foo"]`},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			got, err := Read[record](strings.NewReader(tc.Input))
			assert.Error(t, err)
			assert.Nil(t, got)
		})
	}
}

func TestReadFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"name": "foo", "count": 1}`), 0o644))

	got, err := ReadFromFile[record](path)
	require.NoError(t, err)
	assert.Equal(t, &record{Name: "foo", Count: 1}, got)
}

func TestReadFromFileMissing(t *testing.T) {
	got, err := ReadFromFile[record](filepath.Join(t.TempDir(), "does-not-exist.json"))
	assert.ErrorIs(t, err, os.ErrNotExist)
	assert.Nil(t, got)
}

func TestReadFromFileInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	require.NoError(t, os.WriteFile(path, []byte(`not json`), 0o644))

	got, err := ReadFromFile[record](path)
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestWrite(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, Write(&buf, record{Name: "foo", Count: 2}))

	assert.JSONEq(t, `{"name": "foo", "count": 2}`, buf.String())
	assert.True(t, strings.HasSuffix(buf.String(), "\n"), "output should be newline-terminated")
}

func TestWritePointer(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, Write(&buf, &record{Name: "foo"}))

	assert.JSONEq(t, `{"name": "foo", "count": 0}`, buf.String())
}

func TestWriteUsesMarshaler(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, Write(&buf, &upper{Value: "hello"}))

	assert.JSONEq(t, `"HELLO"`, buf.String())
}

func TestWriteUnsupportedValue(t *testing.T) {
	var buf bytes.Buffer
	assert.Error(t, Write(&buf, make(chan int)))
}

func TestWriteWriterError(t *testing.T) {
	assert.ErrorIs(t, Write(failingWriter{}, record{Name: "foo"}), errWrite)
}

func TestWriteReadRoundTrip(t *testing.T) {
	want := &record{Name: "foo", Count: 7, Tags: []string{"x", "y", "z"}}

	var buf bytes.Buffer
	require.NoError(t, Write(&buf, want))

	got, err := Read[record](&buf)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestWriteToFileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	want := &record{Name: "foo", Count: 7, Tags: []string{"x"}}

	require.NoError(t, WriteToFile(path, want))

	got, err := ReadFromFile[record](path)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestWriteToFileTruncates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	require.NoError(t, os.WriteFile(path, []byte(strings.Repeat("x", 1024)), 0o644))

	require.NoError(t, WriteToFile(path, record{Name: "foo"}))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.JSONEq(t, `{"name": "foo", "count": 0}`, string(data))
}

func TestWriteToFileMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist", "record.json")
	assert.ErrorIs(t, WriteToFile(path, record{Name: "foo"}), os.ErrNotExist)
}
