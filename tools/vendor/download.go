package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"

	"github.com/jeftadlvw/go-pathlib/pathlib"
)

// errDownload is returned when the go command cannot download a module.
var errDownload = errors.New("download failed")

// downloadedModule is a module in the module cache.
type downloadedModule struct {
	// Version is the resolved version, such as "v4.10.4" for "latest".
	Version string

	// Dir is the read-only directory of the module in the module cache.
	Dir *pathlib.Path
}

// downloadJSON is the output of go mod download -json.
type downloadJSON struct {
	// Version is the resolved version.
	Version string `json:"Version"` //nolint:tagliatelle // The go command defines the keys.

	// Dir is the directory of the module in the module cache.
	Dir string `json:"Dir"` //nolint:tagliatelle // The go command defines the keys.

	// Error describes a failed download.
	Error string `json:"Error"` //nolint:tagliatelle // The go command defines the keys.
}

// download fetches version of module into the module cache with go mod
// download. The go command verifies the module against the checksum database.
// It runs in an empty temporary directory, so it never reads or changes the
// go.mod of this module. The returned function removes that directory.
func download(module, version string) (downloadedModule, func() error, error) {
	workDir, dispose, err := pathlib.CreateTempDir()
	if err != nil {
		return downloadedModule{}, nil, fmt.Errorf("create work directory: %w", err)
	}

	spec := module + "@" + version
	cmd := exec.Command("go", "mod", "download", "-json", spec)
	cmd.Dir = workDir.String()

	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	runErr := cmd.Run()

	var result downloadJSON
	decodeErr := json.Unmarshal(stdout.Bytes(), &result)

	switch {
	case decodeErr == nil && result.Error != "":
		_ = dispose()
		return downloadedModule{}, nil, fmt.Errorf("%s: %w: %s", spec, errDownload, result.Error)
	case runErr != nil:
		_ = dispose()
		return downloadedModule{}, nil, fmt.Errorf("%s: %w: %w", spec, errDownload, runErr)
	case decodeErr != nil:
		_ = dispose()
		return downloadedModule{}, nil, fmt.Errorf("%s: decode go mod download: %w", spec, decodeErr)
	}

	downloaded := downloadedModule{
		Version: result.Version,
		Dir:     pathlib.NewPath(result.Dir),
	}

	return downloaded, dispose, nil
}
