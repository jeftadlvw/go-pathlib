// fs_system.go holds fileSystem, the calls to the operating system every
// operation of the library goes through, and hostFS, which makes them on the
// paths of the host.

package pathlib

import (
	"io/fs"
	"os"
	"time"
)

// fileSystem is the set of calls to the operating system the operations of the
// library make. hostFS makes them on the paths of the host, and rootFS below a
// [Root]. The operations take a fileSystem, so they share one implementation,
// and the root of a Root cannot be left by a call that bypasses it.
//
// The methods return the errors of the os package unchanged, and the
// operations give them their error kinds. A method that rejects a path itself
// returns an error of the library, which osErr returns unchanged.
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

	// rename gives the entry at source the name destination.
	rename(source, destination *Path) error

	// link creates destination as a hard link to the file at source.
	link(source, destination *Path) error

	// symlink creates a symbolic link at linkPath that points to target, a
	// path in the native form of the platform.
	symlink(target string, linkPath *Path) error

	// chmod sets the mode of path, following symbolic links.
	chmod(path *Path, mode FileMode) error

	// chtimes sets the access and modification times of path, following
	// symbolic links.
	chtimes(path *Path, accessTime, modTime time.Time) error

	// base returns the absolute path relative paths are resolved against.
	base() (*Path, error)
}

// hostFS is the fileSystem of the host. It passes the native form of every
// path to the os package, and relative paths are relative to the working
// directory.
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

// chmod wraps os.Chmod.
func (hostFS) chmod(path *Path, mode FileMode) error {
	return os.Chmod(path.String(), mode)
}

// chtimes wraps os.Chtimes.
func (hostFS) chtimes(path *Path, accessTime, modTime time.Time) error {
	return os.Chtimes(path.String(), accessTime, modTime)
}

// base returns the working directory, or [ErrLookup] if it cannot be
// determined.
func (hostFS) base() (*Path, error) {
	return NewCwd()
}

// makeAbsolute returns path joined to the base of fsys if it is relative, or a
// copy of it if it is absolute. The errors of the base of fsys apply.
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
