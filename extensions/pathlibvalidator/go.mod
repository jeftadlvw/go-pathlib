module github.com/jeftadlvw/go-pathlib/extensions/pathlibvalidator

go 1.26.0

require (
	github.com/go-playground/validator/v10 v10.30.6
	github.com/jeftadlvw/go-pathlib v0.0.8
	github.com/stretchr/testify v1.11.1
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
	github.com/go-playground/locales v0.14.2 // indirect
	github.com/go-playground/universal-translator v0.18.2 // indirect
	github.com/leodido/go-urn v1.5.0 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	golang.org/x/crypto v0.58.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

// The extension builds against the go-pathlib checkout beside it. Consumers
// ignore this directive and use the version required above.
replace github.com/jeftadlvw/go-pathlib => ../..
