package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLoadCoreSignaturesMissingCoreFile covers the documented contract that a
// missing internal/core/<name>.go is fine: LoadCoreSignatures must return nil
// so the generator falls back to descriptor defaults, instead of failing on the
// wrapped *fs.PathError (os.IsNotExist does not unwrap %w chains).
func TestLoadCoreSignaturesMissingCoreFile(t *testing.T) {
	t.Parallel()

	projectDir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(projectDir, "internal", "core"), 0o755))

	d := &Descriptor{
		Name:        "registry",
		Singular:    "Registry",
		Plural:      "Registries",
		Scope:       "space",
		HasResource: true,
	}

	assert.NoError(t, d.LoadCoreSignatures(projectDir))
	assert.Nil(t, d.inferredCore, "no core file: inferred signatures must stay nil")
}
