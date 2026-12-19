package pathlib_test

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/jeftadlvw/go-pathlib/pathlib"
)

// Every error pairs a kind with a cause. errors.Is matches the kind and its
// groups, and errors.AsType reads the kind and the cause.
func Example_errorHandling() {
	dir, dispose, err := pathlib.CreateTempDir()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = dispose() }()

	_, err = pathlib.ReadFile(dir.JoinStrings("missing.txt"))

	fmt.Println(errors.Is(err, pathlib.ErrPathlib))
	fmt.Println(errors.Is(err, pathlib.ErrNotExist))
	fmt.Println(errors.Is(err, fs.ErrNotExist))

	kind, ok := errors.AsType[*pathlib.ErrorKind](err)
	if ok {
		fmt.Println(kind.Code())
	}

	cause, ok := errors.AsType[*pathlib.PathError](err)
	if ok {
		fmt.Println(cause.Paths()[0].Base())
	}

	// Output:
	// true
	// true
	// true
	// pathlib.not_exist
	// missing.txt
}

// The caller removes a temporary file with the DisposeFunc returned next to
// it.
func ExampleCreateTempFile() {
	file, dispose, err := pathlib.CreateTempFile()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = dispose() }()

	fmt.Println(file.IsFile())

	// Output:
	// true
}

// A deferred DisposeFunc removes a temporary file when the function returns,
// also on an early return. A file that is kept is moved away first, and the
// DisposeFunc then finds nothing to remove. Writing the temporary file in the
// directory of its final name keeps a half-written file away from that name.
func ExampleDisposeFunc() {
	dir, disposeDir, err := pathlib.CreateTempDir()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = disposeDir() }()

	draft, dispose, err := pathlib.CreateTempFileWithOptions(pathlib.TempPathOptions{
		BaseDir: dir,
		Prefix:  "report-*.tmp",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() {
		err := dispose()
		if err != nil {
			fmt.Println(err)
		}
	}()

	_, err = pathlib.WriteString(draft, "complete")
	if err != nil {
		fmt.Println(err)
		return
	}

	report := dir.JoinStrings("report.txt")
	err = pathlib.Move(draft, report)
	if err != nil {
		fmt.Println(err)
		return
	}

	content, err := pathlib.ReadFileToString(report)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(content)
	fmt.Println(draft.LExists())

	// Output:
	// complete
	// false
}

// TempPathOptions place a temporary directory in a base directory and start
// its name with a prefix.
func ExampleCreateTempDirWithOptions() {
	base, disposeBase, err := pathlib.CreateTempDir()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = disposeBase() }()

	dir, dispose, err := pathlib.CreateTempDirWithOptions(pathlib.TempPathOptions{
		BaseDir: base,
		Prefix:  "cache-",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = dispose() }()

	fmt.Println(dir.Parent().Equals(base))
	fmt.Println(strings.HasPrefix(dir.Base(), "cache-"))

	// Output:
	// true
	// true
}

// A hard link is a second name of the same file, so a write through one name
// shows through the other.
func ExampleCreateHardLink() {
	dir, dispose, err := pathlib.CreateTempDir()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = dispose() }()

	original := dir.JoinStrings("original.txt")
	link := dir.JoinStrings("link.txt")

	_, err = pathlib.WriteString(original, "first")
	if err != nil {
		fmt.Println(err)
		return
	}

	err = pathlib.CreateHardLink(original, link)
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = pathlib.WriteString(link, "second")
	if err != nil {
		fmt.Println(err)
		return
	}

	content, err := pathlib.ReadFileToString(original)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(content)
	fmt.Println(original.EqualsFS(link))

	// Output:
	// second
	// true
}

// fs.WalkDir passes the slash-separated names of the file system of Path.FS,
// and NewPathFromPosix joined to the Path turns a name back into a Path.
func ExamplePath_FS() {
	root, dispose, err := pathlib.CreateTempDir()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = dispose() }()

	err = pathlib.MkDir(root.JoinStrings("dir"))
	if err != nil {
		fmt.Println(err)
		return
	}

	for name, content := range map[string]string{"a.txt": "a", "dir/b.txt": "b"} {
		_, err = pathlib.WriteString(root.Join(pathlib.NewPathFromPosix(name)), content)
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		content, err := pathlib.ReadFileToString(root.Join(pathlib.NewPathFromPosix(name)))
		if err != nil {
			return err
		}

		fmt.Println(name, content)
		return nil
	})
	if err != nil {
		fmt.Println(err)
	}

	// Output:
	// a.txt a
	// dir/b.txt b
}

// Compare sorts paths name by name, so a directory comes right before the
// paths below it.
func ExamplePath_Compare() {
	paths := []*pathlib.Path{
		pathlib.NewPathFromPosix("docs.md"),
		pathlib.NewPathFromPosix("docs/b.md"),
		pathlib.NewPathFromPosix("docs"),
		pathlib.NewPathFromPosix("docs/a.md"),
	}

	slices.SortFunc(paths, (*pathlib.Path).Compare)

	for _, p := range paths {
		fmt.Println(p.ToPosix())
	}

	// Output:
	// docs
	// docs/a.md
	// docs/b.md
	// docs.md
}

// A FlagValue sets a *Path variable from a command-line argument. The current
// Path of the variable is the default.
func ExampleFlagValue() {
	dir := pathlib.NewPathFromPosix("out")

	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.Var(pathlib.NewFlagValue(&dir), "dir", "the output directory")

	err := flags.Parse([]string{"-dir", "build/release"})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(dir.ToPosix())

	// Output:
	// build/release
}
