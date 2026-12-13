package pathlib

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPath_Parent(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, string]{
		{Input: NewPath("."), Expect: "."},
		{Input: NewPath(".."), Expect: "."},
		{Input: NewPath("/"), Expect: "/"},
		{Input: NewPath("foo/bar"), Expect: "foo"},
		{Input: NewPath("foo/bar.js"), Expect: "foo"},
		{Input: NewPath("/foo/bar.js"), Expect: "/foo"},
		{Input: NewPath("bar.js"), Expect: "."},
		{Input: NewPath("../bar.js"), Expect: ".."},
		{Input: NewPathFromWindows(`C:`), Expect: "C:"},
		{Input: NewPathFromWindows(`C:foo`), Expect: "C:"},
		{Input: NewPathFromWindows(`C:foo\bar`), Expect: "C:foo"},
		{Input: NewPathFromWindows(`C:..\foo`), Expect: "C:.."},
		{Input: NewPathFromWindows(`C:\`), Expect: "C:/"},
		{Input: NewPathFromWindows(`C:\foo`), Expect: "C:/"},
		{Input: NewPathFromWindows(`\\host\share`), Expect: "//host/share/"},
		{Input: NewPathFromWindows(`\\host\share\foo`), Expect: "//host/share/"},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input.ToPosix())
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect string) {
		t.Helper()

		require.Equal(t, expect, input.Parent().ToPosix())
	})
}

func TestPath_Parts(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, []string]{
		{Input: NewPath("."), Expect: []string{"."}},
		{Input: NewPath(".."), Expect: []string{".."}},
		{Input: NewPath("/"), Expect: []string{}},
		{Input: NewPath("foo/bar"), Expect: []string{"foo", "bar"}},
		{Input: NewPath("foo/bar.js"), Expect: []string{"foo", "bar.js"}},
		{Input: NewPath("/foo/bar.js"), Expect: []string{"foo", "bar.js"}},
		{Input: NewPath("bar.js"), Expect: []string{"bar.js"}},
		{Input: NewPath("../bar.js"), Expect: []string{"..", "bar.js"}},
		{Input: NewPathFromWindows(`C:`), Expect: []string{"C:"}},
		{Input: NewPathFromWindows(`C:foo`).Parent(), Expect: []string{"C:"}},
		{Input: NewPathFromWindows(`C:foo`), Expect: []string{"C:", "foo"}},
		{Input: NewPathFromWindows(`C:..\foo`), Expect: []string{"C:", "..", "foo"}},
		{Input: NewPathFromWindows(`C:\`), Expect: []string{"C:"}},
		{Input: NewPathFromWindows(`C:\foo`), Expect: []string{"C:", "foo"}},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input.ToPosix())
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect []string) {
		t.Helper()

		require.Equal(t, expect, input.Parts())
	})
}

func TestPath_Base(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, string]{
		{Input: NewPath("."), Expect: "."},
		{Input: NewPath(".."), Expect: ".."},
		{Input: NewPath("/"), Expect: "/"},
		{Input: NewPath("foo/bar"), Expect: "bar"},
		{Input: NewPath("foo/bar.js"), Expect: "bar.js"},
		{Input: NewPath("/foo/bar.js"), Expect: "bar.js"},
		{Input: NewPath("bar.js"), Expect: "bar.js"},
		{Input: NewPath("../bar.js"), Expect: "bar.js"},
		{Input: NewPath(".bar.js"), Expect: ".bar.js"},
		{Input: NewPath("..bar.js"), Expect: "..bar.js"},
		{Input: NewPathFromWindows(`C:`), Expect: "."},
		{Input: NewPathFromWindows(`C:foo`).Parent(), Expect: "."},
		{Input: NewPathFromWindows(`C:foo`), Expect: "foo"},
		{Input: NewPathFromWindows(`C:..`), Expect: ".."},
		{Input: NewPathFromWindows(`C:\`), Expect: "/"},
		{Input: NewPathFromWindows(`C:\foo`), Expect: "foo"},
		{Input: NewPathFromWindows(`\\host\share`), Expect: "/"},
		{Input: NewPathFromWindows(`\\host\share\foo`), Expect: "foo"},
		{Input: NewPathFromWindows(`\\host\c$`), Expect: "/"},
		{Input: NewPathFromWindows(`\\host\share-2`), Expect: "/"},
		{Input: NewPathFromWindows(`\\file-server\share\foo`), Expect: "foo"},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input.ToPosix())
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect string) {
		t.Helper()

		require.Equal(t, expect, input.Base())
	})
}

func TestPath_Split(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, []string]{
		{Input: NewPath("."), Expect: []string{".", "."}},
		{Input: NewPath(".."), Expect: []string{".", ".."}},
		{Input: NewPath("/"), Expect: []string{"/", ""}},
		{Input: NewPath("foo/bar"), Expect: []string{"foo", "bar"}},
		{Input: NewPath("foo/bar.js"), Expect: []string{"foo", "bar.js"}},
		{Input: NewPath("/foo/bar.js"), Expect: []string{"/foo", "bar.js"}},
		{Input: NewPath("bar.js"), Expect: []string{".", "bar.js"}},
		{Input: NewPath("../bar.js"), Expect: []string{"..", "bar.js"}},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input)
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect []string) {
		t.Helper()

		require.Len(t, expect, 2)

		inputPartParent, inputPartBase := input.Split()

		require.Equal(t, expect[0], inputPartParent.ToPosix(), "Parent")
		require.Equal(t, expect[1], inputPartBase, "Base")
	})
}

func TestPath_Stem(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, string]{
		{Input: NewPath("."), Expect: "."},
		{Input: NewPath(".."), Expect: ".."},
		{Input: NewPath("/"), Expect: ""},
		{Input: NewPath("foo/bar"), Expect: "bar"},
		{Input: NewPath("foo/bar.js"), Expect: "bar"},
		{Input: NewPath("/foo/bar.js"), Expect: "bar"},
		{Input: NewPath("/foo/baz.kf/bar.js"), Expect: "bar"},
		{Input: NewPath("bar.js"), Expect: "bar"},
		{Input: NewPath("bar.js.foo"), Expect: "bar"},
		{Input: NewPath("bar.js..foo"), Expect: "bar"},
		{Input: NewPath("../bar.js"), Expect: "bar"},
		{Input: NewPath("../bar.js.foo"), Expect: "bar"},
		{Input: NewPath(".bar.js"), Expect: ".bar"},
		{Input: NewPath("..bar.js"), Expect: "..bar"},
		{Input: NewPath("..bar.js."), Expect: "..bar"},
		{Input: NewPath("..bar.js.foo"), Expect: "..bar"},
		{Input: NewPath("..bar.js.."), Expect: "..bar"},
		{Input: NewPath("..bar.js..a"), Expect: "..bar"},
		{Input: NewPath("..bar.js..a.b"), Expect: "..bar"},
		{Input: NewPath("..bar"), Expect: "..bar"},
		{Input: NewPath("...bar."), Expect: "...bar"},
		{Input: NewPath("...bar."), Expect: "...bar"},
		{Input: NewPath("...bar"), Expect: "...bar"},
		{Input: NewPath("...bar.."), Expect: "...bar"},
		{Input: NewPath("...bar..a"), Expect: "...bar"},
		{Input: NewPath("...bar..a.b"), Expect: "...bar"},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input)
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect string) {
		t.Helper()

		require.Equal(t, expect, input.Stem())
	})
}

func TestPath_HasExtensions(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, bool]{
		{Input: NewPath("."), Expect: false},
		{Input: NewPath(".."), Expect: false},
		{Input: NewPath("/"), Expect: false},
		{Input: NewPath("foo/bar"), Expect: false},
		{Input: NewPath("foo/bar.js"), Expect: true},
		{Input: NewPath("/foo/bar.js"), Expect: true},
		{Input: NewPath("bar.js"), Expect: true},
		{Input: NewPath("../bar.js"), Expect: true},
		{Input: NewPath("../bar.js.foo"), Expect: true},
		{Input: NewPath(".bar.js"), Expect: true},
		{Input: NewPath("..bar.js"), Expect: true},
		{Input: NewPath("..bar.js."), Expect: true},
		{Input: NewPath("..bar.js.."), Expect: true},
		{Input: NewPath("..bar.js..a"), Expect: true},
		{Input: NewPath("..bar.js..a.b"), Expect: true},
		{Input: NewPath("..bar"), Expect: false},
		{Input: NewPath("...bar"), Expect: false},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input)
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect bool) {
		t.Helper()

		require.Equal(t, expect, input.HasExtensions())
	})
}

func TestPath_Extension(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, string]{
		{Input: NewPath("."), Expect: ""},
		{Input: NewPath(".."), Expect: ""},
		{Input: NewPath("/"), Expect: ""},
		{Input: NewPath("foo/bar"), Expect: ""},
		{Input: NewPath("foo/bar.js"), Expect: ".js"},
		{Input: NewPath("/foo/bar.js"), Expect: ".js"},
		{Input: NewPath("bar.js"), Expect: ".js"},
		{Input: NewPath("../bar.js"), Expect: ".js"},
		{Input: NewPath("../bar.js.foo"), Expect: ".js.foo"},
		{Input: NewPath(".bar.js"), Expect: ".js"},
		{Input: NewPath("..bar.js"), Expect: ".js"},
		{Input: NewPath("..bar.js."), Expect: ".js."},
		{Input: NewPath("..bar.js.."), Expect: ".js.."},
		{Input: NewPath("..bar.js..a"), Expect: ".js..a"},
		{Input: NewPath("..bar.js..a.b"), Expect: ".js..a.b"},
		{Input: NewPath("..bar"), Expect: ""},
		{Input: NewPath("...bar"), Expect: ""},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input)
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect string) {
		t.Helper()

		require.Equal(t, expect, input.Extension())
	})
}

func TestPath_ExtensionParts(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, []string]{
		{Input: NewPath("."), Expect: []string{}},
		{Input: NewPath(".."), Expect: []string{}},
		{Input: NewPath("/"), Expect: []string{}},
		{Input: NewPath("foo/bar"), Expect: []string{}},
		{Input: NewPath("foo/bar.js"), Expect: []string{"js"}},
		{Input: NewPath("/foo/bar.js"), Expect: []string{"js"}},
		{Input: NewPath("bar.js"), Expect: []string{"js"}},
		{Input: NewPath("../bar.js"), Expect: []string{"js"}},
		{Input: NewPath("../bar.js.foo"), Expect: []string{"js", "foo"}},
		{Input: NewPath("../bar.js.foo."), Expect: []string{"js", "foo", ""}},
		{Input: NewPath("../bar.js.foo.."), Expect: []string{"js", "foo", "", ""}},
		{Input: NewPath("../bar.js.foo..a"), Expect: []string{"js", "foo", "", "a"}},
		{Input: NewPath("../bar.js.foo..a.b"), Expect: []string{"js", "foo", "", "a", "b"}},
		{Input: NewPath(".bar.js"), Expect: []string{"js"}},
		{Input: NewPath("..bar.js"), Expect: []string{"js"}},
		{Input: NewPath("..bar"), Expect: []string{}},
		{Input: NewPath("...bar"), Expect: []string{}},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("[%s]", testCase.Input)
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect []string) {
		t.Helper()

		require.Equal(t, expect, input.ExtensionParts())

		// if the expected parts match, ExtensionCount should also be correct.
		require.Equal(t, len(expect), input.ExtensionCount())
	})
}

func TestPath_Anchor(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, string]{
		{Input: NewPath("."), Expect: ""},
		{Input: NewPath(".."), Expect: ""},
		{Input: NewPath("/"), Expect: "/"},
		{Input: NewPath("c:/"), Expect: onWindows("", "c:")},
		{Input: NewPath("c:/foo"), Expect: onWindows("", "c:")},
		{Input: NewPath("c://"), Expect: onWindows("", "c:")},
		{Input: NewPath("c:\\"), Expect: onWindows("", "c:")},
		{Input: NewPath("c:\\foo"), Expect: onWindows("", "c:")},
		{Input: NewPath("c:\\\\"), Expect: onWindows("", "c:")},
		{Input: NewPath("//host/share"), Expect: onWindows("/", platformNativeUNC("//host/share"))},
		{Input: NewPath("//host/share/"), Expect: onWindows("/", platformNativeUNC("//host/share"))},
		{Input: NewPath("//host/share/foo"), Expect: onWindows("/", platformNativeUNC("//host/share"))},
		{Input: NewPath("\\\\host\\share"), Expect: onWindows("", platformNativeUNC("//host/share"))},
		{Input: NewPath("\\\\host\\share\\"), Expect: onWindows("", platformNativeUNC("//host/share"))},
		{Input: NewPath("\\\\host\\share\\foo"), Expect: onWindows("", platformNativeUNC("//host/share"))},
		{Input: NewPathFromWindows("\\\\host\\share"), Expect: platformNativeUNC("//host/share")},
		{Input: NewPathFromWindows("\\\\host\\share\\"), Expect: platformNativeUNC("//host/share")},
		{Input: NewPathFromWindows("\\\\host\\share\\foo"), Expect: platformNativeUNC("//host/share")},
		{Input: NewPathFromWindows("foo/bar"), Expect: ""},
		{Input: NewPath("foo/bar.js"), Expect: ""},
		{Input: NewPath("/foo/bar.js"), Expect: "/"},
		{Input: NewPath("bar.js"), Expect: ""},
		{Input: NewPath("../bar"), Expect: ""},
		{Input: NewPath("../../bar.js"), Expect: ""},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("%d-[%s]", i, testCase.Input.ToPosix())
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect string) {
		t.Helper()

		require.Equal(t, expect, input.Anchor())
	})
}

func TestPath_WindowsVolume(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, string]{
		{Input: NewPath("."), Expect: ""},
		{Input: NewPath("/"), Expect: ""},
		{Input: NewPath("/foo/bar"), Expect: ""},
		{Input: NewPath("foo/bar"), Expect: ""},
		{Input: NewPathFromWindows("C:/foo"), Expect: "C:"},
		{Input: NewPathFromWindows("c:/"), Expect: "c:"},
		{Input: NewPathFromWindows("D:\\bar"), Expect: "D:"},
		{Input: NewPathFromWindows("c:"), Expect: "c:"},
		{Input: NewPathFromWindows("c:foo"), Expect: "c:"},
		{Input: NewPathFromWindows("\\\\host\\share"), Expect: ""},
		{Input: NewPathFromWindows("\\\\host\\share\\foo"), Expect: ""},
		{Input: NewPathFromWindows("//host/share"), Expect: ""},
		{Input: NewPathFromWindows("//host/share/foo"), Expect: ""},
		{Input: NewPathFromWindows("foo/bar"), Expect: ""},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("%d-[%s]", i, testCase.Input.ToPosix())
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect string) {
		t.Helper()

		require.Equal(t, expect, input.WindowsVolume())
	})
}

func TestPath_WindowsUNCRoot(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, string]{
		{Input: NewPath("."), Expect: ""},
		{Input: NewPath("/"), Expect: ""},
		{Input: NewPath("/foo/bar"), Expect: ""},
		{Input: NewPath("foo/bar"), Expect: ""},
		{Input: NewPathFromWindows("C:/foo"), Expect: ""},
		{Input: NewPathFromWindows("c:/"), Expect: ""},
		{Input: NewPathFromWindows("\\\\host\\share"), Expect: platformNativeUNC("//host/share")},
		{Input: NewPathFromWindows("\\\\host\\share\\"), Expect: platformNativeUNC("//host/share")},
		{Input: NewPathFromWindows("\\\\host\\share\\foo"), Expect: platformNativeUNC("//host/share")},
		{Input: NewPathFromWindows("//server/vol"), Expect: platformNativeUNC("//server/vol")},
		{Input: NewPathFromWindows("//server/vol/bar"), Expect: platformNativeUNC("//server/vol")},
		{Input: NewPathFromWindows(`\\file-server\share`), Expect: platformNativeUNC("//file-server/share")},
		{Input: NewPathFromWindows(`\\srv.example.com\data\foo`), Expect: platformNativeUNC("//srv.example.com/data")},
		{Input: NewPathFromWindows(`\\192.168.0.1\share\foo`), Expect: platformNativeUNC("//192.168.0.1/share")},
		{Input: NewPathFromWindows(`\\host_1\share`), Expect: platformNativeUNC("//host_1/share")},
		{Input: NewPathFromWindows(`\\host\c$\foo`), Expect: platformNativeUNC("//host/c$")},
		{Input: NewPathFromWindows(`\\host\my share\foo`), Expect: platformNativeUNC("//host/my share")},
		{Input: NewPathFromWindows(`\\host\share-2\foo`), Expect: platformNativeUNC("//host/share-2")},
		{Input: NewPathFromWindows(`\\host`), Expect: ""},
		{Input: NewPathFromWindows(`\\host\`), Expect: ""},
		{Input: NewPathFromWindows(`\\?\C:\foo`), Expect: ""},
		{Input: NewPathFromWindows(`\\.\pipe\foo`), Expect: ""},
		{Input: NewPathFromWindows("foo/bar"), Expect: ""},
	}

	for i, testCase := range cases {
		cases[i].Name = fmt.Sprintf("%d-[%s]", i, testCase.Input.ToPosix())
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect string) {
		t.Helper()

		require.Equal(t, expect, input.WindowsUNCRoot())
	})
}

func TestPath_HasDotName(t *testing.T) {
	t.Parallel()

	cases := map[string]bool{
		".config":      true,
		".a":           true,
		"/home/u/.ssh": true,
		"a/b/.hidden":  true,
		"visible.txt":  false,
		"a/b/c":        false,
		".":            false,
		"..":           false,
		"":             false,
	}

	for input, expected := range cases {
		require.Equal(t, expected, NewPath(input).HasDotName(), "HasDotName(%q)", input)
	}
}

func TestPath_HasBackslash(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, bool]{
		{Name: "Posix name with backslash", Input: NewPathFromPosix(`a\b`), Expect: true},
		{Name: "Posix path without backslash", Input: NewPathFromPosix("a/b"), Expect: false},
		{Name: "Windows path converts backslashes", Input: NewPathFromWindows(`C:\a\b`), Expect: false},
		{Name: "Windows UNC path", Input: NewPathFromWindows(`\\host\share\a`), Expect: false},
		{Name: "JoinStrings keeps backslash as name character", Input: NewPathFromPosix("a").JoinStrings(`b\c`), Expect: true},
		{Name: "WithName keeps backslash as name character", Input: NewPathFromPosix("a/b").WithName(`c\d`), Expect: true},
		{Name: "OS path", Input: NewPath(`a\b`), Expect: !runningOnWindows},
		{Name: "Unmarshalled path", Input: func() *Path {
			p := &Path{}
			require.NoError(t, p.UnmarshalText([]byte(`C:\Program Files\Epic Games`)))
			return p
		}(), Expect: false},
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect bool) {
		t.Helper()

		require.Equal(t, expect, input.HasBackslash())
	})
}
