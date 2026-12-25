// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package genapp

import (
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestCommitIfAbsent(t *testing.T) {
	t.Parallel()

	// setup opens a root holding a temporary file, and the target too when present is set.
	setup := func(t *testing.T, present bool) (destination, string) {
		t.Helper()

		root, err := os.OpenRoot(t.TempDir())
		require.NoError(t, err)
		t.Cleanup(func() { _ = root.Close() })

		require.NoError(t, root.WriteFile(".pet.go.tmp", []byte("package generated\n"), 0o600))
		if present {
			require.NoError(t, root.WriteFile("pet.go", []byte("package edited\n"), 0o600))
		}

		return destination{root: root, rel: "pet.go", target: "pet.go", displayed: "pet.go"}, ".pet.go.tmp"
	}

	content := func(t *testing.T, d destination) string {
		t.Helper()

		got, err := d.root.ReadFile(d.rel)
		require.NoError(t, err)

		return string(got)
	}

	t.Run("should keep a target created after the check", func(t *testing.T) {
		t.Parallel()

		d, temporary := setup(t, true)

		require.ErrorIs(t, commitIfAbsent(d, temporary, d.root.Link), ErrKept)
		assert.Equal(t, "package edited\n", content(t, d))
	})

	t.Run("should link, then drop the temporary name", func(t *testing.T) {
		t.Parallel()

		d, temporary := setup(t, false)

		require.NoError(t, commitIfAbsent(d, temporary, d.root.Link))
		assert.Equal(t, "package generated\n", content(t, d))

		_, err := d.root.Lstat(temporary)
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})

	noLinks := func(string, string) error { return errors.New("operation not supported") }

	t.Run("should rename when the file system has no hard links", func(t *testing.T) {
		t.Parallel()

		d, temporary := setup(t, false)

		require.NoError(t, commitIfAbsent(d, temporary, noLinks))
		assert.Equal(t, "package generated\n", content(t, d))
	})

	t.Run("should still keep a target when the file system has no hard links", func(t *testing.T) {
		t.Parallel()

		d, temporary := setup(t, true)

		require.ErrorIs(t, commitIfAbsent(d, temporary, noLinks), ErrKept)
		assert.Equal(t, "package edited\n", content(t, d))
	})
}
