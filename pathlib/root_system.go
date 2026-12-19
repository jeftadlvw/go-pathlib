// root_system.go holds rootFS, the fileSystem that makes every call through an
// os.Root, and the resolution of the symlinks of a name below it.

package pathlib

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
	"time"
)

// maxResolvedSymlinks is the number of symlinks rootFS.checkResolved follows
// in one name before it gives up, as Linux gives up at 40.
const maxResolvedSymlinks = 40

// rootFS is the fileSystem below a [Root]. Every path is a name relative to the
// directory of the root, and boundary rejects a name that leaves it before any
// call. The calls go through handle, which keeps them inside the directory,
// also through symlinks.
type rootFS struct {
	// boundary scopes the names to the directory of the root.
	boundary *Boundary

	// handle is the open directory of the root.
	handle *os.Root
}

// stat wraps os.Root.Stat.
func (r *rootFS) stat(path *Path) (fs.FileInfo, error) {
	name, err := r.name(path)
	if err != nil {
		return nil, err
	}

	info, err := r.handle.Stat(name)
	return info, r.err(err, path)
}

// lstat wraps os.Root.Lstat.
func (r *rootFS) lstat(path *Path) (fs.FileInfo, error) {
	name, err := r.name(path)
	if err != nil {
		return nil, err
	}

	info, err := r.handle.Lstat(name)
	return info, r.err(err, path)
}

// readlink wraps os.Root.Readlink.
func (r *rootFS) readlink(path *Path) (string, error) {
	name, err := r.name(path)
	if err != nil {
		return "", err
	}

	target, err := r.handle.Readlink(name)
	return target, r.err(err, path)
}

// openFile wraps os.Root.OpenFile. The root accepts the permission bits of a
// mode alone, so perm loses its special bits.
func (r *rootFS) openFile(path *Path, flag int, perm FileMode) (*os.File, error) {
	name, err := r.name(path)
	if err != nil {
		return nil, err
	}

	file, err := r.handle.OpenFile(name, flag, perm.Perm())
	return file, r.err(err, path)
}

// readFile wraps os.Root.ReadFile.
func (r *rootFS) readFile(path *Path) ([]byte, error) {
	name, err := r.name(path)
	if err != nil {
		return nil, err
	}

	data, err := r.handle.ReadFile(name)
	return data, r.err(err, path)
}

// mkdir wraps os.Root.Mkdir. The root accepts the permission bits of a mode
// alone, so perm loses its special bits.
func (r *rootFS) mkdir(path *Path, perm FileMode) error {
	name, err := r.name(path)
	if err != nil {
		return err
	}

	return r.err(r.handle.Mkdir(name, perm.Perm()), path)
}

// mkdirAll wraps os.Root.MkdirAll. The root accepts the permission bits of a
// mode alone, so perm loses its special bits.
func (r *rootFS) mkdirAll(path *Path, perm FileMode) error {
	name, err := r.name(path)
	if err != nil {
		return err
	}

	return r.err(r.handle.MkdirAll(name, perm.Perm()), path)
}

// remove wraps os.Root.Remove.
func (r *rootFS) remove(path *Path) error {
	name, err := r.name(path)
	if err != nil {
		return err
	}

	return r.err(r.handle.Remove(name), path)
}

// removeAll wraps os.Root.RemoveAll.
func (r *rootFS) removeAll(path *Path) error {
	name, err := r.name(path)
	if err != nil {
		return err
	}

	return r.err(r.handle.RemoveAll(name), path)
}

// rename wraps os.Root.Rename.
func (r *rootFS) rename(source, destination *Path) error {
	sourceName, err := r.name(source)
	if err != nil {
		return err
	}

	destinationName, err := r.name(destination)
	if err != nil {
		return err
	}

	return r.err(r.handle.Rename(sourceName, destinationName), source)
}

// link wraps os.Root.Link.
func (r *rootFS) link(source, destination *Path) error {
	sourceName, err := r.name(source)
	if err != nil {
		return err
	}

	destinationName, err := r.name(destination)
	if err != nil {
		return err
	}

	return r.err(r.handle.Link(sourceName, destinationName), source)
}

// symlink wraps os.Root.Symlink. os.Root.Symlink accepts any target, so a
// target that leads outside the root returns [ErrOutsideRoot] first. Such a
// target is absolute or Windows-anchored, or leaves the root from the
// directory of linkPath.
func (r *rootFS) symlink(target string, linkPath *Path) error {
	name, err := r.name(linkPath)
	if err != nil {
		return err
	}

	_, err = r.boundary.Join(linkPath.Parent(), NewPath(target))
	if err != nil {
		return err
	}

	return r.err(r.handle.Symlink(target, name), linkPath)
}

// chmod wraps os.Root.Chmod.
func (r *rootFS) chmod(path *Path, mode FileMode) error {
	name, err := r.name(path)
	if err != nil {
		return err
	}

	return r.err(r.handle.Chmod(name, mode), path)
}

// chtimes wraps os.Root.Chtimes.
func (r *rootFS) chtimes(path *Path, accessTime, modTime time.Time) error {
	name, err := r.name(path)
	if err != nil {
		return err
	}

	return r.err(r.handle.Chtimes(name, accessTime, modTime), path)
}

// base returns "/", which stands for the directory of the root, so names
// become absolute without the working directory.
func (r *rootFS) base() (*Path, error) {
	return NewPathFromPosix(canonicalPathSeparator), nil
}

// checkResolved checks that name, a name in the scope of the boundary, stays
// inside the root when its symlinks are resolved. It reads the names of name
// one by one through the handle and replaces each symlink with its target. The
// names after a missing name are accepted, so a name that is created later can
// be checked.
//
// A symlink with an absolute or Windows-anchored target, or one that leads
// above the root, returns [ErrOutsideRoot]. More than maxResolvedSymlinks
// symlinks return [ErrResolve]. A name that cannot be checked returns the error
// of osErr for [ErrStat], and a symlink that cannot be read for
// [ErrReadSymlink].
func (r *rootFS) checkResolved(name *Path) error {
	pending := name.Parts()
	resolved := NewPathFromPosix(".")
	followed := 0

	for len(pending) > 0 {
		next := resolved.JoinStrings(pending[0])
		pending = pending[1:]

		// resolved holds no symlink, so ".." leads to its real parent.
		if !next.IsLocal() {
			return pathErr(ErrOutsideRoot, *name, *r.boundary.base)
		}

		info, err := r.handle.Lstat(next.String())
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return nil
		}
		if err != nil {
			return osErr(ErrStat, r.err(err, next), *next)
		}

		if info.Mode()&fs.ModeSymlink == 0 {
			resolved = next
			continue
		}

		followed++
		if followed > maxResolvedSymlinks {
			return pathErr(ErrResolve, *name)
		}

		targetNames, err := r.symlinkTargetNames(name, next)
		if err != nil {
			return err
		}

		// The target is relative to the directory of the symlink, which is
		// resolved.
		pending = append(targetNames, pending...)
	}

	return nil
}

// symlinkTargetNames returns the names of the target of the symlink link, met
// while checkResolved checks name. An absolute or Windows-anchored target
// returns [ErrOutsideRoot] for name, and a target that cannot be read the error
// of osErr for [ErrReadSymlink].
func (r *rootFS) symlinkTargetNames(name, link *Path) ([]string, error) {
	target, err := r.handle.Readlink(link.String())
	if err != nil {
		return nil, osErr(ErrReadSymlink, r.err(err, link), *link)
	}

	targetPath := NewPath(target)
	if targetPath.IsAbsolute() || targetPath.isWindowsAnchoredPath() {
		return nil, pathErr(ErrOutsideRoot, *name, *r.boundary.base)
	}

	return targetPath.Parts(), nil
}

// name returns the native form of path, checked to be a name in the scope of
// the boundary. A name outside returns [ErrOutsideRoot].
func (r *rootFS) name(path *Path) (string, error) {
	scoped, err := r.boundary.Join(path)
	if err != nil {
		return "", err
	}

	return scoped.String(), nil
}

// err returns err, an error of the handle for path, with [ErrRootClosed] if the
// root is closed. Any other error is returned unchanged.
func (r *rootFS) err(err error, path *Path) error {
	if errors.Is(err, fs.ErrClosed) {
		return wrapErr(ErrRootClosed, err, *path)
	}

	return err
}
