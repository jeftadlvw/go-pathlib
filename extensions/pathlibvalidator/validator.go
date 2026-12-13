// Package pathlibvalidator adds validation tags for paths to
// github.com/go-playground/validator/v10.
//
// [Register] adds the tags below and turns fields of type pathlib.Path into
// their native string form, as [pathlib.Path.ValidatorValue] turns fields of
// type *pathlib.Path. A tag checks a string field or such a path field. It
// interprets the string by [pathlib.NewPath], so a string field holds a path in
// the native form of the platform.
//
//	tag            passes for a path that
//	path_abs       is absolute
//	path_rel       is relative
//	path_local     is local, so it stays below the directory it is joined to
//	path_exists    exists
//	path_file      exists and is no directory
//	path_dir       is an existing directory
//	path_match=P   matches the pattern P
//	path_ext=E     has the extensions E, such as ".tar.gz", or none for ""
//
// The tags apply [pathlib.Path.IsAbsolute], [pathlib.Path.IsRelative],
// [pathlib.Path.IsLocal], [pathlib.Path.Exists], [pathlib.Path.IsFile],
// [pathlib.Path.IsDir], [pathlib.Path.MatchesPatternE], and
// [pathlib.Path.Extension]. path_exists, path_file, and path_dir follow
// symlinks.
//
// The validator separates tags with commas and alternatives with "|". A
// pattern of path_match writes them as 0x2C and 0x7C, such as
// "path_match=*.{yml0x2Cyaml}".
//
// An empty string is the path ".", which is relative and local. The tag
// omitempty skips an empty string and a nil *pathlib.Path.
package pathlibvalidator

import (
	"reflect"
	"strconv"

	"github.com/go-playground/validator/v10"

	"github.com/jeftadlvw/go-pathlib/pathlib"
)

// The names of the tags that [Register] adds.
const (
	// TagAbsolute passes for an absolute path.
	TagAbsolute = "path_abs"

	// TagRelative passes for a relative path.
	TagRelative = "path_rel"

	// TagLocal passes for a local path.
	TagLocal = "path_local"

	// TagExists passes for an existing path.
	TagExists = "path_exists"

	// TagFile passes for an existing path that is no directory.
	TagFile = "path_file"

	// TagDir passes for an existing directory.
	TagDir = "path_dir"

	// TagMatch passes for a path that matches the pattern of its parameter.
	TagMatch = "path_match"

	// TagExtension passes for a path whose extensions equal its parameter.
	TagExtension = "path_ext"
)

// tag is a validation tag of the package.
type tag struct {
	// name is the name of the tag in a struct tag.
	name string

	// check reports whether a path passes the tag with the parameter param.
	check func(p *pathlib.Path, param string) bool
}

// Register adds the tags of the package to validate. It also registers a
// custom type function for fields of type pathlib.Path with
// [validator.Validate.RegisterCustomTypeFunc].
//
// A tag on a field that is neither a string nor a path panics during the
// validation, and so does a malformed pattern of path_match.
//
// Register returns the error of [validator.Validate.RegisterValidation] for a
// tag that validate rejects. Register is not safe for concurrent use with
// validate, as the registrations of the validator are not.
func Register(validate *validator.Validate) error {
	validate.RegisterCustomTypeFunc(nativePath, pathlib.Path{})

	for _, t := range tags() {
		err := validate.RegisterValidation(t.name, t.validation())
		if err != nil {
			return err
		}
	}

	return nil
}

// validation returns the function of the tag for the validator. It interprets
// the field as a native path.
func (t tag) validation() validator.Func {
	return func(fl validator.FieldLevel) bool {
		field := fl.Field()
		if field.Kind() != reflect.String {
			panic("pathlibvalidator.Register: tag " + strconv.Quote(t.name) +
				" requires a string or a path field, got " + field.Type().String())
		}

		return t.check(pathlib.NewPath(field.String()), fl.Param())
	}
}

// tags returns the tags of the package.
func tags() []tag {
	return []tag{
		{name: TagAbsolute, check: ignoreParam((*pathlib.Path).IsAbsolute)},
		{name: TagRelative, check: ignoreParam((*pathlib.Path).IsRelative)},
		{name: TagLocal, check: ignoreParam((*pathlib.Path).IsLocal)},
		{name: TagExists, check: ignoreParam((*pathlib.Path).Exists)},
		{name: TagFile, check: ignoreParam((*pathlib.Path).IsFile)},
		{name: TagDir, check: ignoreParam((*pathlib.Path).IsDir)},
		{name: TagMatch, check: matchesPattern},
		{name: TagExtension, check: hasExtension},
	}
}

// ignoreParam returns a check of a tag without a parameter.
func ignoreParam(check func(p *pathlib.Path) bool) func(p *pathlib.Path, param string) bool {
	return func(p *pathlib.Path, _ string) bool {
		return check(p)
	}
}

// matchesPattern reports whether p matches pattern. A malformed pattern is an
// error of the struct tag, so it panics.
func matchesPattern(p *pathlib.Path, pattern string) bool {
	matches, err := p.MatchesPatternE(pattern)
	if err != nil {
		panic("pathlibvalidator.Register: tag " + strconv.Quote(TagMatch) +
			" requires a valid pattern, got " + strconv.Quote(pattern) + ": " + err.Error())
	}

	return matches
}

// hasExtension reports whether the extensions of p equal extension.
func hasExtension(p *pathlib.Path, extension string) bool {
	return p.Extension() == extension
}

// nativePath returns a field of type pathlib.Path in the native form of the
// platform.
func nativePath(field reflect.Value) any {
	p, ok := reflect.TypeAssert[pathlib.Path](field)
	if !ok {
		return nil
	}

	return p.String()
}
