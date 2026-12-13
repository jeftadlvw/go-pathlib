package pathlib

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPath_Joins(t *testing.T) {
	t.Parallel()

	cases := []TestCase[[]string, *Path]{
		{Input: []string{"/", "."}, Expect: NewPath("/")},
		{Input: []string{"/", "foo"}, Expect: NewPath("/foo")},
		{Input: []string{"/", "../"}, Expect: NewPath("/")},
		{Input: []string{"/", "../b"}, Expect: NewPath("/b")},
		{Input: []string{"a", "b"}, Expect: NewPath("a/b")},
		{Input: []string{"a", "../b"}, Expect: NewPath("b")},
		{Input: []string{"../a", "../b"}, Expect: NewPath("../b")},
		{Input: []string{"../a", "../../b"}, Expect: NewPath("../../b")},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input)
	}

	runForResults(t, cases, func(t *testing.T, input []string, expect *Path) {
		t.Helper()

		require.NotEmpty(t, input)

		basePath := NewPath(input[0])
		joinedStrPath := basePath.JoinStrings(input[1:]...)

		strCvtPath := make([]*Path, 0, len(input)-1)
		for _, pathStr := range input[1:] {
			strCvtPath = append(strCvtPath, NewPath(pathStr))
		}
		joinedPathsPath := basePath.Join(strCvtPath...)

		require.Equal(t, expect, joinedStrPath)
		require.Equal(t, expect, joinedPathsPath)
	})
}

func TestPath_WithName(t *testing.T) {
	t.Parallel()

	type Input struct {
		Original string
		NewName  string
	}

	cases := []TestCase[Input, *Path]{
		{Input: Input{Original: "", NewName: "foo"}, Expect: NewPath("foo")},
		{Input: Input{Original: "/", NewName: "foo"}, Expect: NewPath("/foo")},
		{Input: Input{Original: "../", NewName: "foo"}, Expect: NewPath("foo")},
		{Input: Input{Original: "../..", NewName: "foo"}, Expect: NewPath("../foo")},
		{Input: Input{Original: "foo/bar", NewName: "foo"}, Expect: NewPath("foo/foo")},
		{Input: Input{Original: "/foo/bar", NewName: "foo"}, Expect: NewPath("/foo/foo")},
		{Input: Input{Original: "foo/file.txt", NewName: "bar.txt"}, Expect: NewPath("foo/bar.txt")},
		{Input: Input{Original: "foo/.txt", NewName: ".json"}, Expect: NewPath("foo/.json")},
		{Input: Input{Original: "/foo/.txt", NewName: ".json"}, Expect: NewPath("/foo/.json")},
	}

	windowsCases := []TestCase[[2]*Path, *Path]{
		{Name: "drive-relative volume", Input: [2]*Path{NewPathFromWindows(`C:`), NewPathFromPosix("foo")}, Expect: NewPathFromWindows(`C:foo`)},
		{Name: "drive-relative name", Input: [2]*Path{NewPathFromWindows(`C:bar`), NewPathFromPosix("foo")}, Expect: NewPathFromWindows(`C:foo`)},
		{Name: "rooted volume", Input: [2]*Path{NewPathFromWindows(`C:\`), NewPathFromPosix("foo")}, Expect: NewPathFromWindows(`C:\foo`)},
		{Name: "rooted name", Input: [2]*Path{NewPathFromWindows(`C:\bar`), NewPathFromPosix("foo")}, Expect: NewPathFromWindows(`C:\foo`)},
		{Name: "UNC root", Input: [2]*Path{NewPathFromWindows(`\\host\share`), NewPathFromPosix("foo")}, Expect: NewPathFromWindows(`\\host\share\foo`)},
		{Name: "UNC name", Input: [2]*Path{NewPathFromWindows(`\\host\share\bar`), NewPathFromPosix("foo")}, Expect: NewPathFromWindows(`\\host\share\foo`)},
	}

	runForResults(t, windowsCases, func(t *testing.T, input [2]*Path, expect *Path) {
		t.Helper()

		require.Equal(t, expect, input[0].WithName(input[1].ToPosix()))
	})

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[original:%s__newname:%s]", testCase.Input.Original, testCase.Input.NewName)
	}

	runForResults(t, cases, func(t *testing.T, input Input, expect *Path) {
		t.Helper()

		path := NewPath(input.Original)
		changedName := path.WithName(input.NewName)

		require.Equal(t, expect, changedName)
	})
}
