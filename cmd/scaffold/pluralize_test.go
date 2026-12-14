package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTFDatasourceNamePluralization covers the data source Terraform type name:
// English consonant+y plurals (registry -> registries) must not produce the
// naive "registrys"; regular names keep the "s" suffix and already-plural names
// (dhcp_options) stay untouched.
func TestTFDatasourceNamePluralization(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want string
	}{
		{name: "registry", want: "registries"},
		{name: "vm", want: "vms"},
		{name: "snapshot", want: "snapshots"},
		{name: "dhcp_options", want: "dhcp_options"}, // already plural
		{name: "nic", want: "nics"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := &Descriptor{Name: tt.name}
			assert.Equal(t, tt.want, d.TFDatasourceName())
		})
	}
}

// TestDatasourcePathPluralization pins the generated data source file name to
// the same pluralization rules as TFDatasourceName.
func TestDatasourcePathPluralization(t *testing.T) {
	t.Parallel()

	tests := []struct {
		singular string
		plural   string
		want     string
	}{
		{singular: "Registry", plural: "Registries", want: "datasource_registries.go"},
		{singular: "Vm", plural: "VMs", want: "datasource_vms.go"},
		{singular: "Snapshot", plural: "Snapshots", want: "datasource_snapshots.go"},
	}
	for _, tt := range tests {
		t.Run(tt.plural, func(t *testing.T) {
			t.Parallel()

			g := &Generator{
				Descriptor: &Descriptor{Singular: tt.singular, Plural: tt.plural},
				ProjectDir: "/project",
			}
			assert.Equal(t, tt.want, filepath.Base(g.datasourcePath()))
		})
	}
}
