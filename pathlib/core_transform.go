// core_transform.go holds the derivation of paths from a path, by joining names
// and by replacing them.

package pathlib

import (
	"path"
	"strings"
)

// nameSeparators holds the characters a name may not contain. A backslash
// separates names on Windows.
const nameSeparators = `/\`

// Join returns this Path joined with paths. It wraps [path.Join] and joins
// absolute paths like relative ones. This Path keeps its Windows anchor, and
// the anchors of paths are dropped.
func (p *Path) Join(paths ...*Path) *Path {
	pathsStr := make([]string, len(paths))
	for i, localPath := range paths {
		pathsStr[i] = localPath.path
	}

	return p.copyWithNewPath(path.Join(append([]string{p.path}, pathsStr...)...))
}

// JoinStrings returns this Path joined with paths, each interpreted as a Posix
// path. A Windows or native string is parsed first and passed to [Path.Join],
// as in p.Join(NewPathFromWindows(s)).
func (p *Path) JoinStrings(paths ...string) *Path {
	return p.copyWithNewPath(path.Join(append([]string{p.path}, paths...)...))
}

// WithName returns this Path with its base name replaced by name, so
// "dir/file.txt" with the name "other.txt" becomes "dir/other.txt". The Windows
// anchor is no name and stays in place. [Path.Join] adds names.
//
// A Path without a name, for which [Path.Base] returns ".", "..", or "/",
// returns [ErrNoName]. This holds for "C:", `C:\`, and `\\host\share` as well.
// A name that is empty, is "." or "..", or contains a slash or a backslash
// returns [ErrInvalidName] with the name. Both errors report this Path.
func (p *Path) WithName(name string) (*Path, error) {
	if !p.hasName() {
		return nil, pathErr(ErrNoName, *p)
	}

	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, nameSeparators) {
		return nil, nameErr(name, *p)
	}

	return p.Parent().JoinStrings(name), nil
}

// AddNameSuffix returns this Path with suffix appended to its base name, so
// "dir/file.txt" with the suffix ".bak" becomes "dir/file.txt.bak". It returns
// what [Path.WithName] returns for the base name followed by suffix. The
// suffix can be any text without a slash or a backslash, such as ".bak",
// "_old", or "~". An empty suffix returns a Path equal to this Path.
//
// The errors of [Path.WithName] apply. A Path without a name returns
// [ErrNoName]. A suffix with a slash or a backslash returns [ErrInvalidName],
// and so does a base name with a backslash, such as `a\b` in a Posix path.
// The error holds the base name followed by suffix.
func (p *Path) AddNameSuffix(suffix string) (*Path, error) {
	return p.WithName(p.Base() + suffix)
}

// hasName reports whether this Path ends in a name. [Path.Base] returns ".",
// "..", or "/" for a path without one.
func (p *Path) hasName() bool {
	switch p.Base() {
	case ".", "..", "/":
		return false
	default:
		return true
	}
}
