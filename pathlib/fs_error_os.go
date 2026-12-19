// fs_error_os.go holds osErr, osCreateErr, and osLinkErr, which return the
// error of a call to the operating system with the most specific error kind
// the library knows.

package pathlib

import (
	"errors"
	"io/fs"
	"runtime"
	"syscall"
)

// The error numbers of a link across filesystems or volumes. syscall.EXDEV is
// missing on Plan 9, so the numbers are spelled out.
const (
	// errCrossDeviceUnix is EXDEV on every Unix and on js.
	errCrossDeviceUnix syscall.Errno = 18

	// errCrossDeviceWASI is EXDEV on wasip1.
	errCrossDeviceWASI syscall.Errno = 75

	// errCrossDeviceWindows is ERROR_NOT_SAME_DEVICE on Windows.
	errCrossDeviceWindows syscall.Errno = 17
)

// osErr returns an error of the operation that failed with err, an error of
// the operating system. A condition err matches becomes the error kind of the
// error. Any other error keeps operation as the error kind. err stays the
// underlying error of the PathError.
//
// An err the library created, such as a path a fileSystem rejected, already has
// its error kind and is returned unchanged.
func osErr(operation *ErrorKind, err error, paths ...Path) error {
	if errors.Is(err, ErrPathlib) {
		return err
	}

	return wrapErr(osKind(operation, err), err, paths...)
}

// osCreateErr returns an error of the operation that failed with err while
// creating path. A missing path is its missing parent directory, so an err
// matching fs.ErrNotExist becomes ErrParentNotExist. Any other error is
// returned as osErr returns it.
func osCreateErr(operation *ErrorKind, err error, path Path) error {
	if errors.Is(err, fs.ErrNotExist) && !errors.Is(err, ErrPathlib) {
		return wrapErr(ErrParentNotExist, err, path)
	}

	return osErr(operation, err, path)
}

// osLinkErr returns the error of a hard link at linkPath to target that
// failed with err, an error of the operating system. A link across
// filesystems or volumes becomes ErrCrossDevice with both paths, and an err
// matching errors.ErrUnsupported becomes ErrUnsupported. Any other error is
// returned as osCreateErr returns it for ErrCreate.
func osLinkErr(err error, target, linkPath Path) error {
	switch {
	case errors.Is(err, crossDeviceErrno()):
		return wrapErr(ErrCrossDevice, err, target, linkPath)
	case errors.Is(err, errors.ErrUnsupported):
		return wrapErr(ErrUnsupported, err, linkPath)
	default:
		return osCreateErr(ErrCreate, err, linkPath)
	}
}

// crossDeviceErrno returns the error number the operating system reports for
// a link across filesystems or volumes. Plan 9 has no hard links and reports
// every link as unsupported, so the number of Unix never matches there.
func crossDeviceErrno() syscall.Errno {
	switch {
	case runningOnWindows:
		return errCrossDeviceWindows
	case runtime.GOOS == "wasip1":
		return errCrossDeviceWASI
	default:
		return errCrossDeviceUnix
	}
}

// osKind returns ErrNotExist, ErrExist, or ErrPermissionDenied when err matches
// fs.ErrNotExist, fs.ErrExist, or fs.ErrPermission, and operation otherwise.
func osKind(operation *ErrorKind, err error) *ErrorKind {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return ErrNotExist
	case errors.Is(err, fs.ErrExist):
		return ErrExist
	case errors.Is(err, fs.ErrPermission):
		return ErrPermissionDenied
	default:
		return operation
	}
}
