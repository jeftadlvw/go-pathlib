package pathlib

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPath_AppendText(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, string]{
		{Name: "relative path", Input: NewPathFromPosix("a/b"), Expect: "prefix:a/b"},
		{Name: "absolute path", Input: NewPathFromPosix("/a/b"), Expect: "prefix:/a/b"},
		{Name: "volume path", Input: NewPathFromWindows(`C:\a`), Expect: "prefix:C:/a"},
		{Name: "UNC path", Input: NewPathFromWindows(`\\host\share\a`), Expect: "prefix://host/share/a"},
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect string) {
		t.Helper()

		appended, err := input.AppendText([]byte("prefix:"))
		require.NoError(t, err)
		require.Equal(t, expect, string(appended))

		marshaled, err := input.MarshalText()
		require.NoError(t, err)
		require.Equal(t, "prefix:"+string(marshaled), string(appended))
	})
}

func TestPath_UnmarshalText(t *testing.T) {
	t.Parallel()

	cases := []TestCase[string, *Path]{
		{Name: "Posix path", Input: "a/b", Expect: NewPathFromPosix("a/b")},
		{Name: "backslashes separate names", Input: `a\b`, Expect: NewPathFromPosix("a/b")},
		{Name: "volume with forward slashes", Input: "C:/a", Expect: NewPathFromWindows(`C:\a`)},
		{Name: "UNC root with forward slashes", Input: "//host/share/a", Expect: NewPathFromWindows(`\\host\share\a`)},
		{Name: "empty text", Input: "", Expect: NewPathFromPosix(".")},
	}

	runForResults(t, cases, func(t *testing.T, input string, expect *Path) {
		t.Helper()

		unmarshaled := NewPathFromPosix("previous")
		require.NoError(t, unmarshaled.UnmarshalText([]byte(input)))
		require.Equal(t, *expect, *unmarshaled)
	})
}
