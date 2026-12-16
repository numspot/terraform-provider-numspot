package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"
)

// TestDescriptorValidate covers the core.update validation gaps: dead
// when_changed/unless_changed overlaps inside a single call and orphan
// read_if_unchanged settings that would generate a serialize of a nil
// response.
func TestDescriptorValidate(t *testing.T) {
	t.Parallel()

	// baseDescriptor returns a descriptor that passes validateRequiredFields,
	// validateScope and validateResourceOrDatasource.
	baseDescriptor := func() *Descriptor {
		return &Descriptor{
			Name:        "vm",
			GoName:      "VM",
			Singular:    "Vm",
			Plural:      "VMs",
			Scope:       "space",
			HasResource: true,
			HasUpdate:   true,
		}
	}

	tests := []struct {
		name       string
		descriptor *Descriptor
		wantErr    error
	}{
		{
			name:       "minimal valid descriptor",
			descriptor: baseDescriptor(),
		},
		{
			name: "update calls with sibling unless_changed are valid",
			descriptor: func() *Descriptor {
				d := baseDescriptor()
				d.HasTags = true
				d.Core.Update.Calls = []CoreUpdateCall{
					{
						FunctionName:  "UpdateVMSecurityGroups",
						WhenChanged:   []string{"SecurityGroupIds"},
						UnlessChanged: []string{"Type", "UserData"},
					},
					{
						FunctionName: "UpdateVMAttributes",
						WhenChanged:  []string{"Type", "UserData"},
					},
				}
				return d
			}(),
		},
		{
			name: "field in both when_changed and unless_changed of the same call is rejected",
			descriptor: func() *Descriptor {
				d := baseDescriptor()
				d.Core.Update.Calls = []CoreUpdateCall{
					{
						FunctionName:  "UpdateVMAttributes",
						WhenChanged:   []string{"Type"},
						UnlessChanged: []string{"Type"},
					},
				}
				return d
			}(),
			wantErr: errDescriptorUpdateCallFieldOverlap,
		},
		{
			name: "unless_changed field missing from sibling when_changed is rejected",
			descriptor: func() *Descriptor {
				d := baseDescriptor()
				d.Core.Update.Calls = []CoreUpdateCall{
					{
						FunctionName:  "UpdateVMSecurityGroups",
						WhenChanged:   []string{"SecurityGroupIds"},
						UnlessChanged: []string{"Type"},
					},
				}
				return d
			}(),
			wantErr: errDescriptorUpdateCallUnlessChanged,
		},
		{
			name: "read_if_unchanged without calls or has_tags is rejected",
			descriptor: func() *Descriptor {
				d := baseDescriptor()
				d.HasUpdate = false
				d.Core.Update.ReadIfUnchanged = true
				return d
			}(),
			wantErr: errDescriptorReadIfUnchangedWithoutUpdate,
		},
		{
			name: "read_if_unchanged with has_tags only is valid",
			descriptor: func() *Descriptor {
				d := baseDescriptor()
				d.HasUpdate = false
				d.HasTags = true
				d.Core.Update.ReadIfUnchanged = true
				return d
			}(),
		},
		{
			name: "read_if_unchanged with calls only is valid",
			descriptor: func() *Descriptor {
				d := baseDescriptor()
				d.Core.Update.ReadIfUnchanged = true
				d.Core.Update.Calls = []CoreUpdateCall{
					{
						FunctionName: "UpdateVPCAttributes",
						WhenChanged:  []string{"Name"},
					},
				}
				return d
			}(),
		},
		{
			name: "read_if_unchanged with calls and has_tags is valid",
			descriptor: func() *Descriptor {
				d := baseDescriptor()
				d.HasTags = true
				d.Core.Update.ReadIfUnchanged = true
				d.Core.Update.Calls = []CoreUpdateCall{
					{
						FunctionName: "UpdateVMAttributes",
						WhenChanged:  []string{"Type"},
					},
				}
				return d
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.descriptor.Validate()

			if tt.wantErr == nil {
				assert.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestDescriptorValidateUnknownSafeOverlapErrorMessage(t *testing.T) {
	t.Parallel()

	d := &Descriptor{
		Name:        "vm",
		GoName:      "VM",
		Singular:    "Vm",
		Plural:      "VMs",
		Scope:       "space",
		HasResource: true,
		HasUpdate:   true,
		Core: CoreConfig{
			Update: CoreUpdateConfig{
				Calls: []CoreUpdateCall{
					{
						FunctionName:  "UpdateVMAttributes",
						WhenChanged:   []string{"Type", "UserData"},
						UnlessChanged: []string{"UserData"},
					},
				},
			},
		},
	}

	err := d.Validate()

	assert.ErrorIs(t, err, errDescriptorUpdateCallFieldOverlap)
	assert.ErrorContains(t, err, "UserData")
}

// TestPreserveFieldUnmarshalYAML locks the preserve_from_state entry contract:
// a plain scalar (source defaults to plan) and the {name, from} mapping form,
// plus the validation errors for an unsupported source and a missing name.
func TestPreserveFieldUnmarshalYAML(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		yaml    string
		want    PreserveField
		wantErr error
	}{
		{
			name: "scalar defaults to plan",
			yaml: "- AdminToken",
			want: PreserveField{Name: "AdminToken", From: preserveSourcePlan},
		},
		{
			name: "mapping with from state",
			yaml: "- {name: AdminToken, from: state}",
			want: PreserveField{Name: "AdminToken", From: preserveSourceState},
		},
		{
			name: "mapping without from defaults to plan",
			yaml: "- {name: AdminToken}",
			want: PreserveField{Name: "AdminToken", From: preserveSourcePlan},
		},
		{
			name:    "unsupported source",
			yaml:    "- {name: X, from: nowhere}",
			wantErr: errDescriptorPreserveSource,
		},
		{
			name:    "empty scalar has no name",
			yaml:    `- ""`,
			wantErr: errDescriptorPreserveNameRequired,
		},
		{
			name:    "mapping without name",
			yaml:    "- {from: state}",
			wantErr: errDescriptorPreserveNameRequired,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var entries []PreserveField
			err := yaml.Unmarshal([]byte(tc.yaml), &entries)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, []PreserveField{tc.want}, entries)
		})
	}
}

// TestValidatePreserveFromState rejects a from source outside a refresh-only
// Update, where the knob would be silently meaningless.
func TestPreserveFromStateValidate(t *testing.T) {
	t.Parallel()

	d := &Descriptor{
		Name:              "vm",
		GoName:            "VM",
		Singular:          "Vm",
		Plural:            "VMs",
		Scope:             "space",
		HasResource:       true,
		PreserveFromState: []PreserveField{{Name: "AdminToken", From: preserveSourceState}},
	}

	assert.ErrorIs(t, d.Validate(), errDescriptorPreserveFromRequiresRefreshOnly)

	d.Core.Update.RefreshOnly = true
	assert.NoError(t, d.Validate())
}
