// root_fs.go holds the filesystem operations of Root. They inspect, create,
// and remove entries and links, set modes, times, and owners, copy, move,
// walk, and glob.

package pathlib

import (
	"context"
	"io/fs"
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
// target is returned unchanged, also if it leads outside the root. [Root.Rel]
// converts an absolute target inside the directory to a name below the root.
//
// A name outside the root returns [ErrOutsideRoot], and the errors of
// Path.ReadSymlinkTarget apply.
func (r *Root) ReadSymlinkTarget(name *Path) (*Path, error) {
	return readSymlinkTarget(r.fsys, name)
}

// Resolve returns name with all symlinks resolved, as [Path.Resolve] does. The
// result is a name relative to the root without symlinks, and "." is the
// directory of the root. The symlinks are read through the root. The result can
// be outdated when it is used.
//
// A missing name returns [ErrNotExist]. A name outside the root returns
// [ErrOutsideRoot], and so does a symlink whose target is absolute,
// Windows-anchored, or above the root. This includes an absolute target inside
// the directory, because os.Root follows no absolute symlink. More symlinks
// than Linux follows return [ErrResolve]. A name that cannot be checked returns
// [ErrStat], [ErrReadSymlink], or [ErrPermissionDenied], and a closed root
// returns [ErrRootClosed].
func (r *Root) Resolve(name *Path) (*Path, error) {
	return resolve(r.fsys, name)
}

// EqualsFS reports whether name and other point to the same file below the
// root, as [Path.EqualsFS] does.
func (r *Root) EqualsFS(name, other *Path) bool {
	return equalsFS(r.fsys, name, other)
}

// IsOnCaseSensitiveFS reports whether the filesystem at name below the root is
// case-sensitive, as [Path.IsOnCaseSensitiveFS] does. If the base name of name
// has no letter, it creates and removes a temporary file in the same directory.
//
// A name outside the root, a missing name, a name that cannot be checked, a
// failed creation of the temporary file, and a closed root report false.
func (r *Root) IsOnCaseSensitiveFS(name *Path) bool {
	return isOnCaseSensitiveFS(r.fsys, name)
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
// special bits. FileOptions.Owner sets the owner of a created file through the
// root.
//
// A name outside the root returns [ErrOutsideRoot], and the errors of
// CreateFileWithOptions apply.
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
// [MkDirWithOptions] does. DirOptions.CreateMode loses its special bits.
// DirOptions.Owner sets the owner of the created directories through the root.
//
// A name outside the root returns [ErrOutsideRoot], and the errors of
// MkDirWithOptions apply.
func (r *Root) MkDirWithOptions(name *Path, options DirOptions) (bool, error) {
	return mkDirWithOptions(r.fsys, name, options)
}

// CreateSymlink creates a symbolic link symlinkName below the root that points
// to symlinkTarget, as [CreateSymlink] does. It wraps [os.Root.Symlink].
//
// A relative symlinkTarget is relative to the directory of symlinkName and must
// stay inside the root. os.Root follows no absolute symlink, so an absolute
// symlinkTarget inside the directory of the root is stored as a path relative
// to the directory of symlinkName. It is compared lexically with [Root.Path],
// made absolute with the working directory.
//
// A Windows-anchored target, an absolute target outside the directory, and a
// relative target that leads above the root return [ErrOutsideRoot], and so
// does a symlinkName outside the root. The errors of CreateSymlink apply.
func (r *Root) CreateSymlink(symlinkTarget, symlinkName *Path) error {
	return createSymlink(r.fsys, symlinkTarget, symlinkName)
}

// SymlinkTo creates a symbolic link linkName below the root that points to name
// below the root, as [Path.SymlinkTo] does. The symlink stores the path from
// the directory of linkName to name.
//
// A missing name returns [ErrNotExist]. The errors of [Root.CreateSymlink]
// apply.
func (r *Root) SymlinkTo(name, linkName *Path) error {
	scopedName, err := r.fsys.boundary.Join(name)
	if err != nil {
		return err
	}

	scopedLink, err := r.fsys.boundary.Join(linkName)
	if err != nil {
		return err
	}

	if !exists(r.fsys, scopedName) {
		return wrapErr(ErrNotExist, fs.ErrNotExist, *name)
	}

	target, err := r.fsys.relativePath(scopedLink.Parent(), scopedName)
	if err != nil {
		return err
	}

	return createSymlink(r.fsys, target, scopedLink)
}

// CreateHardLink creates a hard link linkName below the root to the file target
// below the root, as [CreateHardLink] does. It wraps [os.Root.Link]. If target
// is a symlink, it is resolved through the root, as [Root.Resolve] does, and
// linkName links the file it points to.
//
// A name outside the root, and a symlink target that leads outside it, return
// [ErrOutsideRoot]. The errors of CreateHardLink and Root.Resolve apply.
func (r *Root) CreateHardLink(target, linkName *Path) error {
	return createHardLink(r.fsys, target, linkName)
}

// HardLinkTo creates a hard link linkName below the root to the file name below
// the root, as [Root.CreateHardLink] does. The errors of Root.CreateHardLink
// apply.
func (r *Root) HardLinkTo(name, linkName *Path) error {
	return r.CreateHardLink(name, linkName)
}

// Remove removes the file or empty directory name below the root, as [Remove]
// does. A name outside the root returns [ErrOutsideRoot], and the errors of
// Remove apply.
func (r *Root) Remove(name *Path) error {
	return removeWithOptions(r.fsys, name, DefaultRemoveOptions())
}

// RemoveAll removes the entry name below the root and everything below it, as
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

// SetMode sets the mode of name below the root, as [SetMode] does, and follows
// symlinks below the root on every platform.
//
// A name outside the root returns [ErrOutsideRoot], and on Windows so does a
// symlink that leads outside it. More than 40 symlinks in a row return
// [ErrResolve] on Windows. The errors of SetMode apply.
//
// Root.SetMode wraps [os.Root.Chmod], which changes a symlink itself on
// Windows as os.Chmod does. It resolves the symlinks as SetMode does, through
// the root.
func (r *Root) SetMode(name *Path, mode FileMode) error {
	return setMode(r.fsys, name, mode)
}

// SetTimes sets the access and modification times of name below the root, as
// [SetTimes] does. It wraps [os.Root.Chtimes]. A name outside the root returns
// [ErrOutsideRoot], and the errors of SetTimes apply.
func (r *Root) SetTimes(name *Path, accessTime, modTime time.Time) error {
	return setTimes(r.fsys, name, accessTime, modTime)
}

// SetOwner sets the user and group IDs of name below the root to owner, as
// [SetOwner] does. It wraps [os.Root.Chown] and follows symlinks. A name
// outside the root returns [ErrOutsideRoot], and the errors of SetOwner apply.
func (r *Root) SetOwner(name *Path, owner Owner) error {
	return setOwner(r.fsys, name, owner, DefaultOwnerOptions())
}

// SetOwnerWithOptions sets the user and group IDs of name below the root to
// owner with options, as [SetOwnerWithOptions] does. With
// OwnerOptions.NoFollowSymlink, it wraps [os.Root.Lchown] and changes a
// symlink itself. The errors of [Root.SetOwner] apply.
func (r *Root) SetOwnerWithOptions(name *Path, owner Owner, options OwnerOptions) error {
	return setOwner(r.fsys, name, owner, options)
}

// SetUser sets the user ID of name below the root to uid and keeps its group
// ID, as [SetUser] does. It wraps [os.Root.Chown] and follows symlinks. A name
// outside the root returns [ErrOutsideRoot], and the errors of SetUser apply.
func (r *Root) SetUser(name *Path, uid int) error {
	return setUser(r.fsys, name, uid, DefaultOwnerOptions())
}

// SetUserWithOptions sets the user ID of name below the root to uid with
// options, as [SetUserWithOptions] does. With OwnerOptions.NoFollowSymlink,
// it wraps [os.Root.Lchown] and changes a symlink itself. The errors of
// [Root.SetUser] apply.
func (r *Root) SetUserWithOptions(name *Path, uid int, options OwnerOptions) error {
	return setUser(r.fsys, name, uid, options)
}

// SetGroup sets the group ID of name below the root to gid and keeps its user
// ID, as [SetGroup] does. It wraps [os.Root.Chown] and follows symlinks. A
// name outside the root returns [ErrOutsideRoot], and the errors of SetGroup
// apply.
func (r *Root) SetGroup(name *Path, gid int) error {
	return setGroup(r.fsys, name, gid, DefaultOwnerOptions())
}

// SetGroupWithOptions sets the group ID of name below the root to gid with
// options, as [SetGroupWithOptions] does. With OwnerOptions.NoFollowSymlink,
// it wraps [os.Root.Lchown] and changes a symlink itself. The errors of
// [Root.SetGroup] apply.
func (r *Root) SetGroupWithOptions(name *Path, gid int, options OwnerOptions) error {
	return setGroup(r.fsys, name, gid, options)
}

// Copy copies the entry source below the root to destination below the root, as
// [Copy] does. A relative symlink target is rebased, so the copy points to the
// same entry. A symlink target outside the root returns [ErrOutsideRoot]. An
// absolute target inside the directory is stored as a relative one, as
// [Root.CreateSymlink] stores it. Created entries lose the special bits of
// their mode.
//
// A name outside the root returns ErrOutsideRoot, and the errors of Copy apply.
func (r *Root) Copy(source, destination *Path) error {
	return copyEntry(r.fsys, source, destination, DefaultCopyOptions())
}

// CopyWithOptions copies the entry source below the root to destination below
// the root with options, as [CopyWithOptions] does. CopyOptions.PreserveOwner
// sets the owners through the root.
//
// The errors of [Root.Copy] and CopyWithOptions apply.
func (r *Root) CopyWithOptions(source, destination *Path, options CopyOptions) error {
	return copyEntry(r.fsys, source, destination, options)
}

// CopyFromFS copies the file system fsys into the directory destination below
// the root, as [CopyFromFS] does. Created entries lose the special bits of
// their mode. A symlink in fsys with a target outside the root returns
// [ErrOutsideRoot], as [Root.CreateSymlink] does, and the copy stops there.
//
// A name outside the root returns ErrOutsideRoot, and the errors of CopyFromFS
// apply.
func (r *Root) CopyFromFS(fsys fs.FS, destination *Path) error {
	return copyFromFS(r.fsys, fsys, destination)
}

// Move moves the entry source below the root to destination below the root,
// as [Move] does. A symlink whose target leads outside the root returns
// [ErrOutsideRoot]. A name outside the root returns ErrOutsideRoot, and the
// errors of Move apply.
func (r *Root) Move(source, destination *Path) error {
	return move(r.fsys, source, destination, DefaultMoveOptions())
}

// MoveWithOptions moves the entry source below the root to destination below
// the root with options, as [MoveWithOptions] does. MoveOptions.PreserveOwner
// sets the owners through the root.
//
// The errors of [Root.Move] and MoveWithOptions apply.
func (r *Root) MoveWithOptions(source, destination *Path, options MoveOptions) error {
	return move(r.fsys, source, destination, options)
}

// Rename renames the entry source below the root to name in the same directory,
// as [Rename] does. The errors of [Root.Move] apply.
func (r *Root) Rename(source *Path, name string) error {
	return move(r.fsys, source, source.Parent().JoinStrings(name), DefaultMoveOptions())
}

// Walk calls walkFunc for every entry of dir, a directory below the root, as
// [Path.Walk] does. walkFunc receives names relative to the root. A name
// outside the root returns [ErrOutsideRoot], and the errors of Path.Walk apply.
func (r *Root) Walk(dir *Path, walkFunc WalkFunc) error {
	return walk(context.Background(), r.fsys, dir, walkFunc)
}

// WalkContext calls walkFunc for every entry of dir, a directory below the
// root, as [Path.WalkContext] does. The errors of [Root.Walk] apply.
func (r *Root) WalkContext(ctx context.Context, dir *Path, walkFunc WalkFunc) error {
	return walk(ctx, r.fsys, dir, walkFunc)
}

// WalkSeq returns an iterator over the entries of dir, a directory below the
// root, as [Path.WalkSeq] does. The errors of [Root.Walk] apply.
func (r *Root) WalkSeq(dir *Path) iter.Seq2[*Path, error] {
	return walkSeq(context.Background(), r.fsys, dir)
}

// WalkSeqContext returns an iterator over the entries of dir, a directory below
// the root, as [Path.WalkSeqContext] does. The errors of [Root.Walk] apply.
func (r *Root) WalkSeqContext(ctx context.Context, dir *Path) iter.Seq2[*Path, error] {
	return walkSeq(ctx, r.fsys, dir)
}

// WalkR calls walkFunc for every entry below dir, a directory below the root,
// recursively, as [Path.WalkR] does. walkFunc receives names relative to the
// root. A name outside the root returns [ErrOutsideRoot], and the errors of
// Path.WalkR apply.
func (r *Root) WalkR(dir *Path, walkFunc WalkRFunc) error {
	return r.WalkRContext(context.Background(), dir, walkFunc)
}

// WalkRContext calls walkFunc for every entry below dir, a directory below the
// root, recursively, as [Path.WalkRContext] does. The errors of [Root.WalkR]
// apply.
func (r *Root) WalkRContext(ctx context.Context, dir *Path, walkFunc WalkRFunc) error {
	return walkRContext(ctx, r.fsys, dir, walkRFuncAdapter(walkFunc))
}

// Glob returns the entries below dir that match pattern, as [Path.Glob] does.
// dir and the entries are names relative to the root. The errors of
// [Root.GlobWithOptions] apply.
func (r *Root) Glob(dir *Path, pattern string) ([]*Path, error) {
	return r.GlobWithOptionsContext(context.Background(), dir, pattern, DefaultGlobOptions())
}

// GlobContext returns the entries below dir that match pattern, as
// [Path.GlobContext] does. dir and the entries are names relative to the root.
// The errors of [Root.GlobWithOptions] apply.
func (r *Root) GlobContext(ctx context.Context, dir *Path, pattern string) ([]*Path, error) {
	return r.GlobWithOptionsContext(ctx, dir, pattern, DefaultGlobOptions())
}

// GlobWithOptions returns the entries below dir that match pattern, as
// [Path.GlobWithOptions] does. dir and the entries are names relative to the
// root, and GlobOptions.FilterFunc receives these names. A name outside the
// root returns [ErrOutsideRoot], and the errors of Path.GlobWithOptions apply.
func (r *Root) GlobWithOptions(dir *Path, pattern string, options GlobOptions) ([]*Path, error) {
	return r.GlobWithOptionsContext(context.Background(), dir, pattern, options)
}

// GlobWithOptionsContext returns the entries below dir that match pattern, as
// [Path.GlobWithOptionsContext] does. dir and the entries are names relative to
// the root. The errors of [Root.GlobWithOptions] apply.
func (r *Root) GlobWithOptionsContext(
	ctx context.Context, dir *Path, pattern string, options GlobOptions,
) ([]*Path, error) {
	return collectPaths(globSeq(ctx, r.fsys, dir, pattern, options))
}

// GlobSeq returns an iterator over the entries below dir that match pattern, as
// [Path.GlobSeq] does. dir and the entries are names relative to the root. The
// errors of [Root.GlobWithOptions] apply.
func (r *Root) GlobSeq(dir *Path, pattern string) iter.Seq2[*Path, error] {
	return globSeq(context.Background(), r.fsys, dir, pattern, DefaultGlobOptions())
}

// GlobSeqContext returns an iterator over the entries below dir that match
// pattern, as [Path.GlobSeqContext] does. dir and the entries are names
// relative to the root. The errors of [Root.GlobWithOptions] apply.
func (r *Root) GlobSeqContext(ctx context.Context, dir *Path, pattern string) iter.Seq2[*Path, error] {
	return globSeq(ctx, r.fsys, dir, pattern, DefaultGlobOptions())
}

// GlobSeqWithOptions returns an iterator over the entries below dir that match
// pattern, as [Path.GlobSeqWithOptions] does. dir and the entries are names
// relative to the root. The errors of [Root.GlobWithOptions] apply.
func (r *Root) GlobSeqWithOptions(dir *Path, pattern string, options GlobOptions) iter.Seq2[*Path, error] {
	return globSeq(context.Background(), r.fsys, dir, pattern, options)
}

// GlobSeqWithOptionsContext returns an iterator over the entries below dir that
// match pattern, as [Path.GlobSeqWithOptionsContext] does. dir and the entries
// are names relative to the root. The errors of [Root.GlobWithOptions] apply.
func (r *Root) GlobSeqWithOptionsContext(
	ctx context.Context, dir *Path, pattern string, options GlobOptions,
) iter.Seq2[*Path, error] {
	return globSeq(ctx, r.fsys, dir, pattern, options)
}

// HasGlobMatchE reports whether an entry below dir matches pattern, as
// [Path.HasGlobMatchE] does. dir and the entries are names relative to the
// root. The errors of [Root.GlobWithOptions] apply.
func (r *Root) HasGlobMatchE(dir *Path, pattern string) (bool, error) {
	return hasGlobMatchE(r.fsys, dir, pattern)
}

// HasGlobMatch reports whether an entry below dir matches pattern, as
// [Path.HasGlobMatch] does. dir is a name relative to the root. It returns
// false on an error.
func (r *Root) HasGlobMatch(dir *Path, pattern string) bool {
	return hasGlobMatch(r.fsys, dir, pattern)
}

// List returns the entries of dir, a directory below the root, as [Path.List]
// does. The entries are names relative to the root. The errors of
// [Root.GlobWithOptions] apply.
func (r *Root) List(dir *Path, options ListOptions) ([]*Path, error) {
	return list(r.fsys, dir, options)
}

// ListFiles returns the files of dir, a directory below the root, as
// [Path.ListFiles] does. The errors of [Root.GlobWithOptions] apply.
func (r *Root) ListFiles(dir *Path, recursive bool) ([]*Path, error) {
	return list(r.fsys, dir, filteredListOptions(GlobOptionFilterFiles, recursive))
}

// ListDirs returns the directories of dir, a directory below the root, as
// [Path.ListDirs] does. The errors of [Root.GlobWithOptions] apply.
func (r *Root) ListDirs(dir *Path, recursive bool) ([]*Path, error) {
	return list(r.fsys, dir, filteredListOptions(GlobOptionFilterDirectories, recursive))
}
