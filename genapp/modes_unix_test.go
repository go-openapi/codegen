// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build unix

package genapp_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codegen/genapp"
)

// withUmask runs fn under umask, then puts the previous one back.
//
// The umask belongs to the process, so the tests calling this run neither in parallel nor beside a
// parallel test: Go resumes the parallel top-level tests only once every sequential one is done.
func withUmask(t *testing.T, umask int, fn func()) {
	t.Helper()

	previous := syscall.Umask(umask)
	defer syscall.Umask(previous)

	fn()
}

func modeOf(t *testing.T, pth string) fs.FileMode {
	t.Helper()

	info, err := os.Stat(pth)
	require.NoError(t, err)

	return info.Mode().Perm()
}

func TestModes(t *testing.T) {
	t.Run("should write 0o644 files and 0o755 directories under a 0o022 umask", func(t *testing.T) {
		withUmask(t, 0o022, func() {
			out := filepath.Join(t.TempDir(), "gen")
			app := newApp(t, genapp.WithOutputPath(out))

			require.NoError(t, app.RenderFile("models/pet.go", "model", pet))
			require.NoError(t, app.InitModule(genapp.WithModulePath("example.com/gen")))

			assert.Equal(t, fs.FileMode(0o755), modeOf(t, out), "the output path")
			assert.Equal(t, fs.FileMode(0o755), modeOf(t, filepath.Join(out, "models")))
			assert.Equal(t, fs.FileMode(0o644), modeOf(t, filepath.Join(out, "models", "pet.go")))
			assert.Equal(t, fs.FileMode(0o644), modeOf(t, filepath.Join(out, "go.mod")))
		})
	})

	t.Run("should let the umask take bits away", func(t *testing.T) {
		withUmask(t, 0o077, func() {
			out := filepath.Join(t.TempDir(), "gen")
			app := newApp(t, genapp.WithOutputPath(out))

			require.NoError(t, app.RenderFile("models/pet.go", "model", pet))

			assert.Equal(t, fs.FileMode(0o700), modeOf(t, filepath.Join(out, "models")))
			assert.Equal(t, fs.FileMode(0o600), modeOf(t, filepath.Join(out, "models", "pet.go")))
		})
	})

	t.Run("should apply WithFileMode and WithDirMode", func(t *testing.T) {
		withUmask(t, 0o022, func() {
			out := filepath.Join(t.TempDir(), "gen")
			app := newApp(t,
				genapp.WithOutputPath(out),
				genapp.WithFileMode(0o640),
				genapp.WithDirMode(0o750),
			)

			require.NoError(t, app.RenderFile("models/pet.go", "model", pet))
			require.NoError(t, app.InitModule(genapp.WithModulePath("example.com/gen")))

			assert.Equal(t, fs.FileMode(0o750), modeOf(t, filepath.Join(out, "models")))
			assert.Equal(t, fs.FileMode(0o640), modeOf(t, filepath.Join(out, "models", "pet.go")))
			assert.Equal(t, fs.FileMode(0o640), modeOf(t, filepath.Join(out, "go.mod")))
		})
	})

	t.Run("should give a replaced file the mode afresh", func(t *testing.T) {
		withUmask(t, 0o022, func() {
			out := t.TempDir()
			target := filepath.Join(out, "pet.go")
			require.NoError(t, os.WriteFile(target, []byte("package old\n"), 0o600))

			require.NoError(t, newApp(t, genapp.WithOutputPath(out)).RenderFile("pet.go", "model", pet))

			assert.Equal(t, fs.FileMode(0o644), modeOf(t, target))
		})
	})

	t.Run("should keep the unformatted output with the file mode", func(t *testing.T) {
		withUmask(t, 0o022, func() {
			out := t.TempDir()

			err := newApp(t, genapp.WithOutputPath(out)).RenderFile("broken.go", "broken", pet)
			require.Error(t, err)

			assert.Equal(t, fs.FileMode(0o644), modeOf(t, filepath.Join(out, "broken.go.unformatted")))
		})
	})

	t.Run("should write go.mod as 0o644 from the package function", func(t *testing.T) {
		withUmask(t, 0o022, func() {
			dir := filepath.Join(t.TempDir(), "gen")

			require.NoError(t, genapp.InitModule(dir, genapp.WithModulePath("example.com/gen")))

			assert.Equal(t, fs.FileMode(0o755), modeOf(t, dir))
			assert.Equal(t, fs.FileMode(0o644), modeOf(t, filepath.Join(dir, "go.mod")))
		})
	})
}
