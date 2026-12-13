// integration_cmp.go holds the ordering of paths in the form of a comparison
// function of the cmp and slices packages.

package pathlib

import (
	"strings"
)

// Compare returns -1 if this Path sorts before other, 0 if they are equal, and
// +1 if this Path sorts after other. It has the form of [cmp.Compare], as the
// comparison functions of [slices.SortFunc] have.
//
// Compare orders paths by their names, as [Path.ToPosix] writes them. Names
// compare byte-wise and case-sensitively, and a Path sorts before the paths
// below it. "a" sorts before "a/b", and "a/b" sorts before "a.b". Compare
// returns 0 exactly when [Path.Equals] without options reports equality.
//
// A nil Path sorts before every other Path. Two nil Paths are equal.
func (p *Path) Compare(other *Path) int {
	if p == nil || other == nil {
		return compareNil(p == nil, other == nil)
	}

	return comparePosixNames(p.pathWithWindowsAnchor(), other.pathWithWindowsAnchor())
}

// compareNil orders two paths of which at least one is nil. A nil Path sorts
// first.
func compareNil(isNil, isOtherNil bool) int {
	switch {
	case isNil && isOtherNil:
		return 0
	case isNil:
		return -1
	default:
		return 1
	}
}

// comparePosixNames orders two Posix path strings name by name. A string
// that runs out of names first sorts first.
func comparePosixNames(a, b string) int {
	for {
		aName, aRest, aHasMore := strings.Cut(a, canonicalPathSeparator)
		bName, bRest, bHasMore := strings.Cut(b, canonicalPathSeparator)

		result := strings.Compare(aName, bName)
		if result != 0 {
			return result
		}

		switch {
		case aHasMore && bHasMore:
			a, b = aRest, bRest
		case bHasMore:
			return -1
		case aHasMore:
			return 1
		default:
			return 0
		}
	}
}
