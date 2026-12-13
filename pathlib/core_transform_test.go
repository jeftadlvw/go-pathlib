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

// nameResult is the expected result of an operation that changes a name. It
// holds the Path, or the error kind when the operation fails, and the rejected
// name for ErrInvalidName.
type nameResult struct {
	Path *Path
	Err  *ErrorKind
	Name string
}

// requireNameResult checks the result of an operation on original that
// changes a name against expect. A failure reports original, and a rejected
// name is the cause of the failure.
func requireNameResult(t *testing.T, original *Path, expect nameResult, got *Path, err error) {
	t.Helper()

	if expect.Err == nil {
		require.NoError(t, err)
		require.Equal(t, expect.Path, got)
		return
	}

	require.ErrorIs(t, err, expect.Err)
	require.Nil(t, got)

	if expect.Err == ErrInvalidName {
		var nameErr *NameError
		require.ErrorAs(t, err, &nameErr)
		require.Equal(t, []Path{*original}, nameErr.Paths())
		require.Equal(t, expect.Name, nameErr.Name())
		return
	}

	var pathErr *PathError
	require.ErrorAs(t, err, &pathErr)
	require.Equal(t, []Path{*original}, pathErr.Paths())
}

func TestPath_WithName(t *testing.T) {
	t.Parallel()

	type Input struct {
		Original *Path
		Name     string
	}

	ok := func(p *Path) nameResult { return nameResult{Path: p} }
	noName := nameResult{Err: ErrNoName}
	invalidName := func(name string) nameResult { return nameResult{Err: ErrInvalidName, Name: name} }

	cases := []TestCase[Input, nameResult]{
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: "foo"}, Expect: ok(NewPathFromPosix("foo/foo"))},
		{Input: Input{Original: NewPathFromPosix("/foo/bar"), Name: "foo"}, Expect: ok(NewPathFromPosix("/foo/foo"))},
		{Input: Input{Original: NewPathFromPosix("bar"), Name: "foo"}, Expect: ok(NewPathFromPosix("foo"))},
		{Input: Input{Original: NewPathFromPosix("/bar"), Name: "foo"}, Expect: ok(NewPathFromPosix("/foo"))},
		{Input: Input{Original: NewPathFromPosix("../bar"), Name: "foo"}, Expect: ok(NewPathFromPosix("../foo"))},
		{Input: Input{Original: NewPathFromPosix("foo/file.txt"), Name: "bar.txt"}, Expect: ok(NewPathFromPosix("foo/bar.txt"))},
		{Input: Input{Original: NewPathFromPosix("foo/.txt"), Name: ".json"}, Expect: ok(NewPathFromPosix("foo/.json"))},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: "..."}, Expect: ok(NewPathFromPosix("foo/..."))},
		{Input: Input{Original: NewPathFromPosix(`foo/a\b`), Name: "c"}, Expect: ok(NewPathFromPosix("foo/c"))},
		{Input: Input{Original: NewPathFromWindows(`C:bar`), Name: "foo"}, Expect: ok(NewPathFromWindows(`C:foo`))},
		{Input: Input{Original: NewPathFromWindows(`C:\bar`), Name: "foo"}, Expect: ok(NewPathFromWindows(`C:\foo`))},
		{Input: Input{Original: NewPathFromWindows(`\\host\share\bar`), Name: "foo"}, Expect: ok(NewPathFromWindows(`\\host\share\foo`))},

		{Input: Input{Original: NewPathFromPosix("."), Name: "foo"}, Expect: noName},
		{Input: Input{Original: NewPathFromPosix(".."), Name: "foo"}, Expect: noName},
		{Input: Input{Original: NewPathFromPosix("../.."), Name: "foo"}, Expect: noName},
		{Input: Input{Original: NewPathFromPosix("/"), Name: "foo"}, Expect: noName},
		{Input: Input{Original: NewPathFromWindows(`C:`), Name: "foo"}, Expect: noName},
		{Input: Input{Original: NewPathFromWindows(`C:\`), Name: "foo"}, Expect: noName},
		{Input: Input{Original: NewPathFromWindows(`\\host\share`), Name: "foo"}, Expect: noName},
		{Input: Input{Original: NewPathFromPosix("/"), Name: "a/b"}, Expect: noName},

		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: ""}, Expect: invalidName("")},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: "."}, Expect: invalidName(".")},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: ".."}, Expect: invalidName("..")},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: "a/b"}, Expect: invalidName("a/b")},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: "a/../b"}, Expect: invalidName("a/../b")},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: "a/../.b"}, Expect: invalidName("a/../.b")},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: "../a"}, Expect: invalidName("../a")},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: "/a"}, Expect: invalidName("/a")},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: "a/"}, Expect: invalidName("a/")},
		{Input: Input{Original: NewPathFromPosix("foo/bar"), Name: `a\b`}, Expect: invalidName(`a\b`)},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("%d-[original:%s__name:%s]", i, testCase.Input.Original.ToPosix(), testCase.Input.Name)
	}

	runForResults(t, cases, func(t *testing.T, input Input, expect nameResult) {
		t.Helper()

		got, err := input.Original.WithName(input.Name)
		requireNameResult(t, input.Original, expect, got, err)
	})
}

func TestPath_AddNameSuffix(t *testing.T) {
	t.Parallel()

	type Input struct {
		Original *Path
		Suffix   string
	}

	ok := func(p *Path) nameResult { return nameResult{Path: p} }
	noName := nameResult{Err: ErrNoName}
	invalidName := func(name string) nameResult { return nameResult{Err: ErrInvalidName, Name: name} }

	cases := []TestCase[Input, nameResult]{
		{Input: Input{Original: NewPathFromPosix("file.txt"), Suffix: ".bak"}, Expect: ok(NewPathFromPosix("file.txt.bak"))},
		{Input: Input{Original: NewPathFromPosix("dir/file.txt"), Suffix: ".bak"}, Expect: ok(NewPathFromPosix("dir/file.txt.bak"))},
		{Input: Input{Original: NewPathFromPosix("/dir/file.txt"), Suffix: ".bak"}, Expect: ok(NewPathFromPosix("/dir/file.txt.bak"))},
		{Input: Input{Original: NewPathFromPosix("/file.txt"), Suffix: ".bak"}, Expect: ok(NewPathFromPosix("/file.txt.bak"))},
		{Input: Input{Original: NewPathFromPosix("../file.txt"), Suffix: ".bak"}, Expect: ok(NewPathFromPosix("../file.txt.bak"))},
		{Input: Input{Original: NewPathFromPosix("dir/.env"), Suffix: ".local"}, Expect: ok(NewPathFromPosix("dir/.env.local"))},
		{Input: Input{Original: NewPathFromPosix("dir/sub"), Suffix: "_old"}, Expect: ok(NewPathFromPosix("dir/sub_old"))},
		{Input: Input{Original: NewPathFromPosix("dir/sub"), Suffix: "."}, Expect: ok(NewPathFromPosix("dir/sub."))},
		{Input: Input{Original: NewPathFromPosix("dir/file.txt"), Suffix: ""}, Expect: ok(NewPathFromPosix("dir/file.txt"))},
		{Input: Input{Original: NewPathFromWindows(`C:\dir\file.txt`), Suffix: ".bak"}, Expect: ok(NewPathFromWindows(`C:\dir\file.txt.bak`))},
		{Input: Input{Original: NewPathFromWindows(`C:file.txt`), Suffix: ".bak"}, Expect: ok(NewPathFromWindows(`C:file.txt.bak`))},
		{Input: Input{Original: NewPathFromWindows(`\\host\share\file.txt`), Suffix: ".bak"}, Expect: ok(NewPathFromWindows(`\\host\share\file.txt.bak`))},

		{Input: Input{Original: NewPathFromPosix("."), Suffix: ".bak"}, Expect: noName},
		{Input: Input{Original: NewPathFromPosix(".."), Suffix: ".bak"}, Expect: noName},
		{Input: Input{Original: NewPathFromPosix("../.."), Suffix: ".bak"}, Expect: noName},
		{Input: Input{Original: NewPathFromPosix("/"), Suffix: ".bak"}, Expect: noName},
		{Input: Input{Original: NewPathFromPosix("/"), Suffix: ""}, Expect: noName},
		{Input: Input{Original: NewPathFromWindows(`C:`), Suffix: ".bak"}, Expect: noName},
		{Input: Input{Original: NewPathFromWindows(`C:file.txt`).Parent(), Suffix: ".bak"}, Expect: noName},
		{Input: Input{Original: NewPathFromWindows(`C:\`), Suffix: ".bak"}, Expect: noName},
		{Input: Input{Original: NewPathFromWindows(`\\host\share`), Suffix: ".bak"}, Expect: noName},
		{Input: Input{Original: NewPathFromPosix("/"), Suffix: "/sub"}, Expect: noName},

		{Input: Input{Original: NewPathFromPosix("dir/file"), Suffix: "/sub"}, Expect: invalidName("file/sub")},
		{Input: Input{Original: NewPathFromPosix("dir/file"), Suffix: "sub/"}, Expect: invalidName("filesub/")},
		{Input: Input{Original: NewPathFromPosix("dir/file"), Suffix: `\sub`}, Expect: invalidName(`file\sub`)},
		{Input: Input{Original: NewPathFromPosix(`dir/a\b`), Suffix: ".bak"}, Expect: invalidName(`a\b.bak`)},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("%d-[original:%s__suffix:%s]", i, testCase.Input.Original.ToPosix(), testCase.Input.Suffix)
	}

	runForResults(t, cases, func(t *testing.T, input Input, expect nameResult) {
		t.Helper()

		got, err := input.Original.AddNameSuffix(input.Suffix)
		requireNameResult(t, input.Original, expect, got, err)
	})
}
