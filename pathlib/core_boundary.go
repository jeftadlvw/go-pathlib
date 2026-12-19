// core_boundary.go holds Boundary, which scopes names to a base path by their
// text alone.

package pathlib

import (
	"strings"
)

// Boundary scopes names to a base path. A name is relative to the base path,
// and it is in scope if [Path.IsLocal] reports true for it. Such a name has no
// Windows anchor, is not absolute, and its ".." names never lead above the base
// path.
//
// The checks of a Boundary are lexical and read no filesystem. A symlink below
// the base path can still lead outside it, so a Boundary keeps names in scope
// and no more. An open root of the filesystem keeps the operations on the names
// inside the directory as well.
//
// [Boundary.Join] and [Boundary.Rel] return names relative to the base path,
// and [Boundary.HostPath] joins a name to the base path.
//
// A Boundary is immutable and safe for concurrent use.
type Boundary struct {
	// base is the path the names are scoped to.
	base *Path
}

// NewBoundary returns the Boundary that scopes names to base. base may be
// absolute or relative, and the filesystem is not consulted.
func NewBoundary(base *Path) *Boundary {
	return &Boundary{base: base.Copy()}
}

// Path returns the base path of the boundary.
func (b *Boundary) Path() *Path {
	return b.base.Copy()
}

// Join returns names joined to one name in the scope of the boundary. The
// result is relative to the base path, and "." names the base path itself.
// No names return ".".
//
// An absolute or Windows-anchored name returns [ErrOutsideRoot] with the name,
// because joining would drop its anchor. A joined name that leads outside the
// base path, such as "a/../../b", or that [Path.IsLocal] rejects, such as
// "a/nul", returns ErrOutsideRoot with the joined name. Both errors report the
// base path as well.
func (b *Boundary) Join(names ...*Path) (*Path, error) {
	for _, name := range names {
		if name.IsAbsolute() || name.isWindowsAnchoredPath() {
			return nil, pathErr(ErrOutsideRoot, *name, *b.base)
		}
	}

	joined := NewPathFromPosix(".").Join(names...)
	if !joined.IsLocal() {
		return nil, pathErr(ErrOutsideRoot, *joined, *b.base)
	}

	return joined, nil
}

// JoinStrings returns names joined to one name in the scope of the boundary,
// each interpreted as a Posix path by [NewPathFromPosix]. The errors of
// [Boundary.Join] apply.
func (b *Boundary) JoinStrings(names ...string) (*Path, error) {
	paths := make([]*Path, len(names))
	for i, name := range names {
		paths[i] = NewPathFromPosix(name)
	}

	return b.Join(paths...)
}

// Rel returns path relative to the base path of the boundary, the name of path
// in its scope. The computation is lexical, and the base path itself returns
// ".". The comparison is case-sensitive, unless opts holds [CaseInsensitive].
// Then the name keeps the casing of path.
//
// A path outside the base path returns [ErrOutsideRoot] with path and the base
// path. This includes a path whose relation to the base path depends on the
// working directory, such as a relative path and an absolute base path, and a
// path whose name [Path.IsLocal] rejects.
func (b *Boundary) Rel(path *Path, opts ...CompareOption) (*Path, error) {
	name, ok := scopedName(b.base, path, ignoresCase(opts))
	if !ok {
		return nil, pathErr(ErrOutsideRoot, *path, *b.base)
	}

	return name, nil
}

// Contains reports whether path lies in the scope of the boundary, which is
// when [Boundary.Rel] returns no error for it. The base path itself is
// contained. The options of Boundary.Rel apply.
func (b *Boundary) Contains(path *Path, opts ...CompareOption) bool {
	_, ok := scopedName(b.base, path, ignoresCase(opts))
	return ok
}

// HostPath returns the base path of the boundary joined with name, the path
// that name stands for outside the scope. The errors of [Boundary.Join] apply.
func (b *Boundary) HostPath(name *Path) (*Path, error) {
	scoped, err := b.Join(name)
	if err != nil {
		return nil, err
	}

	return b.base.Join(scoped), nil
}

// scopedName returns path relative to base and whether it is a local name. If
// ignoreCase is set, the paths are compared in lower case, and the name keeps
// the casing of path.
func scopedName(base, path *Path, ignoreCase bool) (*Path, bool) {
	if !ignoreCase {
		name, err := path.RelativeTo(base)
		return name, err == nil && name.IsLocal()
	}

	folded, err := path.lowerCase().RelativeTo(base.lowerCase())
	if err != nil || !folded.IsLocal() {
		return nil, false
	}

	if folded.path == "." {
		return folded, true
	}

	// A local name holds no "..", so its names are the last names of path.
	count := strings.Count(folded.path, canonicalPathSeparator) + 1
	names := strings.Split(path.path, canonicalPathSeparator)

	return NewPathFromPosix(strings.Join(names[len(names)-count:], canonicalPathSeparator)), true
}
