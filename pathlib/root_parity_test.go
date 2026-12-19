package pathlib

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// rootOnlyMethods returns the methods of Root without a function or Path
// method in the host files. They open and close the root, check names, and
// leave the root. FS wraps os.Root.FS, as Path.FS of the integration group
// wraps os.DirFS.
func rootOnlyMethods() []string {
	return []string{
		"Boundary", "Close", "Contains", "FS", "HostPath", "Join", "JoinStrings", "OpenRoot", "Path", "Rel",
	}
}

// hostFilePrefixes returns the prefixes of the source files of the groups Root
// mirrors. The core group touches no filesystem, and its Path methods share
// names with functions of the host, such as Path.Copy and Copy.
func hostFilePrefixes() []string {
	return []string{"fs_", "io", "temp"}
}

// hostOnlyFunctions returns the functions and Path methods of the host that
// touch the filesystem and have no method of Root, each with its reason.
func hostOnlyFunctions() map[string]string {
	return map[string]string{}
}

// hostFunction is an exported function or Path method of the host, as
// hostFunctions reads it from the source.
type hostFunction struct {
	// usesHost reports whether the body names hostFS.
	usesHost bool

	// calls are the names the body calls, as plain or selector calls.
	calls []string
}

// TestRoot_MirrorsHost checks that every function and Path method of the host
// that touches the filesystem has a method of Root with the same name, and
// that every method of Root mirrors one. A function touches the filesystem if
// it names hostFS or calls such a function.
func TestRoot_MirrorsHost(t *testing.T) {
	t.Parallel()

	touching := touchingHostFunctions(t)
	rootMethods := exportedMethods(reflect.TypeFor[*Root]())
	hostOnly := hostOnlyFunctions()

	for _, name := range touching {
		if _, ok := hostOnly[name]; ok {
			require.NotContains(t, rootMethods, name, "%s is host-only but Root has it", name)
			continue
		}
		require.Contains(t, rootMethods, name, "Root has no method for the host function %s", name)
	}

	for _, name := range rootMethods {
		if slices.Contains(rootOnlyMethods(), name) {
			require.NotContains(t, touching, name, "%s is Root-only but the host has it", name)
			continue
		}
		require.Contains(t, touching, name, "Root.%s mirrors no host function", name)
	}

	for name := range hostOnly {
		require.Contains(t, touching, name, "host-only %s touches no filesystem", name)
	}
}

// touchingHostFunctions returns the sorted names of the exported functions and
// Path methods of the host that touch the filesystem, read from the files of
// hostFilePrefixes.
func touchingHostFunctions(t *testing.T) []string {
	t.Helper()

	functions := hostFunctions(t)

	touching := map[string]bool{}
	for name, function := range functions {
		touching[name] = function.usesHost
	}

	// A function that calls a touching function touches the filesystem too.
	for changed := true; changed; {
		changed = false
		for name, function := range functions {
			if touching[name] {
				continue
			}
			if slices.ContainsFunc(function.calls, func(call string) bool { return touching[call] }) {
				touching[name] = true
				changed = true
			}
		}
	}

	var names []string
	for name, isTouching := range touching {
		if isTouching {
			names = append(names, name)
		}
	}
	slices.Sort(names)

	return names
}

// hostFunctions parses the files of hostFilePrefixes and returns their
// exported functions and Path methods by name. A function and a Path method
// of the same name share one entry, as Root has one method for both.
func hostFunctions(t *testing.T) map[string]*hostFunction {
	t.Helper()

	files, err := filepath.Glob("*.go")
	require.NoError(t, err)

	functions := map[string]*hostFunction{}
	fileSet := token.NewFileSet()

	for _, file := range files {
		isHostFile := slices.ContainsFunc(hostFilePrefixes(), func(prefix string) bool {
			return strings.HasPrefix(file, prefix)
		})
		if !isHostFile || strings.HasSuffix(file, "_test.go") {
			continue
		}

		parsed, err := parser.ParseFile(fileSet, file, nil, parser.SkipObjectResolution)
		require.NoError(t, err)

		for _, decl := range parsed.Decls {
			funcDecl, ok := decl.(*ast.FuncDecl)
			if !ok || !funcDecl.Name.IsExported() || funcDecl.Body == nil || !isHostReceiver(funcDecl) {
				continue
			}

			function := functions[funcDecl.Name.Name]
			if function == nil {
				function = &hostFunction{}
				functions[funcDecl.Name.Name] = function
			}
			readBody(funcDecl.Body, function)
		}
	}

	return functions
}

// isHostReceiver reports whether funcDecl is a function or a method of Path.
func isHostReceiver(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Recv == nil {
		return true
	}

	receiver := funcDecl.Recv.List[0].Type
	if star, ok := receiver.(*ast.StarExpr); ok {
		receiver = star.X
	}
	ident, ok := receiver.(*ast.Ident)

	return ok && ident.Name == "Path"
}

// readBody records in function whether body names hostFS and which names it
// calls.
func readBody(body *ast.BlockStmt, function *hostFunction) {
	ast.Inspect(body, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.Ident:
			if node.Name == "hostFS" {
				function.usesHost = true
			}
		case *ast.CallExpr:
			switch called := node.Fun.(type) {
			case *ast.Ident:
				function.calls = append(function.calls, called.Name)
			case *ast.SelectorExpr:
				function.calls = append(function.calls, called.Sel.Name)
			}
		}

		return true
	})
}

// exportedMethods returns the sorted names of the exported methods of typ.
func exportedMethods(typ reflect.Type) []string {
	names := make([]string, 0, typ.NumMethod())
	for method := range typ.Methods() {
		names = append(names, method.Name)
	}
	slices.Sort(names)

	return names
}
