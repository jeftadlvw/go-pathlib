package pathlib

import (
	"errors"
	"io/fs"
	"math"
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// ownerOf returns the owner of p without following symlinks.
func ownerOf(t *testing.T, p *Path) Owner {
	t.Helper()

	info, err := p.Lstat()
	require.NoError(t, err)

	owner, ok := info.Owner()
	require.True(t, ok, "the platform provides owners")

	return owner
}

// otherGroup returns a group of the process other than gid. It skips the test
// if the process is a member of no other group.
func otherGroup(t *testing.T, gid int) int {
	t.Helper()

	groups, err := os.Getgroups()
	require.NoError(t, err)

	for _, group := range groups {
		if group != gid {
			return group
		}
	}

	t.Skip("the process is a member of no other group")
	return 0
}

// defaultGroup returns the group the operating system gives a file created in
// dir.
func defaultGroup(t *testing.T, dir *Path) int {
	t.Helper()

	return ownerOf(t, writeTempFile(t, dir, "probe", "")).GID
}

// otherUser returns a user ID other than the effective user ID of the
// process.
func otherUser() int {
	return os.Geteuid() + 1
}

// skipWithoutOwners skips a test on a platform without owners.
func skipWithoutOwners(t *testing.T) {
	t.Helper()

	if runningOnWindows {
		t.Skip("Windows has no numeric owners")
	}
}

// skipAsSuperuser skips a test that needs an owner the process may not set.
func skipAsSuperuser(t *testing.T) {
	t.Helper()

	if os.Geteuid() == 0 {
		t.Skip("the superuser may set every owner")
	}
}

// invalidOwnerIDs returns user and group IDs the library rejects.
func invalidOwnerIDs() []int {
	ids := []int{-1, -2, math.MinInt}

	// 4294967295 is out of the range of int on 32-bit platforms.
	tooLarge, err := strconv.Atoi("4294967295")
	if err == nil {
		ids = append(ids, tooLarge)
	}

	return ids
}

func TestSetOwner(t *testing.T) {
	t.Parallel()
	skipWithoutOwners(t)

	t.Run("Current owner is kept", func(t *testing.T) {
		t.Parallel()

		file := writeTempFile(t, setupTempDir(t), "file.txt", "content")
		owner := ownerOf(t, file)

		require.NoError(t, SetOwner(file, owner))
		require.Equal(t, owner, ownerOf(t, file))

		require.NoError(t, SetUser(file, owner.UID))
		require.Equal(t, owner, ownerOf(t, file))
	})

	t.Run("Group changes and user stays", func(t *testing.T) {
		t.Parallel()

		file := writeTempFile(t, setupTempDir(t), "file.txt", "content")
		owner := ownerOf(t, file)
		group := otherGroup(t, owner.GID)

		require.NoError(t, SetGroup(file, group))
		require.Equal(t, Owner{UID: owner.UID, GID: group}, ownerOf(t, file))
	})

	t.Run("Symlink is followed", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		target := writeTempFile(t, root, "target.txt", "content")
		link := createTempSymlinkAbs(t, root, "target.txt", "link")
		linkOwner := ownerOf(t, link)
		group := otherGroup(t, ownerOf(t, target).GID)

		require.NoError(t, SetGroup(link, group))
		require.Equal(t, group, ownerOf(t, target).GID)
		require.Equal(t, linkOwner, ownerOf(t, link))
	})

	t.Run("NoFollowSymlink changes the symlink itself", func(t *testing.T) {
		t.Parallel()

		root := setupTempDir(t)
		target := writeTempFile(t, root, "target.txt", "content")
		link := createTempSymlinkAbs(t, root, "target.txt", "link")
		targetOwner := ownerOf(t, target)
		group := otherGroup(t, ownerOf(t, link).GID)

		require.NoError(t, SetGroupWithOptions(link, group, OwnerOptions{NoFollowSymlink: true}))
		require.Equal(t, group, ownerOf(t, link).GID)
		require.Equal(t, targetOwner, ownerOf(t, target))

		owner := ownerOf(t, link)
		require.NoError(t, SetOwnerWithOptions(link, owner, OwnerOptions{NoFollowSymlink: true}))
		require.NoError(t, SetUserWithOptions(link, owner.UID, OwnerOptions{NoFollowSymlink: true}))
		require.Equal(t, owner, ownerOf(t, link))
	})

	t.Run("Other user is denied", func(t *testing.T) {
		t.Parallel()
		skipAsSuperuser(t)

		file := writeTempFile(t, setupTempDir(t), "file.txt", "content")
		owner := ownerOf(t, file)

		err := SetUser(file, otherUser())
		require.ErrorIs(t, err, ErrPermissionDenied)
		require.ErrorIs(t, err, fs.ErrPermission)
		require.Equal(t, owner, ownerOf(t, file))
	})

	t.Run("Superuser sets any owner", func(t *testing.T) {
		t.Parallel()

		if os.Geteuid() != 0 {
			t.Skip("only the superuser may set every owner")
		}

		file := writeTempFile(t, setupTempDir(t), "file.txt", "content")
		owner := Owner{UID: 12345, GID: 23456}

		require.NoError(t, SetOwner(file, owner))
		require.Equal(t, owner, ownerOf(t, file))
	})

	t.Run("Missing path", func(t *testing.T) {
		t.Parallel()

		missing := setupTempDir(t).JoinStrings("missing")
		err := SetOwner(missing, Owner{UID: os.Geteuid(), GID: os.Getegid()})
		require.ErrorIs(t, err, ErrNotExist)
		require.ErrorIs(t, err, fs.ErrNotExist)
	})
}

func TestSetOwner_Unsupported(t *testing.T) {
	t.Parallel()

	if !runningOnWindows {
		t.Skip("the platform supports owners")
	}

	file := writeTempFile(t, setupTempDir(t), "file.txt", "content")
	noFollow := OwnerOptions{NoFollowSymlink: true}

	for _, err := range []error{
		SetOwner(file, Owner{}),
		SetOwnerWithOptions(file, Owner{}, noFollow),
		SetUser(file, 0),
		SetUserWithOptions(file, 0, noFollow),
		SetGroup(file, 0),
		SetGroupWithOptions(file, 0, noFollow),
	} {
		require.ErrorIs(t, err, ErrUnsupported)
		require.ErrorIs(t, err, errors.ErrUnsupported)
	}
}

func TestSetOwner_InvalidID(t *testing.T) {
	t.Parallel()

	file := writeTempFile(t, setupTempDir(t), "file.txt", "content")

	for _, id := range invalidOwnerIDs() {
		t.Run(strconv.Itoa(id), func(t *testing.T) {
			t.Parallel()

			for _, err := range []error{
				SetOwner(file, Owner{UID: id, GID: 0}),
				SetOwner(file, Owner{UID: 0, GID: id}),
				SetUser(file, id),
				SetGroup(file, id),
			} {
				require.ErrorIs(t, err, ErrInvalidOwner)
				require.ErrorIs(t, err, ErrInvalid)
			}
		})
	}
}
