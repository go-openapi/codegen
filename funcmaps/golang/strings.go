// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package golang

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/go-openapi/inflect"
)

// asJSON marshals data to a compact JSON string.
func asJSON(data any) (string, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	return string(b), nil
}

// asPrettyJSON marshals data to an indented JSON string.
func asPrettyJSON(data any) (string, error) {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}

	return string(b), nil
}

func pluralizeFirstWord(arg string) string {
	sentence := strings.Split(arg, " ")
	if len(sentence) == 1 {
		return inflect.Pluralize(arg)
	}

	return inflect.Pluralize(sentence[0]) + " " + strings.Join(sentence[1:], " ")
}

// split splits a string around each instance of sep, and returns the parts in a map keyed "_0", "_1", ...
//
// It works like split from sprig, so a template written for sprig keeps working:
//
//	{{ (split "." "pkg.Type")._0 }} renders "pkg"
func split(sep, str string) map[string]string {
	parts := strings.Split(str, sep)
	res := make(map[string]string, len(parts))

	for i, part := range parts {
		res["_"+strconv.Itoa(i)] = part
	}

	return res
}
