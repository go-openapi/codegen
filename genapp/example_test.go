// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package genapp_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"slices"

	"github.com/go-openapi/codegen/formatting"
	"github.com/go-openapi/codegen/formatting/resolve"
	"github.com/go-openapi/codegen/genapp"
	repo "github.com/go-openapi/codegen/templates-repo"
)

// ExampleWithImportsReporter runs the loop that settles the imports the formatter keeps in doubt.
//
// The template imports astutil without using it. Its path does not prove which name the package
// declares, so the first run keeps the import and the reporter collects its path. [resolve.Names]
// loads the package to read its name, and the second run, given that name, prunes the import.
//
// A generator runs the first two steps once over its templates and commits the map. Later runs pass
// only [formatting.WithResolvedImports], and need no toolchain.
func ExampleWithImportsReporter() {
	templates, err := repo.New(repo.FromTemplate("model", []byte(`package {{ .Package }}

import (
	"bytes"
	"golang.org/x/tools/go/ast/astutil"
)

var _ bytes.Buffer
`)))
	if err != nil {
		log.Fatal(err)
	}

	data := struct{ Package string }{Package: "models"}

	// First run: collect the paths in doubt, for every template.
	var inDoubt []string

	first, err := genapp.New(
		genapp.WithTemplates(templates),
		genapp.WithImportsReporter(func(template string, report *formatting.ImportsReport) {
			fmt.Printf("%s: in doubt %v\n", template, report.PathsInDoubt())
			inDoubt = append(inDoubt, report.PathsInDoubt()...)
		}),
	)
	if err != nil {
		log.Fatal(err)
	}

	if err = first.Render(os.Stdout, "model", data); err != nil {
		log.Fatal(err)
	}

	// Resolve: load each package once to read the name it declares.
	slices.Sort(inDoubt)
	names, err := resolve.Names(context.Background(), slices.Compact(inDoubt))
	if err != nil {
		log.Fatal(err)
	}

	// Second run: the formatter knows the name, and prunes the unused import.
	second, err := genapp.New(
		genapp.WithTemplates(templates),
		genapp.WithFormatOptions(formatting.WithResolvedImports(names)),
		genapp.WithImportsReporter(func(template string, report *formatting.ImportsReport) {
			fmt.Printf("%s: in doubt %v\n", template, report.PathsInDoubt())
		}),
	)
	if err != nil {
		log.Fatal(err)
	}

	if err = second.Render(os.Stdout, "model", data); err != nil {
		log.Fatal(err)
	}

	// The reporter runs after the formatted file is written.

	// Output:
	// package models
	//
	// import (
	//	"bytes"
	//
	//	"golang.org/x/tools/go/ast/astutil"
	// )
	//
	// var _ bytes.Buffer
	// model: in doubt [golang.org/x/tools/go/ast/astutil]
	// package models
	//
	// import (
	//	"bytes"
	// )
	//
	// var _ bytes.Buffer
	// model: in doubt []
}

// ExampleImportSet prints, at the end of a run, the packages the generated code imports.
func ExampleImportSet() {
	templates, err := repo.New(
		repo.FromTemplate("model", []byte(`package models

import (
	"context"

	"github.com/go-openapi/strfmt"
)

type Pet struct{ ID strfmt.UUID }

func (Pet) Validate(context.Context) error { return nil }
`)),
		repo.FromTemplate("client", []byte(`package client

import (
	"net/http"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
	"golang.org/x/tools/go/ast/astutil"
)

var (
	_ http.Client
	_ runtime.ClientTransport
	_ strfmt.Registry
)
`)),
	)
	if err != nil {
		log.Fatal(err)
	}

	var imports genapp.ImportSet

	app, err := genapp.New(
		genapp.WithTemplates(templates),
		genapp.WithImportsReporter(imports.Reporter()),
	)
	if err != nil {
		log.Fatal(err)
	}

	for _, name := range []string{"model", "client"} {
		if err = app.Render(io.Discard, name, nil); err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println("imports:")
	for _, path := range imports.Paths() {
		fmt.Println("  ", path)
	}

	fmt.Println("in doubt:")
	for _, path := range imports.InDoubt() {
		fmt.Println("  ", path)
	}

	// Output:
	// imports:
	//    github.com/go-openapi/runtime
	//    github.com/go-openapi/strfmt
	//    golang.org/x/tools/go/ast/astutil
	// in doubt:
	//    golang.org/x/tools/go/ast/astutil
}
