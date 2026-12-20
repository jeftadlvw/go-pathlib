// fs_owner_type.go holds OwnerType, the choice of the owner of a created
// entry.

package pathlib

import (
	"strconv"
)

// The choices of the owner of a created entry.
const (
	// OwnerDefault keeps the owner the operating system gives a created
	// entry. It is the zero value. Unix gives it the effective user ID of the
	// process. Its group is the effective group ID of the process, or the
	// group of the parent directory on macOS and the BSDs, and on Linux below
	// a directory with the setgid bit.
	OwnerDefault OwnerType = iota

	// OwnerProcess gives a created entry the effective user and group IDs of
	// the process, as [os.Geteuid] and [os.Getegid] report them. It differs
	// from OwnerDefault where the group comes from the parent directory.
	OwnerProcess

	// OwnerCustom gives a created entry the CustomOwner of the options.
	OwnerCustom
)

// OwnerType selects the owner of an entry that [CreateFileWithOptions],
// [MkDirWithOptions], [WriteBytesWithOptions], [OpenFileWithOptions], or their
// [Root] variants create. It is the Owner field of their options, and the zero
// value is OwnerDefault. With OwnerCustom, the CustomOwner field holds the
// owner, and any other OwnerType requires its zero value.
//
// Only an entry the call creates gets the owner, and an existing entry keeps
// its own. The owner is set right after the creation, before any content is
// written and before the call returns. Every check the library can make runs
// before anything is created, so an invalid owner or a platform without
// owners leaves no entry behind. An entry whose owner the operating system
// refuses is removed again. The supported platforms, the privileges, and the
// errors of setting an owner are described by [Owner].
type OwnerType int

// Valid reports whether the owner type is one of the OwnerType constants.
func (t OwnerType) Valid() bool {
	switch t {
	case OwnerDefault, OwnerProcess, OwnerCustom:
		return true
	default:
		return false
	}
}

// String returns the name of the owner type, such as "OwnerProcess", or
// "OwnerType(7)" for an invalid owner type.
func (t OwnerType) String() string {
	switch t {
	case OwnerDefault:
		return "OwnerDefault"
	case OwnerProcess:
		return "OwnerProcess"
	case OwnerCustom:
		return "OwnerCustom"
	default:
		return "OwnerType(" + strconv.Itoa(int(t)) + ")"
	}
}
