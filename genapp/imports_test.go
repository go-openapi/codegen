// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package genapp_test

import (
	"bytes"
	"fmt"
	"sync"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codegen/formatting"
	"github.com/go-openapi/codegen/genapp"
	repo "github.com/go-openapi/codegen/templates-repo"
)

// clientTemplate imports a package it uses, one it cannot name, a blank import and the standard library.
const clientTemplate = `package {{ .Package }}

import (
	"net/http"

	"github.com/go-openapi/strfmt"
	"golang.org/x/tools/go/ast/astutil"
	_ "github.com/lib/pq"
)

var _ http.Client
var _ strfmt.UUID
`

// importsApp renders the "model" fixture and clientTemplate, reporting to the reporters given.
func importsApp(t *testing.T, opts ...genapp.Option) *genapp.GoGenApp {
	t.Helper()

	templates := newRepo(t, repo.FromTemplate("client", []byte(clientTemplate)))

	app, err := genapp.New(append([]genapp.Option{
		genapp.WithTemplates(templates),
		genapp.WithOutputPath(t.TempDir()),
	}, opts...)...)
	require.NoError(t, err)

	return app
}

func TestImportSet(t *testing.T) {
	t.Parallel()

	t.Run("should gather the imports of every file, once each", func(t *testing.T) {
		t.Parallel()

		var imports genapp.ImportSet
		app := importsApp(t, genapp.WithImportsReporter(imports.Reporter()))

		var out bytes.Buffer
		require.NoError(t, app.Render(&out, "model", pet))
		require.NoError(t, app.RenderFile("client.go", "client", pet))
		require.NoError(t, app.RenderFile("models/pet.go", "model", pet))

		assert.Equal(t, []string{
			"github.com/go-openapi/strfmt",
			"github.com/lib/pq",
			"golang.org/x/tools/go/ast/astutil",
		}, imports.Paths(), "the standard library and the pruned strings are left out")
		assert.Equal(t, []string{"golang.org/x/tools/go/ast/astutil"}, imports.InDoubt())
	})

	t.Run("should be empty before any file is formatted", func(t *testing.T) {
		t.Parallel()

		var imports genapp.ImportSet

		assert.Empty(t, imports.Paths())
		assert.Empty(t, imports.InDoubt())
	})

	t.Run("should stay empty when nothing is formatted", func(t *testing.T) {
		t.Parallel()

		var imports genapp.ImportSet
		app := importsApp(t, genapp.WithImportsReporter(imports.Reporter()), genapp.WithSkipFormat(true))

		require.NoError(t, app.RenderFile("client.go", "client", pet))

		assert.Empty(t, imports.Paths())
	})

	t.Run("should gather from concurrent renders", func(t *testing.T) {
		t.Parallel()

		const goroutines = 16

		var imports genapp.ImportSet
		app := importsApp(t, genapp.WithImportsReporter(imports.Reporter()))

		var wg sync.WaitGroup

		for i := range goroutines {
			wg.Go(func() {
				name := "model"
				if i%2 == 0 {
					name = "client"
				}

				if err := app.RenderFile(fmt.Sprintf("file_%d.go", i), name, pet); err != nil {
					t.Error(err)
				}
			})
		}

		wg.Wait()

		assert.Equal(t, []string{
			"github.com/go-openapi/strfmt",
			"github.com/lib/pq",
			"golang.org/x/tools/go/ast/astutil",
		}, imports.Paths())
	})
}

func TestImportsReporters(t *testing.T) {
	t.Parallel()

	t.Run("should call every reporter in order, across repeated options", func(t *testing.T) {
		t.Parallel()

		var calls []string
		recording := func(tag string) genapp.ImportsReporter {
			return func(template string, _ *formatting.ImportsReport) {
				calls = append(calls, tag+":"+template)
			}
		}

		app := importsApp(t,
			genapp.WithImportsReporter(recording("a"), nil, recording("b")),
			genapp.WithImportsReporter(recording("c")),
		)

		var out bytes.Buffer
		require.NoError(t, app.Render(&out, "model", pet))

		assert.Equal(t, []string{"a:model", "b:model", "c:model"}, calls, "the nil reporter is skipped")
	})

	t.Run("should accept no reporter at all", func(t *testing.T) {
		t.Parallel()

		app := importsApp(t, genapp.WithImportsReporter())

		var out bytes.Buffer
		require.NoError(t, app.Render(&out, "model", pet))
	})
}
