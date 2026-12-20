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

# The module is go-pathlib for the root module or the name of a directory
# below extensions/. Every module has versions of its own: the tag is `v1.2.3`
# for the root module and `extensions/<name>/v1.2.3` for an extension. A
# release tags the commit checked out and pushes only its tag. It never tags
# another module and never changes the go-pathlib release an extension
# requires, so the modules release independently of each other.
#
# It runs the linters and the tests of the module first. An extension is also
# built and tested without its replace directive, against the go-pathlib
# release its go.mod requires, as consumers build it. It stops when a check
# fails, when the tag exists, or when origin lacks the commit, and asks before
# it tags.
#
# Releases one module as version, for example `just release pathlibvalidator v0.1.0`.
release module version:
    #!/usr/bin/env sh
    set -eu
    module="{{module}}"
    version="{{version}}"
    root=github.com/jeftadlvw/go-pathlib
    if [ "$module" = go-pathlib ]; then
        dir=.
        prefix=
    else
        dir="extensions/$module"
        prefix="extensions/$module/"
        if [ ! -f "$dir/go.mod" ]; then
            echo "release: $module is no module; give go-pathlib or one of:" >&2
            for extension in extensions/*/go.mod; do
                basename "$(dirname "$extension")" >&2
            done
            exit 2
        fi
    fi
    if ! printf '%s\n' "$version" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$'; then
        echo "release: $version is no version of the form v1.2.3" >&2
        exit 2
    fi
    # From v2 on, Go requires the major version as suffix of the module path.
    major="${version#v}"
    major="${major%%.*}"
    path=$(awk '$1 == "module" { print $2 }' "$dir/go.mod")
    if [ "$major" -ge 2 ] && [ "${path##*/}" != "v$major" ]; then
        echo "release: $version needs the module path $path/v$major in $dir/go.mod" >&2
        exit 2
    fi
    tag="$prefix$version"
    if [ -n "$(git status --porcelain)" ]; then
        echo "release: commit or remove the changes of the working tree first" >&2
        exit 1
    fi
    git fetch --quiet --tags origin
    if git rev-parse --quiet --verify "refs/tags/$tag" >/dev/null; then
        echo "release: $tag exists already" >&2
        exit 1
    fi
    if [ -z "$(git branch -r --contains HEAD)" ]; then
        echo "release: origin lacks the commit checked out; push it first" >&2
        exit 1
    fi
    (cd "$dir" && golangci-lint run ./... && go test -race ./...)
    if [ "$dir" = . ]; then
        just check-chars
        just bundle
    else
        # A temporary copy of go.mod without the replace directive builds
        # the extension as consumers do, and leaves go.mod as it is.
        temp=$(mktemp -d)
        trap 'rm -rf "$temp"' EXIT
        cp "$dir/go.mod" "$dir/go.sum" "$temp/"
        go mod edit -dropreplace="$root" "$temp/go.mod"
        (cd "$dir" \
            && go mod tidy -modfile="$temp/go.mod" \
            && go build -modfile="$temp/go.mod" ./... \
            && go test -race -modfile="$temp/go.mod" ./...)
        requires=$(awk -v root="$root" '$1 == root { print $2 }' "$dir/go.mod")
    fi
    if [ -n "$(git status --porcelain)" ]; then
        echo "release: the checks changed the working tree, so nothing is tagged" >&2
        exit 1
    fi
    latest=$(git tag --list "${prefix}v*" --sort=-v:refname | head -n 1)
    echo "Module:   $path"
    echo "Commit:   $(git log -1 --format='%h %s')"
    echo "Latest:   ${latest:-none}"
    echo "New tag:  $tag"
    if [ -n "${requires:-}" ]; then
        echo "Requires: $root $requires"
    fi
    printf 'Tag the commit as %s and push the tag to origin? [y/N] ' "$tag"
    read -r answer
    [ "$answer" = y ] || { echo "release: cancelled" >&2; exit 1; }
    git tag -a "$tag" -m "$path $version"
    git push origin "refs/tags/$tag"
    echo "Released $tag. Users get it with: go get $path@$version"
