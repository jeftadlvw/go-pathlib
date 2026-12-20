package pathlib

import (
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOsErr(t *testing.T) {
	t.Parallel()

	cases := []struct {
		Name   string
		Err    error
		Expect *ErrorKind
	}{
		{"Missing path", &fs.PathError{Op: "open", Path: "a", Err: fs.ErrNotExist}, ErrNotExist},
		{"Existing path", &fs.PathError{Op: "open", Path: "a", Err: fs.ErrExist}, ErrExist},
		{"Denied access", &fs.PathError{Op: "open", Path: "a", Err: fs.ErrPermission}, ErrPermissionDenied},
		{"Unsupported operation", &fs.PathError{Op: "chown", Path: "a", Err: errors.ErrUnsupported}, ErrUnsupported},
		{"Any other error", &fs.PathError{Op: "read", Path: "a", Err: errSimulated}, ErrRead},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()

			err := osErr(ErrRead, c.Err, *NewPath("a"))

			var kind *ErrorKind
			require.ErrorAs(t, err, &kind)
			require.Equal(t, c.Expect, kind, "the most specific kind")
			require.ErrorIs(t, err, c.Err, "the error of the operating system stays wrapped")
		})
	}

	t.Run("Errors of the operating system are classified", func(t *testing.T) {
		t.Parallel()

		_, err := os.Open(setupTempDir(t).JoinStrings("missing").String())
		require.ErrorIs(t, osErr(ErrOpen, err), ErrNotExist)
	})
}

func TestOsCreateErr(t *testing.T) {
	t.Parallel()

	p := *NewPath("a/b")

	cases := []struct {
		Name   string
		Err    error
		Expect *ErrorKind
	}{
		{"Missing parent directory", &fs.PathError{Op: "open", Path: "a/b", Err: fs.ErrNotExist}, ErrParentNotExist},
		{"Existing path", &fs.PathError{Op: "open", Path: "a/b", Err: fs.ErrExist}, ErrExist},
		{"Denied access", &fs.PathError{Op: "open", Path: "a/b", Err: fs.ErrPermission}, ErrPermissionDenied},
		{"Unsupported operation", &fs.PathError{Op: "open", Path: "a/b", Err: errors.ErrUnsupported}, ErrUnsupported},
		{"Any other error", &fs.PathError{Op: "open", Path: "a/b", Err: errSimulated}, ErrCreate},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()

			err := osCreateErr(ErrCreate, c.Err, p)

			var kind *ErrorKind
			require.ErrorAs(t, err, &kind)
			require.Equal(t, c.Expect, kind, "the most specific kind")
			require.ErrorIs(t, err, c.Err, "the error of the operating system stays wrapped")
		})
	}
}

func TestOsLinkErr(t *testing.T) {
	t.Parallel()

	target, linkPath := *NewPath("a"), *NewPath("b")
	linkErr := func(err error) error {
		return &os.LinkError{Op: "link", Old: "a", New: "b", Err: err}
	}

	cases := []struct {
		Name   string
		Err    error
		Expect *ErrorKind
	}{
		{"Link across filesystems", linkErr(crossDeviceErrno()), ErrCrossDevice},
		{"Unsupported link", linkErr(errors.ErrUnsupported), ErrUnsupported},
		{"Missing parent directory", linkErr(fs.ErrNotExist), ErrParentNotExist},
		{"Existing path", linkErr(fs.ErrExist), ErrExist},
		{"Denied access", linkErr(fs.ErrPermission), ErrPermissionDenied},
		{"Any other error", linkErr(errSimulated), ErrCreate},
		{"ERROR_NOT_SAME_DEVICE, the number of EEXIST on Unix", linkErr(errCrossDeviceWindows), onWindows(ErrExist, ErrCrossDevice)},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()

			err := osLinkErr(c.Err, target, linkPath)

			var kind *ErrorKind
			require.ErrorAs(t, err, &kind)
			require.Equal(t, c.Expect, kind, "the most specific kind")
			require.ErrorIs(t, err, c.Err, "the error of the operating system stays wrapped")
		})
	}

	t.Run("A link across filesystems names both paths", func(t *testing.T) {
		t.Parallel()

		err := osLinkErr(linkErr(crossDeviceErrno()), target, linkPath)

		pathErr, ok := errors.AsType[*PathError](err)
		require.True(t, ok)
		require.Equal(t, []Path{target, linkPath}, pathErr.Paths())
	})
}
