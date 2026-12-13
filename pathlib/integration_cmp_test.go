package pathlib

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPath_Compare(t *testing.T) {
	t.Parallel()

	cases := []TestCase[[2]*Path, int]{
		{Name: "equal paths", Input: [2]*Path{NewPathFromPosix("a/b"), NewPathFromPosix("a/b")}, Expect: 0},
		{Name: "names compare byte-wise", Input: [2]*Path{NewPathFromPosix("a"), NewPathFromPosix("b")}, Expect: -1},
		{Name: "case-sensitive", Input: [2]*Path{NewPathFromPosix("B"), NewPathFromPosix("a")}, Expect: -1},
		{Name: "parent before child", Input: [2]*Path{NewPathFromPosix("a"), NewPathFromPosix("a/b")}, Expect: -1},
		{Name: "child after parent", Input: [2]*Path{NewPathFromPosix("a/b"), NewPathFromPosix("a")}, Expect: 1},
		{Name: "child before sibling name", Input: [2]*Path{NewPathFromPosix("a/b"), NewPathFromPosix("a.b")}, Expect: -1},
		{Name: "absolute before relative", Input: [2]*Path{NewPathFromPosix("/z"), NewPathFromPosix("a")}, Expect: -1},
		{Name: "root before its children", Input: [2]*Path{NewPathFromPosix("/"), NewPathFromPosix("/a")}, Expect: -1},
		{Name: "volumes by name", Input: [2]*Path{NewPathFromWindows(`C:\b`), NewPathFromWindows(`D:\a`)}, Expect: -1},
		{Name: "nil before Path", Input: [2]*Path{nil, NewPathFromPosix("a")}, Expect: -1},
		{Name: "Path after nil", Input: [2]*Path{NewPathFromPosix("a"), nil}, Expect: 1},
		{Name: "two nil Paths", Input: [2]*Path{nil, nil}, Expect: 0},
	}

	runForResults(t, cases, func(t *testing.T, input [2]*Path, expect int) {
		t.Helper()

		require.Equal(t, expect, input[0].Compare(input[1]))
		require.Equal(t, -expect, input[1].Compare(input[0]))
		require.Equal(t, expect == 0, input[0].Equals(input[1]))
	})
}

func TestPath_CompareSorts(t *testing.T) {
	t.Parallel()

	paths := []*Path{
		NewPathFromPosix("a.b"),
		NewPathFromPosix("a/b"),
		NewPathFromPosix("/a"),
		NewPathFromPosix("a"),
		nil,
		NewPathFromPosix("a/b/c"),
	}

	slices.SortFunc(paths, (*Path).Compare)

	sorted := make([]string, 0, len(paths))
	for _, p := range paths {
		if p == nil {
			sorted = append(sorted, "<nil>")
			continue
		}
		sorted = append(sorted, p.ToPosix())
	}

	require.Equal(t, []string{"<nil>", "/a", "a", "a/b", "a/b/c", "a.b"}, sorted)
}
