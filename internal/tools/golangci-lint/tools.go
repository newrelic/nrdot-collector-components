// Copyright New Relic, Inc.
// SPDX-License-Identifier: Apache-2.0

//go:build tools

package tools // import "github.com/newrelic/nrdot-collector-components/internal/tools/golangci-lint"

// golangci-lint lives in its own module so that its dependency graph (depguard, protogetter, ...)
// is resolved independently of the other tools in ../go.mod.
import (
	_ "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"
)
