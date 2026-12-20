package pathlib

import (
	"cmp"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultOpenOptions(t *testing.T) {
	t.Parallel()

	options := DefaultOpenOptions()
	require.True(t, options.CreateIfNotExists, "default creation mismatch")
	require.Equal(t, FileMode(0o644), options.CreateMode, "default create mode mismatch")
	require.Equal(t, OpenReadWrite, options.OpenMode, "default open mode mismatch")
	require.Equal(t, OwnerDefault, options.Owner, "default owner mismatch")
	require.Equal(t, Owner{}, options.CustomOwner, "default custom owner mismatch")
}

func TestOpenFileWithOptions_ZeroValueIsReadOnly(t *testing.T) {
	t.Parallel()

	root := setupTempDir(t)
	p := writeTempFile(t, root, "file.txt", "content")

	file, err := OpenFileWithOptions(p, OpenOptions{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })

	_, err = file.WriteString("new")
	require.Error(t, err, "the file is opened for reading alone")

	content, err := os.ReadFile(p.String())
	require.NoError(t, err)
	require.Equal(t, "content", string(content), "the file is not truncated")

	_, err = OpenFileWithOptions(root.JoinStrings("missing"), OpenOptions{})
	require.ErrorIs(t, err, ErrNotExist, "no file is created")
}

func TestOpenFile(t *testing.T) {
	t.Parallel()

	t.Run("missing file is created", func(t *testing.T) {
		t.Parallel()

		filePath := setupTempDir(t).JoinStrings("file.txt")

		file, err := OpenFile(filePath)
		require.NoError(t, err)
		require.NotNil(t, file)
		defer func() { _ = file.Close() }()

		require.Equal(t, filePath.String(), file.Name(), "file name is not correct")
		requireDefaultCreateMode(t, file)
		requireWritable(t, file)
	})

	t.Run("existing directory is refused", func(t *testing.T) {
		t.Parallel()

		dirPath := createTempDir(t, setupTempDir(t), "dir")

		file, err := OpenFile(dirPath)
		require.ErrorIs(t, err, ErrPathlib)
		require.Nil(t, file)
	})

	t.Run("existing file keeps its content", func(t *testing.T) {
		t.Parallel()

		filePath := writeTempFile(t, setupTempDir(t), "file.txt", "content")

		file, err := OpenFile(filePath)
		require.NoError(t, err)
		require.NotNil(t, file)
		defer func() { _ = file.Close() }()

		require.Equal(t, filePath.String(), file.Name(), "file name is not correct")
		requireDefaultCreateMode(t, file)

		content, err := os.ReadFile(filePath.String())
		require.NoError(t, err)
		require.Equal(t, "content", string(content), "content is not kept")

		requireWritable(t, file)
	})

	t.Run("file can be opened twice", func(t *testing.T) {
		t.Parallel()

		filePath := writeTempFile(t, setupTempDir(t), "file.txt", "")

		first, err := OpenFile(filePath)
		require.NoError(t, err)
		require.NotNil(t, first)
		defer func() { _ = first.Close() }()

		second, err := OpenFile(filePath)
		require.NoError(t, err)
		require.NotNil(t, second)
		require.NoError(t, second.Close())
	})
}

// requireDefaultCreateMode asserts that file has the default create mode of
// OpenFile.
func requireDefaultCreateMode(t *testing.T, file *os.File) {
	t.Helper()

	stats, err := file.Stat()
	require.NoError(t, err, "could not call stat()")
	require.Equal(t, effectiveFileMode(DefaultOpenOptions().CreateMode).Perm(), stats.Mode().Perm(), "file permission mismatch")
}

// requireWritable asserts that file can be written to.
func requireWritable(t *testing.T, file *os.File) {
	t.Helper()

	_, err := file.WriteString(generateRandomString(5, 15))
	require.NoError(t, err, "expected file to be writable, but got error")
}

func TestOpenFileWithOptions(t *testing.T) {
	t.Parallel()

	// if false, OpenFile with non-existing path may throw error
	createIfNotExistCases := []bool{
		false, // first value is the default
		false,
		true,
	}

	// the last two cases have bits outside ModePerm and ModeSpecial, every
	// other case is expected to work
	modeCases := []FileMode{
		0o000, // first value is the default
		DefaultOpenOptions().CreateMode,
		0o600,
		0o400,
		0o440,
		0o444,
		0o744,
		0o700,
		0o1644,
		ModeDir | 0o644,
	}

	// the first value is the zero value, the last two are invalid
	openModeCases := []OpenMode{
		OpenRead,
		OpenWrite,
		OpenWriteTruncate,
		OpenReadWrite,
		OpenReadWriteTruncate,
		OpenAppend,
		OpenReadAppend,
		OpenMode(-1),
		OpenMode(99),
	}

	for createIfNotExistIdx, createIfNotExist := range createIfNotExistCases {
		for modeIdx, mode := range modeCases {
			for _, openMode := range openModeCases {
				c := openFileCase{
					options: OpenOptions{
						CreateIfNotExists: createIfNotExist,
						CreateMode:        mode,
						OpenMode:          openMode,
					},
					mode: cmp.Or(mode, DefaultOpenOptions().CreateMode),
				}

				t.Run(fmt.Sprintf("icreate:%d-imode:%d-%s", createIfNotExistIdx, modeIdx, openMode), func(t *testing.T) {
					t.Parallel()

					runOpenFileCase(t, c)
				})
			}
		}
	}
}

// openFileCase is a combination of options passed to OpenFileWithOptions.
type openFileCase struct {
	// options are passed to OpenFileWithOptions.
	options OpenOptions
	// mode is the create mode that applies, with the default filled in.
	mode FileMode
}

// openModeTraits describes what an open mode does with a file.
type openModeTraits struct {
	// valid reports whether the open mode is an OpenMode constant.
	valid bool
	// reads reports whether the file can be read.
	reads bool
	// writes reports whether the file can be written.
	writes bool
	// appends reports whether every write appends to the end of the file.
	appends bool
	// truncates reports whether opening empties the file.
	truncates bool
}

// traitsOf returns what openMode does with a file, independent of the
// implementation. An invalid open mode does nothing.
func traitsOf(openMode OpenMode) openModeTraits {
	switch openMode {
	case OpenRead:
		return openModeTraits{valid: true, reads: true}
	case OpenWrite:
		return openModeTraits{valid: true, writes: true}
	case OpenWriteTruncate:
		return openModeTraits{valid: true, writes: true, truncates: true}
	case OpenReadWrite:
		return openModeTraits{valid: true, reads: true, writes: true}
	case OpenReadWriteTruncate:
		return openModeTraits{valid: true, reads: true, writes: true, truncates: true}
	case OpenAppend:
		return openModeTraits{valid: true, writes: true, appends: true}
	case OpenReadAppend:
		return openModeTraits{valid: true, reads: true, writes: true, appends: true}
	default:
		return openModeTraits{}
	}
}

// traits returns what the open mode of the case does with a file.
func (c openFileCase) traits() openModeTraits {
	return traitsOf(c.options.OpenMode)
}

// openFileRun is the state of one run of an openFileCase. Its steps run in
// order on one shared file.
type openFileRun struct {
	openFileCase

	filePath *Path
	contents string
	file     *os.File
}

// runOpenFileCase opens a missing and then an existing file with the options of
// c, and checks the results. Its steps run in order on one shared file.
func runOpenFileCase(t *testing.T, c openFileCase) {
	t.Helper()

	r := &openFileRun{
		openFileCase: c,
		filePath:     setupTempDir(t).JoinStrings("file.txt"),
		contents:     generateRandomString(5, 15),
	}

	t.Run("path is existing directory", func(t *testing.T) {
		err := os.Mkdir(r.filePath.String(), 0777) //nolint:gosec // Fixtures use common permissions.
		require.NoError(t, err)
		defer func() { _ = os.Remove(r.filePath.String()) }()

		file, err := OpenFileWithOptions(r.filePath, r.options)
		require.ErrorIs(t, err, ErrPathlib)
		require.Nil(t, file)
	})

	var err error
	r.file, err = OpenFileWithOptions(r.filePath, r.options)

	modeOutOfBounds := r.mode&^(ModePerm|ModeSpecial) != 0

	t.Run("file did not exist", func(t *testing.T) {
		if r.options.CreateIfNotExists && r.traits().valid && !modeOutOfBounds {
			r.requireOpened(t, err)
			return
		}

		require.ErrorIs(t, err, ErrPathlib, "file may not be created or invalid open mode")
		require.Nil(t, r.file, "called function must return nil")
	})

	// stop test if open mode is not okay or mode out of bounds
	// file and err tested in "file did not exist" test
	if !r.traits().valid || modeOutOfBounds {
		return
	}

	if r.options.CreateIfNotExists {
		require.NoError(t, r.file.Close(), "could not close file")
	} else {
		// create file with fitting permissions and close handle
		r.createFile(t)
	}

	// reopen file to check handling on existing files
	r.file, err = OpenFileWithOptions(r.filePath, r.options)
	defer func() {
		if r.file != nil {
			require.NoError(t, r.file.Close(), "could not close file")
		}
	}()

	t.Run("file existed", func(t *testing.T) {
		r.checkExisting(t, err)
	})

	// The file is closed by the deferred function and removed with its
	// temporary directory.
}

// checkExisting checks the result of opening the existing file, with the
// error err.
func (r *openFileRun) checkExisting(t *testing.T, err error) {
	t.Helper()

	if r.expectPermissionError() {
		require.ErrorIs(t, err, ErrPathlib)
		require.Nil(t, r.file)
		return
	}

	r.requireOpened(t, err)

	if r.traits().writes && effectiveFileMode(r.mode)&0o400 != 0 {
		// the content after reopening can only be checked if the open mode
		// writes and the mode allows reading the file
		t.Run("file contents truncated or appended", r.checkTruncatedOrAppended)
	}

	t.Run("can open file twice", func(t *testing.T) {
		localFile, localErr := OpenFileWithOptions(r.filePath, r.options)
		require.NoError(t, localErr)
		require.NotNil(t, localFile)
		require.NoError(t, localFile.Close())
	})
}

// expectPermissionError reports whether opening the existing file fails,
// because its permission does not allow the open mode.
func (r *openFileRun) expectPermissionError() bool {
	effectiveMode := effectiveFileMode(r.mode)
	traits := r.traits()
	return traits.valid &&
		((traits.reads && effectiveMode&0o400 == 0) ||
			(traits.writes && effectiveMode&0o200 == 0))
}

// requireOpened checks that the file was opened without the error err, and that
// it is writable exactly if the open mode allows it. The permissions of the
// file are not checked, because they depend on the umask.
func (r *openFileRun) requireOpened(t *testing.T, err error) {
	t.Helper()

	require.NoError(t, err)
	require.NotNil(t, r.file)
	require.Equal(t, r.filePath.String(), r.file.Name(), "file name is not correct")

	t.Run("file writable", func(t *testing.T) {
		_, err := r.file.WriteString(r.contents)
		if r.traits().writes {
			require.NoError(t, err, "file should b writable")
		} else {
			require.Error(t, err, "file should not be writable")
		}
	})
}

// createFile creates the file with the mode and open mode of the case.
func (r *openFileRun) createFile(t *testing.T) {
	t.Helper()

	createOptions := r.options
	createOptions.CreateIfNotExists = true

	createdFile, err := OpenFileWithOptions(r.filePath, createOptions)
	require.NoError(t, err, "could not create file")
	require.NotNil(t, createdFile, "created file must not be nil")
	require.NoError(t, createdFile.Close())
}

// checkTruncatedOrAppended recreates the file, writes the content of the run
// and then "x" to it, and checks that the second write truncated, overwrote,
// or appended to the content as the open mode says. It leaves the file of the
// run open again.
func (r *openFileRun) checkTruncatedOrAppended(t *testing.T) {
	require.NoError(t, r.file.Close(), "could not close file")

	// recreate file
	require.NoError(t, os.Remove(r.filePath.String()), "could not remove file")
	r.createFile(t)

	for _, data := range []string{r.contents, "x"} {
		localFile, err := OpenFileWithOptions(r.filePath, r.options)
		require.NoError(t, err)
		require.NotNil(t, localFile)

		_, err = localFile.WriteString(data)
		require.NoError(t, err)

		require.NoError(t, localFile.Close(), "could not close file")
	}

	readFileContents, err := os.ReadFile(r.filePath.String())
	require.NoError(t, err)

	traits := r.traits()
	switch {
	case traits.appends:
		require.Equal(t, r.contents+"x", string(readFileContents), "appended")
	case traits.truncates:
		require.Equal(t, "x", string(readFileContents), "truncated")
	default:
		require.Equal(t, "x"+r.contents[1:], string(readFileContents), "overwritten from the start")
	}

	// restore previously closed file
	r.file, err = OpenFileWithOptions(r.filePath, r.options)
	require.NoError(t, err)
	require.NotNil(t, r.file)

	_, err = r.file.Stat()
	require.NoError(t, err)
}

//nolint:paralleltest // The steps of a case run in order on one shared file.
func TestReadWriteAppendOperations(t *testing.T) {
	t.Parallel()

	// predefined strings
	predefinedStrings := []string{
		"Hello, world!",
		"The quick brown fox jumps over the lazy dog.",
		"1234567890",
		"Special characters: !@#$%^&*()",
		"Line 1\nLine 2\nLine 3",
		"Lorem ipsum dolor sit amet",
		"Unicode characters: 你好, こんにちは, Привет",
		"",
		"Go is a statically typed, compiled programming language.",
		"This is the final test string.",
	}

	// add random strings
	const randomStringCount = 5
	testStrings := make([]string, 0, len(predefinedStrings)+randomStringCount)
	testStrings = append(testStrings, predefinedStrings...)
	for range randomStringCount {
		testStrings = append(testStrings, generateRandomString(5, 80))
	}

	// combine strings randomly
	type TestCombinationCase struct {
		First  string
		Second string
	}

	testCombinationCases := make([]TestCombinationCase, 20)
	//nolint:gosec // Test inputs need no secure randomness.
	for i := range testCombinationCases {
		testCombinationCases[i] = TestCombinationCase{
			First:  testStrings[rand.IntN(len(testStrings))],
			Second: testStrings[rand.IntN(len(testStrings))],
		}
	}

	for idx, combination := range testCombinationCases {
		t.Run(strconv.Itoa(idx), func(t *testing.T) {
			t.Parallel()

			// Create a temporary path for testing
			tempFile, err := os.CreateTemp(t.TempDir(), "pathlib_io_test")
			require.NoError(t, err)

			tempFilePathStr := tempFile.Name()
			filePath := NewPath(tempFilePathStr)

			err = tempFile.Close()
			require.NoError(t, err)

			appendBytes := []byte(combination.Second)
			byteData := []byte(combination.First)

			t.Run("WriteString", func(t *testing.T) {
				written, err := WriteString(filePath, combination.First)
				require.NoError(t, err)
				require.Equal(t, len(combination.First), written)
			})

			t.Run("ReadFileToString", func(t *testing.T) {
				content, err := ReadFileToString(filePath)
				require.NoError(t, err)
				require.Equal(t, combination.First, content)
			})

			t.Run("AppendString", func(t *testing.T) {
				written, err := AppendString(filePath, combination.Second)
				require.NoError(t, err)
				require.Equal(t, len(combination.Second), written)
			})

			t.Run("Verify string appending", func(t *testing.T) {
				content, err := ReadFileToString(filePath)
				require.NoError(t, err)
				require.Equal(t, combination.First+combination.Second, content)
			})

			t.Run("WriteBytes", func(t *testing.T) {
				byteData := []byte(combination.First)
				written, err := WriteBytes(filePath, byteData)
				require.NoError(t, err)
				require.Equal(t, len(byteData), written)
			})

			t.Run("ReadFile", func(t *testing.T) {
				readBytes, err := ReadFile(filePath)
				require.NoError(t, err)
				require.Equal(t, byteData, readBytes)
			})

			t.Run("AppendBytes", func(t *testing.T) {
				written, err := AppendBytes(filePath, appendBytes)
				require.NoError(t, err)
				require.Equal(t, len(appendBytes), written)
			})

			t.Run("Verify byte appending", func(t *testing.T) {
				readBytes, err := ReadFile(filePath)
				require.NoError(t, err)
				require.Equal(t, append(byteData, appendBytes...), readBytes)
			})
		})
	}
}

func TestIOErrorsAreWrapped(t *testing.T) {
	t.Parallel()

	root := setupTempDir(t)
	missing := root.JoinStrings("missing.txt")

	_, err := ReadFile(missing)
	require.ErrorIs(t, err, ErrNotExist)
	require.NotErrorIs(t, err, ErrRead, "the most specific kind replaces the operation")
	require.ErrorIs(t, err, fs.ErrNotExist)
	require.ErrorAs(t, err, new(*ErrorKind))

	_, err = OpenFileWithOptions(missing, OpenOptions{OpenMode: OpenRead})
	require.ErrorIs(t, err, ErrNotExist)
	require.NotErrorIs(t, err, ErrOpen, "the most specific kind replaces the operation")
	require.ErrorIs(t, err, fs.ErrNotExist)
	require.ErrorAs(t, err, new(*ErrorKind))
}

// writeFuncs returns all write functions with the behavior they share: writing
// to a missing file creates it, and a symlink to a file is written through.
func writeFuncs() map[string]func(*Path, string) (int, error) {
	return map[string]func(*Path, string) (int, error){
		"WriteBytes":  func(p *Path, s string) (int, error) { return WriteBytes(p, []byte(s)) },
		"WriteString": WriteString,
		"WriteBytesWithOptions": func(p *Path, s string) (int, error) {
			return WriteBytesWithOptions(p, []byte(s), FileOptions{ExistOk: true})
		},
		"WriteStringWithOptions": func(p *Path, s string) (int, error) {
			return WriteStringWithOptions(p, s, FileOptions{ExistOk: true})
		},
		"AppendBytes":  func(p *Path, s string) (int, error) { return AppendBytes(p, []byte(s)) },
		"AppendString": AppendString,
	}
}

func TestWrite_CreatesMissingFile(t *testing.T) {
	t.Parallel()

	for name, write := range writeFuncs() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			file := setupTempDir(t).JoinStrings("new.txt")

			n, err := write(file, "content")
			require.NoError(t, err)
			require.Equal(t, len("content"), n)

			content, err := os.ReadFile(file.String())
			require.NoError(t, err)
			require.Equal(t, "content", string(content))

			info, err := file.Stat()
			require.NoError(t, err)
			require.Equal(t, DefaultFileMode().Perm(), info.Mode().Perm())
		})
	}
}

func TestWrite_SymlinkToFileIsWrittenThrough(t *testing.T) {
	t.Parallel()

	for name, write := range writeFuncs() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			root := setupTempDir(t)
			target := writeTempFile(t, root, "target.txt", "")
			link := createTempSymlinkAbs(t, root, "target.txt", "link")

			_, err := write(link, "content")
			require.NoError(t, err)
			require.True(t, link.IsSymlink(), "the link is kept")

			content, err := os.ReadFile(target.String())
			require.NoError(t, err)
			require.Equal(t, "content", string(content))
		})
	}
}

func TestWrite_NonFilePathIsRefused(t *testing.T) {
	t.Parallel()

	for name, write := range writeFuncs() {
		t.Run(name+"/directory", func(t *testing.T) {
			t.Parallel()

			dir := createTempDir(t, setupTempDir(t), "dir")
			_, err := write(dir, "content")
			require.ErrorIs(t, err, ErrNotFile)
		})

		t.Run(name+"/broken symlink", func(t *testing.T) {
			t.Parallel()

			root := setupTempDir(t)
			link := createTempSymlinkAbs(t, root, "target.txt", "link")

			_, err := write(link, "content")
			require.ErrorIs(t, err, ErrNotFile)
			requireLExists(t, false, root.JoinStrings("target.txt"), "the link target is not created")
		})
	}
}

func TestWriteBytesWithOptions(t *testing.T) {
	t.Parallel()

	t.Run("CreateMode applies to a created file", func(t *testing.T) {
		t.Parallel()

		file := setupTempDir(t).JoinStrings("new.txt")

		_, err := WriteBytesWithOptions(file, []byte("content"), FileOptions{CreateMode: 0o600})
		require.NoError(t, err)

		info, err := file.Stat()
		require.NoError(t, err)
		require.Equal(t, effectiveFileMode(0o600).Perm(), info.Mode().Perm())
	})

	t.Run("CreateMode does not change an existing file", func(t *testing.T) {
		t.Parallel()

		file := writeTempFile(t, setupTempDir(t), "file.txt", "old")

		_, err := WriteBytesWithOptions(file, []byte("new"), FileOptions{ExistOk: true, CreateMode: 0o600})
		require.NoError(t, err)

		info, err := file.Stat()
		require.NoError(t, err)
		require.Equal(t, effectiveFileMode(0o644).Perm(), info.Mode().Perm())
	})

	t.Run("ExistOk=true truncates an existing file", func(t *testing.T) {
		t.Parallel()

		file := writeTempFile(t, setupTempDir(t), "file.txt", "old content")

		_, err := WriteStringWithOptions(file, "new", FileOptions{ExistOk: true})
		require.NoError(t, err)

		content, err := ReadFileToString(file)
		require.NoError(t, err)
		require.Equal(t, "new", content)
	})

	t.Run("ExistOk=false refuses an existing file", func(t *testing.T) {
		t.Parallel()

		file := writeTempFile(t, setupTempDir(t), "file.txt", "old content")

		n, err := WriteStringWithOptions(file, "new", FileOptions{ExistOk: false})
		require.ErrorIs(t, err, ErrFileExist)
		require.Zero(t, n)

		content, err := ReadFileToString(file)
		require.NoError(t, err)
		require.Equal(t, "old content", content, "the file is left untouched")
	})

	t.Run("ExistOk=false creates a missing file", func(t *testing.T) {
		t.Parallel()

		file := setupTempDir(t).JoinStrings("new.txt")

		_, err := WriteStringWithOptions(file, "content", FileOptions{ExistOk: false})
		require.NoError(t, err)

		content, err := ReadFileToString(file)
		require.NoError(t, err)
		require.Equal(t, "content", content)
	})
}

func TestAppendBytes_AppendsToExistingFile(t *testing.T) {
	t.Parallel()

	file := writeTempFile(t, setupTempDir(t), "file.txt", "old")

	_, err := AppendString(file, "+new")
	require.NoError(t, err)

	content, err := ReadFileToString(file)
	require.NoError(t, err)
	require.Equal(t, "old+new", content)
}

func TestWriteBytesWithOptions_Owner(t *testing.T) {
	t.Parallel()

	t.Run("Created file gets the owner", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		dir := setupTempDir(t)
		owner := Owner{UID: os.Geteuid(), GID: otherGroup(t, defaultGroup(t, dir))}
		path := dir.JoinStrings("file.txt")
		options := FileOptions{ExistOk: true, Owner: OwnerCustom, CustomOwner: owner}

		_, err := WriteStringWithOptions(path, "content", options)
		require.NoError(t, err)
		require.Equal(t, owner, ownerOf(t, path))

		content, err := ReadFileToString(path)
		require.NoError(t, err)
		require.Equal(t, "content", content)
	})

	t.Run("Existing file keeps its owner", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		file := writeTempFile(t, setupTempDir(t), "file.txt", "old")
		owner := ownerOf(t, file)
		options := FileOptions{
			ExistOk:     true,
			Owner:       OwnerCustom,
			CustomOwner: Owner{UID: owner.UID, GID: otherGroup(t, owner.GID)},
		}

		_, err := WriteStringWithOptions(file, "new", options)
		require.NoError(t, err)
		require.Equal(t, owner, ownerOf(t, file))

		content, err := ReadFileToString(file)
		require.NoError(t, err)
		require.Equal(t, "new", content)
	})

	t.Run("Denied owner removes the file", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)
		skipAsSuperuser(t)

		path := setupTempDir(t).JoinStrings("file.txt")
		options := FileOptions{Owner: OwnerCustom, CustomOwner: Owner{UID: otherUser(), GID: os.Getegid()}}

		_, err := WriteStringWithOptions(path, "content", options)
		require.ErrorIs(t, err, ErrPermissionDenied)
		requireLExists(t, false, path, "no file with another owner remains")
	})

	t.Run("Process owner is unsupported on Windows", func(t *testing.T) {
		t.Parallel()

		if !runningOnWindows {
			t.Skip("the platform supports owners")
		}

		path := setupTempDir(t).JoinStrings("file.txt")

		_, err := WriteStringWithOptions(path, "content", FileOptions{Owner: OwnerProcess})
		require.ErrorIs(t, err, ErrUnsupported)
		requireLExists(t, false, path)
	})
}

func TestOpenFileWithOptions_Owner(t *testing.T) {
	t.Parallel()

	// customOptions returns options that create a file owned by the process
	// and a group other than the one the operating system gives a file in dir.
	customOptions := func(t *testing.T, dir *Path, openMode OpenMode) (OpenOptions, Owner) {
		t.Helper()

		owner := Owner{UID: os.Geteuid(), GID: otherGroup(t, defaultGroup(t, dir))}
		options := OpenOptions{
			CreateIfNotExists: true,
			OpenMode:          openMode,
			Owner:             OwnerCustom,
			CustomOwner:       owner,
		}
		return options, owner
	}

	t.Run("Created file gets the owner", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		dir := setupTempDir(t)
		options, owner := customOptions(t, dir, OpenReadWrite)
		path := dir.JoinStrings("file.txt")

		file, err := OpenFileWithOptions(path, options)
		require.NoError(t, err)
		_, err = file.WriteString("content")
		require.NoError(t, err)
		require.NoError(t, file.Close())

		require.Equal(t, owner, ownerOf(t, path))
		content, err := ReadFileToString(path)
		require.NoError(t, err)
		require.Equal(t, "content", content)
	})

	t.Run("Created file opens read-only", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		dir := setupTempDir(t)
		options, owner := customOptions(t, dir, OpenRead)
		path := dir.JoinStrings("file.txt")

		file, err := OpenFileWithOptions(path, options)
		require.NoError(t, err)
		defer func() { _ = file.Close() }()

		_, err = file.WriteString("content")
		require.Error(t, err, "the file is open for reading alone")
		require.Equal(t, owner, ownerOf(t, path))
	})

	t.Run("Existing file keeps its owner", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		dir := setupTempDir(t)
		file := writeTempFile(t, dir, "file.txt", "content")
		owner := ownerOf(t, file)
		options, _ := customOptions(t, dir, OpenReadWrite)
		options.CustomOwner.GID = otherGroup(t, owner.GID)

		opened, err := OpenFileWithOptions(file, options)
		require.NoError(t, err)
		require.NoError(t, opened.Close())
		require.Equal(t, owner, ownerOf(t, file))
	})

	t.Run("Broken symlink creates no target", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		dir := setupTempDir(t)
		link := createTempSymlinkAbs(t, dir, "missing.txt", "link")
		options, _ := customOptions(t, dir, OpenReadWrite)

		_, err := OpenFileWithOptions(link, options)
		require.ErrorIs(t, err, ErrNotExist)
		requireLExists(t, false, dir.JoinStrings("missing.txt"), "the target is never created")
	})

	t.Run("Directory is no file", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		dir := setupTempDir(t)
		sub := createTempDir(t, dir, "sub")
		options, _ := customOptions(t, dir, OpenRead)

		_, err := OpenFileWithOptions(sub, options)
		require.ErrorIs(t, err, ErrNotFile)
	})

	t.Run("Denied owner removes the file", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)
		skipAsSuperuser(t)

		path := setupTempDir(t).JoinStrings("file.txt")
		options := OpenOptions{
			CreateIfNotExists: true,
			OpenMode:          OpenReadWrite,
			Owner:             OwnerCustom,
			CustomOwner:       Owner{UID: otherUser(), GID: os.Getegid()},
		}

		_, err := OpenFileWithOptions(path, options)
		require.ErrorIs(t, err, ErrPermissionDenied)
		requireLExists(t, false, path, "no file with another owner remains")
	})

	t.Run("Owner without creation opens an existing file", func(t *testing.T) {
		t.Parallel()

		dir := setupTempDir(t)
		file := writeTempFile(t, dir, "file.txt", "content")
		options := OpenOptions{Owner: OwnerProcess}

		opened, err := OpenFileWithOptions(file, options)
		if runningOnWindows {
			require.ErrorIs(t, err, ErrUnsupported, "OwnerProcess needs IDs of the process")
			return
		}
		require.NoError(t, err)
		require.NoError(t, opened.Close())

		_, err = OpenFileWithOptions(dir.JoinStrings("missing.txt"), options)
		require.ErrorIs(t, err, ErrNotExist)
	})

	t.Run("Invalid owner creates nothing", func(t *testing.T) {
		t.Parallel()

		for _, options := range []OpenOptions{
			{CreateIfNotExists: true, Owner: OwnerDefault, CustomOwner: Owner{UID: 1, GID: 0}},
			{CreateIfNotExists: true, Owner: OwnerType(7)},
			{CreateIfNotExists: true, Owner: OwnerCustom, CustomOwner: Owner{UID: -1, GID: 0}},
		} {
			path := setupTempDir(t).JoinStrings("file.txt")

			_, err := OpenFileWithOptions(path, options)
			require.ErrorIs(t, err, ErrInvalidOwner, options)
			requireLExists(t, false, path)
		}
	})

	t.Run("Unsupported on Windows", func(t *testing.T) {
		t.Parallel()

		if !runningOnWindows {
			t.Skip("the platform supports owners")
		}

		for _, options := range []OpenOptions{
			{CreateIfNotExists: true, OpenMode: OpenReadWrite, Owner: OwnerProcess},
			{CreateIfNotExists: true, OpenMode: OpenReadWrite, Owner: OwnerCustom},
		} {
			path := setupTempDir(t).JoinStrings("file.txt")

			_, err := OpenFileWithOptions(path, options)
			require.ErrorIs(t, err, ErrUnsupported, options)
			requireLExists(t, false, path, "nothing remains")
		}
	})
}
