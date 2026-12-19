// fs_stat.go holds the inspection of the filesystem entry at a path: whether
// it exists, its type, its file info, and the target of a symbolic link.

package pathlib

import (
	"errors"
	"io/fs"
	"syscall"
)

// IsFile reports whether this Path exists and is no directory, such as a
// regular file or a device. A symlink is judged by its target, and
// [Path.IsSymlink] reports the symlink itself.
func (p *Path) IsFile() bool {
	return isFile(hostFS{}, p)
}

// IsDir reports whether this Path is an existing directory. A symlink is
// judged by its target, and [Path.IsSymlink] reports the symlink itself.
func (p *Path) IsDir() bool {
	return isDir(hostFS{}, p)
}

// IsEmptyDir reports whether this Path is an existing directory without
// entries. A symlink is judged by its target.
func (p *Path) IsEmptyDir() bool {
	return isEmptyDir(hostFS{}, p)
}

// Exists reports whether this Path exists. A symlink is judged by its target,
// so a broken symlink does not exist, and [Path.LExists] checks the symlink
// itself. A path that cannot be checked, such as for missing permissions, does
// not exist either.
func (p *Path) Exists() bool {
	return exists(hostFS{}, p)
}

// LExists reports whether this Path exists, without following symlinks. A
// symlink exists, whether its target exists or not. A path that cannot be
// checked, such as for missing permissions, does not exist.
func (p *Path) LExists() bool {
	found, err := lexists(hostFS{}, p)
	return found && err == nil
}

// Resolve returns the absolute path of this Path with every symbolic link
// resolved. It wraps [filepath.EvalSymlinks] and [Path.MakeAbsolute].
//
// A missing path returns [ErrNotExist], and denied access returns
// [ErrPermissionDenied]. Any other failed resolution returns [ErrResolve]. The
// errors of Path.MakeAbsolute apply.
func (p *Path) Resolve() (*Path, error) {
	return resolve(hostFS{}, p)
}

// Stat returns the [FileInfo] of this Path. It wraps [os.Stat] and follows
// symbolic links.
//
// A missing path returns [ErrNotExist], and denied access returns
// [ErrPermissionDenied]. Any other failure returns [ErrStat].
func (p *Path) Stat() (*FileInfo, error) {
	return stat(hostFS{}, p)
}

// Lstat returns the [FileInfo] of this Path without following symbolic links.
// It wraps [os.Lstat].
//
// A missing path returns [ErrNotExist], and denied access returns
// [ErrPermissionDenied]. Any other failure returns [ErrStat].
func (p *Path) Lstat() (*FileInfo, error) {
	return lstat(hostFS{}, p)
}

// IsSymlink reports whether this Path is a symbolic link.
func (p *Path) IsSymlink() bool {
	return isSymlink(hostFS{}, p)
}

// IsBlockDevice reports whether this Path is a block device.
func (p *Path) IsBlockDevice() bool {
	return isBlockDevice(hostFS{}, p)
}

// IsCharDevice reports whether this Path is a character device.
func (p *Path) IsCharDevice() bool {
	return isCharDevice(hostFS{}, p)
}

// IsFIFO reports whether this Path is a named pipe (FIFO).
func (p *Path) IsFIFO() bool {
	return checkFileMode(hostFS{}, p, ModeNamedPipe)
}

// IsSocket reports whether this Path is a Unix domain socket.
func (p *Path) IsSocket() bool {
	return checkFileMode(hostFS{}, p, ModeSocket)
}

// ReadSymlinkTarget returns the target of the symbolic link at this Path. It
// wraps [os.Readlink].
//
// A path that is no symlink returns [ErrNotSymlink]. Denied access returns
// [ErrPermissionDenied], and any other failure to read the target returns
// [ErrReadSymlink].
func (p *Path) ReadSymlinkTarget() (*Path, error) {
	return readSymlinkTarget(hostFS{}, p)
}

// isFile reports whether p exists in fsys and is no directory, as
// [Path.IsFile] does.
func isFile(fsys fileSystem, p *Path) bool {
	info, err := fsys.stat(p)
	return err == nil && !info.IsDir()
}

// isDir reports whether p is an existing directory in fsys, as [Path.IsDir]
// does.
func isDir(fsys fileSystem, p *Path) bool {
	info, err := fsys.stat(p)
	return err == nil && info.IsDir()
}

// isEmptyDir reports whether p is an existing directory in fsys without
// entries, as [Path.IsEmptyDir] does.
func isEmptyDir(fsys fileSystem, p *Path) bool {
	return isDir(fsys, p) && !hasGlobMatch(fsys, p, "*")
}

// exists reports whether p exists in fsys, following symbolic links, as
// [Path.Exists] does.
func exists(fsys fileSystem, p *Path) bool {
	_, err := fsys.stat(p)
	return err == nil
}

// resolve returns p with all symlinks resolved in fsys, as [Path.Resolve] does.
// An error of the library from fsys, such as ErrOutsideRoot from a Root, is
// returned unchanged. Any other failure returns [ErrNotExist] if p does not
// exist, and the error of osErr for [ErrResolve] if it does.
func resolve(fsys fileSystem, p *Path) (*Path, error) {
	resolved, err := fsys.evalSymlinks(p)
	if err == nil {
		return resolved, nil
	}
	if errors.Is(err, ErrPathlib) {
		return nil, err
	}

	// A missing, unreadable, or broken path fails the resolution, and it
	// does not exist.
	if !exists(fsys, p) {
		return nil, wrapErr(ErrNotExist, fs.ErrNotExist, *p)
	}

	return nil, osErr(ErrResolve, err, *p)
}

// stat returns the [FileInfo] of p in fsys, following symbolic links, as
// [Path.Stat] does.
func stat(fsys fileSystem, p *Path) (*FileInfo, error) {
	info, err := fsys.stat(p)
	if err != nil {
		return nil, osErr(ErrStat, err, *p)
	}

	return newFileInfo(info), nil
}

// lstat returns the [FileInfo] of p in fsys without following symbolic links,
// as [Path.Lstat] does.
func lstat(fsys fileSystem, p *Path) (*FileInfo, error) {
	info, err := fsys.lstat(p)
	if err != nil {
		return nil, osErr(ErrStat, err, *p)
	}

	return newFileInfo(info), nil
}

// isSymlink reports whether p is a symbolic link in fsys.
func isSymlink(fsys fileSystem, p *Path) bool {
	return checkFileMode(fsys, p, ModeSymlink)
}

// isBlockDevice reports whether p is a block device in fsys.
func isBlockDevice(fsys fileSystem, p *Path) bool {
	return checkFileMode(fsys, p, ModeDevice) && !checkFileMode(fsys, p, ModeCharDevice)
}

// isCharDevice reports whether p is a character device in fsys.
func isCharDevice(fsys fileSystem, p *Path) bool {
	return checkFileMode(fsys, p, ModeDevice) && checkFileMode(fsys, p, ModeCharDevice)
}

// readSymlinkTarget returns the target of the symbolic link at p in fsys, as
// [Path.ReadSymlinkTarget] does.
func readSymlinkTarget(fsys fileSystem, p *Path) (*Path, error) {
	if !isSymlink(fsys, p) {
		return nil, pathErr(ErrNotSymlink, *p)
	}

	target, err := fsys.readlink(p)
	if err != nil {
		return nil, osErr(ErrReadSymlink, err, *p)
	}

	return NewPath(target), nil
}

// requireDir returns nil if p is an existing directory in fsys, following
// symbolic links.
//
// An existing non-directory returns [ErrNotDir]. A failed stat returns the
// error of osErr for [ErrStat], such as [ErrNotExist] for a missing path.
func requireDir(fsys fileSystem, p *Path) error {
	info, err := fsys.stat(p)
	if err != nil {
		return osErr(ErrStat, err, *p)
	}

	if !info.IsDir() {
		return pathErr(ErrNotDir, *p)
	}

	return nil
}

// requireParent returns nil if the parent directory of p exists in fsys,
// following symbolic links. A missing or unreachable parent returns
// [ErrParentNotExist] for p. An error the library created, such as a name a
// fileSystem rejects, is returned as it is.
func requireParent(fsys fileSystem, p *Path) error {
	_, err := fsys.stat(p.Parent())
	if errors.Is(err, ErrPathlib) {
		return err
	}
	if err != nil {
		return wrapErr(ErrParentNotExist, fs.ErrNotExist, *p)
	}

	return nil
}

// lexists reports whether p exists in fsys, without following symbolic links.
// It tells a missing path apart from one that cannot be checked.
//
// A missing path, including one below a non-directory, returns false and no
// error. Any other failure returns the error of osErr for [ErrStat], such as
// [ErrPermissionDenied] for missing permissions.
func lexists(fsys fileSystem, p *Path) (bool, error) {
	_, err := fsys.lstat(p)
	if err == nil {
		return true, nil
	}

	// Posix reports a path below a file as ENOTDIR, Windows as not existing.
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return false, nil
	}

	return false, osErr(ErrStat, err, *p)
}

// checkFileMode reports whether the mode of p in fsys, without following
// symbolic links, has a bit of modeMask. A path that cannot be checked has
// none.
func checkFileMode(fsys fileSystem, p *Path, modeMask FileMode) bool {
	info, err := fsys.lstat(p)
	if err != nil {
		return false
	}
	return info.Mode()&modeMask != 0
}
