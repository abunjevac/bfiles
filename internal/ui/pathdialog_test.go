package ui

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCommonPrefixKeepsWholeRunes(t *testing.T) {
	t.Parallel()

	require.Equal(t, "caf", commonPrefix([]completion{{name: "café"}, {name: "cafè"}}))
	require.Equal(t, "ab", commonPrefix([]completion{{name: "abc"}, {name: "abd"}}))
}

func TestGotoDropsSuggestionsOfPreviousDir(t *testing.T) {
	t.Parallel()

	d := &gotoDialog{complete: true, sel: -1, base: "/"}
	d.setText("/a/")
	d.listedDir, d.items = "/a", []completion{{name: "x"}}

	d.setText("/b/")
	_ = d.refresh()

	require.Empty(t, d.shown, "names of /a are not offered while /b is listed")
}
