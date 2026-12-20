package pathlib

import (
	"os"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

// modeFuncs returns functions that pass a mode to every function that accepts
// one. Each returns the path the mode was meant for and whether the path
// existed before.
func modeFuncs() map[string]func(t *testing.T, root *Path, mode FileMode) (*Path, bool, error) {
	return map[string]func(t *testing.T, root *Path, mode FileMode) (*Path, bool, error){
		"OpenFileWithOptions": func(_ *testing.T, root *Path, mode FileMode) (*Path, bool, error) {
			p := root.JoinStrings("file")
			file, err := OpenFileWithOptions(p, OpenOptions{CreateIfNotExists: true, CreateMode: mode, OpenMode: OpenWrite})
			if file != nil {
				_ = file.Close()
			}
			return p, false, err
		},
		"CreateFileWithOptions": func(_ *testing.T, root *Path, mode FileMode) (*Path, bool, error) {
			p := root.JoinStrings("file")
			_, err := CreateFileWithOptions(p, FileOptions{CreateMode: mode})
			return p, false, err
		},
		"WriteBytesWithOptions": func(_ *testing.T, root *Path, mode FileMode) (*Path, bool, error) {
			p := root.JoinStrings("file")
			_, err := WriteBytesWithOptions(p, []byte("content"), FileOptions{CreateMode: mode})
			return p, false, err
		},
		"MkDirWithOptions": func(_ *testing.T, root *Path, mode FileMode) (*Path, bool, error) {
			p := root.JoinStrings("dir")
			_, err := MkDirWithOptions(p, DirOptions{CreateMode: mode})
			return p, false, err
		},
		"SetMode": func(t *testing.T, root *Path, mode FileMode) (*Path, bool, error) {
			t.Helper()

			p := writeTempFile(t, root, "file", "")
			return p, true, SetMode(p, mode)
		},
	}
}

func TestFileMode_RefusesOtherBits(t *testing.T) {
	t.Parallel()

	modes := map[string]FileMode{
		"directory type bit":          ModeDir | 0o755,
		"symlink type bit":            ModeSymlink | 0o644,
		"Unix octal setuid (0o4755)":  0o4755,
		"Unix octal sticky (0o1644)":  0o1644,
		"permission above 0o777 only": 0o1000,
	}

	for funcName, apply := range modeFuncs() {
		for modeName, mode := range modes {
			t.Run(funcName+"/"+modeName, func(t *testing.T) {
				t.Parallel()

				root := setupTempDir(t)
				p, existed, err := apply(t, root, mode)

				require.ErrorIs(t, err, ErrInvalidFileMode)
				var fileModeErr *FileModeError
				require.ErrorAs(t, err, &fileModeErr)
				require.Equal(t, mode, fileModeErr.FileMode())

				if !existed {
					requireLExists(t, false, p, "nothing is created")
				}
			})
		}
	}
}

func TestFileMode_AcceptsSpecialBits(t *testing.T) {
	t.Parallel()

	modes := map[string]FileMode{
		"setuid": ModeSetuid | 0o755,
		"setgid": ModeSetgid | 0o755,
		"sticky": ModeSticky | 0o755,
	}

	for funcName, apply := range modeFuncs() {
		for modeName, mode := range modes {
			t.Run(funcName+"/"+modeName, func(t *testing.T) {
				t.Parallel()

				p, _, err := apply(t, setupTempDir(t), mode)
				require.NoError(t, err)
				requireLExists(t, true, p)
			})
		}
	}
}

func TestSetMode(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("Skipping permission test on Windows")
	}

	root := setupTempDir(t)

	t.Run("file", func(t *testing.T) {
		t.Parallel()

		filePath := writeTempFile(t, root, "file.txt", "content")

		err := SetMode(filePath, 0o600)
		require.NoError(t, err)

		info, err := filePath.Stat()
		require.NoError(t, err)
		require.Equal(t, FileMode(0o600), info.Mode().Perm())

		// Change again
		err = SetMode(filePath, 0o755)
		require.NoError(t, err)

		info, err = filePath.Stat()
		require.NoError(t, err)
		require.Equal(t, FileMode(0o755), info.Mode().Perm())
	})

	t.Run("directory", func(t *testing.T) {
		t.Parallel()

		dirPath := createTempDir(t, root, "permdir")

		err := SetMode(dirPath, 0o700)
		require.NoError(t, err)

		info, err := dirPath.Stat()
		require.NoError(t, err)
		require.Equal(t, FileMode(0o700), info.Mode().Perm())

		err = SetMode(dirPath, 0o755)
		require.NoError(t, err)

		info, err = dirPath.Stat()
		require.NoError(t, err)
		require.Equal(t, FileMode(0o755), info.Mode().Perm())
	})

	t.Run("non-existent path", func(t *testing.T) {
		t.Parallel()

		nonExistent := root.JoinStrings("does_not_exist")
		err := SetMode(nonExistent, 0o644)
		require.ErrorIs(t, err, ErrNotExist)
	})
}

// setupModeSymlinks creates a file below dir, the symlink "link" to it, and the
// symlink "chain" to "link", and returns the three paths in this order. The
// file is made writable again at the end of the test, so a read-only file does
// not block the removal of dir on Windows.
func setupModeSymlinks(t *testing.T, dir *Path) (*Path, *Path, *Path) {
	t.Helper()

	file := writeTempFile(t, dir, "file.txt", "content")
	link := createTempSymlinkRel(t, dir, "file.txt", "link")
	chain := createTempSymlinkRel(t, dir, "link", "chain")
	t.Cleanup(func() { _ = os.Chmod(file.String(), 0o600) })

	return file, link, chain
}

// requireModeFollowed asserts that file has the mode SetMode gave it with
// mode through a symlink, and that the symlink link itself kept its mode.
func requireModeFollowed(t *testing.T, file, link *Path, linkMode, mode FileMode) {
	t.Helper()

	info, err := os.Stat(file.String())
	require.NoError(t, err)
	require.Equal(t, effectiveFileMode(mode), info.Mode().Perm(), "the target gets the mode")

	linkInfo, err := os.Lstat(link.String())
	require.NoError(t, err)
	require.Equal(t, ModeSymlink, linkInfo.Mode().Type())
	require.Equal(t, linkMode, linkInfo.Mode().Perm(), "the symlink keeps its mode")
}

func TestSetMode_FollowsSymlinks(t *testing.T) {
	t.Parallel()

	t.Run("Chain of symlinks", func(t *testing.T) {
		t.Parallel()

		file, link, chain := setupModeSymlinks(t, setupTempDir(t))
		linkInfo, err := os.Lstat(link.String())
		require.NoError(t, err)

		require.NoError(t, SetMode(chain, 0o400))
		requireModeFollowed(t, file, link, linkInfo.Mode().Perm(), 0o400)

		require.NoError(t, SetMode(link, 0o600))
		requireModeFollowed(t, file, link, linkInfo.Mode().Perm(), 0o600)
	})

	t.Run("Broken symlink", func(t *testing.T) {
		t.Parallel()

		link := createTempSymlinkRel(t, setupTempDir(t), "missing.txt", "link")

		require.ErrorIs(t, SetMode(link, 0o600), ErrNotExist)
	})

	t.Run("Loop of symlinks", func(t *testing.T) {
		t.Parallel()

		dir := setupTempDir(t)
		createTempSymlinkRel(t, dir, "b", "a")
		createTempSymlinkRel(t, dir, "a", "b")

		require.Error(t, SetMode(dir.JoinStrings("a"), 0o600))
	})
}

func TestSetMode_SetsSetuidReliably(t *testing.T) {
	t.Parallel()

	if runningOnWindows {
		t.Skip("Windows has no setuid bit")
	}

	// Creating a file may drop the setuid bit (e.g. on macOS), chmod does not.
	file := writeTempFile(t, setupTempDir(t), "file", "")
	require.NoError(t, SetMode(file, ModeSetuid|0o755))

	info, err := file.Stat()
	require.NoError(t, err)
	require.Equal(t, ModeSetuid|0o755, info.Mode()&(ModePerm|ModeSpecial))
}
