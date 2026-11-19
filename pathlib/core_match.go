// core_match.go holds the matching of paths against patterns with the syntax
// of doublestar, whose vendored matcher does the matching.

package pathlib

import (
	"path"
)

// MatchesPatternE reports whether the Posix form of this Path matches pattern.
// The whole Posix form must match, not a part of it. Patterns separate names
// with forward slashes and use the syntax of doublestar, which extends
// [path.Match]:
//
//	pattern  matches
//	*        any sequence of characters except "/"
//	?        any single character except "/"
//	**       any number of names, also none, as a whole name such as in
//	         "a/**/b" or "**/*.go", and "*" anywhere else
//	[a-z]    one character of the class, or outside it for [!a-z] or [^a-z]
//	{a,b/c}  one of the alternatives, which are patterns themselves
//	\c       the character c, such as \* or \{
//
// The match is case-sensitive, unless opts holds [CaseInsensitive].
//
// An empty pattern returns [ErrEmptyPattern], and a malformed pattern returns
// [ErrBadPattern] with [path.ErrBadPattern] as the underlying error.
func (p *Path) MatchesPatternE(pattern string, opts ...CompareOption) (bool, error) {
	if pattern == "" {
		return false, patternErr(ErrEmptyPattern, pattern, nil, *p)
	}

	match, err := doublestarMatchWithSeparator(pattern, p.ToPosix(), '/', true, ignoresCase(opts))
	if err != nil {
		return false, patternErr(ErrBadPattern, pattern, err, *p)
	}

	return match, nil
}

// MatchesPattern reports whether this Path matches pattern, as
// [Path.MatchesPatternE] does. It returns false on an error.
func (p *Path) MatchesPattern(pattern string, opts ...CompareOption) bool {
	match, err := p.MatchesPatternE(pattern, opts...)
	return match && err == nil
}

// validatePattern returns [path.ErrBadPattern] for a pattern that is malformed
// in the syntax of [Path.MatchesPatternE].
func validatePattern(pattern string) error {
	if !doublestarValidatePattern(pattern) {
		return path.ErrBadPattern
	}

	return nil
}
