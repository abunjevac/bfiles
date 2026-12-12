package ui

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestViewerReverseSearchReachesLastLine(t *testing.T) {
	t.Parallel()

	v := &viewer{match: -1, query: newInput("hit"), plain: []string{"hit", "b", "hit"}}

	v.find(-1, false)
	require.Equal(t, 2, v.match, "first N finds the last line before earlier ones")
}
