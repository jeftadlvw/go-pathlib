// root_error_kinds.go holds the error kinds returned by the root group
// (operations below an open root).

package pathlib

// Error kinds returned by the root group. Their cause is a *[PathError].
var (
	// ErrRootClosed is returned when an operation runs on a [Root] that was
	// closed. The underlying error matches [fs.ErrClosed].
	ErrRootClosed = defineError(ErrPathlib, "root_closed", "root is closed")

	// ErrClose is returned when a [Root] could not be closed. It is a member
	// of the [ErrOperation] group.
	ErrClose = defineError(ErrOperation, "close", "could not close root")
)
