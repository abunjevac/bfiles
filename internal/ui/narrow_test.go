package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestNarrowTerminalLinesFit(t *testing.T) {
	t.Parallel()

	dir := fixture(t)
	h := newHarness(t, dir, dir)

	p := h.m.panel()
	p.exactSizes, p.showHidden, p.sortKey = true, true, "size"

	p.selected[p.view[1].Path] = true

	for _, quick := range []bool{false, true} {
		h.m.quickView, p.showMtime, p.filtering = quick, quick, quick

		for w := 20; w <= 60; w++ {
			h.update(tea.WindowSizeMsg{Width: w, Height: 12})

			for i, line := range strings.Split(h.m.render(), "\n") {
				require.LessOrEqual(t, ansi.StringWidth(line), w, "width %d, line %d: %q", w, i, ansi.Strip(line))
			}
		}
	}
}
