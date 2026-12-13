// integration_flag.go holds FlagValue, a command-line flag of a Path for the
// interfaces of the flag package.

package pathlib

// flagValueType is the name of the value of a FlagValue in a help text.
const flagValueType = "path"

// FlagValue is a command-line flag that sets a *Path variable. It implements
// [flag.Value] and [flag.Getter]. Its Type method names the value "path" in
// the help text of flag packages that ask for it, such as
// github.com/spf13/pflag.
//
// A FlagValue interprets an argument by [NewPath], because the operating
// system hands arguments over. [Path.UnmarshalText] interprets text as
// serialized data, so [flag.TextVar] reads a backslash on Posix as a
// separator.
//
// A FlagValue replaces the *Path of its variable and never changes a Path in
// place. It is not safe for concurrent use.
type FlagValue struct {
	// target is the variable the flag sets. It is nil only for the zero
	// FlagValue.
	target **Path
}

// NewFlagValue returns a FlagValue that sets target. The current *Path of
// target is the default value of the flag. It may be nil, for a flag without
// a default.
//
// NewFlagValue panics if target is nil.
func NewFlagValue(target **Path) *FlagValue {
	if target == nil {
		panic("pathlib.NewFlagValue: target must not be nil")
	}

	return &FlagValue{target: target}
}

// String returns the current Path of the flag in the native form of the
// platform, as [Path.String] returns it. A flag without a Path and the zero
// FlagValue return "".
func (f *FlagValue) String() string {
	current := f.path()
	if current == nil {
		return ""
	}

	return current.String()
}

// Set sets the variable of the flag to the Path of value, interpreted by
// [NewPath]. It never fails.
//
// Set panics on the zero FlagValue, which has no variable.
func (f *FlagValue) Set(value string) error {
	if f.target == nil {
		panic("pathlib.FlagValue.Set: the zero FlagValue has no variable to set")
	}

	*f.target = NewPath(value)
	return nil
}

// Type returns "path", the name of the value of the flag in a help text.
func (f *FlagValue) Type() string {
	return flagValueType
}

// Get returns the current *Path of the flag. It holds a nil *Path for a flag
// without a Path and for the zero FlagValue.
func (f *FlagValue) Get() any {
	return f.path()
}

// path returns the current Path of the flag, or nil.
func (f *FlagValue) path() *Path {
	if f.target == nil {
		return nil
	}

	return *f.target
}
