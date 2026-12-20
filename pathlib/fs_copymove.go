// fs_copymove.go holds the copying, moving, and renaming of files and
// directory trees.

package pathlib

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// copyFromFSFileMode is the mode of a file copyFromFS creates, before the
// execute bits of the source are added, as in os.CopyFS.
const copyFromFSFileMode FileMode = 0o666

// CopyOptions configures a copy. The zero value copies as [Copy] does.
type CopyOptions struct {
	// PreserveOwner gives every created entry the user and group IDs of its
	// source. A file gets them on the open file before its content is
	// copied, and a symlink gets them itself. An existing destination
	// directory keeps its owner. Every check runs before the first entry is
	// created, and an entry whose owner the operating system refuses is
	// removed again. The supported platforms and the errors of setting an
	// owner are described in the doc of Owner.
	PreserveOwner bool
}

// MoveOptions configures a move. The zero value moves as [Move] does.
type MoveOptions struct {
	// PreserveOwner gives the entries a move creates anew the user and group
	// IDs of their source, as PreserveOwner of CopyOptions does. These are a
	// symlink, which is created anew with its target, and the entries copied
	// where the filesystem cannot give the new name, such as across
	// filesystems. A renamed directory and a hard linked file keep their
	// owner without it.
	//
	// A move that creates no entry anew ignores it, also on a platform without
	// owners. The supported platforms and the errors of setting an owner are
	// described in the doc of Owner.
	PreserveOwner bool
}

// DefaultCopyOptions returns the options [Copy] uses. Created entries get the
// owner the operating system gives them.
func DefaultCopyOptions() CopyOptions {
	return CopyOptions{
		PreserveOwner: false,
	}
}

// DefaultMoveOptions returns the options [Move] uses. Entries the move creates
// anew get the owner the operating system gives them.
func DefaultMoveOptions() MoveOptions {
	return MoveOptions{
		PreserveOwner: false,
	}
}

// Copy copies the entry at source to destination. A directory is copied with
// its whole tree, and every other entry as it is. A symlink is copied as a
// symlink, and this includes a broken symlink. A relative symlink target is
// rebased, so the copy points to the same path.
//
// The parent directory of destination must exist. A copied directory needs a
// missing or empty destination directory. A copied file is closed without
// (*os.File).Sync, so a crash can lose its content.
//
// A missing source returns [ErrNotExist], and a missing parent directory of
// destination returns [ErrParentNotExist]. An existing destination returns a
// kind below [ErrExist], or [ErrNotEmptyDir] for a directory with entries. A
// destination of an incompatible type returns [ErrTypeMismatch], and a source
// of a type that cannot be copied returns [ErrUnsupportedType]. Denied access
// returns [ErrPermissionDenied]. Any other failure of the operating system
// returns [ErrStat], [ErrOpen], [ErrReadDir], [ErrCreate], [ErrCopy], or
// [ErrReadSymlink].
//
// Rebasing a symlink target resolves relative paths against the working
// directory and returns [ErrLookup] if it cannot be determined. On Windows, a
// source and destination on different volumes return [ErrAnchorMismatch].
func Copy(source, destination *Path) error {
	return copyEntry(hostFS{}, source, destination, DefaultCopyOptions())
}

// CopyWithOptions copies the entry at source to destination with options, as
// [Copy] does.
//
// CopyOptions.PreserveOwner gives every created entry the owner of its source.
// The supported platforms and the errors of setting an owner are described by
// [Owner].
//
// The errors of Copy apply.
func CopyWithOptions(source, destination *Path, options CopyOptions) error {
	return copyEntry(hostFS{}, source, destination, options)
}

// Move moves the entry at source to destination. A symlink is moved as a
// symlink, this includes a broken symlink.
//
// Move never replaces an entry at destination, also not one created after its
// check. A directory is renamed with [os.Rename], which replaces at most an
// empty directory. A file gets its new name as a hard link with [os.Link], and
// a symlink is created anew with the same target. Both fail for an existing
// destination, and source is removed afterwards. Where this fails for another
// reason, such as across filesystems, the entry is copied and removed. A
// symlink that cannot be created, such as on Windows without the privilege, is
// renamed instead.
//
// The parent directory of destination must exist. destination must not
// exist, unless source is a directory and destination an empty directory. A
// broken symlink at destination exists too.
//
// A missing source returns [ErrNotExist], and an existing destination returns
// [ErrExist]. Denied access returns [ErrPermissionDenied], and any other
// failure to check a path returns [ErrStat]. A failed read of a symlink
// returns [ErrReadSymlink]. The errors of [Copy], [Remove], and [RemoveAll]
// apply.
func Move(source, destination *Path) error {
	return move(hostFS{}, source, destination, DefaultMoveOptions())
}

// MoveWithOptions moves the entry at source to destination with options, as
// [Move] does.
//
// MoveOptions.PreserveOwner gives the entries the move creates anew, a symlink
// and the entries it copies, the owner of their source. The supported
// platforms and the errors of setting an owner are described by [Owner].
//
// The errors of Move apply.
func MoveWithOptions(source, destination *Path, options MoveOptions) error {
	return move(hostFS{}, source, destination, options)
}

// Rename moves the entry at source to name in the same directory, as [Move]
// does. The errors of Move apply.
func Rename(source *Path, name string) error {
	return move(hostFS{}, source, source.Parent().JoinStrings(name), DefaultMoveOptions())
}

// CopyFromFS copies the file system fsys into the directory destination, as
// [os.CopyFS] does. fsys can be any [fs.FS], such as an [embed.FS], the
// [zip.Reader] of an archive, or the file system of [Path.FS].
//
// The parent directory of destination must exist. destination must be missing
// or an empty directory, as for a directory copied by [Copy], and a symlink to
// a directory is followed. Each name of fsys becomes a path below destination
// with [filepath.Localize], so a name that cannot be represented on the
// platform fails the copy.
//
// Files are created with mode 0o666 and the execute bits of their source, and
// directories with mode 0o777, before the umask. Modification times are not
// kept. A symlink is copied as a symlink with its target unchanged, also a
// target that leads outside destination, if fsys implements [fs.ReadLinkFS].
// Otherwise a symlink fails the copy. The copy stops at the first error and
// leaves the entries copied until then. A copied file is closed without
// (*os.File).Sync, so a crash can lose its content.
//
// A missing parent directory of destination returns [ErrParentNotExist]. An
// existing non-directory returns [ErrNotDir], a directory with entries returns
// [ErrNotEmptyDir], and any other existing entry returns [ErrExist]. Denied
// access returns [ErrPermissionDenied]. Any other failure to check destination
// returns [ErrStat], [ErrOpen], or [ErrReadDir], and any other failure of the
// copy returns [ErrNotExist], [ErrExist], or [ErrCopy]. The underlying error
// of a failed copy names the entry it concerns.
func CopyFromFS(fsys fs.FS, destination *Path) error {
	return copyFromFS(hostFS{}, fsys, destination)
}

// copyFromFS copies the file system source into the directory destination in
// fsys, as [CopyFromFS] does.
func copyFromFS(fsys fileSystem, source fs.FS, destination *Path) error {
	err := requireParent(fsys, destination)
	if err != nil {
		return err
	}

	err = requireCopyFromFSDestination(fsys, destination)
	if err != nil {
		return err
	}

	err = fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		return copyFromFSEntry(fsys, source, name, entry, destination)
	})
	if err != nil {
		return osErr(ErrCopy, err, *destination)
	}

	return nil
}

// copyFromFSEntry copies the entry name of source to the same name below
// destination in fsys, as [os.CopyFS] does. It creates a directory with its
// parents, a symlink with the same target, and a file with mode 0o666 plus the
// execute bits of the source. Any other type returns [fs.ErrInvalid].
func copyFromFSEntry(fsys fileSystem, source fs.FS, name string, entry fs.DirEntry, destination *Path) error {
	localName, err := filepath.Localize(name)
	if err != nil {
		return err
	}
	path := destination.Join(NewPath(localName))

	// The default case fails every other type, as os.CopyFS fails it.
	switch entry.Type() { //nolint:exhaustive
	case fs.ModeDir:
		return fsys.mkdirAll(path, ModePerm)
	case fs.ModeSymlink:
		target, err := fs.ReadLink(source, name)
		if err != nil {
			return err
		}
		return fsys.symlink(target, path)
	case 0:
		return copyFromFSFile(fsys, source, name, path)
	default:
		return &fs.PathError{Op: "CopyFS", Path: name, Err: fs.ErrInvalid}
	}
}

// copyFromFSFile copies the file name of source to the new file path in fsys,
// as [os.CopyFS] copies it.
func copyFromFSFile(fsys fileSystem, source fs.FS, name string, path *Path) error {
	reader, err := source.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()

	info, err := reader.Stat()
	if err != nil {
		return err
	}

	writer, err := fsys.openFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, copyFromFSFileMode|info.Mode()&ModePerm)
	if err != nil {
		return err
	}

	_, err = io.Copy(writer, reader)
	if err != nil {
		_ = writer.Close()
		return &fs.PathError{Op: "Copy", Path: path.String(), Err: err}
	}

	return writer.Close()
}

// copyEntry copies the entry at source in fsys to destination with options, as
// [CopyWithOptions] does.
func copyEntry(fsys fileSystem, source, destination *Path, options CopyOptions) error {
	sourceExists, err := lexists(fsys, source)
	if err != nil {
		return err
	}
	if !sourceExists {
		return wrapErr(ErrNotExist, fs.ErrNotExist, *source)
	}

	err = requireParent(fsys, destination)
	if err != nil {
		return err
	}

	switch {
	// IsFile and IsDir follow symlinks, so symlinks are checked first.
	case isSymlink(fsys, source):
		return copySymlink(fsys, source, destination, options)
	case isFile(fsys, source):
		return copyFile(fsys, source, destination, options)
	case isDir(fsys, source):
		return copyDir(fsys, source, destination, options)
	default:
		return pathErr(ErrUnsupportedType, *source)
	}
}

// move moves the entry at source in fsys to destination with options, as
// [MoveWithOptions] does.
func move(fsys fileSystem, source, destination *Path, options MoveOptions) error {
	sourceInfo, err := fsys.lstat(source)
	if err != nil {
		return osErr(ErrStat, err, *source)
	}

	if !sourceInfo.IsDir() || !isEmptyDir(fsys, destination) {
		destinationExists, err := lexists(fsys, destination)
		if err != nil {
			return err
		}
		if destinationExists {
			return wrapErr(ErrExist, fs.ErrExist, *destination)
		}
	}

	moved, err := moveInPlace(fsys, source, destination, sourceInfo, options)
	if moved || err != nil {
		return err
	}

	err = copyEntry(fsys, source, destination, CopyOptions(options))
	if err != nil {
		return err
	}

	return removeWithOptions(fsys, source, RemoveOptions{MissingOk: true, Recursive: true})
}

// moveInPlace gives the entry at source the name destination without copying
// it. A directory is renamed, and every other entry is moved by moveEntry with
// options. It reports false with a nil error where the entry has to be copied,
// such as across filesystems.
func moveInPlace(
	fsys fileSystem, source, destination *Path, sourceInfo fs.FileInfo, options MoveOptions,
) (bool, error) {
	if sourceInfo.IsDir() {
		err := fsys.rename(source, destination)
		return err == nil, nil
	}

	return moveEntry(fsys, source, destination, sourceInfo, options)
}

// moveEntry gives the entry at source, which is no directory, the name
// destination without replacing an entry there, and removes source. A symlink
// is created anew by recreateSymlink with options, and every other entry is
// hard linked, since a hard link of a symlink follows it on some systems. An
// existing destination returns [ErrExist]. moveEntry reports false with a nil
// error where the filesystem cannot give the name, such as across filesystems,
// so the caller copies the entry. A symlink that cannot be created is renamed
// instead.
func moveEntry(fsys fileSystem, source, destination *Path, sourceInfo fs.FileInfo, options MoveOptions) (bool, error) {
	var err error
	sourceIsSymlink := sourceInfo.Mode()&fs.ModeSymlink != 0
	if sourceIsSymlink {
		err = recreateSymlink(fsys, source, destination, sourceInfo, options)
	} else {
		err = fsys.link(source, destination)
	}

	switch {
	case err == nil:
		err = removeMovedSource(fsys, source, destination, sourceInfo)
		return err == nil, err
	case errors.Is(err, ErrPathlib):
		// The fileSystem rejected the name, such as a symlink target outside
		// a Root, or the symlink could not be read or get its owner. A rename
		// would move the entry anyway.
		return false, err
	case errors.Is(err, fs.ErrExist):
		return false, osErr(ErrCreate, err, *destination)
	case sourceIsSymlink:
		// Windows creates symlinks with a privilege alone. A rename needs none,
		// but it replaces an entry created at destination since the check.
		err = fsys.rename(source, destination)
		return err == nil, nil
	default:
		return false, nil
	}
}

// recreateSymlink creates the symlink at source in fsys anew at destination
// with the same target. With options.PreserveOwner, the new symlink gets the
// owner of source, as sourceInfo describes it, and is removed again if the
// owner cannot be set. An error of the operating system from the creation is
// returned unchanged, and every other error is an error of the library.
func recreateSymlink(fsys fileSystem, source, destination *Path, sourceInfo fs.FileInfo, options MoveOptions) error {
	owner, err := sourceOwner(newFileInfo(sourceInfo), source, options.PreserveOwner)
	if err != nil {
		return err
	}

	target, err := fsys.readlink(source)
	if err != nil {
		return osErr(ErrReadSymlink, err, *source)
	}

	err = fsys.symlink(target, destination)
	if err != nil {
		return err
	}

	return owner.ownEntry(fsys, destination)
}

// removeMovedSource removes source after moveEntry gave its entry the name
// destination. If source cannot be removed, the new name is removed again, so
// the move changes nothing.
func removeMovedSource(fsys fileSystem, source, destination *Path, sourceInfo fs.FileInfo) error {
	err := removeWithOptions(fsys, source, DefaultRemoveOptions())
	if err != nil {
		_ = fsys.remove(destination)
		return err
	}

	// Windows clears the read-only attribute of a file to remove it, and a
	// hard link shares the attribute, so it is set again.
	readOnly := sourceInfo.Mode().Perm() == windowsReadOnlyFileMode
	if runningOnWindows && sourceInfo.Mode().IsRegular() && readOnly {
		return setMode(fsys, destination, windowsReadOnlyFileMode)
	}

	return nil
}

// copyFile copies the file at source in fsys to destination, whose parent
// directory exists, with options.
func copyFile(fsys fileSystem, source, destination *Path, options CopyOptions) error {
	// The copy takes the permission of the source.
	sourceInfo, err := stat(fsys, source)
	if err != nil {
		return err
	}

	owner, err := sourceOwner(sourceInfo, source, options.PreserveOwner)
	if err != nil {
		return err
	}

	err = requireCopyFileDestinationFree(fsys, source, destination)
	if err != nil {
		return err
	}

	sourceFile, err := fsys.openFile(source, os.O_RDONLY, 0)
	if err != nil {
		return osErr(ErrOpen, err, *source)
	}
	// The source is only read, so closing it cannot lose data.
	defer func() { _ = sourceFile.Close() }()

	destinationFile, err := createCopyFile(fsys, source, destination, sourceInfo.Mode())
	if err != nil {
		return err
	}

	err = owner.ownFile(fsys, destinationFile, destination)
	if err != nil {
		return err
	}

	_, err = io.Copy(destinationFile, sourceFile)
	if err != nil {
		_ = destinationFile.Close()
		return osErr(ErrCopy, err, *source, *destination)
	}

	// Closing reports a write error the operating system deferred, such as on a
	// network filesystem, so its error means the copy may be incomplete. It
	// does not write the content to the disk. Only Sync does.
	err = destinationFile.Close()
	if err != nil {
		return osErr(ErrCopy, err, *source, *destination)
	}

	return nil
}

// createCopyFile creates the file destination in fsys with mode for the copy
// of the file at source and returns it open for writing. O_EXCL refuses a path
// created since the check, symlinks included, so nothing is overwritten or
// written through. An existing destination returns the errors of
// requireCopyFileDestinationFree.
func createCopyFile(fsys fileSystem, source, destination *Path, mode FileMode) (*os.File, error) {
	file, err := fsys.openFile(destination, os.O_RDWR|os.O_CREATE|os.O_EXCL, mode)
	if err == nil {
		return file, nil
	}

	// Checking again returns the same error as an existing destination before
	// the call.
	if errors.Is(err, fs.ErrExist) {
		checkErr := requireCopyFileDestinationFree(fsys, source, destination)
		if checkErr != nil {
			return nil, checkErr
		}
	}

	return nil, osCreateErr(ErrCreate, err, *destination)
}

// copySymlink copies the symlink at source in fsys to destination, whose
// parent directory exists, with options. A relative target is rebased to
// destination.
func copySymlink(fsys fileSystem, source, destination *Path, options CopyOptions) error {
	sourceInfo, err := lstat(fsys, source)
	if err != nil {
		return err
	}

	owner, err := sourceOwner(sourceInfo, source, options.PreserveOwner)
	if err != nil {
		return err
	}

	target, err := readSymlinkTarget(fsys, source)
	if err != nil {
		return err
	}

	if target.IsRelative() {
		target, err = rebaseSymlinkTarget(fsys, target, source, destination)
		if err != nil {
			return err
		}
	}

	err = createSymlink(fsys, target, destination)
	if err != nil {
		return err
	}

	return owner.ownEntry(fsys, destination)
}

// rebaseSymlinkTarget returns the relative target of the source symlink as seen
// from the destination symlink, so both point to the same path. The target is
// joined to the way from the destination to the source, so a target that
// climbs above the base of fsys keeps climbing, and a Root refuses it.
//
// A relative source or destination is relative to the base of fsys, such as
// the working directory. Both parents are made absolute first, so they share a
// base.
func rebaseSymlinkTarget(fsys fileSystem, target, source, destination *Path) (*Path, error) {
	sourceParent, err := makeAbsolute(fsys, source.Parent())
	if err != nil {
		return nil, err
	}

	destinationParent, err := makeAbsolute(fsys, destination.Parent())
	if err != nil {
		return nil, err
	}

	way, err := sourceParent.RelativeTo(destinationParent)
	if err != nil {
		return nil, err
	}

	return way.Join(target), nil
}

// copyDir copies the directory at source in fsys with its whole tree to
// destination, whose parent directory exists, with options.
func copyDir(fsys fileSystem, source, destination *Path, options CopyOptions) error {
	err := prepareCopyDirDestination(fsys, source, destination, options)
	if err != nil {
		return err
	}

	entries, err := readDirSorted(fsys, source)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		err := copyEntry(fsys, source.JoinStrings(entry.Name()), destination.JoinStrings(entry.Name()), options)
		if err != nil {
			return err
		}
	}

	return nil
}

// prepareCopyDirDestination makes destination ready to receive the entries of
// the directory at source. A missing destination is created with the
// permission of source, and with options.PreserveOwner with its owner. An
// existing destination must be an empty directory, and it keeps its owner.
func prepareCopyDirDestination(fsys fileSystem, source, destination *Path, options CopyOptions) error {
	sourceInfo, err := stat(fsys, source)
	if err != nil {
		return err
	}

	owner, err := sourceOwner(sourceInfo, source, options.PreserveOwner)
	if err != nil {
		return err
	}

	destinationExists, err := lexists(fsys, destination)
	if err != nil {
		return err
	}

	if !destinationExists {
		err = fsys.mkdir(destination, sourceInfo.Mode())
		if err != nil {
			return osCreateErr(ErrCreate, err, *destination)
		}
		return owner.ownEntry(fsys, destination)
	}

	switch {
	case isFile(fsys, destination):
		return pathErr(ErrTypeMismatch, *source, *destination)
	case isDir(fsys, destination):
		return requireEmptyDir(fsys, destination)
	default:
		return wrapErr(ErrExist, fs.ErrExist, *destination)
	}
}

// requireEmptyDir returns [ErrNotEmptyDir] if the directory dir in fsys has
// entries. The underlying error is fs.ErrExist, as for every kind below
// [ErrExist].
func requireEmptyDir(fsys fileSystem, dir *Path) error {
	file, err := fsys.openFile(dir, os.O_RDONLY, 0)
	if err != nil {
		return osErr(ErrOpen, err, *dir)
	}

	// The directory is only read, so closing it cannot lose data.
	defer func() { _ = file.Close() }()

	entries, err := file.ReadDir(1)
	if err != nil && !errors.Is(err, io.EOF) {
		return osErr(ErrReadDir, err, *dir)
	}

	if len(entries) != 0 {
		return wrapErr(ErrNotEmptyDir, fs.ErrExist, *dir)
	}

	return nil
}

// requireCopyFileDestinationFree returns an error if anything exists at the
// destination of a file copied from source in fsys. An existing file returns
// [ErrFileExist], a directory returns [ErrTypeMismatch], and any other entry
// returns [ErrExist]. A path that cannot be checked returns the error of
// [lexists].
func requireCopyFileDestinationFree(fsys fileSystem, source, destination *Path) error {
	// A broken symlink exists too, and writing through it would create its
	// target.
	found, err := lexists(fsys, destination)
	if err != nil {
		return err
	}

	if !found {
		return nil
	}

	switch {
	case isFile(fsys, destination):
		return wrapErr(ErrFileExist, fs.ErrExist, *destination)
	case isDir(fsys, destination):
		return pathErr(ErrTypeMismatch, *source, *destination)
	default:
		return wrapErr(ErrExist, fs.ErrExist, *destination)
	}
}

// requireCopyFromFSDestination returns an error unless destination in fsys is
// missing or an empty directory. A symlink to a directory is followed, as
// [os.CopyFS] follows it. An existing non-directory returns [ErrNotDir], a
// directory with entries returns [ErrNotEmptyDir], and any other entry, such
// as a broken symlink, returns [ErrExist].
func requireCopyFromFSDestination(fsys fileSystem, destination *Path) error {
	found, err := lexists(fsys, destination)
	if err != nil {
		return err
	}

	switch {
	case !found:
		return nil
	case isDir(fsys, destination):
		return requireEmptyDir(fsys, destination)
	case isFile(fsys, destination):
		return pathErr(ErrNotDir, *destination)
	default:
		return wrapErr(ErrExist, fs.ErrExist, *destination)
	}
}
