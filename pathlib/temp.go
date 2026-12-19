// temp.go holds the creation of temporary files and directories.

package pathlib

import (
	"os"
)

// DisposeFunc removes a temporary path created by [CreateTempFile] or
// [CreateTempDir]. A missing path is no error, so calling it again, or after
// the path was moved away, is a no-op.
//
// It is returned next to the path, so the creator alone can remove the path,
// and the code the path is passed to cannot. A symlink that replaced the
// temporary path is removed itself, never its target.
type DisposeFunc func() error

// TempPathOptions configures the creation of a temporary path. The zero value
// creates the path in the temporary directory of the operating system,
// without a prefix.
type TempPathOptions struct {
	// BaseDir is the existing directory the path is created in. Nil selects
	// TempBaseDir. NewPath("") is ".", so it selects the working directory.
	BaseDir *Path

	// Prefix starts the name of the temporary path.
	Prefix string
}

// CreateTempFile creates an empty file in the temporary directory of the
// operating system, as [CreateTempFileWithOptions] does with the zero
// [TempPathOptions].
//
// The errors of CreateTempFileWithOptions apply.
func CreateTempFile() (*Path, DisposeFunc, error) {
	return CreateTempFileWithOptions(TempPathOptions{})
}

// CreateTempFileWithOptions creates an empty file with a unique name in the
// directory and with the prefix of options, as [os.CreateTemp] does. The name
// is the prefix with a random number in place of its last "*", or after the
// prefix if it has none. The file is created with mode 0o600, before the
// umask.
//
// The caller calls the returned [DisposeFunc] to remove the file. It is never
// nil, and a no-op if an error is returned.
//
// A missing TempPathOptions.BaseDir returns [ErrNotExist], and one that is no
// directory returns [ErrNotDir]. Denied access returns [ErrPermissionDenied],
// and any other failed creation returns [ErrCreate], both with the base
// directory as their path. This includes a prefix with a path separator.
func CreateTempFileWithOptions(options TempPathOptions) (*Path, DisposeFunc, error) {
	baseDir, err := options.baseDir()
	if err != nil {
		return nil, voidDispose, err
	}

	path, err := createTemp(hostFS{}, baseDir, options.Prefix, false)
	if err != nil {
		return nil, voidDispose, osErr(ErrCreate, err, *baseDir)
	}

	// The DisposeFunc uses its own Path, independent of the returned one.
	disposed := path.Copy()
	dispose := func() error {
		return RemoveWithOptions(disposed, RemoveOptions{MissingOk: true})
	}

	return path, dispose, nil
}

// CreateTempDir creates an empty directory in the temporary directory of the
// operating system, as [CreateTempDirWithOptions] does with the zero
// [TempPathOptions].
//
// The errors of CreateTempDirWithOptions apply.
func CreateTempDir() (*Path, DisposeFunc, error) {
	return CreateTempDirWithOptions(TempPathOptions{})
}

// CreateTempDirWithOptions creates an empty directory with a unique name in
// the directory and with the prefix of options, as [os.MkdirTemp] does. The
// name is built as for [CreateTempFileWithOptions]. The directory is created
// with mode 0o700, before the umask.
//
// The caller calls the returned [DisposeFunc] to remove the directory with its
// whole tree. It is never nil, and a no-op if an error is returned.
//
// A missing TempPathOptions.BaseDir returns [ErrNotExist], and one that is no
// directory returns [ErrNotDir]. Denied access returns [ErrPermissionDenied],
// and any other failed creation returns [ErrCreate], both with the base
// directory as their path. This includes a prefix with a path separator.
func CreateTempDirWithOptions(options TempPathOptions) (*Path, DisposeFunc, error) {
	baseDir, err := options.baseDir()
	if err != nil {
		return nil, voidDispose, err
	}

	path, err := createTemp(hostFS{}, baseDir, options.Prefix, true)
	if err != nil {
		return nil, voidDispose, osErr(ErrCreate, err, *baseDir)
	}

	// The DisposeFunc uses its own Path, independent of the returned one.
	disposed := path.Copy()
	dispose := func() error {
		return RemoveAll(disposed)
	}

	return path, dispose, nil
}

// TempBaseDir returns the temporary directory of the operating system. It
// wraps [os.TempDir].
func TempBaseDir() *Path {
	return NewPath(os.TempDir())
}

// baseDir returns the directory a temporary path is created in, which is
// [TempBaseDir] when BaseDir is nil. A BaseDir that is no existing directory
// returns the error of [requireDir].
func (t TempPathOptions) baseDir() (*Path, error) {
	if t.BaseDir == nil {
		return TempBaseDir(), nil
	}

	err := requireDir(hostFS{}, t.BaseDir)
	if err != nil {
		return nil, err
	}

	return t.BaseDir, nil
}

// voidDispose is the DisposeFunc returned when no temporary path was created.
func voidDispose() error {
	return nil
}
