package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jeftadlvw/go-pathlib/tools/internal/manifest"
)

var (
	// errUnpairedMarker is returned for a license block without its begin or
	// end marker, or with an end marker of another component.
	errUnpairedMarker = errors.New("unpaired license marker")

	// errDuplicateLicense is returned for a file with more than one license
	// block.
	errDuplicateLicense = errors.New("more than one license block")

	// errLicenseMismatch is returned for two files of one component whose
	// license blocks differ.
	errLicenseMismatch = errors.New("license blocks differ for component")
)

// vendoredLicense is the license block of a vendored source file.
type vendoredLicense struct {
	// id is the ID of the component, which follows both markers.
	id string

	// origin names the module and its version, which follow the ID in the
	// begin marker.
	origin string

	// text is the block comment between the markers, verbatim.
	text string
}

// vendoredComponent collects the bodies of the files of one component.
type vendoredComponent struct {
	// license is the license block all files of the component share.
	license vendoredLicense

	// file is the first file of the component, named in errors.
	file string

	// bodies are the bodies of the files of the component, in file order.
	bodies []string
}

// vendoredComponents maps the ID of each component to its files.
type vendoredComponents map[string]*vendoredComponent

// add adds the body of file, which carries license, to its component. It
// returns errLicenseMismatch if an earlier file of the component carries
// another license block.
func (c vendoredComponents) add(file string, license vendoredLicense, body string) error {
	component, ok := c[license.id]
	if !ok {
		c[license.id] = &vendoredComponent{license: license, file: file, bodies: []string{body}}
		return nil
	}

	if component.license != license {
		return fmt.Errorf("%s and %s: %w %q", component.file, file, errLicenseMismatch, license.id)
	}

	component.bodies = append(component.bodies, body)
	return nil
}

// blocks returns the code of every component between the code markers, sorted
// by ID. Each block starts with the license of its component, so the license
// stays with the code it covers.
func (c vendoredComponents) blocks(markers manifest.Markers) []string {
	ids := slices.Sorted(maps.Keys(c))
	blocks := make([]string, 0, len(ids))
	for _, id := range ids {
		component := c[id]

		parts := slices.Concat(
			[]string{markers.CodeBegin + " " + id + " " + component.license.origin, component.license.text},
			component.bodies,
			[]string{markers.CodeEnd + " " + id},
		)

		blocks = append(blocks, strings.Join(parts, "\n\n"))
	}

	return blocks
}

// parseLicense returns the license block in header, the part of a source file
// above its package clause, and reports whether there is one.
func parseLicense(header string, markers manifest.Markers) (vendoredLicense, bool, error) {
	begins := strings.Count(header, markers.LicenseBegin)
	ends := strings.Count(header, markers.LicenseEnd)

	switch {
	case begins == 0 && ends == 0:
		return vendoredLicense{}, false, nil
	case begins > 1 || ends > 1:
		return vendoredLicense{}, false, errDuplicateLicense
	case begins != ends:
		return vendoredLicense{}, false, errUnpairedMarker
	}

	beginAt := strings.Index(header, markers.LicenseBegin)
	endAt := strings.Index(header, markers.LicenseEnd)
	if endAt < beginAt {
		return vendoredLicense{}, false, errUnpairedMarker
	}

	beginLine, rest, _ := strings.Cut(header[beginAt+len(markers.LicenseBegin):], "\n")
	id, origin, _ := strings.Cut(strings.TrimSpace(beginLine), " ")

	text, after, _ := strings.Cut(rest, markers.LicenseEnd)
	endLine, _, _ := strings.Cut(after, "\n")
	if id == "" || strings.TrimSpace(endLine) != id {
		return vendoredLicense{}, false, errUnpairedMarker
	}

	license := vendoredLicense{
		id:     id,
		origin: strings.TrimSpace(origin),
		text:   strings.TrimSpace(text),
	}

	return license, true, nil
}
