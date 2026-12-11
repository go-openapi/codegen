// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package formatting_test

import (
	"go/format"
	"os"
	"path"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codegen/formatting"
)

// TestImportComments compares each fixture with its golden, which go test -update rewrites.
//
// It also checks that gofmt and a second pass leave the output alone: every import with a comment
// goes through our own alignment, not the printer's.
func TestImportComments(t *testing.T) {
	t.Parallel()

	for fixture, src := range sourceSet(t, "comments") {
		t.Run("should handle "+caseName(fixture), func(t *testing.T) {
			t.Parallel()

			golden := path.Join(sourceRoot, "comments", fixture+".golden")
			out := format2(t, src)

			if *update {
				require.NoError(t, os.WriteFile(golden, []byte(out), 0o600))

				return
			}

			expected, err := os.ReadFile(golden)
			require.NoError(t, err, "run go test -update to write the goldens")
			assert.Equal(t, string(expected), out)

			gofmted, err := format.Source([]byte(out))
			require.NoError(t, err)
			assert.Equal(t, string(gofmted), out, "gofmt must leave the output alone")

			assert.Equal(t, out, format2(t, out), "a second pass must leave the output alone")
		})
	}
}

func TestImportCommentsWithSimplifiedAliases(t *testing.T) {
	t.Parallel()

	const src = "package p\n\nimport (\n\t\"os\"\n\t// above\n\tfmt \"fmt\"\n)\n\nvar _ = fmt.Sprint(os.Args)\n"

	assert.Contains(t, format2(t, src, formatting.WithSimplifiedImportAliases()), "\n\t\"fmt\" // above\n",
		"the comment must follow an import whose alias was dropped")
}
