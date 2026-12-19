// root.go holds Root, an open directory that keeps every operation on its
// names inside it, and its opening, closing, and name checks.

package pathlib

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
)

// Root is an open directory of the filesystem that keeps every operation on
// its names inside the directory. It wraps [os.Root], which resolves each name
// relative to the open directory. A name, a "..", or a symlink that leads
// outside the directory makes the operation fail, also when the tree changes
// while the operation runs. [OpenRoot] opens a Root.
//
// The methods take names relative to the directory and return names relative
// to it, such as the entries of [Root.Glob]. They share the names, behavior,
// and errors of the functions and methods for paths of the host, such as
// [ReadFile] and [Path.Glob]. A name in the scope of the root is local, as
// [Path.IsLocal] reports. An absolute, Windows-anchored, or escaping name
// returns [ErrOutsideRoot] before any call to the operating system. A symlink
// that leads outside the directory returns the error kind of the failed
// operation, such as [ErrOpen], because the os package keeps its error
// unexported.
//
// [Root.Contains] and [Root.HostPath] also resolve symlinks, because their
// results are used outside the root. Their check holds at the time of the
// call.
//
// A Root creates files and directories with the permission bits of a mode
// alone, and [Root.SetMode] sets the special bits. [Root.CreateSymlink] refuses
// a target that leads outside the directory, and [Root.Copy] and [Root.Move]
// refuse a symlink with such a target.
//
// As with os.Root, a hard link inside the directory to a file outside it, mount
// points, bind mounts, and device files stay reachable. On Unix,
// [Root.SetMode] and [Root.SetTimes] can act on a symlink that replaces the
// entry while they run.
//
// A closed Root returns [ErrRootClosed]. A Root is safe for concurrent use.
type Root struct {
	// fsys makes the calls of the root, through its open directory.
	fsys *rootFS
}

// OpenRoot opens the directory path as a [Root]. It wraps [os.OpenRoot] and
// follows a symlink at path. The caller closes the Root.
//
// A missing path returns [ErrNotExist], an existing non-directory returns
// [ErrNotDir], and denied access returns [ErrPermissionDenied]. Any other
// failure to check the path returns [ErrStat], and to open it [ErrOpen]. On
// js, where os.Root cannot keep names inside the directory, it returns
// [ErrUnsupported], whose underlying error matches [errors.ErrUnsupported].
func OpenRoot(path *Path) (*Root, error) {
	if runtime.GOOS == "js" {
		return nil, wrapErr(ErrUnsupported, errors.ErrUnsupported, *path)
	}

	err := requireDir(hostFS{}, path)
	if err != nil {
		return nil, err
	}

	handle, err := os.OpenRoot(path.String())
	if err != nil {
		return nil, osErr(ErrOpen, err, *path)
	}

	return newRoot(path, handle), nil
}

// OpenRoot opens the directory name below the root as a [Root] of its own,
// which keeps operations inside that directory. It wraps [os.Root.OpenRoot].
// The caller closes the returned Root. Closing this root leaves the newly
// created one open.
//
// A name outside the root returns [ErrOutsideRoot]. The errors of the function
// [OpenRoot] apply.
func (r *Root) OpenRoot(name *Path) (*Root, error) {
	scoped, err := r.fsys.boundary.Join(name)
	if err != nil {
		return nil, err
	}

	err = requireDir(r.fsys, scoped)
	if err != nil {
		return nil, err
	}

	handle, err := r.fsys.handle.OpenRoot(scoped.String())
	if err != nil {
		return nil, osErr(ErrOpen, r.fsys.err(err, scoped), *scoped)
	}

	return newRoot(r.fsys.boundary.base.Join(scoped), handle), nil
}

// Close closes the root. Files opened from the root stay open. A closed root
// returns [ErrRootClosed] from every operation, and closing it again returns
// nil.
//
// A failed close returns [ErrClose].
func (r *Root) Close() error {
	err := r.fsys.handle.Close()
	if err != nil {
		return osErr(ErrClose, err, *r.fsys.boundary.base)
	}

	return nil
}

// Boundary returns the [Boundary] that scopes the names of the root to its
// directory. It checks names lexically and keeps working after the root is
// closed.
func (r *Root) Boundary() *Boundary {
	return r.fsys.boundary
}

// Path returns the directory of the root, as it was passed to [OpenRoot]. The
// root keeps its directory if the directory is moved, and Path does not
// follow it.
func (r *Root) Path() *Path {
	return r.fsys.boundary.Path()
}

// Join returns names joined to one name relative to the root, as
// [Boundary.Join] does. The check is lexical, and every operation of the root
// checks the name again when it runs.
func (r *Root) Join(names ...*Path) (*Path, error) {
	return r.fsys.boundary.Join(names...)
}

// JoinStrings returns names joined to one name relative to the root, each
// interpreted as a Posix path, as [Boundary.JoinStrings] does.
func (r *Root) JoinStrings(names ...string) (*Path, error) {
	return r.fsys.boundary.JoinStrings(names...)
}

// Rel returns path, a path of the host, relative to the directory of the root,
// as [Boundary.Rel] does. The check is lexical, and every operation of the
// root checks the name again when it runs.
func (r *Root) Rel(path *Path, opts ...CompareOption) (*Path, error) {
	return r.fsys.boundary.Rel(path, opts...)
}

// Contains reports whether path, a path of the host, lies inside the directory
// of the root. It checks path as [Boundary.Contains] does and resolves the
// symlinks of its existing names through the root, so a symlink that leads
// outside makes it report false. The check holds at the time of the call.
//
// A name that cannot be checked, such as for denied access, and a closed root
// report false.
func (r *Root) Contains(path *Path, opts ...CompareOption) bool {
	name, err := r.fsys.boundary.Rel(path, opts...)
	if err != nil {
		return false
	}

	return r.fsys.checkResolved(name) == nil
}

// HostPath returns the directory of the root joined with name, the path of
// the host that name stands for. It is meant for code that takes a path of the
// host, such as another program. It checks name as [Boundary.HostPath] does
// and resolves the symlinks of its existing names through the root, so a
// symlink that leads outside returns [ErrOutsideRoot]. Names after a missing
// name are accepted, so name may be created later.
//
// The check holds at the time of the call. The tree can change before the
// path is used, and the directory may have moved since [OpenRoot]. The
// operations of the root keep names inside the directory when they run.
//
// A name outside the root returns ErrOutsideRoot. More symlinks than Linux
// follows return [ErrResolve]. A name that cannot be checked returns
// [ErrStat], [ErrReadSymlink], or [ErrPermissionDenied], and a closed root
// returns [ErrRootClosed].
func (r *Root) HostPath(name *Path) (*Path, error) {
	scoped, err := r.fsys.boundary.Join(name)
	if err != nil {
		return nil, err
	}

	err = r.fsys.checkResolved(scoped)
	if err != nil {
		return nil, err
	}

	return r.fsys.boundary.base.Join(scoped), nil
}

// FS returns a file system of the tree below the root. It wraps [os.Root.FS],
// so its names stay inside the directory as well. It implements
// [fs.StatFS], [fs.ReadFileFS], [fs.ReadDirFS], and [fs.ReadLinkFS]. Its names
// and errors are those of the io/fs package, and they carry no error kinds.
func (r *Root) FS() fs.FS {
	return r.fsys.handle.FS()
}

// newRoot returns the Root of handle, the open directory path.
func newRoot(path *Path, handle *os.Root) *Root {
	return &Root{fsys: &rootFS{boundary: NewBoundary(path), handle: handle}}
}
