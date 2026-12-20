// root_system.go holds rootFS, which makes the calls of a Root through an
// os.Root, and the resolution of symlinks below a Root.

package pathlib

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
	"time"
)

// maxResolvedSymlinks is the most symlinks rootFS.resolveName follows in one
// name. Linux has the same limit.
const maxResolvedSymlinks = 40

// rootFS is the fileSystem of a [Root]. Its paths are names relative to the
// directory of the root. boundary rejects a name outside the root before any
// call, and handle keeps the calls inside the directory, also through symlinks.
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

// openFile wraps os.Root.OpenFile. perm keeps only its permission bits, because
// os.Root rejects the special bits.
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

// mkdir wraps os.Root.Mkdir. perm keeps only its permission bits, because
// os.Root rejects the special bits.
func (r *rootFS) mkdir(path *Path, perm FileMode) error {
	name, err := r.name(path)
	if err != nil {
		return err
	}

	return r.err(r.handle.Mkdir(name, perm.Perm()), path)
}

// mkdirAll wraps os.Root.MkdirAll. perm keeps only its permission bits, because
// os.Root rejects the special bits.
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

// symlink wraps os.Root.Symlink. os.Root.Symlink accepts any target, so
// rootTarget checks and converts the target first.
func (r *rootFS) symlink(target string, linkPath *Path) error {
	link, err := r.boundary.Join(linkPath)
	if err != nil {
		return err
	}

	target, err = r.rootTarget(target, link)
	if err != nil {
		return err
	}

	return r.err(r.handle.Symlink(target, link.String()), linkPath)
}

// evalSymlinks returns path with all symlinks resolved, as a name relative to
// the root, using resolveName. A missing name returns an error matching
// fs.ErrNotExist. Any other failure returns an error of the library.
func (r *rootFS) evalSymlinks(path *Path) (*Path, error) {
	name, err := r.boundary.Join(path)
	if err != nil {
		return nil, err
	}

	resolved, found, err := r.resolveName(name)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, &fs.PathError{Op: "evalsymlinks", Path: name.String(), Err: fs.ErrNotExist}
	}

	return resolved, nil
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

// chown wraps os.Root.Chown.
func (r *rootFS) chown(path *Path, uid, gid int) error {
	name, err := r.name(path)
	if err != nil {
		return err
	}

	return r.err(r.handle.Chown(name, uid, gid), path)
}

// lchown wraps os.Root.Lchown.
func (r *rootFS) lchown(path *Path, uid, gid int) error {
	name, err := r.name(path)
	if err != nil {
		return err
	}

	return r.err(r.handle.Lchown(name, uid, gid), path)
}

// base returns "/", the directory of the root as an absolute name, so
// makeAbsolute needs no working directory.
func (r *rootFS) base() (*Path, error) {
	return NewPathFromPosix(canonicalPathSeparator), nil
}

// checkResolved returns an error if a symlink in name leads outside the root.
// name is in the scope of the boundary. A missing part of name ends the check
// without an error, so a name that does not exist yet passes. The errors of
// resolveName apply.
func (r *rootFS) checkResolved(name *Path) error {
	_, _, err := r.resolveName(name)
	return err
}

// resolveName returns name with all symlinks resolved, and true. name is in the
// scope of the boundary. It calls Lstat on each part of name through the handle
// and replaces each symlink with its target. If a part does not exist, it
// returns nil and false.
//
// A symlink with an absolute or Windows-anchored target, or a target above the
// root, returns [ErrOutsideRoot]. More than maxResolvedSymlinks symlinks return
// [ErrResolve]. A failed Lstat returns the error of osErr for [ErrStat], and a
// failed Readlink for [ErrReadSymlink].
func (r *rootFS) resolveName(name *Path) (*Path, bool, error) {
	pending := name.Parts()
	resolved := NewPathFromPosix(".")
	followed := 0

	for len(pending) > 0 {
		next := resolved.JoinStrings(pending[0])
		pending = pending[1:]

		// resolved holds no symlink, so ".." leads to its real parent.
		if !next.IsLocal() {
			return nil, false, pathErr(ErrOutsideRoot, *name, *r.boundary.base)
		}

		info, err := r.handle.Lstat(next.String())
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return nil, false, nil
		}
		if err != nil {
			return nil, false, osErr(ErrStat, r.err(err, next), *next)
		}

		if info.Mode()&fs.ModeSymlink == 0 {
			resolved = next
			continue
		}

		followed++
		if followed > maxResolvedSymlinks {
			return nil, false, pathErr(ErrResolve, *name)
		}

		targetNames, err := r.symlinkTargetNames(name, next)
		if err != nil {
			return nil, false, err
		}

		// The target is relative to the directory of the symlink, which is
		// resolved.
		pending = append(targetNames, pending...)
	}

	return resolved, true, nil
}

// symlinkTargetNames returns the parts of the target of the symlink link. name
// is the name resolveName resolves, and the errors report it. An absolute or
// Windows-anchored target returns [ErrOutsideRoot], and a failed Readlink
// returns the error of osErr for [ErrReadSymlink].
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

// rootTarget returns the target of a new symlink at link in a form os.Root can
// follow. A relative target that stays inside the root is returned unchanged.
// os.Root follows no absolute symlink, so an absolute target inside the
// directory of the root is converted to a path relative to the directory of
// link. The absolute target is compared lexically with the directory of the
// root, made absolute with the working directory.
//
// A Windows-anchored target, an absolute target outside the directory, and a
// relative target that leaves the root return [ErrOutsideRoot].
func (r *rootFS) rootTarget(target string, link *Path) (string, error) {
	targetPath := NewPath(target)
	if !targetPath.IsAbsolute() {
		_, err := r.boundary.Join(link.Parent(), targetPath)
		return target, err
	}

	base, err := makeAbsolute(hostFS{}, r.boundary.base)
	if err != nil {
		return "", err
	}

	name, err := NewBoundary(base).Rel(targetPath)
	if err != nil {
		return "", err
	}

	way, err := r.relativePath(link.Parent(), name)
	if err != nil {
		return "", err
	}

	return way.String(), nil
}

// relativePath returns the path from the directory dir to name, both in the
// scope of the boundary. A symlink in dir with this path as target points to
// name.
func (r *rootFS) relativePath(dir, name *Path) (*Path, error) {
	absoluteDir, err := makeAbsolute(r, dir)
	if err != nil {
		return nil, err
	}

	absoluteName, err := makeAbsolute(r, name)
	if err != nil {
		return nil, err
	}

	return absoluteName.RelativeTo(absoluteDir)
}

// name returns path in native form after checking that it is in the scope of
// the boundary. A path outside returns [ErrOutsideRoot].
func (r *rootFS) name(path *Path) (string, error) {
	scoped, err := r.boundary.Join(path)
	if err != nil {
		return "", err
	}

	return scoped.String(), nil
}

// err returns the error of a call of the handle for path. If the root is
// closed, it returns [ErrRootClosed]. Any other error is returned unchanged.
func (r *rootFS) err(err error, path *Path) error {
	if errors.Is(err, fs.ErrClosed) {
		return wrapErr(ErrRootClosed, err, *path)
	}

	return err
}
