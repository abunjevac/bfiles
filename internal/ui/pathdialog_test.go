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
