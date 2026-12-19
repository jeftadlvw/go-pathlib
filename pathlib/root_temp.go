// root_temp.go holds the creation of temporary files and directories below a
// Root.

package pathlib

// CreateTempFile creates an empty file in the directory of the root, as
// [Root.CreateTempFileWithOptions] does with the zero [TempPathOptions].
//
// The errors of Root.CreateTempFileWithOptions apply.
func (r *Root) CreateTempFile() (*Path, DisposeFunc, error) {
	return r.CreateTempFileWithOptions(TempPathOptions{})
}

// CreateTempFileWithOptions creates an empty file with a unique name below the
// root, as [CreateTempFileWithOptions] does. TempPathOptions.BaseDir is a name
// below the root, and nil selects the directory of the root. The returned path
// is a name below the root. The file is created with mode 0o600, before the
// umask.
//
// The caller calls the returned [DisposeFunc] to remove the file through the
// root. It is never nil, and a no-op if an error is returned. After the root is
// closed, it returns [ErrRootClosed].
//
// A TempPathOptions.BaseDir outside the root returns [ErrOutsideRoot], and the
// errors of CreateTempFileWithOptions apply.
func (r *Root) CreateTempFileWithOptions(options TempPathOptions) (*Path, DisposeFunc, error) {
	name, err := r.createTempEntry(options, false)
	if err != nil {
		return nil, voidDispose, err
	}

	// The DisposeFunc uses its own Path, independent of the returned one.
	disposed := name.Copy()
	dispose := func() error {
		return removeWithOptions(r.fsys, disposed, RemoveOptions{MissingOk: true})
	}

	return name, dispose, nil
}

// CreateTempDir creates an empty directory in the directory of the root, as
// [Root.CreateTempDirWithOptions] does with the zero [TempPathOptions].
//
// The errors of Root.CreateTempDirWithOptions apply.
func (r *Root) CreateTempDir() (*Path, DisposeFunc, error) {
	return r.CreateTempDirWithOptions(TempPathOptions{})
}

// CreateTempDirWithOptions creates an empty directory with a unique name below
// the root, as [CreateTempDirWithOptions] does. TempPathOptions.BaseDir is a
// name below the root, and nil selects the directory of the root. The returned
// path is a name below the root. The directory is created with mode 0o700,
// before the umask.
//
// The caller calls the returned [DisposeFunc] to remove the directory and its
// contents through the root. It is never nil, and a no-op if an error is
// returned. After the root is closed, it returns [ErrRootClosed].
//
// A TempPathOptions.BaseDir outside the root returns [ErrOutsideRoot], and the
// errors of CreateTempDirWithOptions apply.
func (r *Root) CreateTempDirWithOptions(options TempPathOptions) (*Path, DisposeFunc, error) {
	name, err := r.createTempEntry(options, true)
	if err != nil {
		return nil, voidDispose, err
	}

	// The DisposeFunc uses its own Path, independent of the returned one.
	disposed := name.Copy()
	dispose := func() error {
		return removeWithOptions(r.fsys, disposed, RemoveOptions{MissingOk: true, Recursive: true})
	}

	return name, dispose, nil
}

// createTempEntry creates a file, or with isDir a directory, with a unique name
// in the base directory of options below the root. A missing base directory
// returns [ErrNotExist], and one that is no directory returns [ErrNotDir]. Any
// other failure returns the error of osErr for [ErrCreate] with the base
// directory as its path.
func (r *Root) createTempEntry(options TempPathOptions, isDir bool) (*Path, error) {
	baseDir := NewPathFromPosix(".")
	if options.BaseDir != nil {
		baseDir = options.BaseDir
	}

	err := requireDir(r.fsys, baseDir)
	if err != nil {
		return nil, err
	}

	name, err := createTemp(r.fsys, baseDir, options.Prefix, isDir)
	if err != nil {
		return nil, osErr(ErrCreate, err, *baseDir)
	}

	return name, nil
}
