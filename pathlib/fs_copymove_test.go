package pathlib

import (
	"io/fs"
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

//nolint:maintidx // The table of cases is long by design.
func TestCopy(t *testing.T) {
	t.Parallel()

	type Input struct {
		SrcRel string
		DstRel string
		Setup  func(*testing.T, *Path) // Setup for src/dst parents
	}

	type Expect struct {
		State []string // Expected final state of the overall root directory (relative paths to root)
	}

	cases := []TestCase[Input, Expect]{
		{
			Name: "Copy regular file",
			Input: Input{
				SrcRel: "src/file.txt",
				DstRel: "dst/new_file.txt",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "src/file.txt", "hello world")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				State: []string{"dst", "dst/new_file.txt", "src", "src/file.txt"},
			},
			Error: false,
		},
		{
			Name: "Copy file to existing file (should error)",
			Input: Input{
				SrcRel: "src/file.txt",
				DstRel: "dst/existing_file.txt",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "src/file.txt", "src content")
					writeTempFile(t, root, "dst/existing_file.txt", "dst content")
				},
			},
			Expect: Expect{},
			Error:  true,
		},
		{
			Name: "Copy file to existing directory (should error)",
			Input: Input{
				SrcRel: "src/file.txt",
				DstRel: "dst_dir",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "src/file.txt", "content")
					createTempDir(t, root, "dst_dir")
				},
			},
			Expect: Expect{},
			Error:  true,
		},
		{
			Name: "Copy empty directory",
			Input: Input{
				SrcRel: "src_empty_dir",
				DstRel: "dst/new_empty_dir",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					createTempDir(t, root, "src_empty_dir")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				State: []string{"dst", "dst/new_empty_dir", "src_empty_dir"},
			},
			Error: false,
		},
		{
			Name: "Copy directory with files",
			Input: Input{
				SrcRel: "src_dir",
				DstRel: "dst/new_dir",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					srcDir := createTempDir(t, root, "src_dir")
					writeTempFile(t, srcDir, "file1.txt", "content1")
					writeTempFile(t, srcDir, "file2.log", "content2")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				State: []string{"dst", "dst/new_dir", "dst/new_dir/file1.txt", "dst/new_dir/file2.log", "src_dir", "src_dir/file1.txt", "src_dir/file2.log"},
			},
			Error: false,
		},
		{
			Name: "Copy directory with nested structure",
			Input: Input{
				SrcRel: "src_parent",
				DstRel: "dst/copied_parent",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					srcParent := createTempDir(t, root, "src_parent")
					writeTempFile(t, srcParent, "root_file.txt", "")
					subdir1 := createTempDir(t, srcParent, "subdir1")
					writeTempFile(t, subdir1, "nested_file.md", "")
					subdir2 := createTempDir(t, subdir1, "subdir2")
					writeTempFile(t, subdir2, "deep_file.json", "")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				State: []string{
					"dst",
					"dst/copied_parent",
					"dst/copied_parent/root_file.txt",
					"dst/copied_parent/subdir1",
					"dst/copied_parent/subdir1/nested_file.md",
					"dst/copied_parent/subdir1/subdir2",
					"dst/copied_parent/subdir1/subdir2/deep_file.json",
					"src_parent",
					"src_parent/root_file.txt",
					"src_parent/subdir1",
					"src_parent/subdir1/nested_file.md",
					"src_parent/subdir1/subdir2",
					"src_parent/subdir1/subdir2/deep_file.json",
				},
			},
			Error: false,
		},
		{
			Name: "Copy directory to existing non-empty directory (should error)",
			Input: Input{
				SrcRel: "src_dir",
				DstRel: "dst_dir",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					srcDir := createTempDir(t, root, "src_dir")
					writeTempFile(t, srcDir, "file.txt", "")
					dstDir := createTempDir(t, root, "dst_dir")
					writeTempFile(t, dstDir, "existing_file.txt", "")
				},
			},
			Expect: Expect{},
			Error:  true,
		},
		{
			Name: "Copy absolute symlink to file",
			Input: Input{
				SrcRel: "link_to_file",
				DstRel: "dst/new_link",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "target.txt", "symlink target content")
					createTempSymlinkAbs(t, root, "target.txt", "link_to_file")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				State: []string{"dst", "dst/new_link", "link_to_file", "target.txt"},
			},
			Error: false,
		},
		{
			Name: "Copy relative symlink to file",
			Input: Input{
				SrcRel: "link_to_file",
				DstRel: "dst/new_link",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "target.txt", "symlink target content")
					createTempSymlinkRel(t, root, "target.txt", "link_to_file")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				State: []string{"dst", "dst/new_link", "link_to_file", "target.txt"},
			},
			Error: false,
		},
		{
			Name: "Copy symlink to directory",
			Input: Input{
				SrcRel: "link_to_dir",
				DstRel: "dst/new_link_dir",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					createTempDir(t, root, "target_dir")
					createTempSymlinkAbs(t, root, "target_dir", "link_to_dir")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				State: []string{"dst", "dst/new_link_dir", "link_to_dir", "target_dir"},
			},
			Error: false,
		},
		{
			Name: "Source path does not exist",
			Input: Input{
				SrcRel: "non_existent_src",
				DstRel: "dst/target",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{},
			Error:  true,
		},
		{
			Name: "Destination parent does not exist",
			Input: Input{
				SrcRel: "src/file.txt",
				DstRel: "non_existent_parent/target.txt",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "src/file.txt", "")
				},
			},
			Expect: Expect{},
			Error:  true,
		},
	}

	runForResultsE(t, cases, func(t *testing.T, input Input, expect Expect, expectError bool) {
		t.Helper()

		root := setupTempDir(t)
		input.Setup(t, root)

		srcPath := root.JoinStrings(input.SrcRel)
		dstPath := root.JoinStrings(input.DstRel)

		err := Copy(srcPath, dstPath)

		if expectError {
			require.ErrorIs(t, err, ErrPathlib)
		} else {
			require.NoError(t, err)

			// Verify the state of the *entire* root to capture all changes
			// correctly.
			finalRootState := readDirEntries(t, root, root)
			// The cases share their slices, so a sorted clone is compared.
			expect.State = slices.Clone(expect.State)
			slices.Sort(expect.State)
			require.Equal(t, expect.State, finalRootState)

			// Additional checks for symlinks
			if srcPath.IsSymlink() {
				require.True(t, dstPath.IsSymlink(), "Destination should be a symlink")

				// Test both targets target same file
				originalTarget, err := srcPath.ReadSymlinkTarget()
				require.NoError(t, err)
				originalTarget, err = originalTarget.AbsoluteFrom(srcPath.Parent())
				require.NoError(t, err)

				copiedTarget, err := dstPath.ReadSymlinkTarget()
				require.NoError(t, err)
				copiedTarget, err = copiedTarget.AbsoluteFrom(dstPath.Parent())
				require.NoError(t, err)

				require.Equal(t, originalTarget.ToPosix(), copiedTarget.ToPosix(), "Copied symlink target should match original")
				require.True(t, originalTarget.EqualsFS(copiedTarget), "Symlinks do not point to same file on fs")
			}
		}
	})
}

func TestCopy_RelativeSymlinkTarget(t *testing.T) {
	t.Parallel()

	type Input struct {
		SrcRel      string // the copied path, relative to the root
		DstRel      string // the destination, relative to the root
		LinkRel     string // the copied symlink, relative to the root
		AbsoluteSrc bool   // pass the source as an absolute path
		AbsoluteDst bool   // pass the destination as an absolute path
	}

	cases := []TestCase[Input, string]{
		{
			Name:   "Relative source and destination",
			Input:  Input{SrcRel: "src/link", DstRel: "dst/link", LinkRel: "dst/link"},
			Expect: "../target.txt",
		},
		{
			Name:   "Relative source and absolute destination",
			Input:  Input{SrcRel: "src/link", DstRel: "dst/link", LinkRel: "dst/link", AbsoluteDst: true},
			Expect: "../target.txt",
		},
		{
			Name:   "Absolute source and relative destination",
			Input:  Input{SrcRel: "src/link", DstRel: "dst/link", LinkRel: "dst/link", AbsoluteSrc: true},
			Expect: "../target.txt",
		},
		{
			Name:   "Destination at another depth",
			Input:  Input{SrcRel: "src/link", DstRel: "dst/deep/link", LinkRel: "dst/deep/link"},
			Expect: "../../target.txt",
		},
		{
			Name:   "Symlink inside a copied directory",
			Input:  Input{SrcRel: "src", DstRel: "dst/copy", LinkRel: "dst/copy/link"},
			Expect: "../../target.txt",
		},
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()

			root := setupRelativeTempDir(t)
			writeTempFile(t, root, "target.txt", "content")
			createTempSymlinkRel(t, root, "../target.txt", "src/link")
			createTempDir(t, root, "dst/deep")

			absoluteRoot, err := root.MakeAbsolute()
			require.NoError(t, err)

			srcRoot := root
			if c.Input.AbsoluteSrc {
				srcRoot = absoluteRoot
			}
			dstRoot := root
			if c.Input.AbsoluteDst {
				dstRoot = absoluteRoot
			}

			err = Copy(srcRoot.JoinStrings(c.Input.SrcRel), dstRoot.JoinStrings(c.Input.DstRel))
			require.NoError(t, err)

			link := root.JoinStrings(c.Input.LinkRel)
			target, err := link.ReadSymlinkTarget()
			require.NoError(t, err)
			require.Equal(t, c.Expect, target.ToPosix())

			content, err := ReadFileToString(link)
			require.NoError(t, err)
			require.Equal(t, "content", content, "the copied symlink resolves to the original target")
		})
	}
}

func TestCopyFromFS(t *testing.T) {
	t.Parallel()

	source := fstest.MapFS{
		"a.txt":      {Data: []byte("a")},
		"dir/b.txt":  {Data: []byte("b")},
		"dir/empty":  {Mode: fs.ModeDir},
		"dir/link":   {Data: []byte("b.txt"), Mode: fs.ModeSymlink},
		"nested/x/y": {Data: []byte("y")},
		"nested/x/z": {Mode: fs.ModeDir},
	}
	copied := []string{
		"a.txt", "dir", "dir/b.txt", "dir/empty", "dir/link",
		"nested", "nested/x", "nested/x/y", "nested/x/z",
	}

	t.Run("copies into a missing directory", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		destination := root.JoinStrings("copy")

		require.NoError(t, CopyFromFS(source, destination))
		require.Equal(t, copied, readDirEntries(t, destination, destination))

		content, err := ReadFileToString(destination.JoinStrings("dir", "b.txt"))
		require.NoError(t, err)
		require.Equal(t, "b", content)
	})

	t.Run("copies into an empty directory", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		destination := createTempDir(t, root, "copy")

		require.NoError(t, CopyFromFS(source, destination))
		require.Equal(t, copied, readDirEntries(t, destination, destination))
	})

	t.Run("copies a symlink as a symlink", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		destination := root.JoinStrings("copy")

		require.NoError(t, CopyFromFS(source, destination))
		link := destination.JoinStrings("dir", "link")
		require.True(t, link.IsSymlink())

		target, err := link.ReadSymlinkTarget()
		require.NoError(t, err)
		require.True(t, target.EqualsString("b.txt"))
	})

	t.Run("copies the file system of a Path", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		writeTempFile(t, root, "src/a.txt", "a")
		writeTempFile(t, root, "src/dir/b.txt", "b")
		destination := root.JoinStrings("copy")

		require.NoError(t, CopyFromFS(root.JoinStrings("src").FS(), destination))
		require.Equal(t, []string{"a.txt", "dir", "dir/b.txt"}, readDirEntries(t, destination, destination))
	})

	type Input struct {
		DestinationRel string
		Setup          func(*testing.T, *Path)
	}

	cases := []TestCase[Input, error]{
		{
			Name:   "missing parent directory",
			Input:  Input{DestinationRel: "missing/copy"},
			Expect: ErrParentNotExist,
		},
		{
			Name: "directory with entries",
			Input: Input{
				DestinationRel: "copy",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()
					writeTempFile(t, root, "copy/other.txt", "")
				},
			},
			Expect: ErrNotEmptyDir,
		},
		{
			Name: "existing file",
			Input: Input{
				DestinationRel: "copy",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()
					writeTempFile(t, root, "copy", "")
				},
			},
			Expect: ErrNotDir,
		},
		{
			Name: "broken symlink",
			Input: Input{
				DestinationRel: "copy",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()
					createTempSymlinkAbs(t, root, "missing", "copy")
				},
			},
			Expect: ErrExist,
		},
	}

	runForResults(t, cases, func(t *testing.T, input Input, expect error) {
		t.Helper()

		root := setupTempDir(t)
		if input.Setup != nil {
			input.Setup(t, root)
		}

		err := CopyFromFS(source, root.JoinStrings(input.DestinationRel))
		require.ErrorIs(t, err, expect)
		requireLExists(t, false, root.JoinStrings(input.DestinationRel, "a.txt"), "nothing is copied")
	})
}

func TestMove(t *testing.T) {
	t.Parallel()

	type Input struct {
		SrcRel string
		DstRel string
		Setup  func(*testing.T, *Path) // Setup for src/dst parents
	}
	type Expect struct {
		FinalState []string // Expected final state of the overall root directory (relative paths to root)
	}

	cases := []TestCase[Input, Expect]{
		{
			Name: "Move file to new location",
			Input: Input{
				SrcRel: "src/file.txt",
				DstRel: "dst/moved_file.txt",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "src/file.txt", "content")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				FinalState: []string{"dst", "dst/moved_file.txt", "src"}, // src dir remains, but is empty
			},
			Error: false,
		},
		{
			Name: "Move file overwriting existing file (should fail)",
			Input: Input{
				SrcRel: "src/file.txt",
				DstRel: "dst/existing_file.txt",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "src/file.txt", "new content")
					writeTempFile(t, root, "dst/existing_file.txt", "old content")
				},
			},
			Expect: Expect{FinalState: []string{"dst", "dst/existing_file.txt", "src", "src/file.txt"}},
			Error:  true,
		},
		{
			Name: "Move empty directory to new location",
			Input: Input{
				SrcRel: "src_dir",
				DstRel: "dst/moved_dir",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					createTempDir(t, root, "src_dir")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				FinalState: []string{"dst", "dst/moved_dir"},
			},
			Error: false,
		},
		{
			Name: "Move directory with content to new location",
			Input: Input{
				SrcRel: "src_dir",
				DstRel: "dst/moved_dir",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					srcDir := createTempDir(t, root, "src_dir")
					writeTempFile(t, srcDir, "file.txt", "")
					createTempDir(t, srcDir, "subdir")
					writeTempFile(t, srcDir.JoinStrings("subdir"), "nested.log", "")
					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{
				FinalState: []string{
					"dst", "dst/moved_dir", "dst/moved_dir/file.txt",
					"dst/moved_dir/subdir", "dst/moved_dir/subdir/nested.log",
				},
			},
			Error: false,
		},
		{
			Name: "Move directory to existing empty directory",
			Input: Input{
				SrcRel: "src_dir",
				DstRel: "dst/existing_empty_dir",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					srcDir := createTempDir(t, root, "src_dir")
					writeTempFile(t, srcDir, "file.txt", "")
					createTempDir(t, root, "dst/existing_empty_dir")
				},
			},
			Expect: Expect{
				FinalState: []string{"dst", "dst/existing_empty_dir", "dst/existing_empty_dir/file.txt"},
			},
			Error: false,
		},
		{
			Name: "Source path does not exist",
			Input: Input{
				SrcRel: "non_existent_src",
				DstRel: "dst/target",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					createTempDir(t, root, "dst")
				},
			},
			Expect: Expect{FinalState: []string{"dst"}},
			Error:  true,
		},
		{
			Name: "Destination parent does not exist",
			Input: Input{
				SrcRel: "src/file.txt",
				DstRel: "non_existent_parent/target.txt",
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "src/file.txt", "")
				},
			},
			Expect: Expect{FinalState: []string{"src", "src/file.txt"}},
			Error:  true,
		},
		{
			Name: "Move file to existing non-empty directory (should fail)",
			Input: Input{
				SrcRel: "src/file.txt",
				DstRel: "dst_dir", // This *is* a directory
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					writeTempFile(t, root, "src/file.txt", "content")
					dstDir := createTempDir(t, root, "dst_dir")
					writeTempFile(t, dstDir, "other_file.txt", "") // Make it non-empty
				},
			},
			Expect: Expect{
				FinalState: []string{"dst_dir", "dst_dir/other_file.txt", "src", "src/file.txt"}, // Source should still exist
			},
			Error: true,
		},
		{
			Name: "Move directory to existing non-empty directory (should fail)",
			Input: Input{
				SrcRel: "src_dir",
				DstRel: "dst_dir", // This *is* a directory
				Setup: func(t *testing.T, root *Path) {
					t.Helper()

					createTempDir(t, root, "src_dir")
					writeTempFile(t, root.JoinStrings("src_dir"), "file.txt", "")
					dstDir := createTempDir(t, root, "dst_dir")
					writeTempFile(t, dstDir, "other_file.txt", "") // Make it non-empty
				},
			},
			Expect: Expect{
				FinalState: []string{"dst_dir", "dst_dir/other_file.txt", "src_dir", "src_dir/file.txt"}, // Source should still exist
			},
			Error: true,
		},
	}

	runForResultsE(t, cases, func(t *testing.T, input Input, expect Expect, expectError bool) {
		t.Helper()

		root := setupTempDir(t)
		input.Setup(t, root) // Setup initial state

		srcPath := root.JoinStrings(input.SrcRel)
		dstPath := root.JoinStrings(input.DstRel)

		err := Move(srcPath, dstPath)

		if expectError {
			require.ErrorIs(t, err, ErrPathlib)
		} else {
			require.NoError(t, err)
		}

		finalRootState := readDirEntries(t, root, root)
		// The cases share their slices, so a sorted clone is compared.
		expect.FinalState = slices.Clone(expect.FinalState)
		slices.Sort(expect.FinalState)
		require.Equal(t, expect.FinalState, finalRootState)
	})
}

func TestRename(t *testing.T) {
	t.Parallel()

	type Input struct {
		NewName string
		Setup   func(*testing.T, *Path) *Path
	}

	type Expect struct {
		FinalEntries []string // relative to root
	}

	cases := []TestCase[Input, Expect]{
		{
			Name: "Rename file",
			Input: Input{
				NewName: "renamed.txt",
				Setup: func(t *testing.T, root *Path) *Path {
					t.Helper()

					return writeTempFile(t, root, "original.txt", "content")
				},
			},
			Expect: Expect{FinalEntries: []string{"renamed.txt"}},
			Error:  false,
		},
		{
			Name: "Rename directory",
			Input: Input{
				NewName: "renamed_dir",
				Setup: func(t *testing.T, root *Path) *Path {
					t.Helper()

					dir := createTempDir(t, root, "original_dir")
					writeTempFile(t, dir, "child.txt", "")
					return dir
				},
			},
			Expect: Expect{FinalEntries: []string{"renamed_dir", "renamed_dir/child.txt"}},
			Error:  false,
		},
		{
			Name: "Rename to existing name (should error)",
			Input: Input{
				NewName: "existing.txt",
				Setup: func(t *testing.T, root *Path) *Path {
					t.Helper()

					writeTempFile(t, root, "existing.txt", "existing")
					return writeTempFile(t, root, "original.txt", "original")
				},
			},
			Expect: Expect{FinalEntries: []string{"existing.txt", "original.txt"}},
			Error:  true,
		},
	}

	runForResultsE(t, cases, func(t *testing.T, input Input, expect Expect, expectError bool) {
		t.Helper()

		root := setupTempDir(t)
		p := input.Setup(t, root)

		err := Rename(p, input.NewName)
		if expectError {
			require.ErrorIs(t, err, ErrPathlib)
		} else {
			require.NoError(t, err)
		}

		finalState := readDirEntries(t, root, root)
		// The cases share their slices, so a sorted clone is compared.
		expect.FinalEntries = slices.Clone(expect.FinalEntries)
		slices.Sort(expect.FinalEntries)
		require.Equal(t, expect.FinalEntries, finalState)
	})
}

func TestCopy_BrokenSymlinks(t *testing.T) {
	t.Parallel()

	t.Run("broken symlink is copied as symlink", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := createTempSymlinkRel(t, root, "missing", "link")
		dst := root.JoinStrings("copy")

		require.NoError(t, Copy(src, dst))
		require.True(t, dst.IsSymlink())
		target, err := dst.ReadSymlinkTarget()
		require.NoError(t, err)
		require.True(t, target.EqualsString("missing"))
	})

	t.Run("directory containing a broken symlink is copied", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := createTempDir(t, root, "src")
		writeTempFile(t, src, "file.txt", "")
		createTempSymlinkRel(t, root, "missing", "src/link")
		dst := root.JoinStrings("dst")

		require.NoError(t, Copy(src, dst))
		require.True(t, dst.JoinStrings("file.txt").IsFile())
		require.True(t, dst.JoinStrings("link").IsSymlink())
	})

	t.Run("file is not copied through a broken symlink", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := writeTempFile(t, root, "src.txt", "content")
		link := createTempSymlinkAbs(t, root, "target.txt", "link")

		err := Copy(src, link)
		require.ErrorIs(t, err, ErrExist)
		require.True(t, link.IsSymlink(), "the link is left in place")
		requireLExists(t, false, root.JoinStrings("target.txt"), "the link target is not created")
	})

	t.Run("directory is not copied onto a broken symlink", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := createTempDir(t, root, "src")
		link := createTempSymlinkAbs(t, root, "target_dir", "link")

		err := Copy(src, link)
		require.ErrorIs(t, err, ErrExist)
		require.True(t, link.IsSymlink(), "the link is left in place")
		requireLExists(t, false, root.JoinStrings("target_dir"), "the link target is not created")
	})
}

func TestMove_BrokenSymlinks(t *testing.T) {
	t.Parallel()

	t.Run("broken symlink is moved", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := createTempSymlinkRel(t, root, "missing", "link")
		dst := root.JoinStrings("moved")

		require.NoError(t, Move(src, dst))
		requireLExists(t, false, src)
		require.True(t, dst.IsSymlink())
	})

	t.Run("file is not moved onto a broken symlink", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := writeTempFile(t, root, "src.txt", "content")
		link := createTempSymlinkAbs(t, root, "missing", "link")

		require.ErrorIs(t, Move(src, link), ErrExist)
		require.True(t, src.IsFile(), "the source is left in place")
		require.True(t, link.IsSymlink(), "the link is not replaced")
	})
}

func TestMoveEntry(t *testing.T) {
	t.Parallel()

	t.Run("file keeps its content and mode", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := writeTempFile(t, root, "src.txt", "content")
		dst := root.JoinStrings("dst.txt")
		info, err := os.Lstat(src.String())
		require.NoError(t, err)

		moved, err := moveEntry(hostFS{}, src, dst, info, DefaultMoveOptions())
		require.NoError(t, err)
		require.True(t, moved)
		requireLExists(t, false, src)

		content, err := os.ReadFile(dst.String())
		require.NoError(t, err)
		require.Equal(t, "content", string(content))

		dstInfo, err := os.Lstat(dst.String())
		require.NoError(t, err)
		require.Equal(t, info.Mode(), dstInfo.Mode())
	})

	t.Run("read-only file stays read-only", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := writeTempFile(t, root, "src.txt", "content")
		require.NoError(t, SetMode(src, 0o444))
		dst := root.JoinStrings("dst.txt")
		info, err := os.Lstat(src.String())
		require.NoError(t, err)

		moved, err := moveEntry(hostFS{}, src, dst, info, DefaultMoveOptions())
		require.NoError(t, err)
		require.True(t, moved)

		dstInfo, err := os.Lstat(dst.String())
		require.NoError(t, err)
		require.Equal(t, info.Mode().Perm(), dstInfo.Mode().Perm())
	})

	t.Run("symlink keeps its target", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := createTempSymlinkRel(t, root, "missing", "link")
		dst := root.JoinStrings("moved")
		info, err := os.Lstat(src.String())
		require.NoError(t, err)

		moved, err := moveEntry(hostFS{}, src, dst, info, DefaultMoveOptions())
		require.NoError(t, err)
		require.True(t, moved)
		requireLExists(t, false, src)

		target, err := os.Readlink(dst.String())
		require.NoError(t, err)
		require.Equal(t, NewPath("missing").String(), target)
	})

	t.Run("file created at the destination after the check is kept", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := writeTempFile(t, root, "src.txt", "new")
		info, err := os.Lstat(src.String())
		require.NoError(t, err)

		// Move checks the destination before moveEntry runs, so a file that
		// appears in between reaches moveEntry.
		dst := writeTempFile(t, root, "dst.txt", "old")

		moved, err := moveEntry(hostFS{}, src, dst, info, DefaultMoveOptions())
		require.ErrorIs(t, err, ErrExist)
		require.False(t, moved)
		require.True(t, src.IsFile(), "the source is left in place")

		content, err := os.ReadFile(dst.String())
		require.NoError(t, err)
		require.Equal(t, "old", string(content), "the destination is not replaced")
	})

	t.Run("symlink is not created over a destination created after the check", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		src := createTempSymlinkRel(t, root, "missing", "link")
		info, err := os.Lstat(src.String())
		require.NoError(t, err)
		dst := writeTempFile(t, root, "dst.txt", "old")

		moved, err := moveEntry(hostFS{}, src, dst, info, DefaultMoveOptions())
		require.ErrorIs(t, err, ErrExist)
		require.False(t, moved)
		require.True(t, src.IsSymlink(), "the source is left in place")
		require.True(t, dst.IsFile(), "the destination is not replaced")
	})

	t.Run("source that cannot be removed leaves no new name", func(t *testing.T) {
		t.Parallel()

		if runningOnWindows || os.Geteuid() == 0 {
			t.Skip("directory permissions are not enforced")
		}

		root := setupTempDir(t)
		dir := createTempDir(t, root, "src")
		src := writeTempFile(t, dir, "file.txt", "content")
		dst := root.JoinStrings("dst.txt")
		info, err := os.Lstat(src.String())
		require.NoError(t, err)

		// The directory can be searched but not written, so the source can be
		// linked but not removed.
		require.NoError(t, os.Chmod(dir.String(), 0o555))       //nolint:gosec // The test needs a read-only directory.
		t.Cleanup(func() { _ = os.Chmod(dir.String(), 0o755) }) //nolint:gosec // Fixtures use common permissions.

		moved, err := moveEntry(hostFS{}, src, dst, info, DefaultMoveOptions())
		require.ErrorIs(t, err, ErrPermissionDenied)
		require.False(t, moved)
		requireLExists(t, false, dst, "the new name is removed again")
		require.True(t, src.IsFile(), "the source is left in place")
	})
}

// crossDeviceFS is the fileSystem of the host whose hard links and renames
// fail, as they fail across filesystems, so a move copies.
type crossDeviceFS struct {
	hostFS
}

// link fails as a hard link across filesystems fails.
func (crossDeviceFS) link(_, _ *Path) error {
	return errSimulated
}

// rename fails as a rename across filesystems fails.
func (crossDeviceFS) rename(_, _ *Path) error {
	return errSimulated
}

// setGroupOfTree sets the group of the entries below root at names to group,
// without following symlinks.
func setGroupOfTree(t *testing.T, root *Path, names []string, group int) {
	t.Helper()

	for _, name := range names {
		require.NoError(t, SetGroupWithOptions(root.JoinStrings(name), group, OwnerOptions{NoFollowSymlink: true}))
	}
}

func TestCopyWithOptions_PreserveOwner(t *testing.T) {
	t.Parallel()

	t.Run("Every entry keeps its owner", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		root := setupTempDir(t)
		src := createTempDir(t, root, "src")
		writeTempFile(t, root, "src/file.txt", "content")
		createTempDir(t, root, "src/sub")
		createTempSymlinkAbs(t, root, "src/file.txt", "src/link")

		names := []string{"", "file.txt", "sub", "link"}
		setGroupOfTree(t, src, names, otherGroup(t, defaultGroup(t, root)))

		dst := root.JoinStrings("dst")
		require.NoError(t, CopyWithOptions(src, dst, CopyOptions{PreserveOwner: true}))

		for _, name := range names {
			require.Equal(t, ownerOf(t, src.JoinStrings(name)), ownerOf(t, dst.JoinStrings(name)), name)
		}
	})

	t.Run("Setgid bit stays", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		root := setupTempDir(t)
		file := writeTempFile(t, root, "file.txt", "content")
		require.NoError(t, SetGroup(file, os.Getegid()))
		require.NoError(t, SetMode(file, ModeSetgid|0o755))

		info, err := file.Stat()
		require.NoError(t, err)
		if info.Mode()&ModeSetgid == 0 {
			t.Skip("the filesystem keeps no setgid bit")
		}

		plain, preserved := root.JoinStrings("plain"), root.JoinStrings("preserved")
		require.NoError(t, Copy(file, plain))
		require.NoError(t, CopyWithOptions(file, preserved, CopyOptions{PreserveOwner: true}))

		plainInfo, err := plain.Stat()
		require.NoError(t, err)
		preservedInfo, err := preserved.Stat()
		require.NoError(t, err)
		require.Equal(t, plainInfo.Mode(), preservedInfo.Mode(), "the change of the owner keeps the mode")
	})

	t.Run("Denied owner removes the entry", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)
		skipAsSuperuser(t)

		// A file of the system belongs to the superuser.
		source := NewPath("/etc/hosts")
		info, err := source.Stat()
		if err != nil {
			t.Skip("the system has no /etc/hosts")
		}
		owner, ok := info.Owner()
		require.True(t, ok)
		if owner.UID == os.Geteuid() {
			t.Skip("/etc/hosts belongs to the process")
		}

		dst := setupTempDir(t).JoinStrings("hosts")
		err = CopyWithOptions(source, dst, CopyOptions{PreserveOwner: true})
		require.ErrorIs(t, err, ErrPermissionDenied)
		requireLExists(t, false, dst, "no file with another owner remains")
	})

	t.Run("Unsupported on Windows", func(t *testing.T) {
		t.Parallel()

		if !runningOnWindows {
			t.Skip("the platform supports owners")
		}

		root := setupTempDir(t)
		file := writeTempFile(t, root, "file.txt", "content")
		dst := root.JoinStrings("dst")

		err := CopyWithOptions(file, dst, CopyOptions{PreserveOwner: true})
		require.ErrorIs(t, err, ErrUnsupported)
		requireLExists(t, false, dst, "nothing is created")
	})
}

func TestMoveWithOptions_PreserveOwner(t *testing.T) {
	t.Parallel()

	t.Run("Symlink keeps its owner", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		root := setupTempDir(t)
		writeTempFile(t, root, "target.txt", "content")
		link := createTempSymlinkAbs(t, root, "target.txt", "link")
		setGroupOfTree(t, root, []string{"link"}, otherGroup(t, defaultGroup(t, root)))
		owner := ownerOf(t, link)

		moved := root.JoinStrings("moved")
		require.NoError(t, MoveWithOptions(link, moved, MoveOptions{PreserveOwner: true}))
		require.Equal(t, owner, ownerOf(t, moved))
		requireLExists(t, false, link)
	})

	t.Run("Copied entries keep their owner", func(t *testing.T) {
		t.Parallel()
		skipWithoutOwners(t)

		root := setupTempDir(t)
		src := createTempDir(t, root, "src")
		writeTempFile(t, root, "src/file.txt", "content")
		createTempSymlinkAbs(t, root, "src/file.txt", "src/link")

		names := []string{"", "file.txt", "link"}
		setGroupOfTree(t, src, names, otherGroup(t, defaultGroup(t, root)))
		owners := map[string]Owner{}
		for _, name := range names {
			owners[name] = ownerOf(t, src.JoinStrings(name))
		}

		dst := root.JoinStrings("dst")
		require.NoError(t, move(crossDeviceFS{}, src, dst, MoveOptions{PreserveOwner: true}))
		requireLExists(t, false, src)

		for _, name := range names {
			require.Equal(t, owners[name], ownerOf(t, dst.JoinStrings(name)), name)
		}
	})

	t.Run("Hard linked file needs no owner", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		file := writeTempFile(t, root, "file.txt", "content")
		moved := root.JoinStrings("moved")

		require.NoError(t, MoveWithOptions(file, moved, MoveOptions{PreserveOwner: true}))
		requireLExists(t, false, file)
		requireLExists(t, true, moved)
	})

	t.Run("Copy is unsupported on Windows", func(t *testing.T) {
		t.Parallel()

		if !runningOnWindows {
			t.Skip("the platform supports owners")
		}

		root := setupTempDir(t)
		file := writeTempFile(t, root, "file.txt", "content")
		dst := root.JoinStrings("dst")

		err := move(crossDeviceFS{}, file, dst, MoveOptions{PreserveOwner: true})
		require.ErrorIs(t, err, ErrUnsupported)
		requireLExists(t, false, dst, "nothing is created")
		requireLExists(t, true, file, "the source stays")
	})
}
