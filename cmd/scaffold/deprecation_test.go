package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const deprecationFixtureDescriptor = `name: keypair
go_name: Keypair
singular: Keypair
plural: Keypairs
scope: space
has_tags: false
is_async: false
has_update: false
create_direct: true
has_resource: true
has_datasource: true
scaffold_check: false
reason: "test fixture"
deprecation_message: "Use numspot_replacement instead. This resource will be removed in a future version."
`

func TestDeprecationMessageEmittedInGeneratedSchema(t *testing.T) {
	// A deprecated resource must carry Schema.DeprecationMessage so Terraform
	// warns users at plan time. The message is declared in descriptor.yaml and
	// flows through the scaffold templates (resource + datasource); a
	// hand-edit would break the drift guard on scaffold_check resources.
	//
	// executeTemplate parses the real SDK under <projectDir>/internal/sdk/api,
	// so the fixture descriptor lives in a temp dir while projectDir points at
	// the repository root (two levels above this package).
	dir := t.TempDir()
	descPath := filepath.Join(dir, "descriptor.yaml")
	require.NoError(t, os.WriteFile(descPath, []byte(deprecationFixtureDescriptor), 0o644))

	d, err := ParseDescriptor(descPath)
	require.NoError(t, err)
	assert.Equal(t, "Use numspot_replacement instead. This resource will be removed in a future version.", d.DeprecationMessage,
		"the descriptor must parse deprecation_message")

	g := NewGenerator(d, "../..", false)
	rendered, err := g.executeTemplate("resource.go.tmpl")
	require.NoError(t, err)
	assert.Contains(t, rendered, `response.Schema.DeprecationMessage = "Use numspot_replacement instead.`,
		"the generated resource Schema must carry the deprecation message")

	renderedDS, err := g.executeTemplate("datasource.go.tmpl")
	require.NoError(t, err)
	assert.Contains(t, renderedDS, `resp.Schema.DeprecationMessage = "Use numspot_replacement instead.`,
		"the generated datasource Schema must carry the deprecation message")
}

func TestDeprecationMessageOmittedWhenEmpty(t *testing.T) {
	// Resources that are not deprecated must generate exactly as before: no
	// DeprecationMessage field in the rendered Schema.
	dir := t.TempDir()
	desc := strings.Replace(deprecationFixtureDescriptor,
		"deprecation_message: \"Use numspot_replacement instead. This resource will be removed in a future version.\"\n", "", 1)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "descriptor.yaml"), []byte(desc), 0o644))

	d, err := ParseDescriptor(filepath.Join(dir, "descriptor.yaml"))
	require.NoError(t, err)

	g := NewGenerator(d, "../..", false)
	rendered, err := g.executeTemplate("resource.go.tmpl")
	require.NoError(t, err)
	assert.NotContains(t, rendered, "DeprecationMessage",
		"no deprecation message declared -> none emitted")
}
