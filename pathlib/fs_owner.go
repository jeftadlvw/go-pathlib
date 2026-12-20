// fs_owner.go holds Owner, the user and group IDs of an entry, the change of
// the owner of a path, and the owner of created entries.

package pathlib

import (
	"errors"
	"fmt"
	"os"
	"slices"
)

const (
	// maxOwnerID is the largest user or group ID the library accepts. Unix
	// stores an ID as a 32-bit unsigned number and reserves 4294967295, the
	// value of -1, for an ID that stays unchanged.
	maxOwnerID = 1<<32 - 2

	// keepOwnerID leaves an ID unchanged in a call of os.Chown.
	keepOwnerID = -1

	// ownerClearedBits are the mode bits Unix clears from a file whose owner
	// changes.
	ownerClearedBits = ModeSetuid | ModeSetgid

	// userIDName names a user ID in an error.
	userIDName = "user ID"

	// groupIDName names a group ID in an error.
	groupIDName = "group ID"
)

var (
	// errOwnerIDRange is the error of a user or group ID outside 0 to
	// maxOwnerID.
	errOwnerIDRange = errors.New("out of range 0 to 4294967294")

	// errUnknownOwnerType is the error of an OwnerType that is none of the
	// constants.
	errUnknownOwnerType = errors.New("unknown owner type")

	// errCustomOwnerUnused is the error of a CustomOwner that the Owner of
	// the options does not select.
	errCustomOwnerUnused = errors.New("CustomOwner is set, but Owner is not OwnerCustom")
)

// Owner holds the user and group IDs of a filesystem entry, as Unix stores
// them. [FileInfo.Owner] reads them, and [SetOwner], [SetUser], and [SetGroup]
// set them. [OwnerType] and the PreserveOwner option of [CopyOptions] and
// [MoveOptions] give them to entries the library creates. The zero value is
// the superuser root and its group. The rules below apply wherever the
// library sets an owner.
//
// Setting an owner is supported on Unix, such as Linux and macOS, and on js
// outside a [Root]. Windows, Plan 9, and wasip1 keep no numeric IDs, and every
// call that would set an owner there returns [ErrUnsupported].
//
// An ID is a number from 0 to 4294967294, and any other ID returns
// [ErrInvalidOwner]. Changing the user ID needs the privilege of the
// superuser, such as the capability CAP_CHOWN on Linux. Without it, a process
// may set the group ID to a group it is a member of. An owner the process may
// not set returns [ErrPermissionDenied], and any other failure to set an owner
// returns [ErrSetOwner].
//
// Unix clears the setuid and setgid bits of a file whose owner changes. The
// library sets them again on the entries it creates, and [SetMode] sets them
// after SetOwner. Some filesystems, such as FAT32 and exFAT, keep no owner,
// and macOS ignores the owner on volumes with ownership turned off.
type Owner struct {
	// UID is the user ID.
	UID int

	// GID is the group ID.
	GID int
}

// OwnerOptions configures the change of the owner of a path. The zero value
// follows symlinks.
type OwnerOptions struct {
	// NoFollowSymlink, when true, changes the owner of a symlink itself, as
	// os.Lchown does. When false, the zero value, the owner of the entry the
	// symlink points to changes, as os.Chown does. Symlinks among the parent
	// directories of the path are followed either way.
	NoFollowSymlink bool
}

// entryOwner is the owner the library gives an entry it creates. The zero
// value gives none, so the entry keeps the owner the operating system gives
// it.
type entryOwner struct {
	// owner holds the user and group IDs the entry gets.
	owner Owner

	// set reports whether the entry gets owner.
	set bool
}

// DefaultOwnerOptions returns the options [SetOwner], [SetUser], and
// [SetGroup] use. They follow symlinks.
func DefaultOwnerOptions() OwnerOptions {
	return OwnerOptions{
		NoFollowSymlink: false,
	}
}

// SetOwner sets the user ID of path to owner.UID and its group ID to
// owner.GID. It wraps [os.Chown] and follows symlinks. [SetUser] and
// [SetGroup] set one of the IDs and keep the other. The supported platforms,
// the privileges, and the errors of setting an owner are described by
// [Owner].
//
// A missing path returns [ErrNotExist], and denied access returns
// [ErrPermissionDenied]. Any other failure returns [ErrSetOwner].
func SetOwner(path *Path, owner Owner) error {
	return setOwner(hostFS{}, path, owner, DefaultOwnerOptions())
}

// SetOwnerWithOptions sets the user and group IDs of path to owner with
// options, as [SetOwner] does. With OwnerOptions.NoFollowSymlink, it wraps
// [os.Lchown] and changes a symlink itself. The errors of SetOwner apply.
func SetOwnerWithOptions(path *Path, owner Owner, options OwnerOptions) error {
	return setOwner(hostFS{}, path, owner, options)
}

// SetUser sets the user ID of path to uid and keeps its group ID, as
// [SetOwner] does. It wraps [os.Chown] and follows symlinks. The errors of
// SetOwner apply.
func SetUser(path *Path, uid int) error {
	return setUser(hostFS{}, path, uid, DefaultOwnerOptions())
}

// SetUserWithOptions sets the user ID of path to uid with options, as
// [SetUser] does. With OwnerOptions.NoFollowSymlink, it wraps [os.Lchown]
// and changes a symlink itself. The errors of SetUser apply.
func SetUserWithOptions(path *Path, uid int, options OwnerOptions) error {
	return setUser(hostFS{}, path, uid, options)
}

// SetGroup sets the group ID of path to gid and keeps its user ID, as
// [SetOwner] does. It wraps [os.Chown] and follows symlinks. The errors of
// SetOwner apply.
func SetGroup(path *Path, gid int) error {
	return setGroup(hostFS{}, path, gid, DefaultOwnerOptions())
}

// SetGroupWithOptions sets the group ID of path to gid with options, as
// [SetGroup] does. With OwnerOptions.NoFollowSymlink, it wraps [os.Lchown]
// and changes a symlink itself. The errors of SetGroup apply.
func SetGroupWithOptions(path *Path, gid int, options OwnerOptions) error {
	return setGroup(hostFS{}, path, gid, options)
}

// ownFile sets the owner of file, which the library created at path in fsys,
// as setFileOwner does. If the owner cannot be set, the file is closed and
// removed, so no file with another owner remains. Without an owner, ownFile
// does nothing.
func (o entryOwner) ownFile(fsys fileSystem, file *os.File, path *Path) error {
	if !o.set {
		return nil
	}

	err := setFileOwner(file, path, o.owner)
	if err != nil {
		_ = file.Close()
		_ = fsys.remove(path)
	}

	return err
}

// ownEntry sets the owner of the entry at path in fsys, which the library
// created, as setCreatedOwner does. If the owner cannot be set, the entry is
// removed, so no entry with another owner remains. Without an owner, ownEntry
// does nothing.
func (o entryOwner) ownEntry(fsys fileSystem, path *Path) error {
	if !o.set {
		return nil
	}

	err := setCreatedOwner(fsys, path, o.owner)
	if err != nil {
		_ = fsys.remove(path)
	}

	return err
}

// ownDirs sets the owner of dirs, the directories the library created in fsys
// with the outermost first, as setCreatedOwner does. If an owner cannot be
// set, the directories are removed again with the innermost first, so no
// directory with another owner remains. Without an owner, ownDirs does
// nothing.
func (o entryOwner) ownDirs(fsys fileSystem, dirs []*Path) error {
	if !o.set {
		return nil
	}

	for _, dir := range dirs {
		err := setCreatedOwner(fsys, dir, o.owner)
		if err != nil {
			for _, created := range slices.Backward(dirs) {
				_ = fsys.remove(created)
			}
			return err
		}
	}

	return nil
}

// dirsToOwn returns the directories that get the owner when the directory
// path is created in fsys, as missingDirs lists them with all. Without an
// owner, it returns none.
func (o entryOwner) dirsToOwn(fsys fileSystem, path *Path, all bool) ([]*Path, error) {
	if !o.set {
		return nil, nil
	}

	return missingDirs(fsys, path, all)
}

// setOwner sets the user and group IDs of path in fsys to owner with options,
// as [SetOwnerWithOptions] does.
func setOwner(fsys fileSystem, path *Path, owner Owner, options OwnerOptions) error {
	err := checkOwner(owner, path)
	if err != nil {
		return err
	}

	return changeOwner(fsys, path, owner.UID, owner.GID, options)
}

// setUser sets the user ID of path in fsys to uid with options, as
// [SetUserWithOptions] does.
func setUser(fsys fileSystem, path *Path, uid int, options OwnerOptions) error {
	err := checkOwnerID(userIDName, uid, path)
	if err != nil {
		return err
	}

	return changeOwner(fsys, path, uid, keepOwnerID, options)
}

// setGroup sets the group ID of path in fsys to gid with options, as
// [SetGroupWithOptions] does.
func setGroup(fsys fileSystem, path *Path, gid int, options OwnerOptions) error {
	err := checkOwnerID(groupIDName, gid, path)
	if err != nil {
		return err
	}

	return changeOwner(fsys, path, keepOwnerID, gid, options)
}

// changeOwner sets the user ID of path in fsys to uid and its group ID to gid.
// keepOwnerID leaves an ID unchanged. With options.NoFollowSymlink, a symlink
// itself changes. A failure returns the error of osErr for [ErrSetOwner].
func changeOwner(fsys fileSystem, path *Path, uid, gid int, options OwnerOptions) error {
	change := fsys.chown
	if options.NoFollowSymlink {
		change = fsys.lchown
	}

	err := change(path, uid, gid)
	if err != nil {
		return osErr(ErrSetOwner, err, *path)
	}

	return nil
}

// checkOwner returns [ErrInvalidOwner] if an ID of owner is outside 0 to
// maxOwnerID.
func checkOwner(owner Owner, path *Path) error {
	err := checkOwnerID(userIDName, owner.UID, path)
	if err != nil {
		return err
	}

	return checkOwnerID(groupIDName, owner.GID, path)
}

// checkOwnerID returns [ErrInvalidOwner] if id is outside 0 to maxOwnerID. name
// names the ID in the error.
func checkOwnerID(name string, id int, path *Path) error {
	if id >= 0 && int64(id) <= maxOwnerID {
		return nil
	}

	return wrapErr(ErrInvalidOwner, fmt.Errorf("%s %d: %w", name, id, errOwnerIDRange), *path)
}

// createOwner returns the owner an entry created at path gets with ownerType
// and customOwner, the Owner and CustomOwner of [FileOptions], [DirOptions],
// or [OpenOptions].
// OwnerDefault gives none.
//
// A customOwner other than the zero value without OwnerCustom, an unknown
// ownerType, and an ID outside 0 to maxOwnerID return [ErrInvalidOwner]. The
// errors of processOwner apply to OwnerProcess.
func createOwner(ownerType OwnerType, customOwner Owner, path *Path) (entryOwner, error) {
	if ownerType != OwnerCustom && customOwner != (Owner{}) {
		return entryOwner{}, wrapErr(ErrInvalidOwner, errCustomOwnerUnused, *path)
	}

	switch ownerType {
	case OwnerDefault:
		return entryOwner{}, nil
	case OwnerProcess:
		return processOwner(path)
	case OwnerCustom:
		err := checkOwner(customOwner, path)
		if err != nil {
			return entryOwner{}, err
		}
		return entryOwner{owner: customOwner, set: true}, nil
	default:
		cause := fmt.Errorf("%w: %s", errUnknownOwnerType, ownerType)
		return entryOwner{}, wrapErr(ErrInvalidOwner, cause, *path)
	}
}

// processOwner returns the effective user and group IDs of the process, as
// [os.Geteuid] and [os.Getegid] report them. A platform that reports none,
// such as Windows, returns [ErrUnsupported].
func processOwner(path *Path) (entryOwner, error) {
	owner := Owner{UID: os.Geteuid(), GID: os.Getegid()}
	if owner.UID < 0 || owner.GID < 0 {
		return entryOwner{}, wrapErr(ErrUnsupported, errors.ErrUnsupported, *path)
	}

	return entryOwner{owner: owner, set: true}, nil
}

// sourceOwner returns the owner of the source of a copy, as info describes
// it, if preserve asks to keep it. A platform without user and group IDs
// returns [ErrUnsupported].
func sourceOwner(info *FileInfo, source *Path, preserve bool) (entryOwner, error) {
	if !preserve {
		return entryOwner{}, nil
	}

	owner, ok := info.Owner()
	if !ok {
		return entryOwner{}, wrapErr(ErrUnsupported, errors.ErrUnsupported, *source)
	}

	return entryOwner{owner: owner, set: true}, nil
}

// setFileOwner sets the user and group IDs of the open file at path to owner.
// Unix clears the setuid and setgid bits of a file whose owner changes, so a
// mode with them is set again.
func setFileOwner(file *os.File, path *Path, owner Owner) error {
	info, err := file.Stat()
	if err != nil {
		return osErr(ErrStat, err, *path)
	}

	err = file.Chown(owner.UID, owner.GID)
	if err != nil {
		return osErr(ErrSetOwner, err, *path)
	}

	if info.Mode()&ownerClearedBits == 0 {
		return nil
	}

	err = file.Chmod(info.Mode() & (ModePerm | ModeSpecial))
	if err != nil {
		return osErr(ErrSetMode, err, *path)
	}

	return nil
}

// setCreatedOwner sets the user and group IDs of the entry at path in fsys to
// owner without following a symlink. Unix clears the setuid and setgid bits of
// an entry whose owner changes, so a mode with them is set again.
func setCreatedOwner(fsys fileSystem, path *Path, owner Owner) error {
	info, err := fsys.lstat(path)
	if err != nil {
		return osErr(ErrStat, err, *path)
	}

	err = fsys.lchown(path, owner.UID, owner.GID)
	if err != nil {
		return osErr(ErrSetOwner, err, *path)
	}

	if info.Mode()&ownerClearedBits == 0 {
		return nil
	}

	err = fsys.chmod(path, info.Mode()&(ModePerm|ModeSpecial))
	if err != nil {
		return osErr(ErrSetMode, err, *path)
	}

	return nil
}

// missingDirs returns path and its parent directories that are missing in
// fsys, with the outermost first, as mkdirAll creates them. Without all, it
// returns path alone. A path that cannot be checked returns the error of
// [lexists].
func missingDirs(fsys fileSystem, path *Path, all bool) ([]*Path, error) {
	dirs := []*Path{path}
	if !all {
		return dirs, nil
	}

	for dir := path.Parent(); dir.String() != dirs[0].String(); dir = dir.Parent() {
		found, err := lexists(fsys, dir)
		if err != nil {
			return nil, err
		}
		if found {
			break
		}
		dirs = slices.Insert(dirs, 0, dir)
	}

	return dirs, nil
}
