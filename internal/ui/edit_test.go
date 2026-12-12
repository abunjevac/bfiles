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
