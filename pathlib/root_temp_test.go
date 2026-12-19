package pathlib

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRoot_CreateTempFile(t *testing.T) {
	t.Parallel()

	root, dir := setupRoot(t)
	createTempDir(t, dir, "sub")

	cases := []TestCase[TempPathOptions, string]{
		{Name: "zero options", Input: TempPathOptions{}, Expect: "."},
		{Name: "base directory", Input: TempPathOptions{BaseDir: NewPathFromPosix("sub")}, Expect: "sub"},
		{Name: "prefix", Input: TempPathOptions{Prefix: "pre-*.txt"}, Expect: "."},
	}

	runForResults(t, cases, func(t *testing.T, input TempPathOptions, expect string) {
		t.Helper()

		name, dispose, err := root.CreateTempFileWithOptions(input)
		require.NoError(t, err)
		require.True(t, name.IsLocal(), name.String())
		require.Equal(t, expect, name.Parent().ToPosix())
		require.True(t, root.IsFile(name))
		require.False(t, root.IsEmptyDir(name.Parent()))

		if input.Prefix != "" {
			require.True(t, strings.HasPrefix(name.Base(), "pre-"), name.Base())
			require.True(t, strings.HasSuffix(name.Base(), ".txt"), name.Base())
		}

		require.NoError(t, dispose())
		require.False(t, root.LExists(name))
		require.NoError(t, dispose())
	})

	t.Run("default", func(t *testing.T) {
		t.Parallel()

		name, dispose, err := root.CreateTempFile()
		require.NoError(t, err)
		require.True(t, root.IsFile(name))
		require.NoError(t, dispose())
	})
}

func TestRoot_CreateTempDir(t *testing.T) {
	t.Parallel()

	root, _ := setupRoot(t)

	name, dispose, err := root.CreateTempDir()
	require.NoError(t, err)
	require.True(t, root.IsEmptyDir(name))
	writeTempFile(t, root.Path(), name.JoinStrings("a/file.txt").ToPosix(), "x")

	require.NoError(t, dispose())
	require.False(t, root.LExists(name))
	require.NoError(t, dispose())

	name, dispose, err = root.CreateTempDirWithOptions(TempPathOptions{Prefix: "dir-"})
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(name.Base(), "dir-"), name.Base())
	require.NoError(t, dispose())
}

func TestRoot_CreateTemp_Errors(t *testing.T) {
	t.Parallel()

	cases := []TestCase[TempPathOptions, *ErrorKind]{
		{Name: "base outside", Input: TempPathOptions{BaseDir: NewPathFromPosix("../x")}, Expect: ErrOutsideRoot},
		{Name: "missing base", Input: TempPathOptions{BaseDir: NewPathFromPosix("missing")}, Expect: ErrNotExist},
		{Name: "file base", Input: TempPathOptions{BaseDir: NewPathFromPosix("file.txt")}, Expect: ErrNotDir},
		{Name: "separator in prefix", Input: TempPathOptions{Prefix: "a/b"}, Expect: ErrCreate},
	}

	runForResults(t, cases, func(t *testing.T, input TempPathOptions, expect *ErrorKind) {
		t.Helper()

		root, dir := setupRoot(t)
		writeTempFile(t, dir, "file.txt", "x")

		name, dispose, err := root.CreateTempFileWithOptions(input)
		require.ErrorIs(t, err, expect)
		require.Nil(t, name)
		require.NoError(t, dispose())

		name, dispose, err = root.CreateTempDirWithOptions(input)
		require.ErrorIs(t, err, expect)
		require.Nil(t, name)
		require.NoError(t, dispose())
	})

	t.Run("closed root", func(t *testing.T) {
		t.Parallel()

		root, _ := setupRoot(t)
		name, dispose, err := root.CreateTempFile()
		require.NoError(t, err)
		require.NotNil(t, name)
		require.NoError(t, root.Close())

		require.ErrorIs(t, dispose(), ErrRootClosed)
		_, _, err = root.CreateTempDir()
		require.ErrorIs(t, err, ErrRootClosed)
	})
}
