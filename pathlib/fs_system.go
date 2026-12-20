// fs_system.go holds fileSystem, the interface all filesystem calls of the
// library go through, and hostFS, which implements it for the paths of the
// host.

package pathlib

import (
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// fileSystem is the interface all filesystem calls of the library go through.
// hostFS implements it for the paths of the host, and rootFS for the names
// below a [Root]. Operations take a fileSystem, so the host and a Root share
// one implementation.
//
// The methods return the errors of the os package unchanged, and the operations
// assign the error kinds. A method that rejects a path itself returns an error
// of the library, which osErr returns unchanged.
//
//nolint:interfacebloat // The interface mirrors the calls of the os package.
type fileSystem interface {
	// stat returns the file info of path, following symbolic links.
	stat(path *Path) (fs.FileInfo, error)

	// lstat returns the file info of path without following symbolic links.
	lstat(path *Path) (fs.FileInfo, error)

	// readlink returns the target of the symbolic link at path.
	readlink(path *Path) (string, error)

	// openFile opens the file at path with flag and perm, as os.OpenFile does.
	openFile(path *Path, flag int, perm FileMode) (*os.File, error)

	// readFile returns the content of the file at path.
	readFile(path *Path) ([]byte, error)

	// mkdir creates the directory path with perm.
	mkdir(path *Path, perm FileMode) error

	// mkdirAll creates the directory path and its missing parents with perm.
	mkdirAll(path *Path, perm FileMode) error

	// remove removes the file or empty directory at path.
	remove(path *Path) error

	// removeAll removes the entry at path with its whole tree.
	removeAll(path *Path) error

	// rename moves the entry at source to destination.
	rename(source, destination *Path) error

	// link creates destination as a hard link to the file at source.
	link(source, destination *Path) error

	// symlink creates a symbolic link at linkPath with target, a path in the
	// native form of the platform.
	symlink(target string, linkPath *Path) error

	// evalSymlinks returns path with all symbolic links resolved, in a form the
	// fileSystem accepts. A missing path returns an error matching
	// fs.ErrNotExist.
	evalSymlinks(path *Path) (*Path, error)

	// chmod sets the mode of path, following symbolic links.
	chmod(path *Path, mode FileMode) error

	// chtimes sets the access and modification times of path, following
	// symbolic links.
	chtimes(path *Path, accessTime, modTime time.Time) error

	// chown sets the user and group IDs of path, following symbolic links. An
	// ID of -1 stays unchanged.
	chown(path *Path, uid, gid int) error

	// lchown sets the user and group IDs of path without following symbolic
	// links. An ID of -1 stays unchanged.
	lchown(path *Path, uid, gid int) error

	// base returns the absolute path that relative paths are resolved against.
	base() (*Path, error)
}

// hostFS is the fileSystem of the host. It passes paths in native form to the
// os package. Relative paths are relative to the working directory.
type hostFS struct{}

// stat wraps os.Stat.
func (hostFS) stat(path *Path) (fs.FileInfo, error) {
	return os.Stat(path.String())
}

// lstat wraps os.Lstat.
func (hostFS) lstat(path *Path) (fs.FileInfo, error) {
	return os.Lstat(path.String())
}

// readlink wraps os.Readlink.
func (hostFS) readlink(path *Path) (string, error) {
	return os.Readlink(path.String())
}

// openFile wraps os.OpenFile.
func (hostFS) openFile(path *Path, flag int, perm FileMode) (*os.File, error) {
	return os.OpenFile(path.String(), flag, perm)
}

// readFile wraps os.ReadFile.
func (hostFS) readFile(path *Path) ([]byte, error) {
	return os.ReadFile(path.String())
}

// mkdir wraps os.Mkdir.
func (hostFS) mkdir(path *Path, perm FileMode) error {
	return os.Mkdir(path.String(), perm)
}

// mkdirAll wraps os.MkdirAll.
func (hostFS) mkdirAll(path *Path, perm FileMode) error {
	return os.MkdirAll(path.String(), perm)
}

// remove wraps os.Remove.
func (hostFS) remove(path *Path) error {
	return os.Remove(path.String())
}

// removeAll wraps os.RemoveAll.
func (hostFS) removeAll(path *Path) error {
	return os.RemoveAll(path.String())
}

// rename wraps os.Rename.
func (hostFS) rename(source, destination *Path) error {
	return os.Rename(source.String(), destination.String())
}

// link wraps os.Link.
func (hostFS) link(source, destination *Path) error {
	return os.Link(source.String(), destination.String())
}

// symlink wraps os.Symlink.
func (hostFS) symlink(target string, linkPath *Path) error {
	return os.Symlink(target, linkPath.String())
}

// evalSymlinks wraps filepath.EvalSymlinks and makes the result absolute with
// makeAbsolute.
func (h hostFS) evalSymlinks(path *Path) (*Path, error) {
	resolved, err := filepath.EvalSymlinks(path.String())
	if err != nil {
		return nil, err
	}

	return makeAbsolute(h, NewPath(resolved))
}

// chmod wraps os.Chmod.
func (hostFS) chmod(path *Path, mode FileMode) error {
	return os.Chmod(path.String(), mode)
}

// chtimes wraps os.Chtimes.
func (hostFS) chtimes(path *Path, accessTime, modTime time.Time) error {
	return os.Chtimes(path.String(), accessTime, modTime)
}

// chown wraps os.Chown.
func (hostFS) chown(path *Path, uid, gid int) error {
	return os.Chown(path.String(), uid, gid)
}

// lchown wraps os.Lchown.
func (hostFS) lchown(path *Path, uid, gid int) error {
	return os.Lchown(path.String(), uid, gid)
}

// base returns the working directory, or [ErrLookup] if it cannot be
// determined.
func (hostFS) base() (*Path, error) {
	return NewCwd()
}

// makeAbsolute returns path joined to the base of fsys if path is relative, or
// a copy of path if it is absolute. A failing base returns its error.
func makeAbsolute(fsys fileSystem, path *Path) (*Path, error) {
	if path.IsAbsolute() {
		return path.Copy(), nil
	}

	base, err := fsys.base()
	if err != nil {
		return nil, err
	}

	return base.Join(path), nil
}
