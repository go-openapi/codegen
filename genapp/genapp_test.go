// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package genapp_test

import (
	"bytes"
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codegen/formatting"
	"github.com/go-openapi/codegen/funcmaps/golang"
	"github.com/go-openapi/codegen/genapp"
	"github.com/go-openapi/codegen/mangling"
	repo "github.com/go-openapi/codegen/templates-repo"
)

//go:embed testdata/templates
var templates embed.FS

type model struct {
	Package string
	Name    string
}

var pet = model{Package: "models", Name: "pet_owner"}

// newRepo builds the fixture repository the way a generator would.
func newRepo(t testing.TB, opts ...repo.Option) *repo.Repository {
	t.Helper()

	assets, err := fs.Sub(templates, "testdata/templates")
	require.NoError(t, err)

	templates, err := repo.New(append([]repo.Option{
		repo.FromFS(assets, ""),
		repo.WithFuncMap(golang.FuncMap(mangling.MakeGoMangler())),
	}, opts...)...)
	require.NoError(t, err)

	return templates
}

func newApp(t testing.TB, opts ...genapp.Option) *genapp.GoGenApp {
	t.Helper()

	app, err := genapp.New(append([]genapp.Option{
		genapp.WithTemplates(newRepo(t)),
	}, opts...)...)
	require.NoError(t, err)

	return app
}

func TestRender(t *testing.T) {
	t.Parallel()

	t.Run("should render and format a template", func(t *testing.T) {
		t.Parallel()

		var out bytes.Buffer
		require.NoError(t, newApp(t).Render(&out, "model", pet))

		rendered := out.String()
		assert.Contains(t, rendered, "type PetOwner struct {", "the funcmap mangles the name")
		assert.Contains(t, rendered, "func (m *PetOwner) Validate(ctx context.Context) error {")
		assert.NotContains(t, rendered, `"strings"`, "the formatter prunes what the template did not use")
		assert.Contains(t, rendered, "\t\"context\"\n\t\"fmt\"\n\n\t\"github.com/go-openapi/strfmt\"\n",
			"and groups what is left")
	})

	t.Run("should group imports by the prefixes given", func(t *testing.T) {
		t.Parallel()

		var out bytes.Buffer
		app := newApp(t, genapp.WithFormatOptions(formatting.WithImportGroups("github.com/go-openapi")))
		require.NoError(t, app.Render(&out, "model", pet))

		assert.Contains(t, out.String(), "\t\"context\"\n\t\"fmt\"\n\n\t\"github.com/go-openapi/strfmt\"\n")
	})

	t.Run("should reach a template under a directory by its name", func(t *testing.T) {
		t.Parallel()

		var out bytes.Buffer
		require.NoError(t, newApp(t).Render(&out, "modelsNested", pet))

		assert.Contains(t, out.String(), "type PetOwnerNested struct{ Value int }")
	})

	t.Run("should report a template it does not hold", func(t *testing.T) {
		t.Parallel()

		var out bytes.Buffer
		err := newApp(t).Render(&out, "noSuchTemplate", pet)

		require.Error(t, err)
		assert.ErrorIs(t, err, genapp.ErrGenApp)
		assert.Contains(t, err.Error(), "noSuchTemplate")
	})

	t.Run("should report Go that does not format", func(t *testing.T) {
		t.Parallel()

		var out bytes.Buffer
		err := newApp(t).Render(&out, "broken", pet)

		require.Error(t, err)
		assert.ErrorIs(t, err, genapp.ErrGenApp)
		assert.Contains(t, err.Error(), "broken")
	})

	t.Run("should leave the writer untouched when the Go does not parse", func(t *testing.T) {
		t.Parallel()

		var out bytes.Buffer
		require.Error(t, newApp(t).Render(&out, "broken", pet))

		assert.Zero(t, out.Len(), "the formatter reads the whole source before it writes")
	})

	t.Run("should write what the template rendered when format is skipped", func(t *testing.T) {
		t.Parallel()

		var out bytes.Buffer
		app := newApp(t, genapp.WithSkipFormat(true))
		require.NoError(t, app.Render(&out, "broken", pet), "unformattable Go still lands")

		assert.Contains(t, out.String(), "func Broken( {")
	})
}

func TestRenderFile(t *testing.T) {
	t.Parallel()

	t.Run("should write a formatted file under the output path", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		app := newApp(t, genapp.WithOutputPath(dir))

		require.NoError(t, app.RenderFile("models/pet.go", "model", pet))

		written, err := os.ReadFile(filepath.Join(dir, "models", "pet.go"))
		require.NoError(t, err)
		assert.Contains(t, string(written), "type PetOwner struct {")
		assert.NotContains(t, string(written), `"strings"`)
	})

	t.Run("should create the directories a target needs", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		app := newApp(t, genapp.WithOutputPath(dir))

		require.NoError(t, app.RenderFile("a/b/c/pet.go", "model", pet))
		assert.FileExists(t, filepath.Join(dir, "a", "b", "c", "pet.go"))
	})

	t.Run("should copy a target that is not Go through unformatted", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		app := newApp(t, genapp.WithOutputPath(dir))

		require.NoError(t, app.RenderFile("README.md", "readme", pet))

		written, err := os.ReadFile(filepath.Join(dir, "README.md"))
		require.NoError(t, err)
		assert.Equal(t, "# pet_owner\n\nGenerated, and not Go.\n", string(written))
	})

	t.Run("should keep the unformatted output when formatting fails", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		app := newApp(t, genapp.WithOutputPath(dir))

		err := app.RenderFile("broken.go", "broken", pet)
		require.Error(t, err)

		dumped := dumpedPath(t, err)
		assert.Equal(t, filepath.Join(dir, "broken.go.unformatted"), dumped,
			"named for the target, beside it, and the same name on the next run")

		kept, readErr := os.ReadFile(dumped)
		require.NoError(t, readErr, "the error names a file that is there")
		assert.Contains(t, string(kept), "func Broken( {", "and it holds what the template rendered")

		_, statErr := os.Stat(filepath.Join(dir, "broken.go"))
		assert.ErrorIs(t, statErr, os.ErrNotExist, "the target itself was never written")
	})

	t.Run("should keep nothing when the template fails before the formatter", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		app := newApp(t, genapp.WithOutputPath(dir))

		require.Error(t, app.RenderFile("pet.go", "noSuchTemplate", pet))

		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		assert.Empty(t, entries, "nothing was rendered, so there is nothing to inspect")
	})

	t.Run("should leave an existing file untouched when the render fails", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		target := filepath.Join(dir, "broken.go")
		require.NoError(t, os.WriteFile(target, []byte("package kept\n"), 0o600))

		app := newApp(t, genapp.WithOutputPath(dir))
		require.Error(t, app.RenderFile("broken.go", "broken", pet))

		kept, err := os.ReadFile(target)
		require.NoError(t, err)
		assert.Equal(t, "package kept\n", string(kept))
	})

	t.Run("should honour a caller's own skip rule", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		app := newApp(t,
			genapp.WithOutputPath(dir),
			genapp.WithSkipFormatFunc(func(string) bool { return true }),
		)

		require.NoError(t, app.RenderFile("broken.go", "broken", pet), "nothing is formatted")
		assert.FileExists(t, filepath.Join(dir, "broken.go"))
	})
}

// dumpedPath pulls the kept file out of a formatting error.
//
// The message writes the path with %q, so what follows the marker is a Go quoted string, not the path
// itself. On Windows every separator arrives escaped - "D:\\a\\codegen" - so the quotes are cut with
// [strconv.QuotedPrefix] and the escapes undone with [strconv.Unquote] rather than by hand.
func dumpedPath(t *testing.T, err error) string {
	t.Helper()

	const marker = "the unformatted output is kept at "

	message := err.Error()
	start := strings.Index(message, marker)
	require.GreaterOrEqual(t, start, 0, "the error names the file it kept: %v", err)

	quoted, quoteErr := strconv.QuotedPrefix(message[start+len(marker):])
	require.NoError(t, quoteErr, "the path is quoted: %v", err)

	path, unquoteErr := strconv.Unquote(quoted)
	require.NoError(t, unquoteErr)

	return path
}

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("should refuse to build without a repository", func(t *testing.T) {
		t.Parallel()

		_, err := genapp.New(genapp.WithOutputPath(t.TempDir()))

		require.Error(t, err)
		assert.ErrorIs(t, err, genapp.ErrGenApp)
		assert.Contains(t, err.Error(), "WithTemplates")
	})

	t.Run("should expose the repository it built", func(t *testing.T) {
		t.Parallel()

		names := newApp(t).Templates().Names()
		require.NotNil(t, names)

		var found []string
		for name := range names {
			found = append(found, name)
		}

		assert.Contains(t, found, "model")
		assert.Contains(t, found, "modelsNested")
	})
}

func TestRenderFileUnformatted(t *testing.T) {
	t.Parallel()

	t.Run("should write the file as rendered", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		app := newApp(t, genapp.WithOutputPath(dir))

		require.NoError(t, app.RenderFile("broken.go", "broken", pet, genapp.Unformatted(true)),
			"Go that does not parse is written, not rejected")

		written, err := os.ReadFile(filepath.Join(dir, "broken.go"))
		require.NoError(t, err)
		assert.Contains(t, string(written), "func Broken( {")
		assert.FileNotExists(t, filepath.Join(dir, "broken.go.unformatted"), "there was no format to fail")
	})

	t.Run("should hold for its own call only", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()

		var reported []string
		app := newApp(t,
			genapp.WithOutputPath(dir),
			genapp.WithImportsReporter(func(template string, _ *formatting.ImportsReport) {
				reported = append(reported, template)
			}),
		)

		require.NoError(t, app.RenderFile("raw/pet.go", "model", pet, genapp.Unformatted(true)))
		require.NoError(t, app.RenderFile("formatted/pet.go", "model", pet))

		raw, err := os.ReadFile(filepath.Join(dir, "raw", "pet.go"))
		require.NoError(t, err)
		formatted, err := os.ReadFile(filepath.Join(dir, "formatted", "pet.go"))
		require.NoError(t, err)

		assert.NotEqual(t, string(formatted), string(raw), "the template output is not gofmt-clean")
		assert.Equal(t, []string{"model"}, reported, "only the formatted file is reported")
	})

	t.Run("should write to Render's writer as rendered", func(t *testing.T) {
		t.Parallel()

		var reported []string
		app := newApp(t,
			genapp.WithImportsReporter(func(template string, _ *formatting.ImportsReport) {
				reported = append(reported, template)
			}),
		)

		var broken bytes.Buffer
		require.NoError(t, app.Render(&broken, "broken", pet, genapp.Unformatted(true)),
			"Go that does not parse is written, not rejected")
		assert.Contains(t, broken.String(), "func Broken( {")

		var raw, formatted bytes.Buffer
		require.NoError(t, app.Render(&raw, "model", pet, genapp.Unformatted(true)))
		require.NoError(t, app.Render(&formatted, "model", pet))

		assert.NotEqual(t, formatted.String(), raw.String(), "the template output is not gofmt-clean")
		assert.Equal(t, []string{"model"}, reported, "only the formatted render is reported")
	})

	t.Run("should ignore KeepExisting in Render", func(t *testing.T) {
		t.Parallel()

		var out bytes.Buffer
		require.NoError(t, newApp(t).Render(&out, "model", pet, genapp.KeepExisting(true), nil))
		assert.NotEmpty(t, out.String())
	})

	t.Run("should format with Unformatted(false), and let the last option win", func(t *testing.T) {
		t.Parallel()

		app := newApp(t)

		var formatted, notSkipped, lastWins bytes.Buffer
		require.NoError(t, app.Render(&formatted, "model", pet))
		require.NoError(t, app.Render(&notSkipped, "model", pet, genapp.Unformatted(false)))
		require.NoError(t, app.Render(&lastWins, "model", pet, genapp.Unformatted(true), genapp.Unformatted(false)))

		assert.Equal(t, formatted.String(), notSkipped.String())
		assert.Equal(t, formatted.String(), lastWins.String())
	})

	t.Run("should skip a nil option", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		require.NoError(t, newApp(t, genapp.WithOutputPath(dir)).RenderFile("pet.go", "model", pet, nil))
		assert.FileExists(t, filepath.Join(dir, "pet.go"))
	})
}

func TestRenderBytes(t *testing.T) {
	t.Parallel()

	t.Run("should return what RenderFile writes", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		app := newApp(t, genapp.WithOutputPath(dir))

		for _, call := range []struct {
			target, template string
			opts             []genapp.FileOption
		}{
			{target: "models/pet.go", template: "model"},
			{target: "README.md", template: "readme"},
			{target: "raw/pet.go", template: "model", opts: []genapp.FileOption{genapp.Unformatted(true)}},
		} {
			produced, err := app.RenderBytes(call.target, call.template, pet, call.opts...)
			require.NoError(t, err)

			require.NoError(t, app.RenderFile(call.target, call.template, pet, call.opts...))
			written, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(call.target)))
			require.NoError(t, err)

			assert.Equal(t, string(written), string(produced), "%s", call.target)
		}
	})

	t.Run("should write nothing", func(t *testing.T) {
		t.Parallel()

		out := filepath.Join(t.TempDir(), "gen")

		produced, err := newApp(t, genapp.WithOutputPath(out)).RenderBytes("models/pet.go", "model", pet)
		require.NoError(t, err)
		assert.NotEmpty(t, produced)

		assert.DirNotExists(t, out, "not even the output path")
	})

	t.Run("should reject the targets RenderFile rejects", func(t *testing.T) {
		t.Parallel()

		app := newApp(t)

		for _, target := range []string{"", "../pet.go", "/abs/pet.go", "."} {
			_, err := app.RenderBytes(target, "model", pet)
			require.Error(t, err, "%q", target)
			assert.ErrorIs(t, err, genapp.ErrGenApp)
		}
	})

	t.Run("should return no bytes when the format fails", func(t *testing.T) {
		t.Parallel()

		produced, err := newApp(t).RenderBytes("broken.go", "broken", pet)

		require.Error(t, err)
		assert.Nil(t, produced)
		assert.Contains(t, err.Error(), `"broken.go"`, "the error names the target")
	})

	t.Run("should report the imports of a formatted file", func(t *testing.T) {
		t.Parallel()

		var reported []string
		app := newApp(t, genapp.WithImportsReporter(func(template string, _ *formatting.ImportsReport) {
			reported = append(reported, template)
		}))

		_, err := app.RenderBytes("pet.go", "model", pet)
		require.NoError(t, err)
		_, err = app.RenderBytes("README.md", "readme", pet)
		require.NoError(t, err)

		assert.Equal(t, []string{"model"}, reported)
	})

	t.Run("should return bytes the next render does not reuse", func(t *testing.T) {
		t.Parallel()

		app := newApp(t)

		first, err := app.RenderBytes("pet.go", "model", pet)
		require.NoError(t, err)
		kept := string(first)

		_, err = app.RenderBytes("README.md", "readme", pet)
		require.NoError(t, err)

		assert.Equal(t, kept, string(first), "the result is a copy, not the pooled buffer")
	})
}

func TestKeepExisting(t *testing.T) {
	t.Parallel()

	t.Run("should write a target that is absent", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		require.NoError(t, newApp(t, genapp.WithOutputPath(dir)).RenderFile("pet.go", "model", pet, genapp.KeepExisting(true)))

		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		require.Len(t, entries, 1, "no temporary file is left beside the target")
		assert.Equal(t, "pet.go", entries[0].Name())
	})

	t.Run("should overwrite with KeepExisting(false), and let the last option win", func(t *testing.T) {
		t.Parallel()

		for _, opts := range [][]genapp.FileOption{
			{genapp.KeepExisting(false)},
			{genapp.KeepExisting(true), genapp.KeepExisting(false)},
		} {
			dir := t.TempDir()
			target := filepath.Join(dir, "pet.go")
			require.NoError(t, os.WriteFile(target, []byte("package edited\n"), 0o600))

			require.NoError(t, newApp(t, genapp.WithOutputPath(dir)).RenderFile("pet.go", "model", pet, opts...))

			written, err := os.ReadFile(target)
			require.NoError(t, err)
			assert.NotEqual(t, "package edited\n", string(written))
		}
	})

	t.Run("should keep a target that exists, without rendering", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		target := filepath.Join(dir, "configure.go")
		require.NoError(t, os.WriteFile(target, []byte("package edited\n"), 0o600))

		err := newApp(t, genapp.WithOutputPath(dir)).RenderFile("configure.go", "noSuchTemplate", pet, genapp.KeepExisting(true))

		require.ErrorIs(t, err, genapp.ErrKept, "a missing template would fail, so the template never ran")
		assert.NotErrorIs(t, err, genapp.ErrGenApp, "keeping a file is no failure")

		kept, readErr := os.ReadFile(target)
		require.NoError(t, readErr)
		assert.Equal(t, "package edited\n", string(kept))
	})

	t.Run("should keep a dangling symbolic link", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		skipWithoutSymlinks(t, dir)
		require.NoError(t, os.Symlink(filepath.Join(dir, "absent"), filepath.Join(dir, "pet.go")))

		err := newApp(t, genapp.WithOutputPath(dir)).RenderFile("pet.go", "model", pet, genapp.KeepExisting(true))

		require.ErrorIs(t, err, genapp.ErrKept)
		assert.FileNotExists(t, filepath.Join(dir, "absent"), "nothing was written through the link")
	})

	t.Run("should look under the output path when WithRoot is set", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		out := filepath.Join(root, "gen")
		require.NoError(t, os.MkdirAll(out, 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(out, "pet.go"), []byte("package edited\n"), 0o600))

		app := newApp(t, genapp.WithOutputPath(out), genapp.WithRoot(root))

		require.ErrorIs(t, app.RenderFile("pet.go", "model", pet, genapp.KeepExisting(true)), genapp.ErrKept)
		require.NoError(t, app.RenderFile("other.go", "model", pet, genapp.KeepExisting(true)))
	})

	t.Run("should apply to RenderBytes", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "pet.go"), []byte("package edited\n"), 0o600))
		app := newApp(t, genapp.WithOutputPath(dir))

		produced, err := app.RenderBytes("pet.go", "model", pet, genapp.KeepExisting(true))
		require.ErrorIs(t, err, genapp.ErrKept)
		assert.Nil(t, produced)

		produced, err = app.RenderBytes("other.go", "model", pet, genapp.KeepExisting(true))
		require.NoError(t, err)
		assert.NotEmpty(t, produced)
	})

	t.Run("should find nothing under a missing output path, and create nothing", func(t *testing.T) {
		t.Parallel()

		out := filepath.Join(t.TempDir(), "gen")

		produced, err := newApp(t, genapp.WithOutputPath(out)).RenderBytes("pet.go", "model", pet, genapp.KeepExisting(true))
		require.NoError(t, err)
		assert.NotEmpty(t, produced)
		assert.DirNotExists(t, out)
	})
}
