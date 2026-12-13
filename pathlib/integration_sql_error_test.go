package pathlib

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSQLValueError(t *testing.T) {
	t.Parallel()

	t.Run("Kind and cause", func(t *testing.T) {
		t.Parallel()

		err := sqlValueErr(int64(1))
		require.ErrorIs(t, err, ErrInvalidSQLValue)
		require.ErrorIs(t, err, ErrInvalid)
		require.ErrorIs(t, err, ErrPathlib)
		require.ErrorAs(t, err, new(*ErrorKind))
		require.NotErrorAs(t, err, new(*PathError))
	})

	t.Run("Returns the type of the rejected value", func(t *testing.T) {
		t.Parallel()

		cause, ok := errors.AsType[*SQLValueError](sqlValueErr(int64(1)))
		require.True(t, ok)
		require.Equal(t, "int64", cause.ValueType())

		cause, ok = errors.AsType[*SQLValueError](sqlValueErr(nil))
		require.True(t, ok)
		require.Equal(t, "<nil>", cause.ValueType())
	})

	t.Run("Text names the type of the rejected value", func(t *testing.T) {
		t.Parallel()

		cause, ok := errors.AsType[*SQLValueError](sqlValueErr(int64(1)))
		require.True(t, ok)
		require.Equal(t, "(value type int64)", cause.Error())
		require.Contains(t, sqlValueErr(int64(1)).Error(), "(pathlib.invalid.sql_value)")
	})

	t.Run("JSON holds the type of the rejected value", func(t *testing.T) {
		t.Parallel()

		cause, ok := errors.AsType[*SQLValueError](sqlValueErr(int64(1)))
		require.True(t, ok)

		encoded, err := json.Marshal(cause)
		require.NoError(t, err)
		require.JSONEq(t, `{"valueType":"int64"}`, string(encoded))
	})
}
