module github.com/jeftadlvw/go-pathlib/extensions/pathlibjsonschema

go 1.26

require (
	github.com/invopop/jsonschema v0.14.0
	github.com/jeftadlvw/go-pathlib v0.0.8
	github.com/stretchr/testify v1.11.1
)

require (
	github.com/bahlo/generic-list-go v0.2.0 // indirect
	github.com/buger/jsonparser v1.1.2 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pb33f/ordered-map/v2 v2.3.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	go.yaml.in/yaml/v4 v4.0.0-rc.2 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

// The extension builds against the go-pathlib checkout beside it. Consumers
// ignore this directive and use the version required above.
replace github.com/jeftadlvw/go-pathlib => ../..
