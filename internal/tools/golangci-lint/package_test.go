// Copyright New Relic, Inc.
// SPDX-License-Identifier: Apache-2.0

package tools

import (
	"testing"

	"go.uber.org/goleak"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
