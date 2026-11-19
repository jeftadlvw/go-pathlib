package pathlib

import (
	"path"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPath_MatchesPatternE(t *testing.T) {
	t.Parallel()

	type matchInput struct {
		Path    string
		Pattern string
		Opts    []CompareOption
	}

	type matchExpect struct {
		Match bool
		Error bool
	}

	cases := []struct {
		Name   string
		Input  matchInput
		Expect matchExpect
	}{
		{"simple match", matchInput{"foo.go", "*.go", nil}, matchExpect{true, false}},
		{"simple no match", matchInput{"foo.go", "*.txt", nil}, matchExpect{false, false}},
		{"exact match", matchInput{"foo", "foo", nil}, matchExpect{true, false}},
		{"double asterisk", matchInput{"a/b/c.go", "**/*.go", nil}, matchExpect{true, false}},
		{"double asterisk matches all", matchInput{"a/b/c", "**", nil}, matchExpect{true, false}},
		{"single asterisk no cross slash", matchInput{"a/b.go", "*.go", nil}, matchExpect{false, false}},
		{"empty pattern", matchInput{"foo", "", nil}, matchExpect{false, true}},
		{"empty pattern on dot path", matchInput{".", "", nil}, matchExpect{false, true}},
		{"bad pattern syntax", matchInput{"foo", "[", nil}, matchExpect{false, true}},

		// doublestar syntax
		{"double asterisk matches no names", matchInput{"a/c.go", "a/**/c.go", nil}, matchExpect{true, false}},
		{"double asterisk within a name", matchInput{"b.go", "**.go", nil}, matchExpect{true, false}},
		{"double asterisk within a name stays in it", matchInput{"a/b.go", "**.go", nil}, matchExpect{false, false}},
		{"alternatives", matchInput{"a/b/c.go", "{a,x}/b/c.go", nil}, matchExpect{true, false}},
		{"alternatives with names", matchInput{"a/b/c.go", "{a/b,x}/c.go", nil}, matchExpect{true, false}},
		{"alternatives in a name", matchInput{"c.txt", "c.{go,txt}", nil}, matchExpect{true, false}},
		{"unbalanced alternatives", matchInput{"a", "{a", nil}, matchExpect{false, true}},
		{"class negated with bang", matchInput{"b.go", "[!a].go", nil}, matchExpect{true, false}},
		{"class negated with caret", matchInput{"a.go", "[^a].go", nil}, matchExpect{false, false}},
		{"class holds a slash", matchInput{"a/b", "a[/]b", nil}, matchExpect{true, false}},
		{"escaped star", matchInput{"*", `\*`, nil}, matchExpect{true, false}},
		{"escaped star is no wildcard", matchInput{"a", `\*`, nil}, matchExpect{false, false}},

		// case-sensitive (default)
		{"case sensitive default", matchInput{"Foo.GO", "*.go", nil}, matchExpect{false, false}},
		{"case sensitive explicit", matchInput{"Foo.GO", "*.go", []CompareOption{CaseSensitive}}, matchExpect{false, false}},

		// case-insensitive
		{"case insensitive match", matchInput{"Foo.GO", "*.go", []CompareOption{CaseInsensitive}}, matchExpect{true, false}},
		{"case insensitive exact", matchInput{"FOO", "foo", []CompareOption{CaseInsensitive}}, matchExpect{true, false}},
		{"case insensitive alternatives", matchInput{"A/B.GO", "{a,x}/*.go", []CompareOption{CaseInsensitive}}, matchExpect{true, false}},
		{"case insensitive class range", matchInput{"B.go", "[a-c].go", []CompareOption{CaseInsensitive}}, matchExpect{true, false}},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			p := NewPath(tc.Input.Path)
			match, err := p.MatchesPatternE(tc.Input.Pattern, tc.Input.Opts...)
			matchNoErr := p.MatchesPattern(tc.Input.Pattern, tc.Input.Opts...)

			require.Equal(t, match, matchNoErr)

			if tc.Expect.Error {
				require.ErrorIs(t, err, ErrPathlib)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tc.Expect.Match, match)
		})
	}
}

func TestPath_MatchesPatternE_BadPattern(t *testing.T) {
	t.Parallel()

	for _, pattern := range []string{"a/[", "{a", "a}"} {
		_, err := NewPath("a/b").MatchesPatternE(pattern)
		require.ErrorIs(t, err, ErrBadPattern, pattern)
		require.ErrorIs(t, err, path.ErrBadPattern, pattern)
		require.ErrorAs(t, err, new(*ErrorKind), pattern)
	}
}
