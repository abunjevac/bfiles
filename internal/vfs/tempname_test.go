package vfs_test

import (
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abunjevac/bfiles/internal/vfs"
)

func TestTempName(t *testing.T) {
	t.Parallel()

	a := vfs.TempName("/data/file.txt", ".part")
	b := vfs.TempName("/data/file.txt", ".part")

	require.NotEqual(t, a, b, "each call must give a new name")
	require.Equal(t, "/data", path.Dir(a))
	require.True(t, strings.HasPrefix(path.Base(a), ".file.txt."), a)
	require.True(t, strings.HasSuffix(a, ".part"), a)
}
