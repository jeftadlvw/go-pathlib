// fs_create.go holds the creation of files, directories, symbolic links, and
// hard links.

package pathlib

import (
	"errors"
	"io/fs"
	"os"
	"time"
)

// FileOptions configures the creation of a file. The zero value creates a new
// file with [DefaultFileMode] and refuses an existing one.
type FileOptions struct {
	// ExistOk accepts an existing file. CreateFileWithOptions leaves it
	// untouched, and WriteBytesWithOptions truncates it.
	ExistOk bool

	// UpdateTimes sets the access and modification times of an existing file
	// that ExistOk accepts to the current time, as the touch command does.
	// Without ExistOk it has no effect. WriteBytesWithOptions ignores it,
	// because writing sets the modification time.
	UpdateTimes bool

	// CreateMode is the mode of a created file. An existing file keeps its
	// mode. It may only contain ModePerm and ModeSpecial bits. Zero selects
	// DefaultFileMode, because the operating system refuses a file without
	// permissions. On Unix, the umask of the process removes bits from it, as
	// for [os.OpenFile], so a umask of 0o077 creates 0o644 as 0o600.
	// [SetMode] sets an exact mode.
	CreateMode FileMode
}

// DirOptions configures the creation of a directory. The zero value creates a
// new directory with [DefaultDirMode] in an existing parent directory and
// refuses an existing one.
type DirOptions struct {
	// ExistOk accepts an existing directory.
	ExistOk bool

	// UpdateTimes sets the access and modification times of an existing
	// directory that ExistOk accepts to the current time, as the touch command
	// does. Without ExistOk it has no effect.
	UpdateTimes bool

	// CreateMode is the mode of a created directory. An existing directory
	// keeps its mode. It may only contain ModePerm and ModeSpecial bits. Zero
	// selects DefaultDirMode, because the operating system refuses a directory
	// without permissions. On Unix, the umask of the process removes bits from
	// it, as for [os.Mkdir], so a umask of 0o077 creates 0o755 as 0o700.
	// [SetMode] sets an exact mode.
	CreateMode FileMode

	// CreateAll creates missing parent directories as well.
	CreateAll bool
}

// DefaultFileOptions returns the options [CreateFile] uses. They create a new
// file with [DefaultFileMode].
func DefaultFileOptions() FileOptions {
	return FileOptions{
		ExistOk:     false,
		UpdateTimes: false,
		CreateMode:  DefaultFileMode(),
	}
}

// DefaultDirOptions returns the options [MkDir] uses. They create a new
// directory with [DefaultDirMode] in an existing parent directory.
func DefaultDirOptions() DirOptions {
	return DirOptions{
		ExistOk:     false,
		UpdateTimes: false,
		CreateMode:  DefaultDirMode(),
		CreateAll:   false,
	}
}

// CreateFile creates an empty file at path with [DefaultFileMode]. The
// parent directory must exist.
//
// CreateFile never truncates. An existing file returns [ErrFileExist] and is
// left untouched. [CreateFileWithOptions] accepts an existing file with
// FileOptions.ExistOk. With FileOptions.UpdateTimes as well, it sets the times
// of the file to the current time, as a touch command does. [OpenFile]
// creates or truncates a file, as [os.Create] does.
//
// The errors of CreateFileWithOptions apply.
func CreateFile(path *Path) error {
	_, err := CreateFileWithOptions(path, DefaultFileOptions())
	return err
}

// CreateFileWithOptions creates an empty file at path with options and reports
// whether it created one. The parent directory must exist.
//
// An existing file returns [ErrFileExist], unless FileOptions.ExistOk accepts
// it. Then false is returned, and the file is left untouched. With
// FileOptions.UpdateTimes, its access and modification times are set to the
// current time, as [SetTimes] does. An existing path that is no file returns
// [ErrNotFile]. This includes a broken symlink, whose target is never created.
//
// A FileOptions.CreateMode with bits outside [ModePerm] and [ModeSpecial]
// returns [ErrInvalidFileMode]. A missing parent directory returns
// [ErrParentNotExist], and denied access returns [ErrPermissionDenied]. Any
// other failure to check the path returns [ErrStat], any other failed creation
// returns [ErrCreate], and any other failed update of the times returns
// [ErrSetTimes].
func CreateFileWithOptions(path *Path, options FileOptions) (bool, error) {
	err := checkModeBits(options.CreateMode, path)
	if err != nil {
		return false, err
	}

	check := func() (bool, error) {
		return checkCreateTarget(path, path.IsFile, options.ExistOk, options.UpdateTimes, ErrNotFile, ErrFileExist)
	}

	exists, err := check()
	if err != nil || exists {
		return false, err
	}

	if options.CreateMode == 0 {
		options.CreateMode = DefaultFileMode()
	}

	// O_EXCL refuses a path created since the check, symlinks included, so an
	// existing file is never truncated and no symlink target is created.
	file, err := os.OpenFile(path.String(), os.O_RDWR|os.O_CREATE|os.O_EXCL, options.CreateMode)
	if err != nil {
		// Another process may have created the path since the check. Checking
		// again returns the same error as an existing path before the call.
		if errors.Is(err, fs.ErrExist) {
			exists, checkErr := check()
			if checkErr != nil || exists {
				return false, checkErr
			}
		}
		return false, osCreateErr(ErrCreate, err, *path)
	}

	err = file.Close()
	if err != nil {
		return true, osErr(ErrCreate, err, *path)
	}

	return true, nil
}

// MkDir creates a directory at path with [DefaultDirMode]. The parent
// directory must exist.
//
// The errors of [MkDirWithOptions] apply.
func MkDir(path *Path) error {
	_, err := MkDirWithOptions(path, DefaultDirOptions())
	return err
}

// MkDirWithOptions creates a directory at path with options and reports
// whether it created one. The parent directory must exist, unless
// DirOptions.CreateAll creates it.
//
// An existing directory returns [ErrDirExist], unless DirOptions.ExistOk
// accepts it. Then false is returned, and the directory is left untouched.
// With DirOptions.UpdateTimes, its access and modification times are set to
// the current time, as [SetTimes] does. An existing path that is no directory
// returns [ErrNotDir]. This includes a broken symlink.
//
// A DirOptions.CreateMode with bits outside [ModePerm] and [ModeSpecial]
// returns [ErrInvalidFileMode]. A missing parent directory returns
// [ErrParentNotExist], and denied access returns [ErrPermissionDenied]. Any
// other failure to check the path returns [ErrStat], any other failed creation
// returns [ErrCreate], and any other failed update of the times returns
// [ErrSetTimes].
func MkDirWithOptions(path *Path, options DirOptions) (bool, error) {
	err := checkModeBits(options.CreateMode, path)
	if err != nil {
		return false, err
	}

	check := func() (bool, error) {
		return checkCreateTarget(path, path.IsDir, options.ExistOk, options.UpdateTimes, ErrNotDir, ErrDirExist)
	}

	exists, err := check()
	if err != nil || exists {
		return false, err
	}

	if options.CreateMode == 0 {
		options.CreateMode = DefaultDirMode()
	}

	if options.CreateAll {
		err = os.MkdirAll(path.String(), options.CreateMode)
	} else {
		err = os.Mkdir(path.String(), options.CreateMode)
	}

	if err != nil {
		// Another process may have created the path since the check. Checking
		// again returns the same error as an existing path before the call.
		if errors.Is(err, fs.ErrExist) {
			exists, checkErr := check()
			if checkErr != nil || exists {
				return false, checkErr
			}
		}
		return false, osCreateErr(ErrCreate, err, *path)
	}

	return true, nil
}

// CreateSymlink creates a symbolic link at symlinkPath that points to
// symlinkTarget, which may be relative or absolute. The parent directory of
// symlinkPath must exist. It wraps [os.Symlink].
//
// A symlink is an entry of its own that holds the path symlinkTarget. Reads
// and writes through the symlink reach the target, whose mode and owner apply.
// Removing the target breaks the symlink, and removing the symlink leaves the
// target untouched. [CreateHardLink] creates a second name of a file.
//
// symlinkTarget may be missing, a file, or a directory, and it may be on
// another filesystem or volume. A relative symlinkTarget is resolved from the
// directory of symlinkPath. Some filesystems, such as FAT32 and exFAT, have no
// symlinks. On Windows, creating a symlink needs a privilege, which elevated
// administrators hold and Developer Mode grants.
//
// An existing symlinkPath returns [ErrExist], and this includes a broken
// symlink. A missing parent directory returns [ErrParentNotExist], and denied
// access returns [ErrPermissionDenied]. Any other failure to check the path
// returns [ErrStat], and any other failed creation returns [ErrCreate].
func CreateSymlink(symlinkTarget, symlinkPath *Path) error {
	exists, err := lexists(symlinkPath)
	if err != nil {
		return err
	}
	if exists {
		return wrapErr(ErrExist, fs.ErrExist, *symlinkPath)
	}

	if !symlinkPath.Parent().Exists() {
		return wrapErr(ErrParentNotExist, fs.ErrNotExist, *symlinkPath)
	}

	err = os.Symlink(symlinkTarget.String(), symlinkPath.String())
	if err != nil {
		return osCreateErr(ErrCreate, err, *symlinkPath)
	}

	return nil
}

// CreateHardLink creates a hard link at linkPath to the file at target. The
// parent directory of linkPath must exist. It wraps [os.Link].
//
// A hard link is a second name of the same file. All names share the content,
// the mode, and the owner of the file, so a write through one name shows
// through every other. The file exists until its last name is removed. A
// symlink as target is followed, so linkPath names the file the symlink points
// to. [CreateSymlink] creates an entry of its own that holds a path.
//
// Hard links name files alone, never directories. All names of a file are on
// one filesystem or volume. Some filesystems, such as FAT32 and exFAT, have no
// hard links. On Windows, NTFS creates hard links without a privilege.
//
// A missing target returns [ErrNotExist], and this includes a broken symlink.
// A directory target returns [ErrNotFile]. An existing linkPath returns
// [ErrExist], and this includes a broken symlink. A missing parent directory
// returns [ErrParentNotExist], and denied access returns
// [ErrPermissionDenied]. Any other failure to check a path returns [ErrStat],
// and the errors of [Path.Resolve] apply to a symlink target.
//
// A target on another filesystem or volume than linkPath returns
// [ErrCrossDevice]. Its paths are the linked file, which is target with its
// symlinks resolved, and linkPath. A filesystem without hard links returns
// [ErrUnsupported] where the operating system reports the link as unsupported.
// Linux reports it as denied access, which returns ErrPermissionDenied. Any
// other failed creation returns [ErrCreate].
func CreateHardLink(target, linkPath *Path) error {
	targetInfo, err := target.Stat()
	if err != nil {
		return err
	}
	if targetInfo.IsDir() {
		return pathErr(ErrNotFile, *target)
	}

	exists, err := lexists(linkPath)
	if err != nil {
		return err
	}
	if exists {
		return wrapErr(ErrExist, fs.ErrExist, *linkPath)
	}

	if !linkPath.Parent().Exists() {
		return wrapErr(ErrParentNotExist, fs.ErrNotExist, *linkPath)
	}

	// os.Link follows a symlink on some systems and links the symlink itself
	// on others, so the symlink is resolved to link the same file everywhere.
	file := target
	if target.IsSymlink() {
		file, err = target.Resolve()
		if err != nil {
			return err
		}
	}

	err = os.Link(file.String(), linkPath.String())
	if err != nil {
		return osLinkErr(err, *file, *linkPath)
	}

	return nil
}

// SymlinkTo creates a symbolic link at linkPath that points to this Path, as
// [CreateSymlink] does.
//
// If this Path does not exist, [ErrNotExist] is returned. The errors of
// CreateSymlink apply.
func (p *Path) SymlinkTo(linkPath *Path) error {
	if !p.Exists() {
		return wrapErr(ErrNotExist, fs.ErrNotExist, *p)
	}

	return CreateSymlink(p, linkPath)
}

// HardLinkTo creates a hard link at linkPath to the file at this Path, as
// [CreateHardLink] does. The errors of CreateHardLink apply.
func (p *Path) HardLinkTo(linkPath *Path) error {
	return CreateHardLink(p, linkPath)
}

// checkCreateTarget checks the path an entry is created at and reports whether
// the path exists. isKind reports whether the existing path has the kind of
// the created entry.
//
// An existing path of another kind returns notKind, and an existing path of
// the kind returns exist unless existOk is set. An accepted existing entry has
// its access and modification times set to the current time if updateTimes is
// set. A path that cannot be checked returns the error of [lexists], and times
// that cannot be set return the errors of [SetTimes].
func checkCreateTarget(
	path *Path, isKind func() bool, existOk, updateTimes bool, notKind, exist *ErrorKind,
) (bool, error) {
	exists, err := lexists(path)
	if err != nil {
		return false, err
	}

	if !exists {
		return false, nil
	}

	if !isKind() {
		return true, pathErr(notKind, *path)
	}

	if !existOk {
		return true, wrapErr(exist, fs.ErrExist, *path)
	}

	if updateTimes {
		now := time.Now()
		return true, SetTimes(path, now, now)
	}

	return true, nil
}
