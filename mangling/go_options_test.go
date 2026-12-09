// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package mangling

import (
	"slices"
	"testing"

	"github.com/go-openapi/codegen/mangling/internal/tokens"
	"github.com/go-openapi/testify/v2/assert"
)

func TestWithGoReservedSuffix(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler(WithGoReservedSuffix("Kw"))
	assert.EqualT(t, "typeKw", g.IdentUnexported("type"))                // custom suffix
	assert.EqualT(t, "typeVar", MakeGoMangler().IdentUnexported("type")) // default unchanged
}

func TestWithGoFileRepairSuffix(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler(WithGoFileRepairSuffix("gen"))
	assert.EqualT(t, "config_linux_gen", g.File("config_linux"))         // custom suffix
	assert.EqualT(t, "test_swagger.go", MakeGoMangler().File("test.go")) // default unchanged
}

func TestWithGoInitialisms(t *testing.T) {
	t.Parallel()

	t.Run("adds a custom acronym on top of the defaults", func(t *testing.T) {
		t.Parallel()
		g := MakeGoMangler(WithGoInitialisms("FOOBAR"))
		assert.EqualT(t, "FOOBARService", g.IdentExported("foobar service")) // custom recognized
		assert.EqualT(t, "HTTPServer", g.IdentExported("http server"))       // defaults still active
	})

	t.Run("accumulates across calls", func(t *testing.T) {
		t.Parallel()
		g := MakeGoMangler(WithGoInitialisms("FOO"), WithGoInitialisms("BAR"))
		assert.EqualT(t, "FOOBARBaz", g.IdentExported("foo bar baz"))
	})
}

func TestUseGoInitialisms(t *testing.T) {
	t.Parallel()

	t.Run("replaces the defaults", func(t *testing.T) {
		t.Parallel()
		g := MakeGoMangler(UseGoInitialisms("ZZZ"))
		assert.EqualT(t, "ZZZ", g.IdentExported("zzz"))   // custom recognized
		assert.EqualT(t, "Http", g.IdentExported("http")) // HTTP no longer an initialism
	})

	t.Run("no arguments keeps the defaults", func(t *testing.T) {
		t.Parallel()
		g := MakeGoMangler(UseGoInitialisms())
		assert.EqualT(t, "HTTPServer", g.IdentExported("http server"))
	})

	t.Run("combines with WithGoInitialisms (replace then add)", func(t *testing.T) {
		t.Parallel()
		g := MakeGoMangler(UseGoInitialisms("ZZZ"), WithGoInitialisms("QQQ"))
		assert.EqualT(t, "ZZZQQQ", g.IdentExported("zzz qqq"))
		assert.EqualT(t, "Http", g.IdentExported("http")) // default gone
	})
}

func TestPointerConstructors(t *testing.T) {
	t.Parallel()

	// New* return non-nil pointers that behave like their value forms
	assert.EqualT(t, MakeMangler().Camelize("foo bar"), NewMangler().Camelize("foo bar"))
	assert.EqualT(t, MakeGoMangler().IdentExported("foo bar"), NewGoMangler().IdentExported("foo bar"))
}

func TestMakeTargetTransformCustomSeparator(t *testing.T) {
	t.Parallel()

	target := MakeTargetTransform(WithSeparator("."))
	assert.EqualT(t, "foo.bar.baz", MakeMangler().Transform(target, "foo bar baz"))
}

func TestWithTokenSeparatorPredicate(t *testing.T) {
	t.Parallel()

	// only '.' separates; a custom predicate via WithTokenSeparator + WithTokenOptions
	m := MakeMangler(WithTokenOptions(WithTokenSeparator(func(r rune) bool { return r == '.' })))
	assert.EqualT(t, "aB", m.Camelize("a.b"))
}

// TestWithSymbolWords covers the customizable symbol set: overriding a word, adding a symbol (which changes
// segmentation — the rune becomes a token instead of a separator), and removing one (which makes it a separator). It
// also checks the built-in default set is never mutated.
func TestWithSymbolWords(t *testing.T) {
	t.Parallel()

	t.Run("override a word", func(t *testing.T) {
		t.Parallel()
		g := MakeGoMangler(WithManglerOptions(WithSymbolWords(map[rune]string{'@': "arobase"})))
		assert.EqualT(t, "AArobaseB", g.ConstName("a@b"))          // custom word
		assert.EqualT(t, "AAtB", MakeGoMangler().ConstName("a@b")) // default unchanged
	})

	t.Run("add a symbol changes segmentation", func(t *testing.T) {
		t.Parallel()
		// ',' is a separator by default ("a,b" -> "AB"); adding it to the set makes it a verbalizable symbol token.
		g := MakeGoMangler(WithManglerOptions(WithSymbolWords(map[rune]string{',': "comma"})))
		assert.EqualT(t, "ACommaB", g.ConstName("a,b"))
		assert.EqualT(t, "AB", MakeGoMangler().ConstName("a,b")) // default: ',' is a separator
	})

	t.Run("remove a symbol makes it a separator", func(t *testing.T) {
		t.Parallel()
		// An empty word removes '@' from the set, so it segments as a separator (dropped) instead of verbalizing.
		g := MakeGoMangler(WithManglerOptions(WithSymbolWords(map[rune]string{'@': ""})))
		assert.EqualT(t, "AB", g.ConstName("a@b"))
	})

	t.Run("base Mangler honors it too", func(t *testing.T) {
		t.Parallel()
		m := MakeMangler(WithSymbolWords(map[rune]string{'@': "arobase"}))
		assert.EqualT(t, "a arobase b", m.Humanize("a@b"))
		assert.EqualT(t, "A arobase b", m.Sentence("a@b")) // Sentence capitalizes the first word
	})

	t.Run("DefaultSymbolWords returns an independent copy", func(t *testing.T) {
		t.Parallel()
		d := DefaultSymbolWords()
		d['@'] = "MUTATED"
		delete(d, '&')
		// mutating the copy must not leak into a freshly built mangler
		assert.EqualT(t, "AAtB", MakeGoMangler().ConstName("a@b"))
		assert.EqualT(t, "AAndB", MakeGoMangler().ConstName("a&b"))
	})
}

// TestBaseManglerNamesNumeralRune exercises expandRuneNames' numeral branch on the base Mangler path.
//
// A numeral rune is spelled out as words (unlike literal ASCII digits, which Camelize leaves alone).
func TestBaseManglerNamesNumeralRune(t *testing.T) {
	t.Parallel()

	m := MakeMangler(WithASCIIFolding(true))
	assert.EqualT(t, "oneHalfCup", m.Camelize("½ cup"))
}

// TestModuleNonVersionSuffix hits majorVersionDigits' non-digit exit.
//
// "vbeta" looks like a version but isn't, so it is not rewritten to "version…".
func TestModuleNonVersionSuffix(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler()
	assert.EqualT(t, "foo/vbeta", g.Module("foo/vbeta")) // not a version → untouched
	assert.EqualT(t, "foo/version2", g.Module("foo/v2")) // real version → rewritten
}

// TestDefaultSeparatorInjected guards the invariant that a constructed mangler always carries the full default
// separator predicate.
//
// The tokenizer's own nil-Separator fallback is a minimal whitespace/non-graphic rule; if a constructor forgot to
// inject the default, segmentation would silently switch to that weaker (and slower) rule for punctuation. This pins
// the injection for both the base Mangler and the GoMangler, checking a rune the default splits on (a comma, category
// Po) that the minimal fallback would not.
func TestDefaultSeparatorInjected(t *testing.T) {
	t.Parallel()

	for name, sep := range map[string]func(rune) bool{
		"Mangler":   MakeMangler().Separator,
		"GoMangler": MakeGoMangler().Separator,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if sep == nil {
				t.Fatal("constructed mangler has a nil Separator (default not injected)")
			}
			assert.Truef(t, sep(','), "%s: default separator must split on ',' (Po)", name)     // the full rule; basicSeparator would miss it
			assert.Truef(t, sep('-'), "%s: default separator must split on '-' (Pd)", name)     // dashes
			assert.Falsef(t, sep('@'), "%s: '@' verbalizes as a symbol, not a separator", name) // guarded by defaultSymbolWords
			assert.Falsef(t, sep('a'), "%s: letters are never separators", name)
		})
	}
}

// TestTokenizeEarlyBreak covers the yield-returns-false path (consumer stops iterating early).
func TestTokenizeEarlyBreak(t *testing.T) {
	t.Parallel()

	tk := tokens.Tokenizer{Separator: defaultTokenSeparator}
	n := 0
	for range tk.Tokenize("a b c") {
		n++

		break
	}
	assert.EqualT(t, 1, n)
}

// TestTokenizeOrphanLeadingMark covers the orphan/leading combining-mark branch in segment
// (the mark is kept in a word run rather than silently lost).
func TestTokenizeOrphanLeadingMark(t *testing.T) {
	t.Parallel()

	tk := tokens.Tokenizer{Separator: defaultTokenSeparator}
	got := slices.Collect(tk.Tokenize("́abc")) // leading combining acute
	assert.Truef(t, slices.Equal([]string{"́abc"}, got), "got %v", got)
}

func TestGoManglerHumanForms(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler()

	t.Run("should keep initialisms in human-readable forms", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "get HTTP status", g.Humanize("getHTTPStatus"))
		assert.EqualT(t, "Get HTTP status", g.Sentence("getHTTPStatus"))
		assert.EqualT(t, "Get HTTP Status", g.Titleize("getHTTPStatus"))
		assert.EqualT(t, "HTTP status", g.Sentence("http_status"))
		assert.EqualT(t, "allowed CIDRs", g.Humanize("allowedCIDRs"))
	})

	t.Run("should recognize CIDR as an initialism", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "SubnetCIDR", g.IdentExported("subnet_cidr"))
		assert.EqualT(t, "AllowNondistributableArtifactsCIDRs", g.IdentExported("AllowNondistributableArtifactsCIDRs"))
		assert.EqualT(t, "cidrBlock", g.IdentUnexported("CIDR block"))
	})

	t.Run("should leave the base mangler without initialisms", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "get http status", MakeMangler().Humanize("getHTTPStatus"))
	})
}

func TestGoManglerJSONName(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler()

	t.Run("should case an initialism like any other word", func(t *testing.T) {
		t.Parallel()

		for _, c := range []struct{ in, want string }{
			{"ID", "id"},
			{"CreatedAt", "createdAt"},
			{"ExternalID", "externalId"},
			{"HTTPServer", "httpServer"},
			{"GetURLs", "getUrls"},
			{"XMLHTTPRequest", "xmlHttpRequest"},
			{"IsOK", "isOk"},
			{"A1B2", "a1B2"},
			{"subnet_cidr", "subnetCidr"},
		} {
			assert.EqualT(t, c.want, g.JSONName(c.in), c.in)
		}
	})

	t.Run("should keep an initialism run whole where Camelize splits it", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "getUrLs", g.Camelize("GetURLs"))
		assert.EqualT(t, "getUrls", g.JSONName("GetURLs"))
	})

	t.Run("should not repair a name that is not a go identifier", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "type", g.JSONName("Type"))
		assert.EqualT(t, "", g.JSONName(""))
	})

	t.Run("should fold to ASCII only when folding is on", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "resume", g.JSONName("Résumé"))
		assert.EqualT(t, "résumé", MakeGoMangler(WithManglerOptions(WithASCIIFolding(false))).JSONName("Résumé"))
	})
}

func TestGoManglerPackageStem(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler()

	t.Run("should produce a snake-case package name", func(t *testing.T) {
		t.Parallel()

		for in, out := range map[string]string{
			"Pet Store":   "pet_store",
			"ignored-tag": "ignored_tag",
			"#donuts":     "hash_donuts",
			"+donuts":     "plus_donuts",
			"av2on":       "av2on",
			"_hidden":     "hidden",
			"":            "empty",
		} {
			assert.EqualTf(t, out, g.PackageStem(in), "PackageStem(%q)", in)
		}
	})

	t.Run("should start with a letter", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "one_hundred_and_twenty_three_abc", g.PackageStem("123abc"))
	})

	t.Run("should keep a build-constrained suffix", func(t *testing.T) {
		t.Parallel()

		for _, in := range []string{"abc_linux", "abc_test", "x_amd64"} {
			assert.EqualTf(t, in, g.PackageStem(in), "PackageStem(%q)", in)
		}
	})

	t.Run("should repair the names go treats in a special way", func(t *testing.T) {
		t.Parallel()

		for in, out := range map[string]string{
			"type":     "typepkg",
			"len":      "lenpkg",
			"main":     "mainpkg",
			"internal": "internalpkg",
			"vendor":   "vendorpkg",
			"testdata": "testdatapkg",
			"con":      "conpkg",
			"v2":       "version2",
		} {
			assert.EqualTf(t, out, g.PackageStem(in), "PackageStem(%q)", in)
		}
	})

	t.Run("should take the repair suffix from the option", func(t *testing.T) {
		t.Parallel()

		gs := MakeGoMangler(WithGoPackageRepairSuffix("_swagger"))
		for in, out := range map[string]string{
			"select":   "select_swagger",
			"main":     "main_swagger",
			"internal": "internal_swagger",
			"vendor":   "vendor_swagger",
			"v2":       "version2",
		} {
			assert.EqualTf(t, out, gs.PackageStem(in), "PackageStem(%q)", in)
		}
		short, _ := gs.Package("example.com/main")
		assert.EqualT(t, "main_swagger", short)
	})
}

func TestInitialismRuns(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler(WithManglerOptions(WithInnerSymbolsAsSeparators(true)), WithGoInitialisms("OK"))

	t.Run("should split a caps run into initialisms", func(t *testing.T) {
		t.Parallel()

		for in, out := range map[string]string{ //nolint:gosec // identifiers, not credentials
			"IDOK":           "IDOK",
			"HTTPAPI":        "HTTPAPI",
			"getHTTPAPIKey":  "GetHTTPAPIKey",
			"XMLHTTPRequest": "XMLHTTPRequest",
		} {
			assert.EqualTf(t, out, g.IdentExported(in), "IdentExported(%q)", in)
		}
		assert.EqualT(t, "httpAPI", g.IdentUnexported("HTTPAPI"))
		assert.EqualT(t, "xml_http_request", g.FileStem("XMLHTTPRequest"))
	})

	t.Run("should leave a caps run whole when it does not split entirely", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "Gone", g.IdentExported("GONE"))
		assert.EqualT(t, "HTTPS", g.IdentExported("HTTPS"))
		assert.EqualT(t, "Idx", g.IdentExported("IDX"))
		assert.EqualT(t, "zip", g.IdentUnexported("ZIP"))
		assert.EqualT(t, "Ids", g.IdentExported("IDS"))
		assert.EqualT(t, "Ccp", g.IdentExported("CCP"))
	})

	t.Run("should split off one letter beside the initialisms", func(t *testing.T) {
		t.Parallel()

		for in, out := range map[string]string{
			"XAPIKey": "XAPIKey",
			"AUUID":   "AUUID",
			"HTTPV1":  "HTTPV1",
			"APIIDs":  "APIIDs",
		} {
			assert.EqualTf(t, out, g.IdentExported(in), "IdentExported(%q)", in)
		}
	})

	t.Run("should be stable on its own output", func(t *testing.T) {
		t.Parallel()

		for _, in := range []string{
			"showPetByID OK", "get HTTP API key", "XML HTTP request", "user IDs OK",
			"x-api-key", "x-http-request-id", "a UUID", "moby.plugins.http/v1", "api IDs",
		} {
			once := g.IdentExported(in)
			assert.EqualTf(t, once, g.IdentExported(once), "IdentExported(%q)", once)
			assert.EqualTf(t, once, g.IdentExported(g.IdentUnexported(in)), "IdentExported(IdentUnexported(%q))", in)
		}
	})
}

func TestApostrophes(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler()

	for in, out := range map[string]string{
		"field's zones": "FieldsZones",
		"field’s zones": "FieldsZones",
		"don't":         "Dont",
		"'quoted'":      "Quoted",
		"rock 'n' roll": "RockNRoll",
	} {
		assert.EqualTf(t, out, g.IdentExported(in), "IdentExported(%q)", in)
	}
}

func TestInnerSymbolsAsSeparators(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler(WithManglerOptions(WithInnerSymbolsAsSeparators(true)))

	t.Run("should verbalize the symbols at either end", func(t *testing.T) {
		t.Parallel()

		for in, out := range map[string]string{
			"#donuts": "HashDonuts",
			"!+nasty": "BangPlusNasty",
			">=":      "GreaterOrEqual",
			"≥ 10":    "GreaterOrEqual10",
			"😀 hello": "GrinningFaceHello",
			"½ price": "OneHalfPrice",
			"rate%":   "RatePercent",
			"50%":     "FiftyPercent",
			"c#":      "CHash",
			"c++":     "CIncrement", // "++" is an operator
			"x >=":    "XGreaterOrEqual",
			"hello 😀": "HelloGrinningFace",
			"pets/":   "PetsSlash",
		} {
			assert.EqualTf(t, out, g.IdentExported(in), "IdentExported(%q)", in)
		}
	})

	t.Run("should separate words with the symbols inside", func(t *testing.T) {
		t.Parallel()

		for in, out := range map[string]string{
			"get /pets/{id}":   "GetPetsID",
			"application/json": "ApplicationJSON",
			"query#param1":     "QueryParam1",
			"v1.EnvVarSource":  "V1EnvVarSource",
			"a>=b":             "AB",
			"hello 😀 world":    "HelloWorld",
			"acme © 2024":      "Acme2024",
		} {
			assert.EqualTf(t, out, g.IdentExported(in), "IdentExported(%q)", in)
		}
		assert.EqualT(t, "repro-1897", g.Kebabize("repro #1897"))
		assert.EqualT(t, "get_pets", g.FileStem("get /pets"))
	})

	t.Run("should keep letters and numerals inside", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "BetaAlpha", g.IdentExported("beta α"))
		assert.EqualT(t, "PriceOneHalfOff", g.IdentExported("price ½ off"))
	})

	t.Run("should keep distinct names distinct", func(t *testing.T) {
		t.Parallel()

		assert.NotEqualT(t, g.IdentExported("rate"), g.IdentExported("rate%"))
		assert.NotEqualT(t, g.IdentExported("get /pets"), g.IdentExported("get /pets/"))
	})

	t.Run("should be off by default", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "GetSlashPets", MakeGoMangler().IdentExported("get /pets"))
	})
}

func TestGoManglerFileStem(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler()

	t.Run("should mangle every rune of a bare name", func(t *testing.T) {
		t.Parallel()

		for in, out := range map[string]string{
			"v1.EnvVarSource": "v1_dot_env_var_source",
			"../x":            "dot_dot_slash_x",
			"a/b":             "a_slash_b",
			`a\b`:             "a_backslash_b",
			"MyModel":         "my_model",
			"getHTTPStatus":   "get_http_status",
		} {
			assert.EqualTf(t, out, g.FileStem(in), "FileStem(%q)", in)
		}
	})

	t.Run("should repair a build-constrained suffix", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "config_linux_swagger", g.FileStem("config_linux"))
		assert.EqualT(t, "test_swagger", g.FileStem("test"))
	})

	t.Run("should never be empty", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "empty", g.FileStem(""))
		assert.EqualT(t, "empty", g.FileStem("-"))
	})

	t.Run("should keep File path-aware", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "../x", g.File("../x"))
		assert.EqualT(t, "v1.EnvVarSource", g.File("v1.EnvVarSource"))
	})
}

func TestKeepCapsRuns(t *testing.T) {
	t.Parallel()

	g := MakeGoMangler(WithManglerOptions(WithInnerSymbolsAsSeparators(true), WithKeepCapsRuns(true)))

	t.Run("should keep a word in upper case in an exported identifier", func(t *testing.T) {
		t.Parallel()

		// The same names as github.com/go-openapi/swag/mangling's ToGoName.
		for in, out := range map[string]string{
			"api ACMEChallengeType": "APIACMEChallengeType",
			"ACMEChallengeType":     "ACMEChallengeType",
			"getACME":               "GetACME",
			"ACME":                  "ACME",
			"GONE":                  "GONE",
			"CCP":                   "CCP",
			"IDS":                   "IDS",
			"acme ACME":             "AcmeACME",
			"ACMEHTTPClient":        "ACMEHTTPClient",
			"HTTPACMEClient":        "HTTPACMEClient",
			"ACMEv2Type":            "ACMEv2Type",
		} {
			assert.EqualTf(t, out, g.IdentExported(in), "IdentExported(%q)", in)
		}
	})

	t.Run("should still split a word made of initialisms", func(t *testing.T) {
		t.Parallel()

		for in, out := range map[string]string{ //nolint:gosec // identifiers, not credentials
			"XMLHTTPRequest": "XMLHTTPRequest",
			"getHTTPAPIKey":  "GetHTTPAPIKey",
			"HTTPS":          "HTTPS",
			"APIIDs":         "APIIDs",
		} {
			assert.EqualTf(t, out, g.IdentExported(in), "IdentExported(%q)", in)
		}
		assert.EqualT(t, "httpAPI", g.IdentUnexported("HTTPAPI"))
	})

	t.Run("should lower-case a leading word in camelCase", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "acmeChallenge", g.IdentUnexported("ACMEChallenge"))
		assert.EqualT(t, "getACME", g.IdentUnexported("GetACME"))
		assert.EqualT(t, "getACMEStatus", g.IdentUnexported("get ACME status"))
		assert.EqualT(t, "acmeChallenge", g.JSONName("ACMEChallenge"))
		assert.EqualT(t, "getACME", g.JSONName("GetACME"))
		assert.EqualT(t, "getHttp", g.JSONName("GetHTTP")) // a known initialism is still cased as a word
	})

	t.Run("should apply to the base mangler", func(t *testing.T) {
		t.Parallel()

		m := MakeMangler(WithKeepCapsRuns(true))
		assert.EqualT(t, "GetACMEStatus", m.Pascalize("get ACME status"))
		assert.EqualT(t, "getACMEStatus", m.Camelize("get ACME status"))
	})

	t.Run("should not change lower-cased targets", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "get_acme_status", g.Snakize("get ACME status"))
		assert.EqualT(t, "get-acme-status", g.Kebabize("get ACME status"))
		assert.EqualT(t, "acme_challenge", g.FileStem("ACMEChallenge"))
		assert.EqualT(t, "get acme status", g.Humanize("get ACME status"))
	})

	t.Run("should give the same exported identifier from its own output", func(t *testing.T) {
		t.Parallel()

		for _, in := range []string{"api ACMEChallengeType", "getACME", "ACMEHTTPClient", "a ACME b", "ACMEv2Type", "GONE"} {
			once := g.IdentExported(in)
			assert.EqualTf(t, once, g.IdentExported(once), "IdentExported(IdentExported(%q))", in)
		}
	})

	t.Run("should be off by default", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "APIAcmeChallengeType", MakeGoMangler().IdentExported("api ACMEChallengeType"))
		assert.EqualT(t, "Gone", MakeGoMangler().IdentExported("GONE"))
	})
}
