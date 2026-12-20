// io.go holds the opening, reading, writing, and appending of files.

package pathlib

import (
	"errors"
	"io/fs"
	"os"
)

// defaultOpenCreateMode is the mode of a file OpenFileWithOptions creates
// without OpenOptions.CreateMode.
const defaultOpenCreateMode FileMode = 0o644

// OpenOptions configures the opening of a file. The zero value opens an
// existing file for reading alone and creates no file.
type OpenOptions struct {
	// CreateIfNotExists creates a missing file.
	CreateIfNotExists bool

	// CreateMode is the mode of a created file. An existing file keeps its
	// mode. It may only contain ModePerm and ModeSpecial bits. Zero selects
	// 0o644. On Unix, the umask of the process removes bits from it, as for
	// [os.OpenFile]. [SetMode] sets an exact mode.
	CreateMode FileMode

	// OpenMode is the mode the file is opened in. The zero value is OpenRead.
	OpenMode OpenMode

	// Owner selects the owner of a file that CreateIfNotExists creates, as
	// described in the doc of OwnerType. The zero value OwnerDefault keeps the
	// owner the operating system gives the file. OwnerProcess and OwnerCustom
	// never create the target of a broken symlink.
	Owner OwnerType

	// CustomOwner is the owner of a created file with Owner set to
	// OwnerCustom. Any other Owner requires the zero value.
	CustomOwner Owner
}

// DefaultOpenOptions returns the options [OpenFile] uses. They open a file
// with [OpenReadWrite], which keeps its content, and create a missing one with
// mode 0o644 and the owner the operating system gives it.
func DefaultOpenOptions() OpenOptions {
	return OpenOptions{
		CreateIfNotExists: true,
		CreateMode:        defaultOpenCreateMode,
		OpenMode:          OpenReadWrite,
		Owner:             OwnerDefault,
		CustomOwner:       Owner{},
	}
}

// OpenFile opens the file at path for reading and writing, as
// [OpenFileWithOptions] does with [DefaultOpenOptions]. A missing file is
// created with mode 0o644, and an existing file keeps its content. The caller
// closes the returned file.
//
// Unlike [os.Create], OpenFile never truncates a file. Pass
// [OpenReadWriteTruncate] to OpenFileWithOptions to empty it, or write the
// whole content with [WriteBytes].
//
// The errors of OpenFileWithOptions apply.
func OpenFile(path *Path) (*os.File, error) {
	return openFileWithOptions(hostFS{}, path, DefaultOpenOptions())
}

// OpenFileWithOptions opens the file at path with options. The caller closes
// the returned file. Closing does not write the content to the disk. Call
// (*os.File).Sync before for that.
//
// OpenOptions.Owner selects the owner of a file that
// OpenOptions.CreateIfNotExists creates, as described by [OwnerType]. The file
// is then created exclusively first and an existing file opened again, so the
// open knows whether it created the file. A broken symlink then returns
// [ErrNotExist], and its target is never created. The supported platforms and
// the errors of setting an owner are described by [Owner].
//
// An OpenOptions.CreateMode with bits outside [ModePerm] and [ModeSpecial]
// returns [ErrInvalidFileMode], and an OpenOptions.OpenMode that is no
// [OpenMode] constant returns [ErrInvalidOpenMode]. A directory returns
// [ErrNotFile]. A missing file returns [ErrNotExist], or [ErrParentNotExist]
// for a missing parent directory with OpenOptions.CreateIfNotExists. Denied
// access returns [ErrPermissionDenied]. Any other failure to open the file
// returns [ErrOpen], to create it [ErrCreate], and to check it [ErrStat].
func OpenFileWithOptions(path *Path, options OpenOptions) (*os.File, error) {
	return openFileWithOptions(hostFS{}, path, options)
}

// ReadFile returns the content of the file at path. It wraps [os.ReadFile].
//
// A missing file returns [ErrNotExist], and denied access returns
// [ErrPermissionDenied]. Any other failure returns [ErrRead].
func ReadFile(path *Path) ([]byte, error) {
	return readFile(hostFS{}, path)
}

// ReadFileToString returns the content of the file at path as a string, as
// [ReadFile] does.
//
// The errors of ReadFile apply.
func ReadFileToString(path *Path) (string, error) {
	bytes, err := ReadFile(path)
	return string(bytes), err
}

// WriteBytes writes data to the file at path and returns the number of written
// bytes, as [os.WriteFile] does. A missing file is created with
// [DefaultFileMode], and an existing file is truncated. The parent
// directory must exist.
//
// It writes as [WriteBytesWithOptions] does with FileOptions{ExistOk: true},
// and the errors of WriteBytesWithOptions apply.
func WriteBytes(path *Path, data []byte) (int, error) {
	return WriteBytesWithOptions(path, data, FileOptions{ExistOk: true})
}

// WriteString writes data to the file at path, as [WriteBytes] does.
//
// The errors of WriteBytes apply.
func WriteString(path *Path, data string) (int, error) {
	return WriteBytes(path, []byte(data))
}

// WriteBytesWithOptions writes data to the file at path with options and
// returns the number of written bytes. The parent directory must exist.
//
// A missing file is created with FileOptions.CreateMode, and an existing file
// keeps its mode. An existing file is truncated if
// FileOptions.ExistOk is set. Otherwise it returns [ErrFileExist] and is left
// untouched, as in [CreateFileWithOptions].
//
// The file is closed without (*os.File).Sync, as in [os.WriteFile], so a crash
// can lose its content. Write through [OpenFileWithOptions] and call Sync to
// put it on the disk.
//
// A symlink to a file is written through. An existing path that is no file
// returns [ErrNotFile]. This includes a broken symlink, whose target is never
// created.
//
// FileOptions.Owner selects the owner of a created file, as described by
// [OwnerType]. The supported platforms and the errors of setting an owner are
// described by [Owner].
//
// A FileOptions.CreateMode with bits outside [ModePerm] and [ModeSpecial]
// returns [ErrInvalidFileMode]. A missing parent directory returns
// [ErrParentNotExist], and denied access returns [ErrPermissionDenied]. Any
// other failure to check the path returns [ErrStat], to open the file
// [ErrOpen], and to write [ErrWrite].
func WriteBytesWithOptions(path *Path, data []byte, options FileOptions) (int, error) {
	return writeBytes(hostFS{}, path, data, os.O_TRUNC, options)
}

// WriteStringWithOptions writes data to the file at path with options, as
// [WriteBytesWithOptions] does.
//
// The errors of WriteBytesWithOptions apply.
func WriteStringWithOptions(path *Path, data string, options FileOptions) (int, error) {
	return WriteBytesWithOptions(path, []byte(data), options)
}

// AppendBytes appends data to the file at path and returns the number of
// written bytes. A missing file is created with [DefaultFileMode]. The
// parent directory must exist. The file is closed without (*os.File).Sync, as
// in [WriteBytesWithOptions].
//
// A symlink to a file is written through. An existing path that is no file
// returns [ErrNotFile]. This includes a broken symlink, whose target is never
// created.
//
// A missing parent directory returns [ErrParentNotExist], and denied access
// returns [ErrPermissionDenied]. Any other failure to check the path returns
// [ErrStat], to open the file [ErrOpen], and to write [ErrWrite].
func AppendBytes(path *Path, data []byte) (int, error) {
	return writeBytes(hostFS{}, path, data, os.O_APPEND, FileOptions{ExistOk: true})
}

// AppendString appends data to the file at path, as [AppendBytes] does.
//
// The errors of AppendBytes apply.
func AppendString(path *Path, data string) (int, error) {
	return AppendBytes(path, []byte(data))
}

// openFileWithOptions opens the file at path in fsys with options, as
// [OpenFileWithOptions] does.
func openFileWithOptions(fsys fileSystem, path *Path, options OpenOptions) (*os.File, error) {
	err := checkModeBits(options.CreateMode, path)
	if err != nil {
		return nil, err
	}

	if options.CreateMode == 0 {
		options.CreateMode = defaultOpenCreateMode
	}

	flags, ok := options.OpenMode.flags()
	if !ok {
		return nil, openModeErr(options.OpenMode, *path)
	}

	owner, err := createOwner(options.Owner, options.CustomOwner, path)
	if err != nil {
		return nil, err
	}

	switch {
	case !options.CreateIfNotExists:
		return openNonDir(fsys, path, flags, options.CreateMode)
	case owner.set:
		return openOwned(fsys, path, flags, options.CreateMode, owner)
	default:
		return openOrCreate(fsys, path, flags, options.CreateMode)
	}
}

// readFile returns the content of the file at path in fsys, as [ReadFile]
// does.
func readFile(fsys fileSystem, path *Path) ([]byte, error) {
	bytes, err := fsys.readFile(path)
	if err != nil {
		return nil, osErr(ErrRead, err, *path)
	}

	return bytes, nil
}

// writeBytes writes data to the file at path in fsys, opened for writing with
// the additional flag, which is os.O_TRUNC or os.O_APPEND. A missing file is
// created, and options apply as [WriteBytesWithOptions] describes.
func writeBytes(fsys fileSystem, path *Path, data []byte, flag int, options FileOptions) (int, error) {
	err := checkModeBits(options.CreateMode, path)
	if err != nil {
		return 0, err
	}

	owner, err := createOwner(options.Owner, options.CustomOwner, path)
	if err != nil {
		return 0, err
	}

	err = checkWritable(fsys, path, options.ExistOk)
	if err != nil {
		return 0, err
	}

	if options.CreateMode == 0 {
		options.CreateMode = DefaultFileMode()
	}

	file, created, err := openWritable(fsys, path, flag, options.CreateMode, options.ExistOk)
	if err != nil {
		return 0, err
	}

	if !created {
		owner = entryOwner{}
	}

	err = owner.ownFile(fsys, file, path)
	if err != nil {
		return 0, err
	}

	n, err := file.Write(data)
	if err != nil {
		_ = file.Close()
		return n, osErr(ErrWrite, err, *path)
	}

	// Closing reports a write error the operating system deferred, such as on a
	// network filesystem, so its error means the write may be incomplete. It
	// does not write the content to the disk. Only Sync does.
	err = file.Close()
	if err != nil {
		return n, osErr(ErrWrite, err, *path)
	}

	return n, nil
}

// openOrCreate opens the file at path in fsys with flag, as openNonDir does,
// and creates a missing one with perm.
func openOrCreate(fsys fileSystem, path *Path, flag int, perm FileMode) (*os.File, error) {
	if flag != os.O_RDONLY || !runningOnWindows {
		return openNonDir(fsys, path, flag|os.O_CREATE, perm)
	}

	// On Windows, O_CREATE|O_RDONLY either fails for existing read-only files
	// (O_CREATE requires write access) or returns a writable handle for new
	// files. Separate creation from opening to guarantee a read-only handle.
	err := createIfMissing(fsys, path, perm)
	if err != nil {
		return nil, err
	}

	return openNonDir(fsys, path, flag, perm)
}

// openOwned opens the file at path in fsys with flag, as openNonDir does, and
// creates a missing one with perm and owner. It creates the file exclusively
// first, so it knows whether it created the file, and opens an existing file
// again without os.O_CREATE. O_EXCL refuses a symlink, so a broken symlink
// returns [ErrNotExist] and its target is never created. The errors of
// entryOwner.ownFile apply to a created file.
func openOwned(fsys fileSystem, path *Path, flag int, perm FileMode, owner entryOwner) (*os.File, error) {
	file, err := fsys.openFile(path, flag|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		if !errors.Is(err, fs.ErrExist) {
			return nil, osCreateErr(ErrOpen, err, *path)
		}
		return openNonDir(fsys, path, flag, perm)
	}

	err = owner.ownFile(fsys, file, path)
	if err != nil {
		return nil, err
	}

	return file, nil
}

// createIfMissing creates an empty file with permission perm at path in fsys if
// nothing exists there. A failed creation returns the error of osCreateErr for
// [ErrCreate].
func createIfMissing(fsys fileSystem, path *Path, perm FileMode) error {
	_, err := fsys.stat(path)
	if err == nil {
		return nil
	}

	f, err := fsys.openFile(path, os.O_CREATE|os.O_WRONLY, perm)
	if err != nil {
		return osCreateErr(ErrCreate, err, *path)
	}

	_ = f.Close()
	return nil
}

// openNonDir opens the file at path in fsys with flag and perm as [os.OpenFile]
// does.
// A file that cannot be opened returns the error of osErr for [ErrOpen], or of
// osCreateErr if flag creates the file. A failed check of the opened file
// returns [ErrStat], and a directory returns [ErrNotFile].
func openNonDir(fsys fileSystem, path *Path, flag int, perm FileMode) (*os.File, error) {
	file, err := fsys.openFile(path, flag, perm)
	if err != nil {
		if flag&os.O_CREATE != 0 {
			return nil, osCreateErr(ErrOpen, err, *path)
		}
		return nil, osErr(ErrOpen, err, *path)
	}

	// Unix opens a directory read-only, and the library refuses it. The open
	// file is checked, not the path, so the check describes the opened entry
	// even if the path was replaced since.
	stat, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, osErr(ErrStat, err, *path)
	}

	if stat.IsDir() {
		_ = file.Close()
		return nil, pathErr(ErrNotFile, *path)
	}

	return file, nil
}

// openWritable opens the file at path in fsys for writing with the additional
// flag and reports whether it created the file. A missing file is created
// with mode. O_EXCL refuses a path created since the check, symlinks included.
// With existOk, an existing file is opened again without os.O_CREATE, so a
// created file is told apart from an existing one.
//
// A path created since the check returns the errors of checkWritable, and any
// other failure the error of osCreateErr for [ErrOpen].
func openWritable(fsys fileSystem, path *Path, flag int, mode FileMode, existOk bool) (*os.File, bool, error) {
	flag |= os.O_WRONLY

	file, err := fsys.openFile(path, flag|os.O_CREATE|os.O_EXCL, mode)
	if err == nil {
		return file, true, nil
	}

	if existOk && errors.Is(err, fs.ErrExist) {
		file, err = fsys.openFile(path, flag, mode)
		if err == nil {
			return file, false, nil
		}
	}

	// Another process may have created the path since the check. Checking
	// again returns the same error as an existing path before the call.
	if errors.Is(err, fs.ErrExist) {
		checkErr := checkWritable(fsys, path, existOk)
		if checkErr != nil {
			return nil, false, checkErr
		}
	}

	return nil, false, osCreateErr(ErrOpen, err, *path)
}

// checkWritable checks that path in fsys can be written with the ExistOk
// option of [FileOptions] set to existOk. An existing path that is no file
// returns [ErrNotFile], and an existing file returns [ErrFileExist] unless
// existOk is set. A path that cannot be checked returns the error of
// [lexists].
func checkWritable(fsys fileSystem, path *Path, existOk bool) error {
	// The path itself is checked, so a broken symlink is not written through.
	found, err := lexists(fsys, path)
	if err != nil {
		return err
	}

	if !found {
		return nil
	}

	if !isFile(fsys, path) {
		return pathErr(ErrNotFile, *path)
	}

	if !existOk {
		return wrapErr(ErrFileExist, fs.ErrExist, *path)
	}

	return nil
}
