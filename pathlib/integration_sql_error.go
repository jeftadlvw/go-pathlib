// integration_sql_error.go holds SQLValueError, the cause of the errors of
// ErrInvalidSQLValue.

package pathlib

import (
	"encoding/json"
	"fmt"
	"log/slog"
)

// SQLValueError is the cause of the errors of [ErrInvalidSQLValue]. It holds
// the Go type of the rejected value.
//
// Read it with [errors.AsType]:
//
//	sqlValueErr, ok := errors.AsType[*SQLValueError](err)
//	if ok { use(sqlValueErr.ValueType()) }
//
// An SQLValueError is immutable.
type SQLValueError struct {
	// valueType is the Go type of the rejected value, as the %T verb of the
	// fmt package prints it.
	valueType string
}

// ValueType returns the Go type of the rejected value, as the %T verb of
// [fmt] prints it, such as "int64". SQL NULL has the type "<nil>".
func (e *SQLValueError) ValueType() string {
	return e.valueType
}

// Error renders the Go type of the rejected value.
func (e *SQLValueError) Error() string {
	return "(value type " + e.valueType + ")"
}

// LogValue describes the Go type of the rejected value.
func (e *SQLValueError) LogValue() slog.Value {
	return slog.GroupValue(slog.String("valueType", e.valueType))
}

// MarshalJSON describes the Go type of the rejected value.
func (e *SQLValueError) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		ValueType string `json:"valueType"`
	}{ValueType: e.valueType})
}

// sqlValueErr returns ErrInvalidSQLValue for value, which a Path cannot be
// scanned from.
func sqlValueErr(value any) error {
	return wrapError(ErrInvalidSQLValue, &SQLValueError{valueType: fmt.Sprintf("%T", value)})
}
