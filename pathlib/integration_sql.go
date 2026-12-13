// integration_sql.go holds the conversion of a Path to and from a value of a
// database for the interfaces of the database/sql package.

package pathlib

import (
	"database/sql/driver"
)

// Scan sets this Path to value, a string or a byte slice of a database. It
// interprets value by [NewPathFromWindows], as [Path.UnmarshalText] does, so
// a Path stored by [Path.Value] scans back to an equal Path. It implements
// [database/sql.Scanner].
//
// Scan changes this Path in place for [database/sql], which fills a
// destination it owns. The library never shares a *Path with its caller, so
// only Paths the caller owns change.
//
// SQL NULL and a value of any other type return [ErrInvalidSQLValue] and leave
// this Path unchanged. A column that may be NULL scans into a field of type
// *Path, which database/sql sets to nil for NULL, or into a
// [database/sql.Null] of Path.
func (p *Path) Scan(value any) error {
	switch v := value.(type) {
	case string:
		*p = *NewPathFromWindows(v)
	case []byte:
		*p = *NewPathFromWindows(string(v))
	default:
		return sqlValueErr(value)
	}

	return nil
}

// Value returns the Posix form of this Path as a string. It implements
// [database/sql/driver.Valuer].
//
// A nil Path returns nil, which a database stores as SQL NULL.
func (p *Path) Value() (driver.Value, error) {
	if p == nil {
		return nil, nil //nolint:nilnil // A nil value is SQL NULL, which is no error.
	}

	return p.ToPosix(), nil
}
