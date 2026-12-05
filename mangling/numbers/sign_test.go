// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package numbers

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
)

func TestNumberWordsSign(t *testing.T) {
	t.Parallel()

	m := MakeNumberMangler()
	for in, out := range map[string]string{
		"+1":     "plus one",
		"-1":     "minus one",
		"1":      "one",
		"+1.5":   "plus one dot five",
		"a +2 b": "a plus two b",
		"x+1":    "x+one", // a sign right after a letter is not a sign
		"+ 1":    "+ one",
	} {
		assert.EqualTf(t, out, m.NumberWords(in), "NumberWords(%q)", in)
	}
}
