package ui

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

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

// editedText is the content of the edited copy.
const editedText = "edited"

// editedCopy sets up a remote-style edit of dir/target.txt: the original holds
// "old", the edited copy in its own temp dir holds editedText.
func editedCopy(t *testing.T, h *harness, dir string) editReadyMsg {
	t.Helper()

	target := filepath.Join(dir, "target.txt")
	require.NoError(t, os.WriteFile(target, []byte("old"), 0o600))

	remote, err := h.m.local.Stat(context.Background(), target)
	require.NoError(t, err)

	tmp := t.TempDir()
	copyPath := filepath.Join(tmp, "target.txt")
	require.NoError(t, os.WriteFile(copyPath, []byte(editedText), 0o600))

	return editReadyMsg{fs: h.m.local, path: target, local: copyPath, tmpDir: tmp, remote: remote}
}

func TestSaveEditUploadsWhenRemoteUnchanged(t *testing.T) {
	t.Parallel()

	dir := fixture(t)
	h := newHarness(t, dir, dir)
	r := editedCopy(t, h, dir)

	h.run(h.m.saveEdit(editCheckedMsg{ready: r, now: r.remote}))
	h.waitFor(func() bool {
		b, _ := os.ReadFile(r.path)

		return string(b) == editedText
	}, "upload")

	require.Empty(t, h.m.overlays, "no question when nothing changed")
}

func TestSaveEditAsksWhenRemoteChanged(t *testing.T) {
	t.Parallel()

	dir := fixture(t)
	h := newHarness(t, dir, dir)
	r := editedCopy(t, h, dir)

	now := r.remote
	now.ModTime = now.ModTime.Add(time.Second)

	h.run(h.m.saveEdit(editCheckedMsg{ready: r, now: now}))

	require.Len(t, h.m.overlays, 1, "the user must be asked")

	d, ok := h.m.overlays[0].(*confirmDialog)
	require.True(t, ok)

	d.opened = time.Time{} // skip the arming delay

	h.keys("esc")

	got, err := os.ReadFile(r.path)
	require.NoError(t, err)
	require.Equal(t, "old", string(got), "the remote file must stay untouched")
	require.DirExists(t, r.tmpDir, "the edited copy must be kept")
	require.Contains(t, h.m.toasts[len(h.m.toasts)-1].text, "kept in")
}
