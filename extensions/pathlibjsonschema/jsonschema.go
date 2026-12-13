// Package pathlibjsonschema describes paths in the JSON schemas that
// github.com/invopop/jsonschema reflects.
//
// A path encodes to JSON as a string in its Posix form, as
// [pathlib.Path.MarshalText] writes it. [Mapper] gives a path type the schema
// of a string:
//
//	reflector := jsonschema.Reflector{Mapper: pathlibjsonschema.Mapper}
//	schema := reflector.Reflect(&Config{})
package pathlibjsonschema

import (
	"encoding"
	"reflect"

	"github.com/invopop/jsonschema"
)

// pathMethods is the method set that marks a path type. pathlib.Path has it,
// and so does the Path of a single-file bundle of go-pathlib.
type pathMethods interface {
	encoding.TextMarshaler
	encoding.TextUnmarshaler

	// ToPosix returns the path with forward slashes.
	ToPosix() string

	// ToWindows returns the path with backslashes.
	ToWindows() string
}

// Mapper returns the schema of a string for a path type, and nil for every
// other type. It has the form of [jsonschema.Reflector.Mapper].
//
// A path type is pathlib.Path, *pathlib.Path, or a type with the methods of
// pathlib.Path that encode it, such as the Path of a single-file bundle. A
// Mapper of another package calls Mapper first and goes on for a nil result.
func Mapper(t reflect.Type) *jsonschema.Schema {
	if !isPathType(t) {
		return nil
	}

	return &jsonschema.Schema{Type: "string"}
}

// isPathType reports whether t or a pointer to t has the methods of a path.
func isPathType(t reflect.Type) bool {
	methods := reflect.TypeFor[pathMethods]()
	return t.Implements(methods) || reflect.PointerTo(t).Implements(methods)
}
