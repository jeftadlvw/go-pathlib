// core_boundary.go holds Boundary, which scopes names to a base path by their
// text alone.

package pathlib

import (
	"strings"
)

// Boundary scopes names to a base path. A name is relative to the base path. It
// is in scope if [Path.IsLocal] reports true for it, so it is not absolute, has
// no Windows anchor, and its ".." parts never lead above the base path.
//
// A Boundary checks names lexically and reads no filesystem, so a symlink below
// the base path can still lead outside it. A Root of the fs group checks names
// on the filesystem.
//
// [Boundary.Join] and [Boundary.Rel] return names relative to the base path,
// and [Boundary.HostPath] joins a name to the base path.
//
// A Boundary is immutable and safe for concurrent use.
type Boundary struct {
	// base is the path the names are scoped to.
	base *Path
}

// NewBoundary returns a Boundary for base. base may be absolute or relative.
// The filesystem is not read.
func NewBoundary(base *Path) *Boundary {
	return &Boundary{base: base.Copy()}
}

// Path returns the base path of the boundary.
func (b *Boundary) Path() *Path {
	return b.base.Copy()
}

// Join joins names and returns the result relative to the base path. "." is the
// base path itself. No names return ".".
//
// An absolute or Windows-anchored name returns [ErrOutsideRoot] with that name,
// because joining would drop its anchor. A result that leads above the base
// path, such as "a/../../b", or that [Path.IsLocal] rejects, such as "a/nul",
// returns ErrOutsideRoot with the result. Both errors also report the base
// path.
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

// JoinStrings joins names given as Posix paths, as [Boundary.Join] joins them.
// [NewPathFromPosix] parses each name. The errors of Boundary.Join apply.
func (b *Boundary) JoinStrings(names ...string) (*Path, error) {
	paths := make([]*Path, len(names))
	for i, name := range names {
		paths[i] = NewPathFromPosix(name)
	}

	return b.Join(paths...)
}

// Rel returns path relative to the base path. The comparison is lexical, and
// the base path itself returns ".". It is case-sensitive unless opts holds
// [CaseInsensitive], and the result keeps the casing of path.
//
// A path outside the base path returns [ErrOutsideRoot] with path and the base
// path. This includes a path whose relation to the base path depends on the
// working directory, such as a relative path and an absolute base path, and a
// result that [Path.IsLocal] rejects.
func (b *Boundary) Rel(path *Path, opts ...CompareOption) (*Path, error) {
	name, ok := scopedName(b.base, path, ignoresCase(opts))
	if !ok {
		return nil, pathErr(ErrOutsideRoot, *path, *b.base)
	}

	return name, nil
}

// Contains reports whether [Boundary.Rel] accepts path. The base path itself is
// contained. The options of Boundary.Rel apply.
func (b *Boundary) Contains(path *Path, opts ...CompareOption) bool {
	_, ok := scopedName(b.base, path, ignoresCase(opts))
	return ok
}

// HostPath returns the base path joined with name. The errors of
// [Boundary.Join] apply.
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
