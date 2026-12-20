// fs_create.go holds the creation of files, directories, symbolic links, hard
// links, and entries with a unique name.

package pathlib

import (
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// tempAttempts is the number of names createTemp tries before it fails, as
	// in os.CreateTemp.
	tempAttempts = 10000

	// tempFileMode is the mode of a file createTemp creates, as in
	// os.CreateTemp.
	tempFileMode FileMode = 0o600

	// tempDirMode is the mode of a directory createTemp creates, as in
	// os.MkdirTemp.
	tempDirMode FileMode = 0o700
)

// errTempPatternSeparator is returned by createTemp for a pattern with a path
// separator. os.CreateTemp returns the same message.
var errTempPatternSeparator = errors.New("pattern contains path separator")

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

	// Owner selects the owner of a created file, as described in the doc of
	// OwnerType. The zero value OwnerDefault keeps the owner the operating
	// system gives the file.
	Owner OwnerType

	// CustomOwner is the owner of a created file with Owner set to
	// OwnerCustom. Any other Owner requires the zero value.
	CustomOwner Owner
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

	// Owner selects the owner of a created directory, as described in the
	// doc of OwnerType. With CreateAll, every directory the call creates
	// gets it. The zero value OwnerDefault keeps the owner the operating
	// system gives the directory.
	Owner OwnerType

	// CustomOwner is the owner of a created directory with Owner set to
	// OwnerCustom. Any other Owner requires the zero value.
	CustomOwner Owner
}

// DefaultFileOptions returns the options [CreateFile] uses. They create a new
// file with [DefaultFileMode] and the owner the operating system gives it.
func DefaultFileOptions() FileOptions {
	return FileOptions{
		ExistOk:     false,
		UpdateTimes: false,
		CreateMode:  DefaultFileMode(),
		Owner:       OwnerDefault,
		CustomOwner: Owner{},
	}
}

// DefaultDirOptions returns the options [MkDir] uses. They create a new
// directory with [DefaultDirMode] and the owner the operating system gives it
// in an existing parent directory.
func DefaultDirOptions() DirOptions {
	return DirOptions{
		ExistOk:     false,
		UpdateTimes: false,
		CreateMode:  DefaultDirMode(),
		CreateAll:   false,
		Owner:       OwnerDefault,
		CustomOwner: Owner{},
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
	_, err := createFileWithOptions(hostFS{}, path, DefaultFileOptions())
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
// FileOptions.Owner selects the owner of a created file, as described by
// [OwnerType]. The supported platforms and the errors of setting an owner are
// described by [Owner].
//
// A FileOptions.CreateMode with bits outside [ModePerm] and [ModeSpecial]
// returns [ErrInvalidFileMode]. A missing parent directory returns
// [ErrParentNotExist], and denied access returns [ErrPermissionDenied]. Any
// other failure to check the path returns [ErrStat], any other failed creation
// returns [ErrCreate], and any other failed update of the times returns
// [ErrSetTimes].
func CreateFileWithOptions(path *Path, options FileOptions) (bool, error) {
	return createFileWithOptions(hostFS{}, path, options)
}

// MkDir creates a directory at path with [DefaultDirMode]. The parent
// directory must exist.
//
// The errors of [MkDirWithOptions] apply.
func MkDir(path *Path) error {
	_, err := mkDirWithOptions(hostFS{}, path, DefaultDirOptions())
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
// DirOptions.Owner selects the owner of every created directory, as described
// by [OwnerType]. The supported platforms and the errors of setting an owner
// are described by [Owner].
//
// A DirOptions.CreateMode with bits outside [ModePerm] and [ModeSpecial]
// returns [ErrInvalidFileMode]. A missing parent directory returns
// [ErrParentNotExist], and denied access returns [ErrPermissionDenied]. Any
// other failure to check the path returns [ErrStat], any other failed creation
// returns [ErrCreate], and any other failed update of the times returns
// [ErrSetTimes].
func MkDirWithOptions(path *Path, options DirOptions) (bool, error) {
	return mkDirWithOptions(hostFS{}, path, options)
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
	return createSymlink(hostFS{}, symlinkTarget, symlinkPath)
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
	return createHardLink(hostFS{}, target, linkPath)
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

// createFileWithOptions creates an empty file at path in fsys with options, as
// [CreateFileWithOptions] does.
func createFileWithOptions(fsys fileSystem, path *Path, options FileOptions) (bool, error) {
	err := checkModeBits(options.CreateMode, path)
	if err != nil {
		return false, err
	}

	owner, err := createOwner(options.Owner, options.CustomOwner, path)
	if err != nil {
		return false, err
	}

	check := func() (bool, error) {
		isKind := func() bool { return isFile(fsys, path) }
		return checkCreateTarget(fsys, path, isKind, options.ExistOk, options.UpdateTimes, ErrNotFile, ErrFileExist)
	}

	found, err := check()
	if err != nil || found {
		return false, err
	}

	if options.CreateMode == 0 {
		options.CreateMode = DefaultFileMode()
	}

	file, created, err := openNewFile(fsys, path, options.CreateMode, check)
	if err != nil || !created {
		return false, err
	}

	err = owner.ownFile(fsys, file, path)
	if err != nil {
		return false, err
	}

	err = file.Close()
	if err != nil {
		return true, osErr(ErrCreate, err, *path)
	}

	return true, nil
}

// mkDirWithOptions creates a directory at path in fsys with options, as
// [MkDirWithOptions] does.
func mkDirWithOptions(fsys fileSystem, path *Path, options DirOptions) (bool, error) {
	err := checkModeBits(options.CreateMode, path)
	if err != nil {
		return false, err
	}

	owner, err := createOwner(options.Owner, options.CustomOwner, path)
	if err != nil {
		return false, err
	}

	check := func() (bool, error) {
		isKind := func() bool { return isDir(fsys, path) }
		return checkCreateTarget(fsys, path, isKind, options.ExistOk, options.UpdateTimes, ErrNotDir, ErrDirExist)
	}

	found, err := check()
	if err != nil || found {
		return false, err
	}

	if options.CreateMode == 0 {
		options.CreateMode = DefaultDirMode()
	}

	// The directories are listed before their creation, so the owner is set
	// on the directories the call creates alone.
	created, err := owner.dirsToOwn(fsys, path, options.CreateAll)
	if err != nil {
		return false, err
	}

	made, err := makeDir(fsys, path, options, check)
	if err != nil || !made {
		return false, err
	}

	err = owner.ownDirs(fsys, created)
	if err != nil {
		return false, err
	}

	return true, nil
}

// openNewFile creates the file path in fsys with mode and returns it open for
// reading and writing, and reports whether it created it. O_EXCL refuses a
// path created since the check, symlinks included, so an existing file is
// never truncated and no symlink target is created. check checks the path
// again after a creation that fails for an existing path, so the result
// matches the one of an existing path before the call.
func openNewFile(fsys fileSystem, path *Path, mode FileMode, check func() (bool, error)) (*os.File, bool, error) {
	file, err := fsys.openFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, mode)
	if err == nil {
		return file, true, nil
	}

	// Another process may have created the path since the check.
	if errors.Is(err, fs.ErrExist) {
		found, checkErr := check()
		if checkErr != nil || found {
			return nil, false, checkErr
		}
	}

	return nil, false, osCreateErr(ErrCreate, err, *path)
}

// makeDir creates the directory path in fsys with options.CreateMode, and its
// missing parent directories with options.CreateAll, and reports whether it
// created path. check checks the path again after a creation that fails for an
// existing path, so the result matches the one of an existing path before the
// call.
func makeDir(fsys fileSystem, path *Path, options DirOptions, check func() (bool, error)) (bool, error) {
	var err error
	if options.CreateAll {
		err = fsys.mkdirAll(path, options.CreateMode)
	} else {
		err = fsys.mkdir(path, options.CreateMode)
	}

	if err == nil {
		return true, nil
	}

	// Another process may have created the path since the check.
	if errors.Is(err, fs.ErrExist) {
		found, checkErr := check()
		if checkErr != nil || found {
			return false, checkErr
		}
	}

	return false, osCreateErr(ErrCreate, err, *path)
}

// createSymlink creates a symbolic link at symlinkPath in fsys that points to
// symlinkTarget, as [CreateSymlink] does.
func createSymlink(fsys fileSystem, symlinkTarget, symlinkPath *Path) error {
	found, err := lexists(fsys, symlinkPath)
	if err != nil {
		return err
	}
	if found {
		return wrapErr(ErrExist, fs.ErrExist, *symlinkPath)
	}

	err = requireParent(fsys, symlinkPath)
	if err != nil {
		return err
	}

	err = fsys.symlink(symlinkTarget.String(), symlinkPath)
	if err != nil {
		return osCreateErr(ErrCreate, err, *symlinkPath)
	}

	return nil
}

// createHardLink creates a hard link at linkPath in fsys to the file at
// target, as [CreateHardLink] does.
func createHardLink(fsys fileSystem, target, linkPath *Path) error {
	targetInfo, err := stat(fsys, target)
	if err != nil {
		return err
	}
	if targetInfo.IsDir() {
		return pathErr(ErrNotFile, *target)
	}

	found, err := lexists(fsys, linkPath)
	if err != nil {
		return err
	}
	if found {
		return wrapErr(ErrExist, fs.ErrExist, *linkPath)
	}

	err = requireParent(fsys, linkPath)
	if err != nil {
		return err
	}

	// os.Link follows a symlink on some systems and links the symlink itself
	// on others, so the symlink is resolved to link the same file everywhere.
	file := target
	if isSymlink(fsys, target) {
		file, err = resolve(fsys, target)
		if err != nil {
			return err
		}
	}

	err = fsys.link(file, linkPath)
	if err != nil {
		return osLinkErr(err, *file, *linkPath)
	}

	return nil
}

// checkCreateTarget checks the path an entry is created at in fsys and reports
// whether the path exists. isKind reports whether the existing path has the
// kind of the created entry.
//
// An existing path of another kind returns notKind, and an existing path of
// the kind returns exist unless existOk is set. An accepted existing entry has
// its access and modification times set to the current time if updateTimes is
// set. A path that cannot be checked returns the error of [lexists], and times
// that cannot be set return the errors of [SetTimes].
func checkCreateTarget(
	fsys fileSystem, path *Path, isKind func() bool, existOk, updateTimes bool, notKind, exist *ErrorKind,
) (bool, error) {
	found, err := lexists(fsys, path)
	if err != nil {
		return false, err
	}

	if !found {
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
		return true, setTimes(fsys, path, now, now)
	}

	return true, nil
}

// createTemp creates an entry with a unique name in dir in fsys and returns its
// path, as [os.CreateTemp] and [os.MkdirTemp] do. The name is pattern with its
// last "*" replaced by a random number, or with the number appended if pattern
// has no "*". With isDir, it creates a directory with tempDirMode, otherwise an
// empty file with tempFileMode.
//
// If the name exists, it tries another number, up to tempAttempts times. A
// pattern with a path separator returns errTempPatternSeparator. Any other
// error is the error of fsys.
func createTemp(fsys fileSystem, dir *Path, pattern string, isDir bool) (*Path, error) {
	prefix, suffix, err := tempPatternParts(pattern)
	if err != nil {
		return nil, err
	}

	for range tempAttempts {
		// The number only makes a collision unlikely. O_EXCL and Mkdir refuse
		// an existing name, so the name is unique without a secure random.
		number := strconv.FormatUint(uint64(rand.Uint32()), 10) //nolint:gosec
		path := dir.Join(NewPath(prefix + number + suffix))

		if isDir {
			err = fsys.mkdir(path, tempDirMode)
		} else {
			err = createEmptyFile(fsys, path, tempFileMode)
		}

		if err == nil {
			return path, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
	}

	return nil, &fs.PathError{Op: "createtemp", Path: prefix + "*" + suffix, Err: fs.ErrExist}
}

// tempPatternParts splits pattern at its last "*" and returns the parts before
// and after it, as os.CreateTemp does. Without "*", the whole pattern is the
// prefix. A pattern with a path separator returns errTempPatternSeparator.
func tempPatternParts(pattern string) (string, string, error) {
	for i := range len(pattern) {
		if os.IsPathSeparator(pattern[i]) {
			return "", "", &fs.PathError{Op: "createtemp", Path: pattern, Err: errTempPatternSeparator}
		}
	}

	pos := strings.LastIndexByte(pattern, '*')
	if pos == -1 {
		return pattern, "", nil
	}

	return pattern[:pos], pattern[pos+1:], nil
}

// createEmptyFile creates an empty file at path in fsys with mode. If path
// exists, it returns the error of fsys, which matches fs.ErrExist.
func createEmptyFile(fsys fileSystem, path *Path, mode FileMode) error {
	file, err := fsys.openFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}

	return file.Close()
}
