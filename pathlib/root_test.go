package pathlib

import (
	"context"
	"io/fs"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// rootOperation is an operation of a Root on name, for the tables that run
// every operation on one name.
type rootOperation struct {
	// name names the operation in the subtest.
	name string

	// run runs the operation on name.
	run func(r *Root, name *Path) error
}

// hostileTree is a Root whose directory holds symlinks that lead outside it,
// next to a directory with a secret file outside the root.
type hostileTree struct {
	// root is the open root.
	root *Root

	// dir is the directory of the root.
	dir *Path

	// outside is the directory outside the root.
	outside *Path

	// secret is the file in outside.
	secret *Path
}

// secretContent is the content of the secret file outside a hostileTree.
const secretContent = "secret"

// setupRoot opens a Root on an empty temporary directory and closes it when
// the test ends.
func setupRoot(t *testing.T) (*Root, *Path) {
	t.Helper()

	dir := createTempDir(t, setupTempDir(t), "root")
	root, err := OpenRoot(dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = root.Close() })

	return root, dir
}

// setupHostileTree creates a hostileTree. Below the root, "out" is a relative
// symlink to the outside directory and "abs" an absolute one. "dir/up" is a
// relative symlink to the secret file, and "dir/file" a regular file. "in" is
// a symlink to "dir", which stays inside.
func setupHostileTree(t *testing.T) *hostileTree {
	t.Helper()

	base := setupTempDir(t)
	outside := createTempDir(t, base, "outside")
	secret := writeTempFile(t, outside, "secret.txt", secretContent)

	dir := createTempDir(t, base, "root")
	writeTempFile(t, dir, "dir/file.txt", "inside")
	createTempSymlinkRel(t, dir, "../outside", "out")
	createTempSymlinkAbs(t, base, "outside", "root/abs")
	createTempSymlinkRel(t, dir, "../../outside/secret.txt", "dir/up")
	createTempSymlinkRel(t, dir, "dir", "in")

	root, err := OpenRoot(dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = root.Close() })

	return &hostileTree{root: root, dir: dir, outside: outside, secret: secret}
}

// requireOutsideUntouched asserts that the outside directory of tree holds the
// secret file alone, with its content.
func (h *hostileTree) requireOutsideUntouched(t *testing.T) {
	t.Helper()

	entries, err := os.ReadDir(h.outside.String())
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, "secret.txt", entries[0].Name())

	content, err := os.ReadFile(h.secret.String())
	require.NoError(t, err)
	require.Equal(t, secretContent, string(content))
}

// rootOperations returns every operation of a Root that follows the name or
// creates an entry below it.
func rootOperations() []rootOperation {
	return []rootOperation{
		{"ReadFile", func(r *Root, name *Path) error { _, err := r.ReadFile(name); return err }},
		{"WriteString", func(r *Root, name *Path) error { _, err := r.WriteString(name, "x"); return err }},
		{"AppendString", func(r *Root, name *Path) error { _, err := r.AppendString(name, "x"); return err }},
		{"OpenFile", func(r *Root, name *Path) error {
			f, err := r.OpenFile(name)
			if err == nil {
				_ = f.Close()
			}
			return err
		}},
		{"Stat", func(r *Root, name *Path) error { _, err := r.Stat(name); return err }},
		{"SetMode", func(r *Root, name *Path) error { return r.SetMode(name, 0o600) }},
		{"SetTimes", func(r *Root, name *Path) error { return r.SetTimes(name, time.Now(), time.Now()) }},
		{"Copy from", func(r *Root, name *Path) error { return r.Copy(name, NewPathFromPosix("copy")) }},
		{"Walk", func(r *Root, name *Path) error { return r.Walk(name, func(*Path) error { return nil }) }},
		{"Glob", func(r *Root, name *Path) error { _, err := r.Glob(name, "*"); return err }},
	}
}

// rootCreatingOperations returns the operations of a Root that create or
// remove the entry at the name itself.
func rootCreatingOperations() []rootOperation {
	return []rootOperation{
		{"CreateFile", func(r *Root, name *Path) error { return r.CreateFile(name) }},
		{"MkDir", func(r *Root, name *Path) error { return r.MkDir(name) }},
		{"MkDirWithOptions", func(r *Root, name *Path) error {
			_, err := r.MkDirWithOptions(name, DirOptions{CreateAll: true})
			return err
		}},
		{"CreateSymlink", func(r *Root, name *Path) error { return r.CreateSymlink(NewPathFromPosix("x"), name) }},
		{"Remove", func(r *Root, name *Path) error { return r.Remove(name) }},
		{"RemoveAll", func(r *Root, name *Path) error { return r.RemoveAll(name) }},
		{"Copy to", func(r *Root, name *Path) error { return r.Copy(NewPathFromPosix("dir/file.txt"), name) }},
		{"Move to", func(r *Root, name *Path) error { return r.Move(NewPathFromPosix("dir/file.txt"), name) }},
		{"Lstat", func(r *Root, name *Path) error { _, err := r.Lstat(name); return err }},
		{"OpenRoot", func(r *Root, name *Path) error {
			sub, err := r.OpenRoot(name)
			if err == nil {
				_ = sub.Close()
			}
			return err
		}},
	}
}

func TestOpenRoot(t *testing.T) {
	t.Parallel()

	base := setupTempDir(t)
	dir := createTempDir(t, base, "dir")
	file := writeTempFile(t, base, "file.txt", "")

	t.Run("Directory", func(t *testing.T) {
		t.Parallel()

		root, err := OpenRoot(dir)
		require.NoError(t, err)
		t.Cleanup(func() { _ = root.Close() })

		require.True(t, root.Path().Equals(dir))
		require.True(t, root.Boundary().Path().Equals(dir))
	})

	t.Run("Symlink to a directory", func(t *testing.T) {
		t.Parallel()

		link := createTempSymlinkAbs(t, base, "dir", "link")

		root, err := OpenRoot(link)
		require.NoError(t, err)
		t.Cleanup(func() { _ = root.Close() })
	})

	t.Run("Missing path", func(t *testing.T) {
		t.Parallel()

		_, err := OpenRoot(base.JoinStrings("missing"))
		require.ErrorIs(t, err, ErrNotExist)
	})

	t.Run("File", func(t *testing.T) {
		t.Parallel()

		_, err := OpenRoot(file)
		require.ErrorIs(t, err, ErrNotDir)
	})
}

func TestRoot_Close(t *testing.T) {
	t.Parallel()

	root, dir := setupRoot(t)
	writeTempFile(t, dir, "file.txt", "content")

	require.NoError(t, root.Close())
	require.NoError(t, root.Close())

	_, err := root.ReadFile(NewPathFromPosix("file.txt"))
	require.ErrorIs(t, err, ErrRootClosed)
	require.ErrorIs(t, err, fs.ErrClosed)

	_, err = root.Stat(NewPathFromPosix("file.txt"))
	require.ErrorIs(t, err, ErrRootClosed)

	require.ErrorIs(t, root.CreateFile(NewPathFromPosix("new.txt")), ErrRootClosed)

	_, err = root.HostPath(NewPathFromPosix("file.txt"))
	require.ErrorIs(t, err, ErrRootClosed)

	// The lexical checks keep working.
	name, err := root.Boundary().JoinStrings("a")
	require.NoError(t, err)
	require.Equal(t, "a", name.ToPosix())
}

func TestRoot_OpenRoot(t *testing.T) {
	t.Parallel()

	tree := setupHostileTree(t)

	sub, err := tree.root.OpenRoot(NewPathFromPosix("dir"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = sub.Close() })

	require.True(t, sub.Path().Equals(tree.dir.JoinStrings("dir")))

	content, err := sub.ReadFileToString(NewPathFromPosix("file.txt"))
	require.NoError(t, err)
	require.Equal(t, "inside", content)

	// The sub root ends at its own directory.
	_, err = sub.ReadFile(NewPathFromPosix("../dir/file.txt"))
	require.ErrorIs(t, err, ErrOutsideRoot)

	_, err = sub.ReadFile(NewPathFromPosix("up"))
	require.Error(t, err)

	_, err = tree.root.OpenRoot(NewPathFromPosix("dir/file.txt"))
	require.ErrorIs(t, err, ErrNotDir)

	tree.requireOutsideUntouched(t)
}

func TestRoot_DelegatesNameChecks(t *testing.T) {
	t.Parallel()

	root, dir := setupRoot(t)
	boundary := root.Boundary()

	for _, name := range []string{".", "a", "a/b", "a/../b", "..", "a/../../b", "/etc", "nul"} {
		got, gotErr := root.JoinStrings(name)
		want, wantErr := boundary.JoinStrings(name)
		require.Equal(t, wantErr == nil, gotErr == nil, name)
		require.True(t, want.Equals(got), name)

		got, gotErr = root.Join(NewPathFromPosix(name))
		want, wantErr = boundary.Join(NewPathFromPosix(name))
		require.Equal(t, wantErr == nil, gotErr == nil, name)
		require.True(t, want.Equals(got), name)
	}

	for _, path := range []*Path{dir, dir.JoinStrings("a/b"), dir.Parent(), NewPathFromPosix("a")} {
		got, gotErr := root.Rel(path)
		want, wantErr := boundary.Rel(path)
		require.Equal(t, wantErr == nil, gotErr == nil, path.String())
		require.True(t, want.Equals(got), path.String())
	}
}

func TestRoot_RejectsEscapingNames(t *testing.T) {
	t.Parallel()

	operations := slices.Concat(rootOperations(), rootCreatingOperations())

	// The first names leave the root by their text, the others through a
	// symlink in the middle of the name.
	lexical := []string{"../outside/secret.txt", "dir/../../outside/secret.txt", "/etc/passwd"}
	throughSymlinks := []string{"out/secret.txt", "abs/secret.txt", "out/new.txt", "abs/new/dir"}

	for _, operation := range operations {
		for _, name := range slices.Concat(lexical, throughSymlinks) {
			t.Run(operation.name+" "+name, func(t *testing.T) {
				t.Parallel()

				tree := setupHostileTree(t)

				err := operation.run(tree.root, NewPathFromPosix(name))
				require.Error(t, err)
				if slices.Contains(lexical, name) {
					require.ErrorIs(t, err, ErrOutsideRoot)
				}

				tree.requireOutsideUntouched(t)
			})
		}
	}
}

func TestRoot_DoesNotFollowSymlinksOutside(t *testing.T) {
	t.Parallel()

	// "dir/up" is a symlink inside the root whose target is outside.
	for _, operation := range rootOperations() {
		t.Run(operation.name, func(t *testing.T) {
			t.Parallel()

			tree := setupHostileTree(t)

			require.Error(t, operation.run(tree.root, NewPathFromPosix("dir/up")))
			tree.requireOutsideUntouched(t)
		})
	}

	t.Run("Checks", func(t *testing.T) {
		t.Parallel()

		tree := setupHostileTree(t)
		up := NewPathFromPosix("dir/up")

		require.False(t, tree.root.Exists(up))
		require.False(t, tree.root.IsFile(up))
		require.True(t, tree.root.LExists(up))
		require.True(t, tree.root.IsSymlink(up))

		target, err := tree.root.ReadSymlinkTarget(up)
		require.NoError(t, err)
		require.Equal(t, "../../outside/secret.txt", target.ToPosix())
	})
}

func TestRoot_CreateSymlink(t *testing.T) {
	t.Parallel()

	cases := []TestCase[[2]string, bool]{
		{Name: "target beside the link", Input: [2]string{"dir/file.txt", "link"}, Expect: true},
		{Name: "target above the link", Input: [2]string{"../dir/file.txt", "sub/link"}, Expect: true},
		{Name: "target above the root", Input: [2]string{"../outside/secret.txt", "link"}, Expect: false},
		{Name: "target above the root from below", Input: [2]string{"../../x", "sub/link"}, Expect: false},
		{Name: "absolute target", Input: [2]string{"/etc/passwd", "link"}, Expect: false},
	}

	runForResults(t, cases, func(t *testing.T, input [2]string, expect bool) {
		t.Helper()

		tree := setupHostileTree(t)
		createTempDir(t, tree.dir, "sub")

		err := tree.root.CreateSymlink(NewPathFromPosix(input[0]), NewPathFromPosix(input[1]))
		if !expect {
			require.ErrorIs(t, err, ErrOutsideRoot)
			requireLExists(t, false, tree.dir.JoinStrings(input[1]))
			return
		}

		require.NoError(t, err)
		require.True(t, tree.root.IsSymlink(NewPathFromPosix(input[1])))
	})
}

func TestRoot_Copy_Symlinks(t *testing.T) {
	t.Parallel()

	t.Run("Relative target is rebased", func(t *testing.T) {
		t.Parallel()

		root, dir := setupRoot(t)
		writeTempFile(t, dir, "target.txt", "content")
		createTempSymlinkRel(t, dir, "../target.txt", "a/link")
		createTempDir(t, dir, "b/c")

		require.NoError(t, root.Copy(NewPathFromPosix("a/link"), NewPathFromPosix("b/c/link")))

		target, err := root.ReadSymlinkTarget(NewPathFromPosix("b/c/link"))
		require.NoError(t, err)
		require.Equal(t, "../../target.txt", target.ToPosix())

		content, err := root.ReadFileToString(NewPathFromPosix("b/c/link"))
		require.NoError(t, err)
		require.Equal(t, "content", content)
	})

	t.Run("Target outside is refused", func(t *testing.T) {
		t.Parallel()

		tree := setupHostileTree(t)

		err := tree.root.Copy(NewPathFromPosix("dir/up"), NewPathFromPosix("up"))
		require.ErrorIs(t, err, ErrOutsideRoot)
		requireLExists(t, false, tree.dir.JoinStrings("up"))
	})

	t.Run("Move with a target outside is refused", func(t *testing.T) {
		t.Parallel()

		tree := setupHostileTree(t)

		err := tree.root.Move(NewPathFromPosix("dir/up"), NewPathFromPosix("up"))
		require.ErrorIs(t, err, ErrOutsideRoot)
		requireLExists(t, true, tree.dir.JoinStrings("dir/up"))
		requireLExists(t, false, tree.dir.JoinStrings("up"))
	})
}

func TestRoot_HostPath(t *testing.T) {
	t.Parallel()

	cases := []TestCase[string, string]{
		{Name: "base", Input: ".", Expect: "."},
		{Name: "file", Input: "dir/file.txt", Expect: "dir/file.txt"},
		{Name: "missing names", Input: "missing/a/b", Expect: "missing/a/b"},
		{Name: "below a file", Input: "dir/file.txt/a", Expect: "dir/file.txt/a"},
		{Name: "symlink inside", Input: "in/file.txt", Expect: "in/file.txt"},
		{Name: "symlink outside", Input: "out/secret.txt", Error: true},
		{Name: "absolute symlink", Input: "abs", Error: true},
		{Name: "final symlink outside", Input: "dir/up", Error: true},
		{Name: "dot-dot", Input: "../outside", Error: true},
	}

	runForResultsE(t, cases, func(t *testing.T, input string, expect string, expectError bool) {
		t.Helper()

		tree := setupHostileTree(t)

		host, err := tree.root.HostPath(NewPathFromPosix(input))
		require.Equal(t, !expectError, tree.root.Contains(tree.dir.JoinStrings(input)))

		if expectError {
			require.ErrorIs(t, err, ErrOutsideRoot)
			return
		}

		require.NoError(t, err)
		require.True(t, host.Equals(tree.dir.JoinStrings(expect)), host.String())
	})
}

func TestRoot_HostPath_SymlinkLoop(t *testing.T) {
	t.Parallel()

	root, dir := setupRoot(t)
	createTempSymlinkRel(t, dir, "b", "a")
	createTempSymlinkRel(t, dir, "a", "b")

	_, err := root.HostPath(NewPathFromPosix("a/x"))
	require.ErrorIs(t, err, ErrResolve)
	require.False(t, root.Contains(dir.JoinStrings("a")))
}

func TestRoot_Contains(t *testing.T) {
	t.Parallel()

	tree := setupHostileTree(t)

	require.True(t, tree.root.Contains(tree.dir))
	require.False(t, tree.root.Contains(tree.outside))
	require.False(t, tree.root.Contains(tree.secret))
	require.False(t, tree.root.Contains(NewPathFromPosix("dir")))
}

func TestRoot_Files(t *testing.T) {
	t.Parallel()

	root, dir := setupRoot(t)
	file := NewPathFromPosix("a/file.txt")

	require.NoError(t, root.MkDir(NewPathFromPosix("a")))
	require.ErrorIs(t, root.MkDir(NewPathFromPosix("a")), ErrDirExist)

	created, err := root.MkDirWithOptions(NewPathFromPosix("x/y/z"), DirOptions{CreateAll: true})
	require.NoError(t, err)
	require.True(t, created)
	require.True(t, root.IsEmptyDir(NewPathFromPosix("x/y/z")))

	require.NoError(t, root.CreateFile(file))
	require.ErrorIs(t, root.CreateFile(file), ErrFileExist)

	created, err = root.CreateFileWithOptions(file, FileOptions{ExistOk: true})
	require.NoError(t, err)
	require.False(t, created)

	_, err = root.WriteString(file, "one")
	require.NoError(t, err)
	_, err = root.AppendString(file, "two")
	require.NoError(t, err)
	_, err = root.AppendBytes(file, []byte("three"))
	require.NoError(t, err)

	content, err := root.ReadFileToString(file)
	require.NoError(t, err)
	require.Equal(t, "onetwothree", content)

	_, err = root.WriteBytes(file, []byte("bytes"))
	require.NoError(t, err)
	_, err = root.WriteStringWithOptions(NewPathFromPosix("a/other.txt"), "new", FileOptions{})
	require.NoError(t, err)
	_, err = root.WriteBytesWithOptions(NewPathFromPosix("a/other.txt"), []byte("again"), FileOptions{})
	require.ErrorIs(t, err, ErrFileExist)

	data, err := root.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, "bytes", string(data))

	opened, err := root.OpenFile(file)
	require.NoError(t, err)
	require.NoError(t, opened.Close())

	opened, err = root.OpenFileWithOptions(file, OpenOptions{OpenMode: OpenRead})
	require.NoError(t, err)
	require.NoError(t, opened.Close())

	_, err = root.OpenFileWithOptions(NewPathFromPosix("a"), OpenOptions{})
	require.ErrorIs(t, err, ErrNotFile)

	// The file lies in the directory of the root on the host.
	hostContent, err := os.ReadFile(dir.JoinStrings("a/file.txt").String())
	require.NoError(t, err)
	require.Equal(t, "bytes", string(hostContent))
}

func TestRoot_Inspection(t *testing.T) {
	t.Parallel()

	root, dir := setupRoot(t)
	writeTempFile(t, dir, "a/file.txt", "content")
	createTempSymlinkRel(t, dir, "file.txt", "a/link")
	file := NewPathFromPosix("a/file.txt")
	link := NewPathFromPosix("a/link")

	require.True(t, root.IsFile(file))
	require.False(t, root.IsDir(file))
	require.True(t, root.IsDir(NewPathFromPosix("a")))
	require.False(t, root.IsEmptyDir(NewPathFromPosix("a")))
	require.True(t, root.Exists(link))
	require.True(t, root.LExists(link))
	require.False(t, root.Exists(NewPathFromPosix("missing")))
	require.True(t, root.IsSymlink(link))
	require.False(t, root.IsSymlink(file))
	require.False(t, root.IsBlockDevice(file))
	require.False(t, root.IsCharDevice(file))
	require.False(t, root.IsFIFO(file))
	require.False(t, root.IsSocket(file))
	require.True(t, root.EqualsFS(file, link))

	info, err := root.Stat(link)
	require.NoError(t, err)
	require.False(t, info.IsDir())
	require.Equal(t, int64(len("content")), info.Size())

	info, err = root.Lstat(link)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&ModeSymlink)

	_, err = root.Stat(NewPathFromPosix("missing"))
	require.ErrorIs(t, err, ErrNotExist)

	target, err := root.ReadSymlinkTarget(link)
	require.NoError(t, err)
	require.Equal(t, "file.txt", target.ToPosix())

	_, err = root.ReadSymlinkTarget(file)
	require.ErrorIs(t, err, ErrNotSymlink)
}

func TestRoot_ModesAndTimes(t *testing.T) {
	t.Parallel()

	root, dir := setupRoot(t)
	writeTempFile(t, dir, "file.txt", "")
	file := NewPathFromPosix("file.txt")

	require.NoError(t, root.SetMode(file, 0o600))
	info, err := root.Stat(file)
	require.NoError(t, err)
	require.Equal(t, effectiveFileMode(0o600), info.Mode().Perm())

	require.ErrorIs(t, root.SetMode(file, ModeDir|0o600), ErrInvalidFileMode)

	modTime := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	require.NoError(t, root.SetTimes(file, modTime, modTime))
	info, err = root.Stat(file)
	require.NoError(t, err)
	require.True(t, info.ModTime().Equal(modTime))
}

func TestRoot_CopyMoveRemove(t *testing.T) {
	t.Parallel()

	root, dir := setupRoot(t)
	writeTempFile(t, dir, "src/a.txt", "a")
	writeTempFile(t, dir, "src/sub/b.txt", "b")

	require.NoError(t, root.Copy(NewPathFromPosix("src"), NewPathFromPosix("copy")))
	src, copied := dir.JoinStrings("src"), dir.JoinStrings("copy")
	require.Equal(t, readDirEntries(t, src, src), readDirEntries(t, copied, copied))

	require.NoError(t, root.Move(NewPathFromPosix("copy"), NewPathFromPosix("moved")))
	require.False(t, root.Exists(NewPathFromPosix("copy")))
	require.True(t, root.IsFile(NewPathFromPosix("moved/sub/b.txt")))

	require.NoError(t, root.Rename(NewPathFromPosix("moved/a.txt"), "renamed.txt"))
	require.True(t, root.IsFile(NewPathFromPosix("moved/renamed.txt")))

	require.ErrorIs(t, root.Remove(NewPathFromPosix("moved")), ErrNotEmptyDir)
	require.NoError(t, root.Remove(NewPathFromPosix("moved/renamed.txt")))
	require.ErrorIs(t, root.Remove(NewPathFromPosix("moved/renamed.txt")), ErrNotExist)
	require.NoError(t, root.RemoveWithOptions(NewPathFromPosix("missing"), RemoveOptions{MissingOk: true}))
	require.NoError(t, root.RemoveAll(NewPathFromPosix("moved")))
	require.False(t, root.LExists(NewPathFromPosix("moved")))
}

func TestRoot_WalkAndGlob(t *testing.T) {
	t.Parallel()

	root, dir := setupRoot(t)
	writeTempFile(t, dir, "d/a.go", "")
	writeTempFile(t, dir, "d/b.txt", "")
	writeTempFile(t, dir, "d/sub/c.go", "")
	d := NewPathFromPosix("d")
	ctx := context.Background()

	var walked []string
	require.NoError(t, root.Walk(d, func(p *Path) error {
		walked = append(walked, p.ToPosix())
		return nil
	}))
	require.Equal(t, []string{"d/a.go", "d/b.txt", "d/sub"}, walked)

	walked = nil
	require.NoError(t, root.WalkContext(ctx, d, func(p *Path) error {
		walked = append(walked, p.ToPosix())
		return nil
	}))
	require.Len(t, walked, 3)

	entries, err := collectPaths(root.WalkSeq(d))
	require.NoError(t, err)
	require.Len(t, entries, 3)

	entries, err = collectPaths(root.WalkSeqContext(ctx, d))
	require.NoError(t, err)
	require.Len(t, entries, 3)

	walked = nil
	require.NoError(t, root.WalkR(d, func(p *Path, _ error) error {
		walked = append(walked, p.ToPosix())
		return nil
	}))
	require.Equal(t, []string{"d/a.go", "d/b.txt", "d/sub", "d/sub/c.go"}, walked)

	require.ErrorIs(t, root.WalkRContext(ctx, d, func(*Path, error) error { return errSimulated }), ErrWalkInterrupted)

	globbed := func(paths []*Path, err error) []string {
		require.NoError(t, err)
		names := make([]string, len(paths))
		for i, p := range paths {
			names[i] = p.ToPosix()
		}
		return names
	}

	options := GlobOptions{Filter: GlobOptionFilterFiles}
	require.Equal(t, []string{"d/a.go", "d/sub/c.go"}, globbed(root.Glob(d, "**/*.go")))
	require.Equal(t, []string{"d/a.go"}, globbed(root.GlobContext(ctx, d, "*.go")))
	require.Equal(t, []string{"d/a.go", "d/b.txt"}, globbed(root.GlobWithOptions(d, "*", options)))
	require.Equal(t, []string{"d/sub"}, globbed(root.GlobWithOptionsContext(ctx, d, "s*", GlobOptions{})))
	require.Equal(t, []string{"d/a.go"}, globbed(collectPaths(root.GlobSeq(d, "a*"))))
	require.Equal(t, []string{"d/a.go"}, globbed(collectPaths(root.GlobSeqContext(ctx, d, "a*"))))
	require.Equal(t, []string{"d/b.txt"}, globbed(collectPaths(root.GlobSeqWithOptions(d, "*.txt", options))))
	require.Equal(
		t, []string{"d/b.txt"}, globbed(collectPaths(root.GlobSeqWithOptionsContext(ctx, d, "*.txt", options))),
	)

	hasMatch, err := root.HasGlobMatchE(d, "*.go")
	require.NoError(t, err)
	require.True(t, hasMatch)
	require.False(t, root.HasGlobMatch(d, "*.md"))

	require.Equal(t, []string{"d/a.go", "d/b.txt", "d/sub"}, globbed(root.List(d, DefaultListOptions())))
	require.Equal(t, []string{"d/a.go", "d/b.txt", "d/sub/c.go"}, globbed(root.ListFiles(d, true)))
	require.Equal(t, []string{"d/sub"}, globbed(root.ListDirs(d, false)))
}

func TestRoot_FS(t *testing.T) {
	t.Parallel()

	tree := setupHostileTree(t)
	fsys := tree.root.FS()

	content, err := fs.ReadFile(fsys, "dir/file.txt")
	require.NoError(t, err)
	require.Equal(t, "inside", string(content))

	_, err = fs.ReadFile(fsys, "dir/up")
	require.Error(t, err)

	_, err = fs.ReadFile(fsys, "out/secret.txt")
	require.Error(t, err)
}
