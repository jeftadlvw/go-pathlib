package pathlibjsonschema

import (
	"reflect"
	"testing"

	"github.com/invopop/jsonschema"
	"github.com/stretchr/testify/require"

	"github.com/jeftadlvw/go-pathlib/pathlib"
)

func TestMapper(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		typ      reflect.Type
		isString bool
	}{
		{name: "Path", typ: reflect.TypeFor[pathlib.Path](), isString: true},
		{name: "pointer to Path", typ: reflect.TypeFor[*pathlib.Path](), isString: true},
		{name: "string", typ: reflect.TypeFor[string](), isString: false},
		{name: "struct", typ: reflect.TypeFor[struct{ Name string }](), isString: false},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			schema := Mapper(test.typ)
			if !test.isString {
				require.Nil(t, schema)
				return
			}

			require.NotNil(t, schema)
			require.Equal(t, "string", schema.Type)
		})
	}
}

func TestMapper_Reflector(t *testing.T) {
	t.Parallel()

	type config struct {
		Root    *pathlib.Path  `json:"root"`
		Output  pathlib.Path   `json:"output"`
		Sources []pathlib.Path `json:"sources"`
	}

	reflector := jsonschema.Reflector{Mapper: Mapper, ExpandedStruct: true}
	schema := reflector.Reflect(&config{})

	for _, name := range []string{"root", "output"} {
		property, ok := schema.Properties.Get(name)
		require.True(t, ok, name)
		require.Equal(t, "string", property.Type, name)
	}

	sources, ok := schema.Properties.Get("sources")
	require.True(t, ok)
	require.Equal(t, "array", sources.Type)
	require.Equal(t, "string", sources.Items.Type)
}
