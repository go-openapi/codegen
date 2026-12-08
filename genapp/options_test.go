// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package genapp_test

import (
	"bytes"
	"testing"
	"text/template"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codegen/formatting"
	"github.com/go-openapi/codegen/genapp"
	repo "github.com/go-openapi/codegen/templates-repo"
)

func TestOptions(t *testing.T) {
	t.Parallel()

	t.Run("should render from a repository built by the caller", func(t *testing.T) {
		t.Parallel()

		templates, err := repo.New(repo.FromTemplate("mine", []byte("package {{ .Package }}\n")))
		require.NoError(t, err)

		app, err := genapp.New(genapp.WithTemplates(templates))
		require.NoError(t, err)

		var out bytes.Buffer
		require.NoError(t, app.Render(&out, "mine", pet))
		assert.Equal(t, "package models\n", out.String())
	})

	t.Run("should render with whatever funcmap the repository carries", func(t *testing.T) {
		t.Parallel()

		app, err := genapp.New(genapp.WithTemplates(newRepo(t, repo.WithFuncMap(template.FuncMap{
			"pascalize": func(string) string { return "Overridden" },
		}))))
		require.NoError(t, err)

		var out bytes.Buffer
		require.NoError(t, app.Render(&out, "model", pet))
		assert.Contains(t, out.String(), "type Overridden struct {", "the later funcmap wins")
	})

	t.Run("should pass options through to the formatter", func(t *testing.T) {
		t.Parallel()

		app, err := genapp.New(
			genapp.WithTemplates(newRepo(t)),
			genapp.WithFormatOptions(formatting.WithGoFumpt()),
		)
		require.NoError(t, err)

		var out bytes.Buffer
		err = app.Render(&out, "model", pet)

		require.Error(t, err, "the gofumpt enable module is not linked into this test")
		assert.ErrorIs(t, err, formatting.ErrNoGoFumpt)
	})

	t.Run("with imports reporter", func(t *testing.T) {
		t.Parallel()

		// recorder returns an app that writes under a temporary directory, and the template names
		// and reports it received.
		recorder := func(t *testing.T, opts ...genapp.Option) (*genapp.GoGenApp, *[]string, *[]*formatting.ImportsReport) {
			t.Helper()

			var (
				names   []string
				reports []*formatting.ImportsReport
			)

			app := newApp(t, append([]genapp.Option{
				genapp.WithOutputPath(t.TempDir()),
				genapp.WithImportsReporter(func(template string, report *formatting.ImportsReport) {
					names = append(names, template)
					reports = append(reports, report)
				}),
			}, opts...)...)

			return app, &names, &reports
		}

		t.Run("should report every formatted file with its template", func(t *testing.T) {
			t.Parallel()

			app, names, reports := recorder(t)

			var out bytes.Buffer
			require.NoError(t, app.Render(&out, "model", pet))
			require.NoError(t, app.RenderFile("models/pet.go", "modelsNested", pet))

			assert.Equal(t, []string{"model", "modelsNested"}, *names)
			require.Len(t, *reports, 2)

			pruned := (*reports)[0].Pruned()
			require.Len(t, pruned, 1)
			assert.Equal(t, "strings", pruned[0].Path, "the report holds what the formatter pruned")
			assert.Empty(t, (*reports)[1].Imports(), "a file with no imports still gets a report")
		})

		t.Run("should list an import in doubt, and none once it is resolved", func(t *testing.T) {
			t.Parallel()

			const astutil = "golang.org/x/tools/go/ast/astutil"

			templates, err := repo.New(repo.FromTemplate("doubt", []byte(
				"package {{ .Package }}\n\nimport \""+astutil+"\"\n",
			)))
			require.NoError(t, err)

			var reports []*formatting.ImportsReport
			reporter := genapp.WithImportsReporter(func(_ string, report *formatting.ImportsReport) {
				reports = append(reports, report)
			})

			unresolved, err := genapp.New(genapp.WithTemplates(templates), reporter)
			require.NoError(t, err)
			resolved, err := genapp.New(genapp.WithTemplates(templates), reporter,
				genapp.WithFormatOptions(formatting.WithResolvedImports(map[string]string{astutil: "astutil"})),
			)
			require.NoError(t, err)

			var out bytes.Buffer
			require.NoError(t, unresolved.Render(&out, "doubt", pet))
			assert.Contains(t, out.String(), astutil, "an import in doubt stays")

			out.Reset()
			require.NoError(t, resolved.Render(&out, "doubt", pet))
			assert.NotContains(t, out.String(), astutil, "a resolved import is pruned")

			require.Len(t, reports, 2)
			assert.Equal(t, []string{astutil}, reports[0].PathsInDoubt())
			assert.False(t, reports[1].HasImportsInDoubt())
		})

		t.Run("should not report a file written unformatted", func(t *testing.T) {
			t.Parallel()

			app, names, _ := recorder(t)
			require.NoError(t, app.RenderFile("README.md", "readme", pet))

			skipped, skippedNames, _ := recorder(t, genapp.WithSkipFormat(true))
			var out bytes.Buffer
			require.NoError(t, skipped.Render(&out, "model", pet))
			require.NoError(t, skipped.RenderFile("models/pet.go", "model", pet))

			assert.Empty(t, *names, "a target that is not Go is not formatted")
			assert.Empty(t, *skippedNames, "WithSkipFormat formats nothing")
		})

		t.Run("should not report a file that fails to format", func(t *testing.T) {
			t.Parallel()

			app, names, _ := recorder(t)

			var out bytes.Buffer
			require.Error(t, app.Render(&out, "broken", pet))
			require.Error(t, app.RenderFile("broken.go", "broken", pet))

			assert.Empty(t, *names)
		})
	})

}

func TestExecuteError(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer
	err := newApp(t).Render(&out, "model", struct{ Package string }{Package: "models"})

	require.Error(t, err, "the template reaches a field the data does not carry")
	assert.ErrorIs(t, err, genapp.ErrGenApp)
	assert.Contains(t, err.Error(), "model")
}
