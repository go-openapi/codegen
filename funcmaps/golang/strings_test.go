// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"fmt"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestStringsMap(t *testing.T) {
	t.Parallel()

	m := stringsBase()

	const expectedSymbols = 14
	t.Run(fmt.Sprintf("stringsBase should contain %d functions", expectedSymbols), func(*testing.T) {
		require.Len(t, m, expectedSymbols)
	})

	t.Run("stringsBase should contain the expected functions", func(*testing.T) {
		symbols := []string{
			"cleanPath",
			"contains",
			"fold",
			"hasPrefix",
			"joinFilePath",
			"joinPath",
			"json",
			"mdBlock",
			"pluralizeFirstWord",
			"prettyjson",
			"split",
			"stringContains",
			"trimSpace",
			"upper",
		}
		for _, symbol := range symbols {
			assert.MapContainsT(t, m, symbol)
		}
	})
}

func TestAsJSON(t *testing.T) {
	t.Parallel()

	t.Run("asJSON and prettyJSON should expose signature func(any) (string,error)", func(t *testing.T) {
		t.Parallel()

		m := stringsBase()

		asJSON, ok := m["json"].(func(any) (string, error))
		require.TrueT(t, ok)
		require.NotNil(t, asJSON)

		asPrettyJSON, ok := m["prettyjson"].(func(any) (string, error))
		require.TrueT(t, ok)
		require.NotNil(t, asPrettyJSON)
	})

	t.Run("asJSON and prettyJSON should jsonify anything that is serializable to JSON", func(t *testing.T) {
		t.Parallel()

		for _, jsonFunc := range []func(any) (string, error){
			asJSON,
			asPrettyJSON,
		} {
			res, err := jsonFunc(struct {
				A string `json:"a"`
				B int
			}{A: "good", B: 3})
			require.NoError(t, err)
			assert.JSONEqT(t, `{"a":"good","B":3}`, res)

			_, err = jsonFunc(struct {
				A string `json:"a"`
				B func() string
			}{A: "good", B: func() string { return "" }})
			require.Error(t, err)
		}
	})
}

func TestPluralizeFirstWord(t *testing.T) {
	t.Parallel()

	t.Run("pluralizeFirstWord should expose signature func(string) string", func(t *testing.T) {
		t.Parallel()

		m := stringsBase()

		pluralize, ok := m["pluralizeFirstWord"].(func(string) string)
		require.True(t, ok)
		require.NotNil(t, pluralize)
	})

	t.Run("pluralizeFirstWord should plurarize an English word using inflect", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "ponies of the round table", pluralizeFirstWord("pony of the round table"))
		assert.EqualT(t, "dwarves", pluralizeFirstWord("dwarf"))
		assert.EqualT(t, "", pluralizeFirstWord(""))
	})
}

func TestSplit(t *testing.T) {
	t.Parallel()

	t.Run("should key the parts as sprig does", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, map[string]string{"_0": "pkg", "_1": "Type"}, split(".", "pkg.Type"))
		assert.Equal(t, map[string]string{"_0": "Type"}, split(".", "Type"))
	})

	t.Run("should index a part from a template", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "pkg TYPE", render(t, `{{ (split "." .)._0 }} {{ upper (split "." .)._1 }}`, "pkg.Type"))
	})
}

func TestFold(t *testing.T) {
	t.Parallel()

	fold, ok := stringsBase()["fold"].(func(string) string)
	require.TrueT(t, ok)

	assert.EqualT(t, "line1 line2", fold("line1\nline2"))
	assert.EqualT(t, "line1 line2", fold("line1\r\nline2"))
	assert.EqualT(t, "one line", fold("one line"))
}

func TestMarkdownBlock(t *testing.T) {
	t.Parallel()

	mdBlock, ok := stringsBase()["mdBlock"].(func(string) string)
	require.TrueT(t, ok)

	assert.EqualT(t, "line1</br>line2", mdBlock("line1\nline2"))
	assert.EqualT(t, "line1</br>line2", mdBlock("line1\r\nline2"))
	assert.EqualT(t, "line1</br>line2", mdBlock("line1\rline2"))
	assert.EqualT(t, "trimmed", mdBlock("  trimmed\n  "))
}
