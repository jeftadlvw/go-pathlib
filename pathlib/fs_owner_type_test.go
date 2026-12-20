package pathlib

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOwnerType(t *testing.T) {
	t.Parallel()

	type Expect struct {
		Valid  bool
		String string
	}

	cases := []TestCase[OwnerType, Expect]{
		{Name: "Default", Input: OwnerDefault, Expect: Expect{Valid: true, String: "OwnerDefault"}},
		{Name: "Process", Input: OwnerProcess, Expect: Expect{Valid: true, String: "OwnerProcess"}},
		{Name: "Custom", Input: OwnerCustom, Expect: Expect{Valid: true, String: "OwnerCustom"}},
		{Name: "Unknown", Input: OwnerType(7), Expect: Expect{Valid: false, String: "OwnerType(7)"}},
		{Name: "Negative", Input: OwnerType(-1), Expect: Expect{Valid: false, String: "OwnerType(-1)"}},
	}

	runForResults(t, cases, func(t *testing.T, input OwnerType, expect Expect) {
		t.Helper()

		require.Equal(t, expect.Valid, input.Valid())
		require.Equal(t, expect.String, input.String())
	})
}
