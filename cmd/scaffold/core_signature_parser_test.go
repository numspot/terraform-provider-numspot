package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadCoreSignaturesWithMissingCoreFile(t *testing.T) {
	// t.Parallel not available on a shared TempDir-free helper; fast anyway.
	// The first `make scaffold` of a brand-new resource runs before any
	// internal/core/<name>.go exists: the signature loader must treat a
	// missing file as "use template defaults", not as a hard failure.
	d := &Descriptor{
		Name:     "never_scaffolded_resource",
		Singular: "NeverScaffoldedResource",
		Plural:   "NeverScaffoldedResources",
	}

	require.NoError(t, d.LoadCoreSignatures(t.TempDir()),
		"a missing core file must not fail the scaffold generation")
}
