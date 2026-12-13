// integration_validator.go holds the value a validation library checks for a
// Path, in the method form of go-playground/validator.

package pathlib

// ValidatorValue returns this Path in the native form of the platform, as
// [Path.String] returns it. It has the method form of the Valuer interface of
// github.com/go-playground/validator/v10, so the string tags of that library,
// such as "file" or "dir", check a field of type *Path. The string is the form
// the operating system receives, which [NewPath] reads back.
func (p *Path) ValidatorValue() any {
	return p.String()
}
