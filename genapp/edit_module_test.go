// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package genapp_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	"golang.org/x/mod/modfile"

	"github.com/go-openapi/codegen/genapp"
)

const existingGoMod = `// the generated server
module example.com/app

go 1.25

require github.com/go-openapi/strfmt v0.23.0 // pinned by hand
`

// writeGoMod writes content as the go.mod of a new directory, and returns the directory.
func writeGoMod(t *testing.T, content string) string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte(content), 0o600))

	return dir
}

// parseGoMod parses the go.mod in dir.
func parseGoMod(t *testing.T, dir string) (*modfile.File, string) {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	require.NoError(t, err)

	file, err := modfile.Parse("go.mod", content, nil)
	require.NoError(t, err)

	return file, string(content)
}

func requiresByPath(file *modfile.File) map[string]*modfile.Require {
	byPath := make(map[string]*modfile.Require, len(file.Require))
	for _, required := range file.Require {
		byPath[required.Mod.Path] = required
	}

	return byPath
}

func replacesByPath(file *modfile.File) map[string]*modfile.Replace {
	byPath := make(map[string]*modfile.Replace, len(file.Replace))
	for _, replaced := range file.Replace {
		byPath[replaced.Old.Path] = replaced
	}

	return byPath
}

func TestEditModule(t *testing.T) {
	t.Parallel()

	t.Run("should add requirements and replacements, and keep the rest", func(t *testing.T) {
		t.Parallel()

		dir := writeGoMod(t, existingGoMod)

		require.NoError(t, genapp.EditModule(dir,
			genapp.WithRequire("github.com/go-openapi/strfmt", "v0.24.0", false),
			genapp.WithRequire("github.com/go-openapi/errors", "v0.22.8", true),
			genapp.WithRequire("github.com/go-openapi/swag", "v0.25.0", true),
			genapp.WithReplace("example.com/models", "../models", ""),
			genapp.WithReplace("github.com/go-openapi/runtime", "github.com/example/runtime", "v0.36.1"),
		))

		file, content := parseGoMod(t, dir)
		assert.Equal(t, "example.com/app", file.Module.Mod.Path)
		assert.Equal(t, "1.25", file.Go.Version, "a directive not passed stays")
		assert.Contains(t, content, "// the generated server", "comments stay")

		requires := requiresByPath(file)
		require.Len(t, requires, 3)
		assert.Equal(t, "v0.24.0", requires["github.com/go-openapi/strfmt"].Mod.Version, "the version is set")
		assert.False(t, requires["github.com/go-openapi/strfmt"].Indirect)
		assert.True(t, requires["github.com/go-openapi/errors"].Indirect)
		assert.True(t, requires["github.com/go-openapi/swag"].Indirect, "every indirect requirement is marked")

		replaces := replacesByPath(file)
		require.Len(t, replaces, 2)
		assert.Equal(t, "../models", replaces["example.com/models"].New.Path)
		assert.Empty(t, replaces["example.com/models"].New.Version)
		assert.Equal(t, "github.com/example/runtime", replaces["github.com/go-openapi/runtime"].New.Path)
		assert.Equal(t, "v0.36.1", replaces["github.com/go-openapi/runtime"].New.Version)
	})

	t.Run("should change the module path and the go directive", func(t *testing.T) {
		t.Parallel()

		dir := writeGoMod(t, existingGoMod)

		require.NoError(t, genapp.EditModule(dir,
			genapp.WithModulePath("example.com/renamed"),
			genapp.WithGoVersion("1.26"),
			genapp.WithToolchain("1.26.1"),
		))

		file, _ := parseGoMod(t, dir)
		assert.Equal(t, "example.com/renamed", file.Module.Mod.Path)
		assert.Equal(t, "1.26", file.Go.Version)
		assert.Equal(t, "go1.26.1", file.Toolchain.Name)
	})

	t.Run("should let a later replace of the same module win", func(t *testing.T) {
		t.Parallel()

		dir := writeGoMod(t, existingGoMod)

		require.NoError(t, genapp.EditModule(dir,
			genapp.WithReplace("example.com/models", "../first", ""),
			genapp.WithReplace("example.com/models", "../second", ""),
		))

		file, _ := parseGoMod(t, dir)
		require.Len(t, file.Replace, 1)
		assert.Equal(t, "../second", file.Replace[0].New.Path)
	})

	t.Run("should edit the go.mod of the output path", func(t *testing.T) {
		t.Parallel()

		dir := writeGoMod(t, existingGoMod)
		app := newApp(t, genapp.WithOutputPath(dir), genapp.WithRoot(filepath.Dir(dir)))

		require.NoError(t, app.EditModule(genapp.WithReplace("example.com/models", "../models", "")))

		file, _ := parseGoMod(t, dir)
		require.Len(t, file.Replace, 1)
	})

	t.Run("should create nothing when the go.mod is missing", func(t *testing.T) {
		t.Parallel()

		dir := filepath.Join(t.TempDir(), "missing")

		err := genapp.EditModule(dir, genapp.WithReplace("example.com/models", "../models", ""))
		require.Error(t, err)
		assert.ErrorIs(t, err, fs.ErrNotExist)
		assert.ErrorIs(t, err, genapp.ErrGenApp)
		assert.DirNotExists(t, dir)
	})

	t.Run("should leave the go.mod alone on a bad option", func(t *testing.T) {
		t.Parallel()

		for name, opt := range map[string]genapp.ModOption{
			"a replacement with no version that is not a directory": genapp.WithReplace(
				"example.com/models", "example.com/other", ""),
			"a replacement at a bad version": genapp.WithReplace(
				"example.com/models", "example.com/other", "latest"),
			"a bad module to replace": genapp.WithReplace("", "../models", ""),
			"a bad requirement":       genapp.WithRequire("github.com/go-openapi/strfmt", "not-a-version", false),
			"a bad go version":        genapp.WithGoVersion("one"),
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				dir := writeGoMod(t, existingGoMod)

				err := genapp.EditModule(dir, opt)
				require.Error(t, err)
				assert.ErrorIs(t, err, genapp.ErrGenApp)

				_, content := parseGoMod(t, dir)
				assert.Equal(t, existingGoMod, content)
			})
		}
	})

	t.Run("should report a go.mod that does not parse", func(t *testing.T) {
		t.Parallel()

		dir := writeGoMod(t, "module\n")

		err := genapp.EditModule(dir, genapp.WithRequire("github.com/go-openapi/strfmt", "v0.24.0", false))
		require.Error(t, err)
		assert.ErrorIs(t, err, genapp.ErrGenApp)
	})
}

func TestInitModuleWithReplace(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	require.NoError(t, genapp.InitModule(dir,
		genapp.WithModulePath("example.com/app"),
		genapp.WithRequire("example.com/models", "v0.0.0", false),
		genapp.WithReplace("example.com/models", "../models", ""),
	))

	file, _ := parseGoMod(t, dir)
	require.Len(t, file.Replace, 1)
	assert.Equal(t, "example.com/models", file.Replace[0].Old.Path)
	assert.Equal(t, "../models", file.Replace[0].New.Path)
}
