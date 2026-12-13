package pathlib

import (
	"flag"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFlagValue(t *testing.T) {
	t.Parallel()

	t.Run("Implements the interfaces of the flag package", func(t *testing.T) {
		t.Parallel()

		var target *Path
		var value flag.Getter = NewFlagValue(&target)
		require.NotNil(t, value)
	})

	t.Run("Set replaces the variable with the native Path", func(t *testing.T) {
		t.Parallel()

		previous := NewPathFromPosix("default")
		target := previous

		flags := flag.NewFlagSet("test", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		flags.Var(NewFlagValue(&target), "dir", "the directory")
		require.NoError(t, flags.Parse([]string{"-dir", "a/b"}))

		require.Equal(t, *NewPath("a/b"), *target)
		require.Equal(t, *NewPathFromPosix("default"), *previous)
	})

	t.Run("Default is the current Path", func(t *testing.T) {
		t.Parallel()

		target := NewPathFromPosix("a/b")
		value := NewFlagValue(&target)

		require.Equal(t, NewPathFromPosix("a/b").String(), value.String())
		require.Equal(t, target, value.Get())
	})

	t.Run("Flag without a Path", func(t *testing.T) {
		t.Parallel()

		var target *Path
		value := NewFlagValue(&target)

		require.Empty(t, value.String())
		require.Nil(t, value.Get())
	})

	t.Run("Zero FlagValue", func(t *testing.T) {
		t.Parallel()

		var value FlagValue

		require.Empty(t, value.String())
		require.Nil(t, value.Get())
		require.Panics(t, func() { _ = value.Set("a") })
	})

	t.Run("Type names the value", func(t *testing.T) {
		t.Parallel()

		var target *Path
		require.Equal(t, "path", NewFlagValue(&target).Type())
	})

	t.Run("Nil target panics", func(t *testing.T) {
		t.Parallel()

		require.Panics(t, func() { _ = NewFlagValue(nil) })
	})
}
