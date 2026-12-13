package pathlib

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNameError(t *testing.T) {
	t.Parallel()

	p := *NewPathFromPosix("a/b")

	t.Run("Kind and cause", func(t *testing.T) {
		t.Parallel()

		err := nameErr("c/d", p)
		require.ErrorIs(t, err, ErrInvalidName)
		require.ErrorIs(t, err, ErrInvalid)
		require.NotErrorIs(t, err, ErrNoName)
		require.ErrorIs(t, err, ErrPathlib)
		require.ErrorAs(t, err, new(*ErrorKind))
		require.NotErrorAs(t, err, new(*PathError))
	})

	t.Run("Returns the rejected value", func(t *testing.T) {
		t.Parallel()

		var cause *NameError
		require.ErrorAs(t, nameErr("c/d", p), &cause)
		require.Equal(t, "c/d", cause.Name())
		require.Equal(t, []Path{p}, cause.Paths())
	})

	t.Run("Text names the path and the rejected name", func(t *testing.T) {
		t.Parallel()

		var cause *NameError
		require.ErrorAs(t, nameErr("c/d", p), &cause)
		require.Equal(t, p.String()+` (name "c/d")`, cause.Error())
		require.Contains(t, nameErr("c/d", p).Error(), `(name "c/d")`)
	})

	t.Run("JSON holds the rejected name", func(t *testing.T) {
		t.Parallel()

		var cause *NameError
		require.ErrorAs(t, nameErr("c/d", p), &cause)

		encoded, err := json.Marshal(cause)
		require.NoError(t, err)
		require.JSONEq(t, `{"paths":["a/b"],"name":"c/d"}`, string(encoded))
	})
}
