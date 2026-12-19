// root.go holds Root, an open directory whose operations cannot leave it, with
// its opening, closing, and name checks.

package pathlib

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
)

// Root is an open directory whose operations cannot leave it. It wraps
// [os.Root]. An operation fails if its name, a "..", or a symlink leads outside
// the directory, also if the tree changes while the operation runs. [OpenRoot]
// opens a Root.
//
// The methods take and return names relative to the directory, such as the
// entries of [Root.Glob]. They behave as the functions and methods for host
// paths, such as [ReadFile] and [Path.Glob], and return the same errors. A name
// must be local, as [Path.IsLocal] reports. An absolute, Windows-anchored, or
// escaping name returns [ErrOutsideRoot] before any system call. A symlink that
// leads outside returns the error kind of the operation, such as [ErrOpen],
// because the os package does not export its error.
//
// [Root.Resolve], [Root.Contains], and [Root.HostPath] resolve symlinks through
// the root and return a result. The result can be outdated when it is used,
// because the tree can change.
//
// A Root creates files and directories with only the permission bits of a mode,
// and [Root.SetMode] sets the special bits. [Root.CreateSymlink], [Root.Copy],
// [Root.Move], and [Root.CopyFromFS] refuse a symlink target outside the
// directory. os.Root follows no absolute symlink, so they store an absolute
// target inside the directory as a relative one.
//
// As with os.Root, a hard link inside the directory to a file outside, mount
// points, bind mounts, and device files stay reachable. On Unix, [Root.SetMode]
// and [Root.SetTimes] can act on a symlink that replaces the entry while they
// run.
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

// OpenRoot opens the directory name below the root as a separate [Root]. It
// wraps [os.Root.OpenRoot]. The caller closes the returned Root, and closing
// this root leaves it open.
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

// Boundary returns the [Boundary] of the root, which checks names lexically. It
// works after the root is closed.
func (r *Root) Boundary() *Boundary {
	return r.fsys.boundary
}

// Path returns the directory of the root as passed to [OpenRoot]. If the
// directory is moved, the root keeps using it, but Path returns the old path.
func (r *Root) Path() *Path {
	return r.fsys.boundary.Path()
}

// Join joins names to a name relative to the root, as [Boundary.Join] does. The
// check is lexical, and every operation of the root checks the name again.
func (r *Root) Join(names ...*Path) (*Path, error) {
	return r.fsys.boundary.Join(names...)
}

// JoinStrings joins names given as Posix paths to a name relative to the root,
// as [Boundary.JoinStrings] does.
func (r *Root) JoinStrings(names ...string) (*Path, error) {
	return r.fsys.boundary.JoinStrings(names...)
}

// Rel returns path, a host path, relative to the directory of the root, as
// [Boundary.Rel] does. The check is lexical, and every operation of the root
// checks the name again.
func (r *Root) Rel(path *Path, opts ...CompareOption) (*Path, error) {
	return r.fsys.boundary.Rel(path, opts...)
}

// Contains reports whether path, a host path, is inside the directory of the
// root. It checks path as [Boundary.Contains] does, then resolves the symlinks
// of its existing parts through the root. A symlink that leads outside makes it
// report false. The result can be outdated when it is used.
//
// A path that cannot be checked, such as for denied access, and a closed root
// report false.
func (r *Root) Contains(path *Path, opts ...CompareOption) bool {
	name, err := r.fsys.boundary.Rel(path, opts...)
	if err != nil {
		return false
	}

	return r.fsys.checkResolved(name) == nil
}

// HostPath returns the directory of the root joined with name, for code that
// takes host paths, such as another program. It checks name as
// [Boundary.HostPath] does, then resolves the symlinks of its existing parts
// through the root. A symlink that leads outside returns [ErrOutsideRoot], and
// so does any absolute symlink, because os.Root follows none. Parts after a
// missing part are accepted, so name does not need to exist.
//
// The result can be outdated when it is used. The tree can change, and the
// directory may have moved since [OpenRoot]. The operations of the root check
// names when they run.
//
// A name outside the root returns ErrOutsideRoot. More symlinks than Linux
// follows return [ErrResolve]. A name that cannot be checked returns [ErrStat],
// [ErrReadSymlink], or [ErrPermissionDenied], and a closed root returns
// [ErrRootClosed].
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

// FS returns the tree below the root as an [fs.FS]. It wraps [os.Root.FS], so
// its names stay inside the directory too. It implements [fs.StatFS],
// [fs.ReadFileFS], [fs.ReadDirFS], and [fs.ReadLinkFS]. Its names and errors
// are those of the io/fs package, without error kinds.
func (r *Root) FS() fs.FS {
	return r.fsys.handle.FS()
}

// newRoot returns a Root for handle, the open directory at path.
func newRoot(path *Path, handle *os.Root) *Root {
	return &Root{fsys: &rootFS{boundary: NewBoundary(path), handle: handle}}
}
