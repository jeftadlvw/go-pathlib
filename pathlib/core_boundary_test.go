package pathlib

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// boundaryRelInput is the input of a case of Boundary.Rel and
// Boundary.Contains.
type boundaryRelInput struct {
	// base is the base path of the boundary, in Posix form.
	base string

	// path is the checked path, in Posix form.
	path string

	// ignoreCase passes CaseInsensitive.
	ignoreCase bool
}

func TestNewBoundary(t *testing.T) {
	t.Parallel()

	base := NewPathFromPosix("/srv/data")
	boundary := NewBoundary(base)

	require.True(t, boundary.Path().Equals(base))
	require.NotSame(t, base, boundary.Path())
}

func TestBoundary_Join(t *testing.T) {
	t.Parallel()

	cases := []TestCase[[]string, string]{
		{Name: "no names", Input: nil, Expect: "."},
		{Name: "one name", Input: []string{"a"}, Expect: "a"},
		{Name: "several names", Input: []string{"a", "b/c"}, Expect: "a/b/c"},
		{Name: "dot", Input: []string{"."}, Expect: "."},
		{Name: "dot-dot inside", Input: []string{"a/../b"}, Expect: "b"},
		{Name: "dot-dot back to the base", Input: []string{"a", ".."}, Expect: "."},
		{Name: "dot-dot", Input: []string{".."}, Error: true},
		{Name: "dot-dot above the base", Input: []string{"a/../../b"}, Error: true},
		{Name: "dot-dot across names", Input: []string{"a", "../../b"}, Error: true},
		{Name: "absolute", Input: []string{"/etc"}, Error: true},
		{Name: "absolute after a name", Input: []string{"a", "/etc"}, Error: true},
		{Name: "reserved name", Input: []string{"a/nul"}, Error: true},
		{Name: "colon", Input: []string{"a:b"}, Error: true},
		{Name: "backslash dot-dot", Input: []string{`a\..\..\b`}, Error: true},
		{Name: "leading backslash", Input: []string{`\a`}, Error: true},
	}

	runForResultsE(t, cases, func(t *testing.T, input []string, expect string, expectError bool) {
		t.Helper()

		boundary := NewBoundary(NewPathFromPosix("/srv"))

		names := make([]*Path, len(input))
		for i, name := range input {
			names[i] = NewPathFromPosix(name)
		}

		for _, join := range []func() (*Path, error){
			func() (*Path, error) { return boundary.Join(names...) },
			func() (*Path, error) { return boundary.JoinStrings(input...) },
		} {
			name, err := join()
			if expectError {
				require.ErrorIs(t, err, ErrOutsideRoot)
				require.Nil(t, name)
				continue
			}

			require.NoError(t, err)
			require.Equal(t, expect, name.ToPosix())
		}
	})
}

func TestBoundary_Join_WindowsAnchor(t *testing.T) {
	t.Parallel()

	boundary := NewBoundary(NewPathFromPosix("/srv"))

	for _, name := range []*Path{
		NewPathFromWindows(`C:\a`),
		NewPathFromWindows(`C:a`),
		NewPathFromWindows(`\\host\share\a`),
	} {
		_, err := boundary.Join(name)
		require.ErrorIs(t, err, ErrOutsideRoot, name.ToPosix())
	}
}

func TestBoundary_Join_ErrorPaths(t *testing.T) {
	t.Parallel()

	boundary := NewBoundary(NewPathFromPosix("/srv"))

	_, err := boundary.JoinStrings("a", "../../b")
	require.ErrorIs(t, err, ErrOutsideRoot)

	pathErr, ok := errors.AsType[*PathError](err)
	require.True(t, ok)
	require.Len(t, pathErr.Paths(), 2)
	require.Equal(t, "../b", pathErr.Paths()[0].ToPosix())
	require.Equal(t, "/srv", pathErr.Paths()[1].ToPosix())
}

func TestBoundary_Rel(t *testing.T) {
	t.Parallel()

	cases := []TestCase[boundaryRelInput, string]{
		{Name: "base itself", Input: boundaryRelInput{base: "/srv", path: "/srv"}, Expect: "."},
		{Name: "below the base", Input: boundaryRelInput{base: "/srv", path: "/srv/a/b"}, Expect: "a/b"},
		{Name: "below the root", Input: boundaryRelInput{base: "/", path: "/etc"}, Expect: "etc"},
		{Name: "relative base", Input: boundaryRelInput{base: "a", path: "a/b"}, Expect: "b"},
		{Name: "dot base", Input: boundaryRelInput{base: ".", path: "b"}, Expect: "b"},
		{Name: "sibling with prefix", Input: boundaryRelInput{base: "/srv", path: "/srvx"}, Error: true},
		{Name: "parent", Input: boundaryRelInput{base: "/srv", path: "/"}, Error: true},
		{Name: "relative path", Input: boundaryRelInput{base: "/srv", path: "srv/a"}, Error: true},
		{Name: "above a dot base", Input: boundaryRelInput{base: ".", path: "../b"}, Error: true},
		{Name: "reserved name", Input: boundaryRelInput{base: "/srv", path: "/srv/nul"}, Error: true},
		{Name: "other casing", Input: boundaryRelInput{base: "/srv", path: "/SRV/a"}, Error: true},
		{
			Name:   "other casing ignored",
			Input:  boundaryRelInput{base: "/Srv", path: "/sRV/Data/X", ignoreCase: true},
			Expect: "Data/X",
		},
		{
			Name:   "base itself in other casing",
			Input:  boundaryRelInput{base: "/Srv", path: "/sRV", ignoreCase: true},
			Expect: ".",
		},
		{
			Name:  "outside in other casing",
			Input: boundaryRelInput{base: "/Srv/a", path: "/sRV/b", ignoreCase: true},
			Error: true,
		},
	}

	runForResultsE(t, cases, func(t *testing.T, input boundaryRelInput, expect string, expectError bool) {
		t.Helper()

		boundary := NewBoundary(NewPathFromPosix(input.base))
		path := NewPathFromPosix(input.path)

		var opts []CompareOption
		if input.ignoreCase {
			opts = append(opts, CaseInsensitive)
		}

		name, err := boundary.Rel(path, opts...)
		require.Equal(t, !expectError, boundary.Contains(path, opts...))

		if expectError {
			require.ErrorIs(t, err, ErrOutsideRoot)
			return
		}

		require.NoError(t, err)
		require.Equal(t, expect, name.ToPosix())
	})
}

func TestBoundary_Rel_WindowsAnchor(t *testing.T) {
	t.Parallel()

	boundary := NewBoundary(NewPathFromWindows(`C:\srv`))

	name, err := boundary.Rel(NewPathFromWindows(`C:\srv\a\b`))
	require.NoError(t, err)
	require.Equal(t, "a/b", name.ToPosix())

	name, err = boundary.Rel(NewPathFromWindows(`c:\SRV\Data`), CaseInsensitive)
	require.NoError(t, err)
	require.Equal(t, "Data", name.ToPosix())

	require.False(t, boundary.Contains(NewPathFromWindows(`D:\srv\a`)))
	require.False(t, boundary.Contains(NewPathFromPosix("/srv/a")))
}

func TestBoundary_HostPath(t *testing.T) {
	t.Parallel()

	cases := []TestCase[string, string]{
		{Input: ".", Expect: "/srv"},
		{Input: "a/b", Expect: "/srv/a/b"},
		{Input: "a/../b", Expect: "/srv/b"},
		{Input: "../x", Error: true},
		{Input: "/etc", Error: true},
	}

	runForResultsE(t, cases, func(t *testing.T, input string, expect string, expectError bool) {
		t.Helper()

		boundary := NewBoundary(NewPathFromPosix("/srv"))

		host, err := boundary.HostPath(NewPathFromPosix(input))
		if expectError {
			require.ErrorIs(t, err, ErrOutsideRoot)
			return
		}

		require.NoError(t, err)
		require.Equal(t, expect, host.ToPosix())
	})
}

func TestBoundary_HostPath_KeepsWindowsAnchor(t *testing.T) {
	t.Parallel()

	boundary := NewBoundary(NewPathFromWindows(`C:\srv`))

	host, err := boundary.HostPath(NewPathFromPosix("a"))
	require.NoError(t, err)
	require.True(t, host.Equals(NewPathFromWindows(`C:\srv\a`)), host.ToPosix())
	require.True(t, strings.HasPrefix(host.ToPosix(), "C:"))
}
