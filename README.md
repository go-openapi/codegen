# codegen

<!-- Badges: status  -->
[![Tests][test-badge]][test-url] [![Coverage][cov-badge]][cov-url] [![CI vuln scan][vuln-scan-badge]][vuln-scan-url] [![CodeQL][codeql-badge]][codeql-url]
<!-- Badges: release & docker images  -->
<!-- Badges: code quality  -->
<!-- Badges: license & compliance -->
[![Release][release-badge]][release-url] [![CodeFactor Grade][codefactor-badge]][codefactor-url] [![License][license-badge]][license-url]
<!-- Badges: documentation & support -->
<!-- Badges: others & stats -->
[![GoDoc][godoc-badge]][godoc-url] [![Discord Channel][discord-badge]][discord-url] [![go version][goversion-badge]][goversion-url] ![Top language][top-badge] ![Commits since latest release][commits-badge]

---

Tools to generate and test golang code.

* [Contents](#contents)
* [Dependencies](#dependencies)
* [Change log](#change-log)
* [Licensing](#licensing)
* [Note to contributors](#note-to-contributors)
* [Roadmap](#roadmap)

## Announcements

* **2026-06-22** : new community chat on discord
  * a new discord community channel is available to be notified of changes and support users

You may join the discord community by clicking the invite link on the discord badge (also above). [![Discord Channel][discord-badge]][discord-url]

## Status

Early days. The API has stabilized.

Yet it needs its first consumer (`github.com/go-swagger/go-swagger`) to be wired against it. This may incur a few minor changes to the API.

## Import this library in your project

```cmd
go get github.com/go-openapi/codegen/{module}
```

## Contents

`go-openapi/codegen` exposes a collection of code generation tools and utilities.

* `formatting`: go code formatting,  including imports resolution and go.mod formatting
* `funcmaps`: useful pre-assembled funcmaps
* `genapp`: a composable app-generator to build clean, formatted go code
* `gentesting`: tools to test generated code from their behavior and desired properties
* `mangling`: name mangling utilities to produce clean go identifiers (this is the successor of `github.com/go-openapi/swag/mangling`)
* `templates-repo`: a repository to cache templates with a unified namespace
  (this is the successor of `github.com/go-swagger/go-swagger/generator/internal/templates-repo`)

---

## Dependencies

The root module `github.com/go-openapi/codegen` at the repo level maintains a few
dependencies outside of the standard library and `golang.org` packages:

* `github.com/go-openapi/inflect`: a pluralizer for English words - we'll eventually transfer this functionality in `mangling`
* `github.com/go-openapi/swag/conv`: go-openapi's type conversion utilities
* `github.com/go-openapi/swag/pools`: go-openapi's memory pooling utilities
* `github.com/go-openapi/testify/v2`: go-openapi's test assertion library, a fork of `stretchr/testify`

### Runtime dependencies

* package `genapp` calls go commands such as `go mod tidy` and requires a go compiler installed
  to support all features.

### Optional dependencies

* importing `github.com/go-openapi/codegen/formatting/enable/gofumpt` imports `gofumpt` so formatting
  may apply its rules (stricter than the standard `gofmt`).

### Test or internal usage only

* `mangling/ucd`: our internal tables for unicode transliteration, maintained from the standard unicode tables

---

## Note to contributors

All kinds of contributions are welcome.

This repo is a go mono-repo.

More general guidelines are available [here][contributing-doc-site].

## Roadmap

* `go-swagger` to be the first consumer of this library, which is intended to support code-generation first apps.

* `mangling`: stable API.
  * Next: backport a reduced version of `inflect` to support English pluralization of single words.
  * _Future/Maybe_ - Leads for future enhancements, but no immediate plans:
    * improve unicode transliteration (greek is not bad, but cyrillic is not really good)
    * unicode transliteration for CJK Han and Korean Hangul (help needed)
    * kit to build custom transformers

* `formatting`: stable API. No immediate plans.
* `funcmaps`: stable API. New funcmap bundles to be added, possibly the current go-swagger one.
* `genapp`: stable API.
  * Next: `go-swagger` replaces its own template renderer with `genapp`: `RenderFile`, `RenderBytes`,
    `PackagePath`, `InitModule` and `TidyModule`.
* `templates-repo`: stable API. No immediate plans.
* [] `gentesting`: test utilities to run black-box tests on generated code. New library to be added.

## Change log

See <https://github.com/go-openapi/codegen/releases>

## Licensing

This library ships under the [SPDX-License-Identifier: Apache-2.0](./LICENSE).

## Cutting a new release

Maintainers can cut a new release by running:

* running [this workflow](https://github.com/go-openapi/codegen/actions/workflows/bump-release.yml)

<!-- Badges: status  -->
[test-badge]: https://github.com/go-openapi/codegen/actions/workflows/go-test.yml/badge.svg
[test-url]: https://github.com/go-openapi/codegen/actions/workflows/go-test.yml
[cov-badge]: https://codecov.io/gh/go-openapi/codegen/branch/master/graph/badge.svg
[cov-url]: https://codecov.io/gh/go-openapi/codegen
[vuln-scan-badge]: https://github.com/go-openapi/codegen/actions/workflows/scanner.yml/badge.svg
[vuln-scan-url]: https://github.com/go-openapi/codegen/actions/workflows/scanner.yml
[codeql-badge]: https://github.com/go-openapi/codegen/actions/workflows/codeql.yml/badge.svg
[codeql-url]: https://github.com/go-openapi/codegen/actions/workflows/codeql.yml
<!-- Badges: release & docker images  -->
[release-badge]: https://badge.fury.io/gh/go-openapi%2Fcodegen.svg
[release-url]: https://badge.fury.io/gh/go-openapi%2Fcodegen
[gomod-badge]: https://badge.fury.io/go/github.com%2Fgo-openapi%2Fcodegen.svg
[gomod-url]: https://badge.fury.io/go/github.com%2Fgo-openapi%2Fcodegen
<!-- Badges: code quality  -->
[codefactor-badge]: https://img.shields.io/codefactor/grade/github/go-openapi/codegen
[codefactor-url]: https://www.codefactor.io/repository/github/go-openapi/codegen
<!-- Badges: documentation & support -->
[godoc-badge]: https://pkg.go.dev/badge/github.com/go-openapi/codegen
[godoc-url]: http://pkg.go.dev/github.com/go-openapi/codegen
[discord-badge]: https://img.shields.io/discord/1446918742398341256?logo=discord&label=discord&color=blue
[discord-url]: https://discord.gg/FfnFYaC3k5

<!-- Badges: license & compliance -->
[license-badge]: http://img.shields.io/badge/license-Apache%20v2-orange.svg
[license-url]: https://github.com/go-openapi/codegen/?tab=Apache-2.0-1-ov-file#readme
<!-- Badges: others & stats -->
[goversion-badge]: https://img.shields.io/github/go-mod/go-version/go-openapi/codegen
[goversion-url]: https://github.com/go-openapi/codegen/blob/master/go.mod
[top-badge]: https://img.shields.io/github/languages/top/go-openapi/codegen
[commits-badge]: https://img.shields.io/github/commits-since/go-openapi/codegen/latest
<!-- Organization docs -->
[contributing-doc-site]: https://go-openapi.github.io/doc-site/contributing/contributing/index.html
[maintainers-doc-site]: https://go-openapi.github.io/doc-site/maintainers/index.html
[style-doc-site]: https://go-openapi.github.io/doc-site/contributing/style/index.html
