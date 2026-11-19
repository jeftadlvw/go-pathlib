package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jeftadlvw/go-pathlib/pathlib"
)

var (
	// errUnknownEntryPoint is returned for an entry point the files do not
	// declare.
	errUnknownEntryPoint = errors.New("entry point not declared at package level")

	// errUnresolved is returned when a vendored declaration uses a name the
	// listed files do not declare.
	errUnresolved = errors.New("vendored declaration does not type-check")

	// errBuildConstraint is returned for a source file with a build
	// constraint, which a bundle cannot hold.
	errBuildConstraint = errors.New("carries a build constraint")

	// errEmbeddedField is returned for a struct that embeds a vendored type,
	// whose implicit field name the renaming would change.
	errEmbeddedField = errors.New("embeds a vendored type")
)

// extractedFile is the vendored part of one source file of a module.
type extractedFile struct {
	// name is the name of the source file, such as "match.go".
	name string

	// imports maps the import paths the vendored declarations use to their
	// local names, or "" where the name is the name of the package.
	imports map[string]string

	// body holds the vendored declarations with their doc comments, in their
	// order in the source file, with renamed package-level names.
	body string
}

// unit is a top-level declaration of a source file that is vendored as a
// whole. A grouped var, const, or type declaration is one unit.
type unit struct {
	// file is the index of the source file in the parsed files.
	file int

	// decl is the declaration.
	decl ast.Decl

	// objects are the package-level objects the declaration declares.
	objects []types.Object

	// receiver is the type a method belongs to, or nil for anything else.
	receiver types.Object
}

// renameEdit replaces the name at a byte offset of a declaration.
type renameEdit struct {
	// offset is the byte offset of the name in the declaration.
	offset int

	// length is the length of the name in bytes.
	length int

	// name is the new name.
	name string
}

// reacher finds the units that units reach, starting with the visited ones.
type reacher struct {
	// unitOf maps each package-level object to the unit that declares it.
	unitOf map[types.Object]*unit

	// methodsOf maps each type to the units of its methods.
	methodsOf map[types.Object][]*unit

	// kept holds the visited units.
	kept map[*unit]bool

	// queue holds the visited units whose uses are not followed yet.
	queue []*unit
}

// parsedPackage is the listed source files of a module, type-checked together.
type parsedPackage struct {
	// fset holds the positions of the files.
	fset *token.FileSet

	// names are the names of the files.
	names []string

	// sources are the contents of the files.
	sources []string

	// files are the parsed files.
	files []*ast.File

	// pkg is the type-checked package of the files.
	pkg *types.Package

	// info maps the identifiers of the files to their objects.
	info *types.Info

	// errors are the type errors of the files, which name declarations of
	// files that are not listed.
	errors []types.Error
}

// newReacher returns a reacher over units that has visited none of them.
func newReacher(units []*unit) *reacher {
	r := &reacher{
		unitOf:    map[types.Object]*unit{},
		methodsOf: map[types.Object][]*unit{},
		kept:      map[*unit]bool{},
	}

	for _, u := range units {
		for _, obj := range u.objects {
			r.unitOf[obj] = u
		}
		if u.receiver != nil {
			r.methodsOf[u.receiver] = append(r.methodsOf[u.receiver], u)
		}
	}

	return r
}

// visit keeps u and queues it, unless u is nil or kept already.
func (r *reacher) visit(u *unit) {
	if u != nil && !r.kept[u] {
		r.kept[u] = true
		r.queue = append(r.queue, u)
	}
}

// drain follows the uses of every queued unit and the methods of the types it
// declares, until no unit is left to follow.
func (r *reacher) drain(info *types.Info) {
	for len(r.queue) > 0 {
		u := r.queue[0]
		r.queue = r.queue[1:]

		for _, obj := range u.objects {
			for _, method := range r.methodsOf[obj] {
				r.visit(method)
			}
		}

		ast.Inspect(u.decl, func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)
			if ok {
				r.visit(r.unitOf[info.Uses[ident]])
			}
			return true
		})
	}
}

// extract returns the declarations of the files in dir that entryPoints reach,
// one extractedFile per source file that holds any. Every package-level name
// they declare gets id as a prefix, such as "Match" to "doublestarMatch".
func extract(dir *pathlib.Path, fileNames, entryPoints []string, id string) ([]extractedFile, error) {
	parsed, err := parseFiles(dir, fileNames)
	if err != nil {
		return nil, err
	}

	units := collectUnits(parsed)

	kept, err := reachable(parsed, units, entryPoints)
	if err != nil {
		return nil, err
	}

	err = checkKept(parsed, kept)
	if err != nil {
		return nil, err
	}

	renamed := map[types.Object]string{}
	for _, u := range kept {
		for _, obj := range u.objects {
			renamed[obj] = prefixedName(id, obj.Name())
		}
	}

	var extracted []extractedFile
	for fileIndex, name := range parsed.names {
		var fileUnits []*unit
		for _, u := range kept {
			if u.file == fileIndex {
				fileUnits = append(fileUnits, u)
			}
		}
		if len(fileUnits) == 0 {
			continue
		}

		file := renderFile(parsed, fileIndex, fileUnits, renamed)
		file.name = name
		extracted = append(extracted, file)
	}

	return extracted, nil
}

// parseFiles parses and type-checks the files fileNames in dir. Type errors
// are kept, because the files are a part of their package and may use
// declarations of files that are not listed. checkKept rejects those errors
// that concern a vendored declaration.
func parseFiles(dir *pathlib.Path, fileNames []string) (*parsedPackage, error) {
	parsed := &parsedPackage{
		fset:  token.NewFileSet(),
		names: fileNames,
		info: &types.Info{
			Defs: map[*ast.Ident]types.Object{},
			Uses: map[*ast.Ident]types.Object{},
		},
	}

	for _, name := range fileNames {
		src, err := pathlib.ReadFileToString(dir.JoinStrings(name))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}

		file, err := parser.ParseFile(parsed.fset, name, src, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}

		if strings.Contains(src, "//go:build") || strings.Contains(src, "// +build") {
			return nil, fmt.Errorf("%s %w", name, errBuildConstraint)
		}

		parsed.sources = append(parsed.sources, src)
		parsed.files = append(parsed.files, file)
	}

	config := types.Config{
		Importer: importer.ForCompiler(parsed.fset, "source", nil),
		Error: func(err error) {
			typeErr, ok := errors.AsType[types.Error](err)
			if ok {
				parsed.errors = append(parsed.errors, typeErr)
			}
		},
	}

	// The errors are collected by config.Error, and the package is complete
	// enough to resolve every name the listed files declare.
	parsed.pkg, _ = config.Check(parsed.files[0].Name.Name, parsed.fset, parsed.files, parsed.info)

	return parsed, nil
}

// collectUnits returns the top-level declarations of the parsed files, except
// their imports.
func collectUnits(parsed *parsedPackage) []*unit {
	var units []*unit
	for fileIndex, file := range parsed.files {
		for _, decl := range file.Decls {
			u := &unit{file: fileIndex, decl: decl}

			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil {
					u.receiver = receiverType(parsed.info, d.Recv.List[0].Type)
				} else {
					u.objects = append(u.objects, parsed.info.Defs[d.Name])
				}
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				u.objects = specObjects(parsed.info, d.Specs)
			}

			units = append(units, u)
		}
	}

	return units
}

// reachable returns the units that the entry points reach, in their order in
// the files. A method is reachable with the type it belongs to.
func reachable(parsed *parsedPackage, units []*unit, entryPoints []string) ([]*unit, error) {
	r := newReacher(units)

	scope := parsed.pkg.Scope()
	for _, name := range entryPoints {
		u := r.unitOf[scope.Lookup(name)]
		if u == nil {
			return nil, fmt.Errorf("%q: %w", name, errUnknownEntryPoint)
		}
		r.visit(u)
	}

	r.drain(parsed.info)

	return slices.DeleteFunc(slices.Clone(units), func(u *unit) bool { return !r.kept[u] }), nil
}

// checkKept rejects a kept unit that holds a type error or embeds a vendored
// type.
func checkKept(parsed *parsedPackage, kept []*unit) error {
	for _, u := range kept {
		err := checkTypeErrors(parsed, u)
		if err != nil {
			return err
		}

		err = checkEmbedded(parsed, u)
		if err != nil {
			return err
		}
	}

	return nil
}

// checkTypeErrors returns errUnresolved for a type error inside u.
func checkTypeErrors(parsed *parsedPackage, u *unit) error {
	start, end := unitRange(parsed, u)
	for _, typeErr := range parsed.errors {
		position := parsed.fset.Position(typeErr.Pos)
		if position.Filename == parsed.names[u.file] && position.Offset >= start && position.Offset < end {
			return fmt.Errorf("%w: %s", errUnresolved, typeErr.Error())
		}
	}

	return nil
}

// checkEmbedded returns errEmbeddedField for a struct in u that embeds a
// vendored type.
func checkEmbedded(parsed *parsedPackage, u *unit) error {
	var embedErr error
	ast.Inspect(u.decl, func(node ast.Node) bool {
		field, ok := node.(*ast.Field)
		if ok && len(field.Names) == 0 && isPackageType(parsed, field.Type) {
			embedErr = fmt.Errorf("%s: %w", parsed.fset.Position(field.Pos()), errEmbeddedField)
		}
		return embedErr == nil
	})

	return embedErr
}

// renderFile returns the kept units of one file with their doc comments and
// renamed package-level names, and the imports they use.
func renderFile(parsed *parsedPackage, fileIndex int, units []*unit, renamed map[types.Object]string) extractedFile {
	src := parsed.sources[fileIndex]
	file := extractedFile{imports: map[string]string{}}

	parts := make([]string, 0, len(units))
	for _, u := range units {
		start, end := unitRange(parsed, u)
		parts = append(parts, renameUnit(parsed, u, src[start:end], start, renamed, file.imports))
	}

	file.body = strings.Join(parts, "\n\n")
	return file
}

// renameUnit returns text, the source of u that starts at the byte offset
// start of its file, with the names of renamed replaced. It records the
// imports u uses in imports.
func renameUnit(
	parsed *parsedPackage, u *unit, text string, start int, renamed map[types.Object]string, imports map[string]string,
) string {
	var edits []renameEdit
	ast.Inspect(u.decl, func(node ast.Node) bool {
		ident, ok := node.(*ast.Ident)
		if !ok {
			return true
		}

		obj := parsed.info.Defs[ident]
		if obj == nil {
			obj = parsed.info.Uses[ident]
		}

		pkgName, isPkgName := obj.(*types.PkgName)
		if isPkgName {
			imports[strconv.Quote(pkgName.Imported().Path())] = importAlias(pkgName)
		}

		newName, isRenamed := renamed[obj]
		if isRenamed {
			offset := parsed.fset.Position(ident.Pos()).Offset - start
			edits = append(edits, renameEdit{offset: offset, length: len(ident.Name), name: newName})
		}
		return true
	})

	// Edits are applied from the end, so the offsets of the others stay valid.
	slices.SortFunc(edits, func(a, b renameEdit) int { return b.offset - a.offset })
	for _, e := range edits {
		text = text[:e.offset] + e.name + text[e.offset+e.length:]
	}

	return text
}

// unitRange returns the byte range of u in its source file, including its doc
// comment.
func unitRange(parsed *parsedPackage, u *unit) (int, int) {
	start := u.decl.Pos()
	switch d := u.decl.(type) {
	case *ast.FuncDecl:
		if d.Doc != nil {
			start = d.Doc.Pos()
		}
	case *ast.GenDecl:
		if d.Doc != nil {
			start = d.Doc.Pos()
		}
	}

	return parsed.fset.Position(start).Offset, parsed.fset.Position(u.decl.End()).Offset
}

// specObjects returns the objects the specs of a var, const, or type
// declaration declare.
func specObjects(info *types.Info, specs []ast.Spec) []types.Object {
	var objects []types.Object
	for _, spec := range specs {
		switch s := spec.(type) {
		case *ast.ValueSpec:
			for _, name := range s.Names {
				if name.Name != "_" {
					objects = append(objects, info.Defs[name])
				}
			}
		case *ast.TypeSpec:
			objects = append(objects, info.Defs[s.Name])
		}
	}

	return objects
}

// receiverType returns the type object of a method receiver, such as T for
// *T or T[K].
func receiverType(info *types.Info, expr ast.Expr) types.Object {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		case *ast.Ident:
			return info.Uses[e]
		default:
			return nil
		}
	}
}

// isPackageType reports whether expr, the type of an embedded field, names a
// type of the vendored package.
func isPackageType(parsed *parsedPackage, expr ast.Expr) bool {
	obj := receiverType(parsed.info, expr)
	return obj != nil && obj.Pkg() == parsed.pkg
}

// importAlias returns the local name of an import, or "" where it is the name
// of the imported package.
func importAlias(pkgName *types.PkgName) string {
	if pkgName.Name() == pkgName.Imported().Name() {
		return ""
	}

	return pkgName.Name()
}

// prefixedName returns name with the prefix id, such as "doublestarMatch" for
// "Match" and "doublestarMatchRune" for "matchRune".
func prefixedName(id, name string) string {
	first, size := utf8.DecodeRuneInString(name)
	return id + string(unicode.ToUpper(first)) + name[size:]
}
