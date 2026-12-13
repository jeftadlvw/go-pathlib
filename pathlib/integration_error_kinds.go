// integration_error_kinds.go holds the error kinds returned by the integration
// group (interfaces of the standard library).

package pathlib

// Error kinds returned by the integration group.
var (
	// ErrInvalidSQLValue is returned when a value of a database cannot be
	// scanned into a Path, because it is SQL NULL or neither a string nor a
	// byte slice. It is a member of the [ErrInvalid] group. Its cause is an
	// *[SQLValueError].
	ErrInvalidSQLValue = defineError(ErrInvalid, "sql_value", "SQL value must be a string or a byte slice")
)
