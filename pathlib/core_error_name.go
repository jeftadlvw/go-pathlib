// core_error_name.go holds NameError, the cause of the errors of
// ErrInvalidName.

package pathlib

import (
	"encoding/json"
	"log/slog"
	"slices"
	"strconv"
)

// NameError is the cause of the errors of [ErrInvalidName]. It holds the
// rejected name and the paths the error concerns. The name is the one the
// library checked, such as the name passed to [Path.WithName] or the base name
// followed by the suffix passed to [Path.AddNameSuffix].
//
// Read it with [errors.AsType]:
//
//	nameErr, ok := errors.AsType[*NameError](err)
//	if ok { use(nameErr.Name()) }
//
// A NameError is immutable.
type NameError struct {
	// paths are the paths the error concerns. May be empty.
	paths []Path

	// name is the rejected name.
	name string
}

// Paths returns a copy of the paths the error concerns. It may be empty.
func (e *NameError) Paths() []Path {
	return slices.Clone(e.paths)
}

// Name returns the rejected name.
func (e *NameError) Name() string {
	return e.name
}

// Error renders the paths and the rejected name.
func (e *NameError) Error() string {
	msg := "(name " + strconv.Quote(e.name) + ")"

	paths := formatPaths(e.paths)
	if paths == "" {
		return msg
	}

	return paths + " " + msg
}

// LogValue describes the paths in their Posix form and the rejected name.
func (e *NameError) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Any("paths", posixPaths(e.paths)),
		slog.String("name", e.name),
	)
}

// MarshalJSON describes the paths in their Posix form and the rejected name.
func (e *NameError) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Paths []string `json:"paths"`
		Name  string   `json:"name"`
	}{Paths: posixPaths(e.paths), Name: e.name})
}

// nameErr returns ErrInvalidName for name, which is empty, is "." or "..", or
// contains a separator.
func nameErr(name string, paths ...Path) error {
	return wrapError(ErrInvalidName, &NameError{paths: slices.Clone(paths), name: name})
}
