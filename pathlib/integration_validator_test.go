package pathlib

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPath_ValidatorValue(t *testing.T) {
	t.Parallel()

	cases := []TestCase[*Path, string]{
		{Name: "relative path", Input: NewPath("a/b"), Expect: NewPath("a/b").String()},
		{Name: "absolute path", Input: NewPath("/a/b"), Expect: NewPath("/a/b").String()},
	}

	runForResults(t, cases, func(t *testing.T, input *Path, expect string) {
		t.Helper()

		value := input.ValidatorValue()
		require.Equal(t, expect, value)
		require.True(t, input.Equals(NewPath(input.String())))
	})
}
