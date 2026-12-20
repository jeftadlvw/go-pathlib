// root_io.go holds the file operations of Root, which open, read, write, and
// append files.

package pathlib

import (
	"os"
)

// OpenFile opens the file name below the root for reading and writing, as
// [OpenFile] does. It wraps [os.Root.OpenFile]. The caller closes the returned
// file, and closing the root leaves it open.
//
// A name outside the root returns [ErrOutsideRoot], and the errors of OpenFile
// apply.
func (r *Root) OpenFile(name *Path) (*os.File, error) {
	return openFileWithOptions(r.fsys, name, DefaultOpenOptions())
}

// OpenFileWithOptions opens the file name below the root with options, as
// [OpenFileWithOptions] does. OpenOptions.CreateMode loses its special bits.
// OpenOptions.Owner sets the owner of a created file through the root. The
// caller closes the returned file.
//
// A name outside the root returns [ErrOutsideRoot], and the errors of
// OpenFileWithOptions apply.
func (r *Root) OpenFileWithOptions(name *Path, options OpenOptions) (*os.File, error) {
	return openFileWithOptions(r.fsys, name, options)
}

// ReadFile returns the content of the file name below the root, as [ReadFile]
// does. It wraps [os.Root.ReadFile]. A name outside the root returns
// [ErrOutsideRoot], and the errors of ReadFile apply.
func (r *Root) ReadFile(name *Path) ([]byte, error) {
	return readFile(r.fsys, name)
}

// ReadFileToString returns the content of the file name below the root as a
// string, as [Root.ReadFile] does. The errors of Root.ReadFile apply.
func (r *Root) ReadFileToString(name *Path) (string, error) {
	bytes, err := readFile(r.fsys, name)
	return string(bytes), err
}

// WriteBytes writes data to the file name below the root, as [WriteBytes]
// does. A name outside the root returns [ErrOutsideRoot], and the errors of
// WriteBytes apply.
func (r *Root) WriteBytes(name *Path, data []byte) (int, error) {
	return writeBytes(r.fsys, name, data, os.O_TRUNC, FileOptions{ExistOk: true})
}

// WriteString writes data to the file name below the root, as
// [Root.WriteBytes] does. The errors of Root.WriteBytes apply.
func (r *Root) WriteString(name *Path, data string) (int, error) {
	return r.WriteBytes(name, []byte(data))
}

// WriteBytesWithOptions writes data to the file name below the root with
// options, as [WriteBytesWithOptions] does. FileOptions.CreateMode loses its
// special bits. FileOptions.Owner sets the owner of a created file through the
// root.
//
// A name outside the root returns [ErrOutsideRoot], and the errors of
// WriteBytesWithOptions apply.
func (r *Root) WriteBytesWithOptions(name *Path, data []byte, options FileOptions) (int, error) {
	return writeBytes(r.fsys, name, data, os.O_TRUNC, options)
}

// WriteStringWithOptions writes data to the file name below the root with
// options, as [Root.WriteBytesWithOptions] does. The errors of
// Root.WriteBytesWithOptions apply.
func (r *Root) WriteStringWithOptions(name *Path, data string, options FileOptions) (int, error) {
	return r.WriteBytesWithOptions(name, []byte(data), options)
}

// AppendBytes appends data to the file name below the root, as [AppendBytes]
// does. A name outside the root returns [ErrOutsideRoot], and the errors of
// AppendBytes apply.
func (r *Root) AppendBytes(name *Path, data []byte) (int, error) {
	return writeBytes(r.fsys, name, data, os.O_APPEND, FileOptions{ExistOk: true})
}

// AppendString appends data to the file name below the root, as
// [Root.AppendBytes] does. The errors of Root.AppendBytes apply.
func (r *Root) AppendString(name *Path, data string) (int, error) {
	return r.AppendBytes(name, []byte(data))
}
