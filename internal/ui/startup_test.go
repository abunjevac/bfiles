package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abunjevac/bfiles/internal/location"
)

// TestFailedStartupLocationFallsBackToHome is not parallel: it sets HOME for the fallback.
func TestFailedStartupLocationFallsBackToHome(t *testing.T) {
	home := fixture(t)
	t.Setenv("HOME", home)

	bad := filepath.Join(t.TempDir(), "broken.zip")
	require.NoError(t, os.WriteFile(bad, []byte("not an archive"), 0o600))

	h := newHarnessSpecs(t, location.Spec{Kind: location.Archive, Path: bad}, location.Spec{Kind: location.Local, Path: home})

	h.waitFor(func() bool { return h.m.panels[0].fs != nil }, "fallback listing")

	require.Equal(t, home, h.m.panels[0].dir)
	require.NotEmpty(t, h.m.toasts, "the open error is still shown")
}
