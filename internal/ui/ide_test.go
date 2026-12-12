package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// ideRecorder configures an IDE command that writes its working directory to a file
// and returns a function that waits for that directory.
func ideRecorder(t *testing.T, h *harness) func() string {
	t.Helper()

	out := filepath.Join(t.TempDir(), "cwd")
	h.m.cfg.IDE = []string{"sh", "-c", `pwd > "$0.tmp" && mv "$0.tmp" "$0"`, out}

	return func() string {
		var got string

		h.waitFor(func() bool {
			b, err := os.ReadFile(out)
			got = strings.TrimSpace(string(b))

			return err == nil
		}, "ide started")

		return got
	}
}

func TestIDEHereRunsInPanelDir(t *testing.T) {
	t.Parallel()

	dir := fixture(t)
	h := newHarness(t, dir, dir)
	wait := ideRecorder(t, h)

	h.m.panel().selectName("docs")
	h.keys("space", "w")

	require.Equal(t, dir, wait())
}

func TestIDESelectedRunsInCursorDir(t *testing.T) {
	t.Parallel()

	dir := fixture(t)
	h := newHarness(t, dir, dir)
	wait := ideRecorder(t, h)

	h.m.panel().selectName("docs")
	h.keys("space", "W")

	require.Equal(t, filepath.Join(dir, "docs"), wait())
}

func TestIDESelectedOnFileFallsBackToPanelDir(t *testing.T) {
	t.Parallel()

	dir := fixture(t)
	h := newHarness(t, dir, dir)
	wait := ideRecorder(t, h)

	h.m.panel().selectName("alpha.txt")
	h.keys("space", "W")

	require.Equal(t, dir, wait())
}

func TestIDENotConfigured(t *testing.T) {
	t.Parallel()

	dir := fixture(t)
	h := newHarness(t, dir, dir)
	h.m.cfg.IDE = nil

	h.keys("space", "w")

	require.Len(t, h.m.toasts, 1)
	require.Equal(t, "ide is not configured", h.m.toasts[0].text)
}
