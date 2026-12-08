// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package genapp

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
)

func TestGoVersionOf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		toolchain string
		expected  string
	}{
		{name: "should drop the patch of a release", toolchain: "go1.27.4", expected: "1.27"},
		{name: "should keep the minor of a first release", toolchain: "go1.27.0", expected: "1.27"},
		{name: "should keep the minor of a release candidate", toolchain: "go1.28rc1", expected: "1.28"},
		{name: "should keep a two-digit minor", toolchain: "go1.100.2", expected: "1.100"},
		{name: "should fall back on a development build", toolchain: "devel go1.28-abc123 Tue Dec 1", expected: "1.26"},
		{name: "should fall back on an empty version", toolchain: "", expected: "1.26"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.expected, goVersionOf(tt.toolchain))
		})
	}
}
