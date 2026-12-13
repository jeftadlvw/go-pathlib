package pathlib

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPath_Scan(t *testing.T) {
	t.Parallel()

	cases := []TestCase[any, *Path]{
		{Name: "string", Input: "a/b", Expect: NewPathFromPosix("a/b")},
		{Name: "byte slice", Input: []byte("/a/b"), Expect: NewPathFromPosix("/a/b")},
		{Name: "volume path", Input: "C:/a", Expect: NewPathFromWindows(`C:\a`)},
		{Name: "UNC path", Input: "//host/share/a", Expect: NewPathFromWindows(`\\host\share\a`)},
		{Name: "backslashes separate names", Input: `a\b`, Expect: NewPathFromPosix("a/b")},
		{Name: "empty string", Input: "", Expect: NewPathFromPosix(".")},
	}

	runForResults(t, cases, func(t *testing.T, input any, expect *Path) {
		t.Helper()

		scanned := NewPathFromPosix("previous")
		require.NoError(t, scanned.Scan(input))
		require.Equal(t, *expect, *scanned)
	})
}

func TestPath_ScanRejectsValue(t *testing.T) {
	t.Parallel()

	cases := []TestCase[any, string]{
		{Name: "SQL NULL", Input: nil, Expect: "<nil>"},
		{Name: "integer", Input: int64(1), Expect: "int64"},
		{Name: "boolean", Input: true, Expect: "bool"},
	}

	runForResults(t, cases, func(t *testing.T, input any, expect string) {
		t.Helper()

		scanned := NewPathFromPosix("previous")
		err := scanned.Scan(input)
		require.ErrorIs(t, err, ErrInvalidSQLValue)
		require.ErrorIs(t, err, ErrInvalid)

		cause, ok := errors.AsType[*SQLValueError](err)
		require.True(t, ok)
		require.Equal(t, expect, cause.ValueType())
		require.Equal(t, *NewPathFromPosix("previous"), *scanned)
	})
}

func TestPath_Value(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, driver.Value]{
		{Name: "relative path", Input: NewPathFromPosix("a/b"), Expect: "a/b"},
		{Name: "absolute path", Input: NewPathFromPosix("/a/b"), Expect: "/a/b"},
		{Name: "volume path", Input: NewPathFromWindows(`C:\a`), Expect: "C:/a"},
		{Name: "UNC path", Input: NewPathFromWindows(`\\host\share\a`), Expect: "//host/share/a"},
		{Name: "nil Path is NULL", Input: nil, Expect: nil},
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect driver.Value) {
		t.Helper()

		value, err := input.Value()
		require.NoError(t, err)
		require.Equal(t, expect, value)
	})
}

func TestPath_ValueRoundTrip(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, *Path]{
		{Name: "relative path", Input: NewPathFromPosix("a/b"), Expect: NewPathFromPosix("a/b")},
		{Name: "absolute path", Input: NewPathFromPosix("/a/b"), Expect: NewPathFromPosix("/a/b")},
		{Name: "drive-relative path", Input: NewPathFromWindows(`C:a`), Expect: NewPathFromWindows(`C:a`)},
		{Name: "volume path", Input: NewPathFromWindows(`C:\a`), Expect: NewPathFromWindows(`C:\a`)},
		{
			Name:   "UNC path",
			Input:  NewPathFromWindows(`\\host\share\a`),
			Expect: NewPathFromWindows(`\\host\share\a`),
		},
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect *Path) {
		t.Helper()

		value, err := input.Value()
		require.NoError(t, err)

		scanned := &Path{}
		require.NoError(t, scanned.Scan(value))
		require.True(t, expect.Equals(scanned), "scanned %q", scanned.ToPosix())
	})
}

func TestPath_ScanNull(t *testing.T) {
	t.Parallel()

	t.Run("Null of Path scans NULL as invalid", func(t *testing.T) {
		t.Parallel()

		var nullable sql.Null[Path]
		require.NoError(t, nullable.Scan(nil))
		require.False(t, nullable.Valid)
	})

	t.Run("Null of Path scans a string through Scan", func(t *testing.T) {
		t.Parallel()

		var nullable sql.Null[Path]
		require.NoError(t, nullable.Scan("C:/a"))
		require.True(t, nullable.Valid)
		require.Equal(t, *NewPathFromWindows(`C:\a`), nullable.V)
	})
}
