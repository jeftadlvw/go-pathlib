// Package manifest reads the manifests of the release tools, bundle.json and
// vendor.json, and formats the blocks that mark vendored code.
package manifest

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jeftadlvw/go-pathlib/pathlib"
)

// errMissingMarker is returned for a bundle manifest without one of the
// markers of vendored code.
var errMissingMarker = errors.New("missing marker of vendored code")

// Bundle is the schema of bundle.json. It names the groups with their filename
// prefixes, the artifacts to emit, how to render the license preamble, and the
// markers of vendored code.
type Bundle struct {
	// Package is the package name of every artifact.
	Package string `json:"package"`

	// SourceDir is the directory of the source files.
	SourceDir string `json:"sourceDir"`

	// DistDir is the directory the artifacts are written to.
	DistDir string `json:"distDir"`

	// License is the SPDX identifier of the license.
	License string `json:"license"`

	// LicenseMode is "full" for the whole license text, or "spdx" for its
	// identifier alone.
	LicenseMode string `json:"licenseMode"`

	// LicenseFile is the file of the license text.
	LicenseFile string `json:"licenseFile"`

	// Groups maps each group name to the filename prefix of its files.
	Groups map[string]string `json:"groups"`

	// Artifacts are the bundles to emit.
	Artifacts []Artifact `json:"artifacts"`

	// Vendored holds the markers of vendored code.
	Vendored Markers `json:"vendored"`
}

// Artifact is one emitted single-file bundle. It holds the files of its groups
// and is written to <dist>/<Name>/pathlib.go.
type Artifact struct {
	// Name is the directory of the artifact below the dist directory.
	Name string `json:"name"`

	// Groups are the groups whose files the artifact holds.
	Groups []string `json:"groups"`
}

// Markers are the comment lines that mark vendored code. A vendored source
// file carries its license between LicenseBegin and LicenseEnd above its
// package clause. A bundle holds the code of every vendored component between
// CodeBegin and CodeEnd, which the bundler adds. Each begin marker is followed
// by the component and its origin, and each end marker by the component.
type Markers struct {
	// LicenseBegin starts the license of a vendored source file.
	LicenseBegin string `json:"licenseBegin"`

	// LicenseEnd ends the license of a vendored source file.
	LicenseEnd string `json:"licenseEnd"`

	// CodeBegin starts the code of a vendored component in a bundle.
	CodeBegin string `json:"codeBegin"`

	// CodeEnd ends the code of a vendored component in a bundle.
	CodeEnd string `json:"codeEnd"`
}

// Vendor is the schema of vendor.json. It lists the third-party modules whose
// code is vendored into the source directory of bundle.json. It is edited by
// hand.
type Vendor struct {
	// Components maps the ID of each vendored component to its origin. The ID
	// is a lowercase Go identifier. It prefixes the names of the vendored
	// declarations and the files they are written to.
	Components map[string]Component `json:"components"`
}

// Component is a third-party Go module whose declarations are vendored.
type Component struct {
	// Module is the module path, such as "github.com/bmatcuk/doublestar/v4".
	Module string `json:"module"`

	// Version is the exact version of the module, such as "v4.10.4".
	Version string `json:"version"`

	// License is the file of the license text in the module.
	License string `json:"license"`

	// Group is the group of bundle.json the vendored files belong to.
	Group string `json:"group"`

	// Files are the source files of the module that hold the vendored
	// declarations.
	Files []string `json:"files"`

	// EntryPoints are the declarations pathlib calls. Every declaration they
	// reach is vendored, and nothing else.
	EntryPoints []string `json:"entryPoints"`
}

// LoadBundle reads and parses the bundle manifest at path. It requires every
// marker of vendored code, so a vendored license is never dropped silently.
func LoadBundle(path *pathlib.Path) (*Bundle, error) {
	var bundle Bundle
	err := load(path, &bundle)
	if err != nil {
		return nil, err
	}

	markers := map[string]string{
		"licenseBegin": bundle.Vendored.LicenseBegin,
		"licenseEnd":   bundle.Vendored.LicenseEnd,
		"codeBegin":    bundle.Vendored.CodeBegin,
		"codeEnd":      bundle.Vendored.CodeEnd,
	}
	for name, marker := range markers {
		if marker == "" {
			return nil, fmt.Errorf("%s: %w vendored.%s", path.Base(), errMissingMarker, name)
		}
	}

	return &bundle, nil
}

// LoadVendor reads and parses the vendor manifest at path.
func LoadVendor(path *pathlib.Path) (*Vendor, error) {
	var vendor Vendor
	err := load(path, &vendor)
	if err != nil {
		return nil, err
	}

	return &vendor, nil
}

// LicenseBlock returns the license block of a vendored source file. It holds
// the license text in a block comment between the begin marker, followed by id
// and origin, and the end marker, followed by id.
func (m Markers) LicenseBlock(id, origin, license string) string {
	return m.LicenseBegin + " " + id + " " + origin + "\n\n/*\n" + license + "\n*/\n\n" + m.LicenseEnd + " " + id
}

// load reads the JSON file at path into target.
func load(path *pathlib.Path, target any) error {
	raw, err := pathlib.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path.Base(), err)
	}

	err = json.Unmarshal(raw, target)
	if err != nil {
		return fmt.Errorf("parse %s: %w", path.Base(), err)
	}

	return nil
}
