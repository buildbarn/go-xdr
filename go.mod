module github.com/buildbarn/go-xdr

go 1.27.4

// rules_go doesn't support gomock's package mode.
replace go.uber.org/mock => go.uber.org/mock v0.4.0

require (
	github.com/antlr/antlr4/runtime/Go/antlr v1.4.10
	github.com/gordonklaus/ineffassign v0.2.0
	github.com/stretchr/testify v1.12.1
	go.uber.org/mock v0.6.0
	golang.org/x/sync v0.25.0
	mvdan.cc/gofumpt v0.12.0
)

require (
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
)
