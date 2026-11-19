// Command vendor writes the code of a third-party Go module into the source
// directory of pathlib, as vendor.json configures it.
//
// It downloads the version of the module that vendor.json names through the
// Go module proxy, which verifies it against the checksum database. It keeps
// the declarations the entry points of the component reach, gives every
// package-level name the ID of the component as a prefix so nothing is
// exported, and writes one file per source file of the module. Each file
// carries the license of the module between the markers of bundle.json, so
// the bundler keeps it.
//
// Usage:
//
//	vendor [id...]
//
// Without an ID, every component of vendor.json is vendored, and vendored
// files of components vendor.json no longer lists are removed. So a run
// without changes to vendor.json leaves no diff. vendor.json is edited by
// hand. Its versions must be exact, such as "v4.10.4", so the vendored code
// always matches it.
package main

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/jeftadlvw/go-pathlib/pathlib"
	"github.com/jeftadlvw/go-pathlib/tools/internal/manifest"
)

// filePrefixInfix separates the group prefix and the ID of a component in the
// names of vendored files, such as core_vendor_doublestar_match.go.
const filePrefixInfix = "_vendor_"

var (
	// errUnknownComponent is returned for an ID that vendor.json does not list.
	errUnknownComponent = errors.New("unknown component")

	// errInvalidID is returned for an ID that is no lowercase Go identifier.
	errInvalidID = errors.New("ID must match ^[a-z][a-z0-9]*$")

	// errUnknownGroup is returned for a component in a group that bundle.json
	// does not define.
	errUnknownGroup = errors.New("unknown group")

	// errInexactVersion is returned for a version in vendor.json that the go
	// command resolves to another version, such as "latest".
	errInexactVersion = errors.New("version must be exact")

	// errLicenseComment is returned for a license text that would end the
	// block comment it is written into.
	errLicenseComment = errors.New("license text contains */")

	// idPattern is the form of the ID of a component.
	idPattern = regexp.MustCompile(`^[a-z][a-z0-9]*$`)
)

// preparedComponent is a downloaded and extracted component, ready to be
// written.
type preparedComponent struct {
	// id is the ID of the component.
	id string

	// origin names the module and its version.
	origin string

	// prefix starts the names of the files of the component, such as
	// "core_vendor_doublestar_".
	prefix string

	// header is what every file of the component starts with.
	header fileHeader

	// files are the vendored parts of the source files of the module.
	files []extractedFile
}

// write writes the files of the component into srcDir and returns their
// names.
func (c preparedComponent) write(srcDir *pathlib.Path) ([]string, error) {
	written := make([]string, 0, len(c.files))
	for _, file := range c.files {
		name := c.prefix + file.name
		err := writeVendored(srcDir.JoinStrings(name), c.header, file)
		if err != nil {
			return nil, fmt.Errorf("write %s: %w", name, err)
		}
		written = append(written, name)
	}

	return written, nil
}

func main() {
	err := run(os.Args[1:])
	if err != nil {
		log.Fatalf("vendor: %v", err)
	}
}

// run vendors the components ids names, or every component of vendor.json
// for no ID. Every component is downloaded and extracted before the first file
// is removed, so a failure leaves the vendored files as they were.
func run(ids []string) error {
	bundle, err := manifest.LoadBundle(pathlib.NewPath("bundle.json"))
	if err != nil {
		return err
	}

	vendor, err := manifest.LoadVendor(pathlib.NewPath("vendor.json"))
	if err != nil {
		return err
	}

	ids, stale := selectComponents(vendor, ids)

	prepared, err := prepareAll(bundle, vendor, ids)
	if err != nil {
		return err
	}

	srcDir := pathlib.NewPath(bundle.SourceDir)
	err = removeVendored(srcDir, stale)
	if err != nil {
		return err
	}

	return writeAll(srcDir, prepared)
}

// selectComponents returns the IDs to vendor and the patterns of the stale
// files to remove. No IDs select every component of vendor, and then every
// vendored file is stale, also of components vendor no longer lists.
func selectComponents(vendor *manifest.Vendor, ids []string) ([]string, []string) {
	if len(ids) == 0 {
		return slices.Sorted(maps.Keys(vendor.Components)), []string{"*" + filePrefixInfix + "*.go"}
	}

	stale := make([]string, 0, len(ids))
	for _, id := range ids {
		stale = append(stale, "*"+filePrefixInfix+id+"_*.go")
	}

	return ids, stale
}

// prepareAll downloads and extracts the components ids names.
func prepareAll(bundle *manifest.Bundle, vendor *manifest.Vendor, ids []string) ([]preparedComponent, error) {
	prepared := make([]preparedComponent, 0, len(ids))
	for _, id := range ids {
		component, err := lookupComponent(vendor, bundle, id)
		if err != nil {
			return nil, err
		}

		ready, err := prepare(bundle, id, component)
		if err != nil {
			return nil, fmt.Errorf("component %q: %w", id, err)
		}
		prepared = append(prepared, ready)
	}

	return prepared, nil
}

// writeAll writes the files of every prepared component into srcDir and
// reports them on stdout.
func writeAll(srcDir *pathlib.Path, prepared []preparedComponent) error {
	for _, ready := range prepared {
		written, err := ready.write(srcDir)
		if err != nil {
			return fmt.Errorf("component %q: %w", ready.id, err)
		}

		//nolint:forbidigo // The command reports its result on stdout.
		fmt.Printf("vendored %s %s  ->  %s\n", ready.id, ready.origin, strings.Join(written, ", "))
	}

	return nil
}

// lookupComponent returns the component id of vendor and checks its ID and
// group.
func lookupComponent(vendor *manifest.Vendor, bundle *manifest.Bundle, id string) (manifest.Component, error) {
	if !idPattern.MatchString(id) {
		return manifest.Component{}, fmt.Errorf("%q: %w", id, errInvalidID)
	}

	component, ok := vendor.Components[id]
	if !ok {
		return manifest.Component{}, fmt.Errorf("%w %q", errUnknownComponent, id)
	}

	_, ok = bundle.Groups[component.Group]
	if !ok {
		return manifest.Component{}, fmt.Errorf("component %q: %w %q", id, errUnknownGroup, component.Group)
	}

	return component, nil
}

// prepare downloads the version of component, reads its license, and extracts
// its declarations.
func prepare(bundle *manifest.Bundle, id string, component manifest.Component) (preparedComponent, error) {
	module, dispose, err := download(component.Module, component.Version)
	if err != nil {
		return preparedComponent{}, err
	}
	defer func() { _ = dispose() }()

	if module.Version != component.Version {
		return preparedComponent{}, fmt.Errorf("%s@%s: %w, it resolves to %s",
			component.Module, component.Version, errInexactVersion, module.Version)
	}

	license, err := pathlib.ReadFileToString(module.Dir.JoinStrings(component.License))
	if err != nil {
		return preparedComponent{}, fmt.Errorf("read license: %w", err)
	}
	license = strings.TrimSpace(license)
	if strings.Contains(license, "*/") {
		return preparedComponent{}, errLicenseComment
	}

	files, err := extract(module.Dir, component.Files, component.EntryPoints, id)
	if err != nil {
		return preparedComponent{}, err
	}

	origin := component.Module + " " + component.Version
	ready := preparedComponent{
		id:     id,
		origin: origin,
		prefix: bundle.Groups[component.Group] + filePrefixInfix + id + "_",
		header: fileHeader{
			markers: bundle.Vendored,
			pkg:     bundle.Package,
			id:      id,
			origin:  origin,
			license: license,
		},
		files: files,
	}

	return ready, nil
}

// removeVendored removes the files in srcDir that match one of patterns, the
// files earlier runs vendored.
func removeVendored(srcDir *pathlib.Path, patterns []string) error {
	for _, pattern := range patterns {
		stale, err := srcDir.Glob(pattern)
		if err != nil {
			return fmt.Errorf("find vendored files: %w", err)
		}

		for _, file := range stale {
			err := pathlib.Remove(file)
			if err != nil {
				return fmt.Errorf("remove %s: %w", file.Base(), err)
			}
		}
	}

	return nil
}
