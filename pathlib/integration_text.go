// integration_text.go holds the text encoding of a Path for the interfaces of
// the encoding package.

package pathlib

// MarshalText returns the Posix form of this Path. It implements
// [encoding.TextMarshaler].
func (p *Path) MarshalText() ([]byte, error) {
	return []byte(p.ToPosix()), nil
}

// AppendText appends the Posix form of this Path to b and returns the extended
// buffer. It implements [encoding.TextAppender].
func (p *Path) AppendText(b []byte) ([]byte, error) {
	return append(b, p.ToPosix()...), nil
}

// UnmarshalText sets this Path to text, interpreted by [NewPathFromWindows].
// It implements [encoding.TextUnmarshaler].
//
// The Windows interpretation keeps the anchors [Path.MarshalText] writes with
// forward slashes, such as "c:/" or "//host/share".
//
// UnmarshalText changes this Path in place for decoders such as
// [encoding/json], which fill a field they own. The library never shares a
// *Path with its caller, so only Paths the caller owns change.
func (p *Path) UnmarshalText(text []byte) error {
	*p = *NewPathFromWindows(string(text))
	return nil
}
