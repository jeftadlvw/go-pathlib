// fs_permission.go holds the default modes, the check of the bits the library
// accepts in a mode, and the change of the mode of a path.

package pathlib

const (
	// posixDefaultFileMode is the default mode of a file outside Windows.
	posixDefaultFileMode FileMode = 0o644

	// posixDefaultDirMode is the default mode of a directory outside Windows.
	posixDefaultDirMode FileMode = 0o755

	// windowsWritableFileMode is the mode Windows applies to a writable file.
	windowsWritableFileMode FileMode = 0o666

	// windowsReadOnlyFileMode is the mode Windows applies to a read-only file.
	windowsReadOnlyFileMode FileMode = 0o444

	// windowsDirMode is the mode Windows applies to every directory.
	windowsDirMode FileMode = 0o777
)

// DefaultFileMode returns the default mode of a file. It is 0o644 (rw-r--r--)
// on Unix and 0o666 on Windows, which only knows writable and read-only files.
// On Unix, the umask of the process removes bits from it when a file is
// created.
func DefaultFileMode() FileMode {
	return effectiveFileMode(posixDefaultFileMode)
}

// DefaultDirMode returns the default mode of a directory. It is 0o755
// (rwxr-xr-x) on Unix and 0o777 on Windows, which applies 0o777 to every
// directory. On Unix, the umask of the process removes bits from it when a
// directory is created.
func DefaultDirMode() FileMode {
	return effectiveDirMode(posixDefaultDirMode)
}

// SetMode sets the mode of path to mode and follows symlinks on every
// platform. The setuid and setgid bits are set reliably. An NTFS junction, a
// link to a directory that exists on Windows alone, counts as no symlink and
// changes itself.
//
// A mode with bits outside [ModePerm] and [ModeSpecial] returns
// [ErrInvalidFileMode]. A missing path or a broken symlink returns
// [ErrNotExist], and denied access returns [ErrPermissionDenied]. Any other
// failure, such as a loop of symlinks, returns [ErrSetMode].
//
// SetMode wraps [os.Chmod]. os.Chmod changes a symlink itself on Windows, so
// on Windows SetMode resolves the symlinks of path first and changes the entry
// they lead to.
func SetMode(path *Path, mode FileMode) error {
	return setMode(hostFS{}, path, mode)
}

// effectiveFileMode returns the mode the operating system applies to a file
// created with mode, before the umask on Unix. Windows knows writable (0o666)
// and read-only (0o444) files alone.
func effectiveFileMode(mode FileMode) FileMode {
	if !runningOnWindows {
		return mode
	}
	if mode&0o200 != 0 {
		return windowsWritableFileMode
	}
	return windowsReadOnlyFileMode
}

// effectiveDirMode returns the mode the operating system applies to a
// directory created with mode, before the umask on Unix. Windows applies 0o777
// to every directory.
func effectiveDirMode(mode FileMode) FileMode {
	if !runningOnWindows {
		return mode
	}
	return windowsDirMode
}

// setMode sets the mode of path in fsys to mode, as [SetMode] does. Errors
// report path, also where a symlink of path led to another entry.
func setMode(fsys fileSystem, path *Path, mode FileMode) error {
	err := checkModeBits(mode, path)
	if err != nil {
		return err
	}

	target, err := modeTarget(fsys, path)
	if err != nil {
		return osErr(ErrSetMode, err, *path)
	}

	err = fsys.chmod(target, mode)
	if err != nil {
		return osErr(ErrSetMode, err, *path)
	}

	return nil
}

// modeTarget returns the path whose mode fsys.chmod changes, so the mode of
// the entry path leads to changes. On Unix, chmod follows symlinks itself, and
// path is returned. On Windows, os.Chmod and os.Root.Chmod change a symlink
// itself, so path is returned with its symlinks resolved, as
// fsys.evalSymlinks resolves them. A symlink in a Root that leads outside it
// then returns [ErrOutsideRoot].
func modeTarget(fsys fileSystem, path *Path) (*Path, error) {
	if !runningOnWindows {
		return path, nil
	}

	return fsys.evalSymlinks(path)
}

// checkModeBits returns [ErrInvalidFileMode] for path if mode has bits outside
// [ModePerm] and [ModeSpecial].
func checkModeBits(mode FileMode, path *Path) error {
	if mode&^(ModePerm|ModeSpecial) != 0 {
		return fileModeErr(mode, *path)
	}

	return nil
}
