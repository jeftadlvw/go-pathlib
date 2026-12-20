package pathlib

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

func TestFileInfo_Size(t *testing.T) {
	t.Parallel()

	type Input struct {
		// Stat returns the file info of an entry created below root.
		Stat func(*testing.T, *Path) (*FileInfo, error)
	}

	cases := []TestCase[Input, int64]{
		{
			Name: "Regular file has its length",
			Input: Input{Stat: func(t *testing.T, root *Path) (*FileInfo, error) {
				t.Helper()

				return writeTempFile(t, root, "file.txt", "content").Stat()
			}},
			Expect: int64(len("content")),
		},
		{
			Name: "Symlink to a file has the length of the file with Stat",
			Input: Input{Stat: func(t *testing.T, root *Path) (*FileInfo, error) {
				t.Helper()

				writeTempFile(t, root, "file.txt", "content")
				return createTempSymlinkAbs(t, root, "file.txt", "link").Stat()
			}},
			Expect: int64(len("content")),
		},
		{
			Name: "Symlink has no size with Lstat",
			Input: Input{Stat: func(t *testing.T, root *Path) (*FileInfo, error) {
				t.Helper()

				writeTempFile(t, root, "file.txt", "content")
				return createTempSymlinkAbs(t, root, "file.txt", "link").Lstat()
			}},
			Expect: 0,
		},
		{
			Name: "Directory has no size",
			Input: Input{Stat: func(t *testing.T, root *Path) (*FileInfo, error) {
				t.Helper()

				dir := createTempDir(t, root, "dir")
				writeTempFile(t, dir, "file.txt", "content")
				return dir.Stat()
			}},
			Expect: 0,
		},
	}

	runForResults(t, cases, func(t *testing.T, input Input, expect int64) {
		t.Helper()

		info, err := input.Stat(t, setupTempDir(t))
		require.NoError(t, err)
		require.Equal(t, expect, info.Size())
	})
}

func TestFileInfo_MatchesOS(t *testing.T) {
	t.Parallel()

	root := setupTempDir(t)
	file := writeTempFile(t, root, "file.txt", "content")

	info, err := file.Stat()
	require.NoError(t, err)
	osInfo, err := os.Stat(file.String())
	require.NoError(t, err)

	require.Equal(t, osInfo.Name(), info.Name())
	require.Equal(t, osInfo.Mode(), info.Mode())
	require.Equal(t, osInfo.ModTime(), info.ModTime())
	require.Equal(t, osInfo.IsDir(), info.IsDir())
	require.Equal(t, osInfo.Sys(), info.Sys())
}

func TestFileInfo_SameFile(t *testing.T) {
	t.Parallel()

	root := setupTempDir(t)
	file := writeTempFile(t, root, "file.txt", "content")
	other := writeTempFile(t, root, "other.txt", "content")
	link := createTempSymlinkAbs(t, root, "file.txt", "link")

	fileInfo, err := file.Stat()
	require.NoError(t, err)
	otherInfo, err := other.Stat()
	require.NoError(t, err)
	linkInfo, err := link.Stat()
	require.NoError(t, err)

	require.True(t, fileInfo.SameFile(fileInfo))
	require.True(t, fileInfo.SameFile(linkInfo), "a followed symlink is its target")
	require.False(t, fileInfo.SameFile(otherInfo))
	require.False(t, fileInfo.SameFile(nil))
}

func TestFileInfo_Owner(t *testing.T) {
	t.Parallel()

	t.Run("File of the process", func(t *testing.T) {
		t.Parallel()

		file := writeTempFile(t, setupTempDir(t), "file.txt", "content")
		info, err := file.Stat()
		require.NoError(t, err)

		owner, ok := info.Owner()
		if runningOnWindows {
			require.False(t, ok, "Windows has no numeric owners")
			require.Equal(t, Owner{}, owner)
			return
		}

		require.True(t, ok)
		require.Equal(t, os.Geteuid(), owner.UID)
	})

	t.Run("No data of the operating system", func(t *testing.T) {
		t.Parallel()

		fsys := fstest.MapFS{"file.txt": &fstest.MapFile{Data: []byte("content")}}
		fsInfo, err := fsys.Stat("file.txt")
		require.NoError(t, err)

		owner, ok := newFileInfo(fsInfo).Owner()
		require.False(t, ok)
		require.Equal(t, Owner{}, owner)
	})

	t.Run("Data without numeric IDs", func(t *testing.T) {
		t.Parallel()

		// The fields carry the names of syscall.Dir on Plan 9.
		sys := &struct{ Uid, Gid string }{"glenda", "sys"} //nolint:revive // Owner reads these names.
		fsys := fstest.MapFS{"file.txt": &fstest.MapFile{Sys: sys}}
		fsInfo, err := fsys.Stat("file.txt")
		require.NoError(t, err)

		_, ok := newFileInfo(fsInfo).Owner()
		require.False(t, ok, "Plan 9 holds names of users")
	})

	t.Run("Data with numeric IDs", func(t *testing.T) {
		t.Parallel()

		// The fields carry the names of syscall.Stat_t on Unix.
		sys := &struct{ Uid, Gid uint32 }{1000, 100} //nolint:revive // Owner reads these names.
		fsys := fstest.MapFS{"file.txt": &fstest.MapFile{Sys: sys}}
		fsInfo, err := fsys.Stat("file.txt")
		require.NoError(t, err)

		owner, ok := newFileInfo(fsInfo).Owner()
		require.True(t, ok)
		require.Equal(t, Owner{UID: 1000, GID: 100}, owner)
	})
}
