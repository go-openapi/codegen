// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package genapp

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestEnclosingModuleUnderWASI(t *testing.T) {
	t.Parallel()

	// The module sits above the directory a WASI runtime opened, and stat on anything outside the
	// preopen fails with EBADF, so the walk must pass over go.mod paths it cannot reach.
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, goModFile), []byte("module example.com/petstore\n"), 0o600))

	preopen := filepath.Join(root, "work")
	out := filepath.Join(preopen, "out")
	require.NoError(t, os.MkdirAll(out, 0o750))

	outsidePreopen := func(name string) (fs.FileInfo, error) {
		if dir := filepath.Dir(name); dir != out && dir != preopen {
			return nil, &fs.PathError{Op: "stat", Path: name, Err: syscall.EBADF}
		}

		return os.Stat(name)
	}

	t.Run("should pass over a go.mod stat cannot reach", func(t *testing.T) {
		t.Parallel()

		_, _, err := enclosingModule(outsidePreopen, out)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrNoModule, "EBADF means no go.mod here, not a broken one")
	})

	t.Run("should find a go.mod inside the preopen", func(t *testing.T) {
		t.Parallel()

		inside := t.TempDir()
		inner := filepath.Join(inside, "work")
		innerOut := filepath.Join(inner, "out")
		require.NoError(t, os.MkdirAll(innerOut, 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(inner, goModFile), []byte("module example.com/inner\n"), 0o600))

		stat := func(name string) (fs.FileInfo, error) {
			if dir := filepath.Dir(name); dir != innerOut && dir != inner {
				return nil, &fs.PathError{Op: "stat", Path: name, Err: syscall.EBADF}
			}

			return os.Stat(name)
		}

		modulePath, _, err := enclosingModule(stat, innerOut)
		require.NoError(t, err)
		assert.Equal(t, "example.com/inner", modulePath)
	})

	t.Run("should stop on a go.mod stat finds and read cannot", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		unreadable := filepath.Join(dir, goModFile)
		existing := filepath.Join(root, goModFile)

		// stat answers for a file that ReadFile then cannot open.
		stat := func(name string) (fs.FileInfo, error) {
			if name == unreadable {
				return os.Stat(existing)
			}

			return nil, fs.ErrNotExist
		}

		_, _, err := enclosingModule(stat, dir)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrGenApp)
		assert.NotErrorIs(t, err, ErrNoModule, "a go.mod was found, and it is broken")
	})
}
