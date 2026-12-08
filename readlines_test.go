package goflags

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeTempFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "list.txt")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestStringSliceFileLongLine(t *testing.T) {
	longComment := "# " + strings.Repeat("x", 70000)
	path := writeTempFile(t, "10.0.0.1\n"+longComment+"\n10.0.0.2\n")

	got, err := ToStringSlice(path, FileNormalizedOriginalStringSliceOptions)
	require.NoError(t, err)
	require.Equal(t, []string{"10.0.0.1", "10.0.0.2"}, got)
}

func TestStringSliceFileByteOrderMark(t *testing.T) {
	path := writeTempFile(t, "\xef\xbb\xbf10.0.0.1\n10.0.0.2\n")

	got, err := ToStringSlice(path, FileNormalizedOriginalStringSliceOptions)
	require.NoError(t, err)
	require.Equal(t, []string{"10.0.0.1", "10.0.0.2"}, got)
}

func TestStringSliceFileLineEndings(t *testing.T) {
	path := writeTempFile(t, "a\r\nb\n\nc")

	got, err := ToStringSlice(path, Options{IsFromFile: isFromFile})
	require.NoError(t, err)
	require.Equal(t, []string{"a", "b", "", "c"}, got)
}

func TestRuntimeMapFileByteOrderMarkAndLongLine(t *testing.T) {
	long := "skip=" + strings.Repeat("y", 70000)
	path := writeTempFile(t, "\xef\xbb\xbfa=1\n"+long+"\nb=2\n")

	var m RuntimeMap
	require.NoError(t, m.Set(path))
	require.Equal(t, "1", m.kv["a"])
	require.Equal(t, "2", m.kv["b"])
	require.Len(t, m.kv["skip"], 70000)
}
