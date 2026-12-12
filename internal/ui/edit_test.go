package ui

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinishEditKeepsUnreadableCopy(t *testing.T) {
	t.Parallel()

	dir := fixture(t)
	h := newHarness(t, dir, dir)
	tmp := t.TempDir()

	h.run(h.m.finishEdit(editDoneMsg{ready: editReadyMsg{
		fs: h.m.local, path: "/remote/file", local: filepath.Join(tmp, "gone"), tmpDir: tmp, sum: "x",
	}}))
	h.settle()

	require.DirExists(t, tmp, "the temporary copy must survive")
	require.Len(t, h.m.toasts, 1)
	require.Contains(t, h.m.toasts[0].text, "edited copy not saved")
}

func TestSFTPURLEscapesPath(t *testing.T) {
	t.Parallel()

	require.Equal(t, "sftp://bob@example.com:2222/data/a%23b%3F%25c", sftpURL("bob", "example.com", 2222, "/data/a#b?%c"))
	require.Equal(t, "sftp://bob@[::1]:22/srv", sftpURL("bob", "::1", 22, "/srv"))
}
