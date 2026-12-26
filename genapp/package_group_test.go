// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package genapp_test

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codegen/formatting"
	"github.com/go-openapi/codegen/genapp"
)

// fourGroups is the import block of the grouped template, for an output path in module example.com/app.
const fourGroups = `import (
	"fmt"

	"github.com/go-openapi/strfmt"

	"example.com/app/gen/inner"

	"golang.org/x/text/language"
)`

// inModule returns an output path "gen" in a new module example.com/app.
func inModule(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\ngo 1.25\n"), 0o600))

	return filepath.Join(dir, "gen")
}

// groupedApp builds an app that groups go-openapi, then the package of out.
func groupedApp(t *testing.T, out string, enabled bool) *genapp.GoGenApp {
	t.Helper()

	return newApp(t,
		genapp.WithOutputPath(out),
		genapp.WithFormatOptions(formatting.WithImportGroups("github.com/go-openapi")),
		genapp.WithPackageImportGroup(enabled),
	)
}

func groupedData(local string) map[string]string {
	return map[string]string{"Package": "gen", "Local": local}
}

func TestWithPackageImportGroup(t *testing.T) {
	t.Parallel()

	t.Run("should group the imports of the output path after the other groups", func(t *testing.T) {
		t.Parallel()

		out := inModule(t)
		app := groupedApp(t, out, true)
		data := groupedData("example.com/app/gen/inner")

		t.Run("with RenderBytes", func(t *testing.T) {
			content, err := app.RenderBytes("grouped.go", "grouped", data)
			require.NoError(t, err)

			assert.Contains(t, string(content), fourGroups)
		})

		t.Run("with Render", func(t *testing.T) {
			var buf bytes.Buffer
			require.NoError(t, app.Render(&buf, "grouped", data))

			assert.Contains(t, buf.String(), fourGroups)
		})

		t.Run("with RenderFile", func(t *testing.T) {
			require.NoError(t, app.RenderFile("grouped.go", "grouped", data))

			content, err := os.ReadFile(filepath.Join(out, "grouped.go"))
			require.NoError(t, err)
			assert.Contains(t, string(content), fourGroups)
		})
	})

	t.Run("should leave the package with the rest when disabled", func(t *testing.T) {
		t.Parallel()

		content, err := groupedApp(t, inModule(t), false).
			RenderBytes("grouped.go", "grouped", groupedData("example.com/app/gen/inner"))
		require.NoError(t, err)

		assert.Contains(t, string(content), `import (
	"fmt"

	"github.com/go-openapi/strfmt"

	"example.com/app/gen/inner"
	"golang.org/x/text/language"
)`)
	})

	t.Run("should pick up a go.mod written after New", func(t *testing.T) {
		t.Parallel()

		out := filepath.Join(t.TempDir(), "fresh")
		app := groupedApp(t, out, true)
		data := groupedData("example.com/fresh/inner")

		err := app.RenderFile("grouped.go", "grouped", data)
		require.Error(t, err)
		assert.ErrorIs(t, err, genapp.ErrNoModule)
		assert.ErrorIs(t, err, genapp.ErrGenApp)
		assert.DirNotExists(t, out, "the template did not run: nothing is written, not even a .unformatted file")

		require.NoError(t, os.MkdirAll(out, 0o750))
		require.NoError(t, app.InitModule(genapp.WithModulePath("example.com/fresh")))
		require.NoError(t, app.RenderFile("grouped.go", "grouped", data))

		content, err := os.ReadFile(filepath.Join(out, "grouped.go"))
		require.NoError(t, err)
		assert.Contains(t, string(content), "\t\"github.com/go-openapi/strfmt\"\n\n\t\"example.com/fresh/inner\"\n\n")
	})

	t.Run("should fail RenderBytes and Render the same way with no module", func(t *testing.T) {
		t.Parallel()

		app := groupedApp(t, filepath.Join(t.TempDir(), "orphan"), true)
		data := groupedData("example.com/orphan/inner")

		_, err := app.RenderBytes("grouped.go", "grouped", data)
		require.ErrorIs(t, err, genapp.ErrNoModule)

		var buf bytes.Buffer
		require.ErrorIs(t, app.Render(&buf, "grouped", data), genapp.ErrNoModule)
		assert.Zero(t, buf.Len())
	})

	t.Run("should need no package path for a file left unformatted", func(t *testing.T) {
		t.Parallel()

		out := filepath.Join(t.TempDir(), "orphan")
		app := groupedApp(t, out, true)
		data := groupedData("example.com/orphan/inner")

		require.NoError(t, app.RenderFile("grouped.go", "grouped", data, genapp.Unformatted(true)))
		require.NoError(t, app.RenderFile("README.md", "readme", pet), "not a .go file: not formatted")

		_, err := app.RenderBytes("grouped.go", "grouped", data, genapp.Unformatted(true))
		require.NoError(t, err)
	})

	t.Run("should group the same way from concurrent renders", func(t *testing.T) {
		t.Parallel()

		app := groupedApp(t, inModule(t), true)
		data := groupedData("example.com/app/gen/inner")

		const renders = 16
		results := make([]string, renders)
		errs := make([]error, renders)

		var wg sync.WaitGroup
		for i := range renders {
			wg.Go(func() {
				content, err := app.RenderBytes("grouped.go", "grouped", data)
				results[i], errs[i] = string(content), err
			})
		}
		wg.Wait()

		for i := range renders {
			require.NoError(t, errs[i])
			assert.Contains(t, results[i], fourGroups)
		}
	})
}
