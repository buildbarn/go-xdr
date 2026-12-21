package tools

import (
	// Used by CI.
	_ "github.com/gordonklaus/ineffassign"
	// Used by tests.
	_ "github.com/stretchr/testify/require"
	// Used by CI.
	_ "mvdan.cc/gofumpt"
	// Used by tests.
	"go.uber.org/mock/gomock"
)
