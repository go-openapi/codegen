package aliased

import (
	"crypto/rand"
	_ "embed" // challenge with a comment
	mrand "math/rand"
)

// Fill shows two packages that both declare rand, kept apart by an alias.
//
//nolint:gosec // the purpose of this test case is precisely to import another "rand" package.
func Fill(b []byte) int {
	_, _ = rand.Read(b)

	return mrand.Int()
}
