# Justfile drives building, testing, linting, bundling and documenting the
# library.

# Version of gomarkdoc, which `just docs` runs.
gomarkdoc_version := "v1.1.0"

# The repository the API reference links to. Passing it explicitly keeps the
# generated links independent of the remote of the local clone.
repository_url := "https://github.com/jeftadlvw/go-pathlib"

# Lists the available recipes.
default:
    @just --list

# Compiles every package, for example `just build ./pathlib/...`.
build *packages="./...":
    go build {{packages}}

# Runs Go tests with the race detector in the root module and every extension module, or the named packages of the root module, for example `just test ./pathlib/...`.
test *packages:
    #!/usr/bin/env sh
    set -e
    if [ -n "{{packages}}" ]; then
        go test -race {{packages}}
        exit
    fi
    for dir in . extensions/*/; do
        (cd "$dir" && go test -race ./...)
    done

# Runs golangci-lint in the root module and every extension module, or on the named packages of the root module, for example `just lint ./tools/...`.
lint *packages:
    #!/usr/bin/env sh
    set -e
    if [ -n "{{packages}}" ]; then
        golangci-lint run {{packages}}
        exit
    fi
    for dir in . extensions/*/; do
        (cd "$dir" && golangci-lint run ./...)
    done

# Runs golangci-lint and applies its automatic fixes, in the modules or packages `just lint` covers.
lint-fix *packages:
    #!/usr/bin/env sh
    set -e
    if [ -n "{{packages}}" ]; then
        golangci-lint run --fix {{packages}}
        exit
    fi
    for dir in . extensions/*/; do
        (cd "$dir" && golangci-lint run --fix ./...)
    done

# Formats every Go file with the formatters in .golangci.yml.
fmt:
    golangci-lint fmt

# Rejects en dashes, em dashes, curly quotes, and the ellipsis character in Go and Markdown files, as CI does. Vendored files keep their upstream text.
check-chars:
    @! LC_ALL=C git grep --untracked -nP '\xE2\x80[\x93\x94\x98\x99\x9C\x9D\xA6]' -- '*.go' '*.md' ':!pathlib/*_vendor_*.go'

# Applies vendor.json to pathlib/, so every vendored file matches it, or only the named components, such as `just vendor doublestar`.
vendor *ids:
    go run ./tools/vendor {{ids}}

# Writes the single-file bundles of bundle.json into dist/ and compiles them.
bundle:
    go run ./tools/bundle
    go build ./dist/...

# Generates the API reference into the embed tags of docs/pathlib.md.
docs:
    go run github.com/princjef/gomarkdoc/cmd/gomarkdoc@{{gomarkdoc_version}} \
        --repository.url {{repository_url}} \
        --repository.default-branch main \
        --repository.path / \
        --embed \
        --output docs/pathlib.md \
        ./pathlib
