package pathlib

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPath_AbsoluteAndRelative(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, bool]{
		{Input: NewPath("."), Expect: false},
		{Input: NewPath(".."), Expect: false},
		{Input: NewPath("/"), Expect: true},
		{Input: NewPath("c:"), Expect: false},
		{Input: NewPath("c:/"), Expect: onWindows(false, true)},
		{Input: NewPath("c://"), Expect: onWindows(false, true)},
		{Input: NewPath("c:\\"), Expect: onWindows(false, true)},
		{Input: NewPath("c:\\\\"), Expect: onWindows(false, true)},
		{Input: NewPath("foo/bar"), Expect: false},
		{Input: NewPath("/foo/bar.js"), Expect: true},
		{Input: NewPath("bar.js"), Expect: false},
		{Input: NewPath("../bar"), Expect: false},
		{Input: NewPath("../../bar.js"), Expect: false},
		{Input: NewPathFromWindows(`\\file-server\share`), Expect: true},
		{Input: NewPathFromWindows(`\\host\c$\foo`), Expect: true},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input)
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect bool) {
		t.Helper()

		require.Equal(t, expect, input.IsAbsolute())
		require.Equal(t, !expect, input.IsRelative())
	})
}

func TestPath_RelativeTo(t *testing.T) {
	t.Parallel()

	// what to apply on b to get to a

	cases := []TestCase[[]*Path, *Path]{
		{Input: []*Path{NewPath("/"), NewPath("/a/b")}, Expect: NewPath("../../")},
		{Input: []*Path{NewPath("/a"), NewPath("/a/b")}, Expect: NewPath("../")},
		{Input: []*Path{NewPath("a"), NewPath("a/b")}, Expect: NewPath("../")},
		{Input: []*Path{NewPath("a/b"), NewPath("a")}, Expect: NewPath("b")},
		{Input: []*Path{NewPath("a/b/c"), NewPath("a/b/d")}, Expect: NewPath("../c")},
		{Input: []*Path{NewPath("/a"), NewPath("/b")}, Expect: NewPath("../a")},
		{Input: []*Path{NewPath("/a/c"), NewPath("/b/d")}, Expect: NewPath("../../a/c")},
		{Input: []*Path{NewPath("/a/b"), NewPath("/")}, Expect: NewPath("a/b")},
		{Input: []*Path{NewPath("/a/b"), NewPath("")}, Error: true},
		{Input: []*Path{NewPath("/a/b"), NewPath("../")}, Error: true},
		{Input: []*Path{NewPath("a/b"), NewPath("../b")}, Error: true},
		{Input: []*Path{NewPathFromPosix("a/d"), NewPathFromPosix("a/b\\ whitespace/c")}, Expect: NewPathFromPosix("../../d")},

		{Input: []*Path{NewPathFromWindows(`C:\a\b`), NewPathFromWindows(``)}, Error: true},
		{Input: []*Path{NewPathFromWindows(`C:\a\b`), NewPathFromWindows(`..\`)}, Error: true},
		{Input: []*Path{NewPathFromWindows(`C:\a`), NewPathFromWindows(`D:\b`)}, Error: true},
		{Input: []*Path{NewPathFromWindows(`C:\a`), NewPathFromWindows(`\\server\share:\b`)}, Error: true},
		{Input: []*Path{NewPathFromWindows(`C:/a/c`), NewPathFromWindows(`C:/b/d`)}, Expect: NewPathFromWindows(`..\..\a\c`)},
		{Input: []*Path{NewPathFromWindows(`\\server\share\a`), NewPathFromWindows(`\\server\share\b`)}, Expect: NewPathFromWindows(`..\a`)},
		{Input: []*Path{NewPathFromWindows(`\\server\share\a\b`), NewPathFromWindows(`\\server\share\a`)}, Expect: NewPathFromWindows(`b`)},
		{Input: []*Path{NewPathFromWindows("a/d"), NewPathFromWindows("a/b\\ whitespace/c")}, Expect: NewPathFromWindows("../../../d")},
	}

	for i := range cases {
		cases[i].Name = fmt.Sprintf("[%d]", i+1)
	}

	runForResultsE(t, cases, func(t *testing.T, input []*Path, expect *Path, expectError bool) {
		t.Helper()

		require.Len(t, input, 2)

		a := input[0]
		b := input[1]
		relativePath, err := a.RelativeTo(b)

		require.Equal(t, expectError, err != nil)
		if !expectError {
			require.Equal(t, expect, relativePath)
		}
	})
}

func TestPath_RelativeFrom(t *testing.T) {
	t.Parallel()

	// what to apply on a to get to b

	cases := []TestCase[[]*Path, *Path]{
		{Input: []*Path{NewPath("/"), NewPath("/a/b")}, Expect: NewPath("a/b")},
		{Input: []*Path{NewPath("/a"), NewPath("/a/b")}, Expect: NewPath("b")},
		{Input: []*Path{NewPath("a"), NewPath("a/b")}, Expect: NewPath("b")},
		{Input: []*Path{NewPath("a/b"), NewPath("a")}, Expect: NewPath("..")},
		{Input: []*Path{NewPath("a/b/c"), NewPath("a/b/d")}, Expect: NewPath("../d")},
		{Input: []*Path{NewPath("/a"), NewPath("/b")}, Expect: NewPath("../b")},
		{Input: []*Path{NewPath("/a/c"), NewPath("/b/d")}, Expect: NewPath("../../b/d")},
		{Input: []*Path{NewPath("/a/b"), NewPath("/")}, Expect: NewPath("../..")},
		{Input: []*Path{NewPath("/a/b"), NewPath("")}, Error: true},
		{Input: []*Path{NewPath("/a/b"), NewPath("../")}, Error: true},
		{Input: []*Path{NewPath("a/b"), NewPath("../b")}, Expect: NewPath("../../../b")},
		{Input: []*Path{NewPathFromPosix("a/d"), NewPathFromPosix("a/b\\ whitespace/c")}, Expect: NewPathFromPosix("../b\\ whitespace/c")},

		{Input: []*Path{NewPathFromWindows(`C:\a\b`), NewPathFromWindows(``)}, Error: true},
		{Input: []*Path{NewPathFromWindows(`C:\a\b`), NewPathFromWindows(`..\`)}, Error: true},
		{Input: []*Path{NewPathFromWindows(`C:\a`), NewPathFromWindows(`D:\b`)}, Error: true},
		{Input: []*Path{NewPathFromWindows(`C:\a`), NewPathFromWindows(`\\server\share:\b`)}, Error: true},
		{Input: []*Path{NewPathFromWindows(`C:/a/c`), NewPathFromWindows(`C:/b/d`)}, Expect: NewPathFromWindows(`..\..\b\d`)},
		{Input: []*Path{NewPathFromWindows(`\\server\share\a`), NewPathFromWindows(`\\server\share\b`)}, Expect: NewPathFromWindows(`..\b`)},
		{Input: []*Path{NewPathFromWindows(`\\server\share\a\b`), NewPathFromWindows(`\\server\share\a`)}, Expect: NewPathFromWindows(`..`)},
		{Input: []*Path{NewPathFromWindows("a/d"), NewPathFromWindows("a/b\\ whitespace/c")}, Expect: NewPathFromWindows("../b/ whitespace/c")},
	}

	for i := range cases {
		cases[i].Name = fmt.Sprintf("[%d]", i+1)
	}

	runForResultsE(t, cases, func(t *testing.T, input []*Path, expect *Path, expectError bool) {
		t.Helper()

		require.Len(t, input, 2)

		a := input[0]
		b := input[1]
		relativePath, err := a.RelativeFrom(b)

		require.Equal(t, expectError, err != nil)
		if !expectError {
			require.Equal(t, expect, relativePath)
		}
	})
}

func TestPath_Absolute(t *testing.T) {
	t.Parallel()

	wdPath, err := NewCwd()
	require.NoError(t, err)

	cases := []TestCase[*Path, *Path]{
		{Input: NewPath("."), Expect: wdPath.JoinStrings(".")},
		{Input: NewPath("foo"), Expect: wdPath.JoinStrings("foo")},
		{Input: NewPath("foo/bar"), Expect: wdPath.JoinStrings("foo/bar")},
		{Input: NewPath("/"), Expect: NewPath("/")},
		{Input: NewPath("/foo"), Expect: NewPath("/foo")},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input)
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect *Path) {
		t.Helper()

		absolutePath, err := input.MakeAbsolute()
		require.NoError(t, err)

		require.Equal(t, expect, absolutePath)
	})
}

func TestPath_AbsoluteFrom(t *testing.T) {
	t.Parallel()

	cases := []TestCase[[]*Path, *Path]{
		{Input: []*Path{NewPath("."), NewPath(".")}, Error: true},
		{Input: []*Path{NewPath("/"), NewPath(".")}, Expect: NewPath("/")},
		{Input: []*Path{NewPath("."), NewPath("/foo")}, Expect: NewPath("/foo")},
		{Input: []*Path{NewPath("hello"), NewPath("/foo")}, Expect: NewPath("/foo/hello")},
		{Input: []*Path{NewPath("../hello"), NewPath("/foo")}, Expect: NewPath("/hello")},
		{Input: []*Path{NewPath("hello/bar"), NewPath("/foo")}, Expect: NewPath("/foo/hello/bar")},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input)
	}

	runForResultsE(t, cases, func(t *testing.T, input []*Path, expect *Path, expectError bool) {
		t.Helper()

		require.Len(t, input, 2)

		base := input[0]
		other := input[1]
		absolutePath, err := base.AbsoluteFrom(other)
		require.Equal(t, expectError, err != nil)

		if !expectError {
			require.Equal(t, expect, absolutePath)
		}
	})
}
