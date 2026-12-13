package pathlibvalidator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"

	"github.com/jeftadlvw/go-pathlib/pathlib"
)

// newValidate returns a validator with the tags of the package.
func newValidate(t *testing.T) *validator.Validate {
	t.Helper()

	validate := validator.New()
	require.NoError(t, Register(validate))

	return validate
}

func TestRegister_Tags(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	file := filepath.Join(dir, "config.tar.gz")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	missing := filepath.Join(dir, "missing")

	cases := []struct {
		name  string
		path  string
		tag   string
		valid bool
	}{
		{name: "absolute path is absolute", path: dir, tag: TagAbsolute, valid: true},
		{name: "relative path is no absolute", path: "a/b", tag: TagAbsolute, valid: false},
		{name: "relative path is relative", path: "a/b", tag: TagRelative, valid: true},
		{name: "absolute path is no relative", path: dir, tag: TagRelative, valid: false},
		{name: "name below is local", path: "a/b", tag: TagLocal, valid: true},
		{name: "parent is no local", path: "../a", tag: TagLocal, valid: false},
		{name: "absolute path is no local", path: dir, tag: TagLocal, valid: false},
		{name: "file exists", path: file, tag: TagExists, valid: true},
		{name: "missing path does not exist", path: missing, tag: TagExists, valid: false},
		{name: "file is a file", path: file, tag: TagFile, valid: true},
		{name: "directory is no file", path: dir, tag: TagFile, valid: false},
		{name: "directory is a directory", path: dir, tag: TagDir, valid: true},
		{name: "file is no directory", path: file, tag: TagDir, valid: false},
		{name: "missing path is no directory", path: missing, tag: TagDir, valid: false},
		{name: "path matches pattern", path: "a/b.go", tag: TagMatch + "=**/*.go", valid: true},
		{name: "path misses pattern", path: "a/b.md", tag: TagMatch + "=**/*.go", valid: false},
		{name: "escaped comma in pattern", path: "a.yaml", tag: TagMatch + "=*.{yml0x2Cyaml}", valid: true},
		{name: "extensions match", path: "a.tar.gz", tag: TagExtension + "=.tar.gz", valid: true},
		{name: "last extension alone misses", path: "a.tar.gz", tag: TagExtension + "=.gz", valid: false},
		{name: "empty extension matches none", path: "a", tag: TagExtension + "=", valid: true},
		{name: "alternative extensions", path: "a.yml", tag: TagExtension + "=.yaml|" + TagExtension + "=.yml", valid: true},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			validate := newValidate(t)
			p := pathlib.NewPath(test.path)

			values := map[string]any{
				"string":        test.path,
				"*pathlib.Path": p,
				"pathlib.Path":  *p,
			}

			for kind, value := range values {
				err := validate.Var(value, test.tag)
				if test.valid {
					require.NoError(t, err, kind)
				} else {
					require.Error(t, err, kind)
				}
			}
		})
	}
}

func TestRegister_Struct(t *testing.T) {
	t.Parallel()

	type config struct {
		Root   *pathlib.Path `validate:"required,path_abs,path_dir"`
		Output *pathlib.Path `validate:"omitempty,path_local"`
		Name   string        `validate:"omitempty,path_local"`
	}

	t.Run("Valid struct", func(t *testing.T) {
		t.Parallel()

		cfg := config{Root: pathlib.NewPath(t.TempDir()), Output: pathlib.NewPath("out"), Name: "a"}
		require.NoError(t, newValidate(t).Struct(cfg))
	})

	t.Run("Omitted fields", func(t *testing.T) {
		t.Parallel()

		cfg := config{Root: pathlib.NewPath(t.TempDir())}
		require.NoError(t, newValidate(t).Struct(cfg))
	})

	t.Run("Invalid field", func(t *testing.T) {
		t.Parallel()

		cfg := config{Root: pathlib.NewPath(t.TempDir()), Output: pathlib.NewPath("../out")}

		var validationErrs validator.ValidationErrors
		require.ErrorAs(t, newValidate(t).Struct(cfg), &validationErrs)
		require.Len(t, validationErrs, 1)
		require.Equal(t, "Output", validationErrs[0].Field())
		require.Equal(t, TagLocal, validationErrs[0].Tag())
	})

	t.Run("Missing required field", func(t *testing.T) {
		t.Parallel()

		var validationErrs validator.ValidationErrors
		require.ErrorAs(t, newValidate(t).Struct(config{}), &validationErrs)
		require.Equal(t, "required", validationErrs[0].Tag())
	})
}

func TestRegister_Panics(t *testing.T) {
	t.Parallel()

	t.Run("Field of another type", func(t *testing.T) {
		t.Parallel()

		validate := newValidate(t)
		require.Panics(t, func() { _ = validate.Var(1, TagAbsolute) })
	})

	t.Run("Malformed pattern", func(t *testing.T) {
		t.Parallel()

		validate := newValidate(t)
		require.Panics(t, func() { _ = validate.Var("a", TagMatch+"=[") })
	})
}
