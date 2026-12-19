// root_fs.go holds the filesystem operations of Root. They inspect, create,
// and remove entries, set modes and times, copy, move, walk, and glob.

package pathlib

import (
	"context"
	"iter"
	"time"
)

// IsFile reports whether name exists below the root and is no directory, as
// [Path.IsFile] does.
func (r *Root) IsFile(name *Path) bool {
	return isFile(r.fsys, name)
}

// IsDir reports whether name is an existing directory below the root, as
// [Path.IsDir] does.
func (r *Root) IsDir(name *Path) bool {
	return isDir(r.fsys, name)
}

// IsEmptyDir reports whether name is an existing directory below the root
// without entries, as [Path.IsEmptyDir] does.
func (r *Root) IsEmptyDir(name *Path) bool {
	return isEmptyDir(r.fsys, name)
}

// Exists reports whether name exists below the root, as [Path.Exists] does. A
// symlink that leads outside the root does not exist.
func (r *Root) Exists(name *Path) bool {
	return exists(r.fsys, name)
}

// LExists reports whether name exists below the root, without following
// symlinks, as [Path.LExists] does.
func (r *Root) LExists(name *Path) bool {
	found, err := lexists(r.fsys, name)
	return found && err == nil
}

// Stat returns the [FileInfo] of name below the root, as [Path.Stat] does. It
// wraps [os.Root.Stat]. A name outside the root returns [ErrOutsideRoot], and
// the errors of Path.Stat apply.
func (r *Root) Stat(name *Path) (*FileInfo, error) {
	return stat(r.fsys, name)
}

// Lstat returns the [FileInfo] of name below the root without following
// symlinks, as [Path.Lstat] does. It wraps [os.Root.Lstat]. A name outside the
// root returns [ErrOutsideRoot], and the errors of Path.Lstat apply.
func (r *Root) Lstat(name *Path) (*FileInfo, error) {
	return lstat(r.fsys, name)
}

// IsSymlink reports whether name below the root is a symbolic link, as
// [Path.IsSymlink] does.
func (r *Root) IsSymlink(name *Path) bool {
	return isSymlink(r.fsys, name)
}

// IsBlockDevice reports whether name below the root is a block device, as
// [Path.IsBlockDevice] does.
func (r *Root) IsBlockDevice(name *Path) bool {
	return isBlockDevice(r.fsys, name)
}

// IsCharDevice reports whether name below the root is a character device, as
// [Path.IsCharDevice] does.
func (r *Root) IsCharDevice(name *Path) bool {
	return isCharDevice(r.fsys, name)
}

// IsFIFO reports whether name below the root is a named pipe, as
// [Path.IsFIFO] does.
func (r *Root) IsFIFO(name *Path) bool {
	return checkFileMode(r.fsys, name, ModeNamedPipe)
}

// IsSocket reports whether name below the root is a Unix domain socket, as
// [Path.IsSocket] does.
func (r *Root) IsSocket(name *Path) bool {
	return checkFileMode(r.fsys, name, ModeSocket)
}

// ReadSymlinkTarget returns the target of the symbolic link name below the
// root, as [Path.ReadSymlinkTarget] does. It wraps [os.Root.Readlink]. The
// target is returned as it is, also one that leads outside the root.
//
// A name outside the root returns [ErrOutsideRoot], and the errors of
// Path.ReadSymlinkTarget apply.
func (r *Root) ReadSymlinkTarget(name *Path) (*Path, error) {
	return readSymlinkTarget(r.fsys, name)
}

// EqualsFS reports whether name and other point to the same file below the
// root, as [Path.EqualsFS] does.
func (r *Root) EqualsFS(name, other *Path) bool {
	return equalsFS(r.fsys, name, other)
}

// CreateFile creates an empty file name below the root, as [CreateFile] does.
// A name outside the root returns [ErrOutsideRoot], and the errors of
// CreateFile apply.
func (r *Root) CreateFile(name *Path) error {
	_, err := createFileWithOptions(r.fsys, name, DefaultFileOptions())
	return err
}

// CreateFileWithOptions creates an empty file name below the root with
// options, as [CreateFileWithOptions] does. FileOptions.CreateMode loses its
// special bits. A name outside the root returns [ErrOutsideRoot], and the
// errors of CreateFileWithOptions apply.
func (r *Root) CreateFileWithOptions(name *Path, options FileOptions) (bool, error) {
	return createFileWithOptions(r.fsys, name, options)
}

// MkDir creates the directory name below the root, as [MkDir] does. A name
// outside the root returns [ErrOutsideRoot], and the errors of MkDir apply.
func (r *Root) MkDir(name *Path) error {
	_, err := mkDirWithOptions(r.fsys, name, DefaultDirOptions())
	return err
}

// MkDirWithOptions creates the directory name below the root with options, as
// [MkDirWithOptions] does. DirOptions.CreateMode loses its special bits. A
// name outside the root returns [ErrOutsideRoot], and the errors of
// MkDirWithOptions apply.
func (r *Root) MkDirWithOptions(name *Path, options DirOptions) (bool, error) {
	return mkDirWithOptions(r.fsys, name, options)
}

// CreateSymlink creates a symbolic link symlinkName below the root that points
// to symlinkTarget, as [CreateSymlink] does. It wraps [os.Root.Symlink].
//
// symlinkTarget is relative to the directory of symlinkName and must stay
// inside the root. An absolute or Windows-anchored target, or one that leads
// above the root, returns [ErrOutsideRoot], and so does a symlinkName outside
// the root. The errors of CreateSymlink apply.
func (r *Root) CreateSymlink(symlinkTarget, symlinkName *Path) error {
	return createSymlink(r.fsys, symlinkTarget, symlinkName)
}

// Remove removes the file or empty directory name below the root, as [Remove]
// does. A name outside the root returns [ErrOutsideRoot], and the errors of
// Remove apply.
func (r *Root) Remove(name *Path) error {
	return removeWithOptions(r.fsys, name, DefaultRemoveOptions())
}

// RemoveAll removes the entry name below the root with its whole tree, as
// [RemoveAll] does. It wraps [os.Root.RemoveAll]. A name outside the root
// returns [ErrOutsideRoot], and the errors of RemoveAll apply.
func (r *Root) RemoveAll(name *Path) error {
	return removeWithOptions(r.fsys, name, RemoveOptions{MissingOk: true, Recursive: true})
}

// RemoveWithOptions removes the entry name below the root with options, as
// [RemoveWithOptions] does. A name outside the root returns [ErrOutsideRoot],
// and the errors of RemoveWithOptions apply.
func (r *Root) RemoveWithOptions(name *Path, options RemoveOptions) error {
	return removeWithOptions(r.fsys, name, options)
}

// SetMode sets the mode of name below the root, as [SetMode] does. It wraps
// [os.Root.Chmod]. A name outside the root returns [ErrOutsideRoot], and the
// errors of SetMode apply.
func (r *Root) SetMode(name *Path, mode FileMode) error {
	return setMode(r.fsys, name, mode)
}

// SetTimes sets the access and modification times of name below the root, as
// [SetTimes] does. It wraps [os.Root.Chtimes]. A name outside the root returns
// [ErrOutsideRoot], and the errors of SetTimes apply.
func (r *Root) SetTimes(name *Path, accessTime, modTime time.Time) error {
	return setTimes(r.fsys, name, accessTime, modTime)
}

// Copy copies the entry source below the root to destination below the root,
// as [Copy] does. A relative symlink target is rebased against the root, and a
// symlink whose target leads outside the root returns [ErrOutsideRoot].
// Created entries lose the special bits of their mode.
//
// A name outside the root returns ErrOutsideRoot, and the errors of Copy
// apply.
func (r *Root) Copy(source, destination *Path) error {
	return copyEntry(r.fsys, source, destination)
}

// Move moves the entry source below the root to destination below the root,
// as [Move] does. A symlink whose target leads outside the root returns
// [ErrOutsideRoot]. A name outside the root returns ErrOutsideRoot, and the
// errors of Move apply.
func (r *Root) Move(source, destination *Path) error {
	return move(r.fsys, source, destination)
}

// Rename moves the entry source below the root to name in the same directory,
// as [Rename] does. The errors of [Root.Move] apply.
func (r *Root) Rename(source *Path, name string) error {
	return move(r.fsys, source, source.Parent().JoinStrings(name))
}

// Walk calls walkFunc for every entry of the directory dir below the root, as
// [Path.Walk] does. walkFunc receives the names of the entries below the root.
// A name outside the root returns [ErrOutsideRoot], and the errors of
// Path.Walk apply.
func (r *Root) Walk(dir *Path, walkFunc WalkFunc) error {
	return walk(context.Background(), r.fsys, dir, walkFunc)
}

// WalkContext calls walkFunc for every entry of the directory dir below the
// root, as [Path.WalkContext] does. The errors of [Root.Walk] apply.
func (r *Root) WalkContext(ctx context.Context, dir *Path, walkFunc WalkFunc) error {
	return walk(ctx, r.fsys, dir, walkFunc)
}

// WalkSeq returns an iterator over the entries of the directory dir below the
// root, as [Path.WalkSeq] does. The errors of [Root.Walk] apply.
func (r *Root) WalkSeq(dir *Path) iter.Seq2[*Path, error] {
	return walkSeq(context.Background(), r.fsys, dir)
}

// WalkSeqContext returns an iterator over the entries of the directory dir
// below the root, as [Path.WalkSeqContext] does. The errors of [Root.Walk]
// apply.
func (r *Root) WalkSeqContext(ctx context.Context, dir *Path) iter.Seq2[*Path, error] {
	return walkSeq(ctx, r.fsys, dir)
}

// WalkR calls walkFunc for every entry below the directory dir below the root,
// recursively, as [Path.WalkR] does. walkFunc receives the names of the
// entries below the root. A name outside the root returns [ErrOutsideRoot],
// and the errors of Path.WalkR apply.
func (r *Root) WalkR(dir *Path, walkFunc WalkRFunc) error {
	return r.WalkRContext(context.Background(), dir, walkFunc)
}

// WalkRContext calls walkFunc for every entry below the directory dir below
// the root, as [Path.WalkRContext] does. The errors of [Root.WalkR] apply.
func (r *Root) WalkRContext(ctx context.Context, dir *Path, walkFunc WalkRFunc) error {
	return walkRContext(ctx, r.fsys, dir, walkRFuncAdapter(walkFunc))
}

// Glob returns the entries below the directory dir below the root that match
// pattern, as [Path.Glob] does. The entries are names below the root. The
// errors of [Root.GlobWithOptions] apply.
func (r *Root) Glob(dir *Path, pattern string) ([]*Path, error) {
	return r.GlobWithOptionsContext(context.Background(), dir, pattern, DefaultGlobOptions())
}

// GlobContext returns the entries below the directory dir below the root that
// match pattern, as [Path.GlobContext] does. The errors of
// [Root.GlobWithOptions] apply.
func (r *Root) GlobContext(ctx context.Context, dir *Path, pattern string) ([]*Path, error) {
	return r.GlobWithOptionsContext(ctx, dir, pattern, DefaultGlobOptions())
}

// GlobWithOptions returns the entries below the directory dir below the root
// that match pattern, as [Path.GlobWithOptions] does. The entries are names
// below the root, and GlobOptions.FilterFunc receives them as well. A name
// outside the root returns [ErrOutsideRoot], and the errors of
// Path.GlobWithOptions apply.
func (r *Root) GlobWithOptions(dir *Path, pattern string, options GlobOptions) ([]*Path, error) {
	return r.GlobWithOptionsContext(context.Background(), dir, pattern, options)
}

// GlobWithOptionsContext returns the entries below the directory dir below the
// root that match pattern, as [Path.GlobWithOptionsContext] does. The errors
// of [Root.GlobWithOptions] apply.
func (r *Root) GlobWithOptionsContext(
	ctx context.Context, dir *Path, pattern string, options GlobOptions,
) ([]*Path, error) {
	return collectPaths(globSeq(ctx, r.fsys, dir, pattern, options))
}

// GlobSeq returns an iterator over the entries below the directory dir below
// the root that match pattern, as [Path.GlobSeq] does. The errors of
// [Root.GlobWithOptions] apply.
func (r *Root) GlobSeq(dir *Path, pattern string) iter.Seq2[*Path, error] {
	return globSeq(context.Background(), r.fsys, dir, pattern, DefaultGlobOptions())
}

// GlobSeqContext returns an iterator over the entries below the directory dir
// below the root that match pattern, as [Path.GlobSeqContext] does. The errors
// of [Root.GlobWithOptions] apply.
func (r *Root) GlobSeqContext(ctx context.Context, dir *Path, pattern string) iter.Seq2[*Path, error] {
	return globSeq(ctx, r.fsys, dir, pattern, DefaultGlobOptions())
}

// GlobSeqWithOptions returns an iterator over the entries below the directory
// dir below the root that match pattern, as [Path.GlobSeqWithOptions] does.
// The errors of [Root.GlobWithOptions] apply.
func (r *Root) GlobSeqWithOptions(dir *Path, pattern string, options GlobOptions) iter.Seq2[*Path, error] {
	return globSeq(context.Background(), r.fsys, dir, pattern, options)
}

// GlobSeqWithOptionsContext returns an iterator over the entries below the
// directory dir below the root that match pattern, as
// [Path.GlobSeqWithOptionsContext] does. The errors of [Root.GlobWithOptions]
// apply.
func (r *Root) GlobSeqWithOptionsContext(
	ctx context.Context, dir *Path, pattern string, options GlobOptions,
) iter.Seq2[*Path, error] {
	return globSeq(ctx, r.fsys, dir, pattern, options)
}

// HasGlobMatchE reports whether an entry below the directory dir below the
// root matches pattern, as [Path.HasGlobMatchE] does. The errors of
// [Root.GlobWithOptions] apply.
func (r *Root) HasGlobMatchE(dir *Path, pattern string) (bool, error) {
	return hasGlobMatchE(r.fsys, dir, pattern)
}

// HasGlobMatch reports whether an entry below the directory dir below the root
// matches pattern, as [Path.HasGlobMatch] does. It returns false on an error.
func (r *Root) HasGlobMatch(dir *Path, pattern string) bool {
	return hasGlobMatch(r.fsys, dir, pattern)
}

// List returns the entries of the directory dir below the root, as [Path.List]
// does. The entries are names below the root. The errors of
// [Root.GlobWithOptions] apply.
func (r *Root) List(dir *Path, options ListOptions) ([]*Path, error) {
	return list(r.fsys, dir, options)
}

// ListFiles returns the files of the directory dir below the root, as
// [Path.ListFiles] does. The errors of [Root.GlobWithOptions] apply.
func (r *Root) ListFiles(dir *Path, recursive bool) ([]*Path, error) {
	return list(r.fsys, dir, filteredListOptions(GlobOptionFilterFiles, recursive))
}

// ListDirs returns the directories of the directory dir below the root, as
// [Path.ListDirs] does. The errors of [Root.GlobWithOptions] apply.
func (r *Root) ListDirs(dir *Path, recursive bool) ([]*Path, error) {
	return list(r.fsys, dir, filteredListOptions(GlobOptionFilterDirectories, recursive))
}
