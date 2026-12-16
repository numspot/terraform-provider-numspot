package registry

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/numspot/terraform-provider-numspot/v2/internal/core"
	"github.com/numspot/terraform-provider-numspot/v2/internal/sdk/api"
	"github.com/numspot/terraform-provider-numspot/v2/internal/services"
	"github.com/numspot/terraform-provider-numspot/v2/internal/services/registry/resource_registry"
	"github.com/numspot/terraform-provider-numspot/v2/internal/utils"
)

var (
	_ resource.Resource                = &registryResource{}
	_ resource.ResourceWithConfigure   = &registryResource{}
	_ resource.ResourceWithImportState = &registryResource{}
)

// registryResource is the Terraform resource implementation for numspot_registry.
type registryResource struct {
	services.BaseResource
}

// NewRegistryResource returns a new registryResource instance.
func NewRegistryResource() resource.Resource {
	return &registryResource{}
}

// Metadata sets the resource type name.
func (r *registryResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_registry"
}

// Schema defines the schema for the resource.
func (r *registryResource) Schema(ctx context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = resource_registry.RegistryResourceSchema(ctx)
}

// Create creates the resource.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *registryResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan resource_registry.RegistryModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}
	numspotRegistry, err := core.CreateRegistry(ctx, r.Provider, deserializeCreateRegistryRequest(&plan))
	if err != nil {
		response.Diagnostics.AddError("unable to create registry", err.Error())
		return
	}

	state := serializeRegistry(ctx, numspotRegistry, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	state.AdminPassword = utils.PreserveFromState(plan.AdminPassword)
	readAdminPassword(ctx, r.Provider, &state, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &state)...)
}

// Read reads the current resource state.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *registryResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state resource_registry.RegistryModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	numspotRegistry, err := core.ReadRegistry(ctx, r.Provider, state.Id.ValueString())
	if err != nil {
		if utils.IsResourceGone(err) {
			tflog.Warn(ctx, "unable to read registry (not found or access forbidden); removing from state")
			response.State.RemoveResource(ctx)
			return
		}
		response.Diagnostics.AddError("unable to read registry", err.Error())
		return
	}

	newState := serializeRegistry(ctx, numspotRegistry, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	newState.AdminPassword = state.AdminPassword
	readAdminPassword(ctx, r.Provider, &newState, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &newState)...)
}

// Update updates the resource.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *registryResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var (
		err             error
		state, plan     resource_registry.RegistryModel
		numspotRegistry *api.Registry
	)

	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	if !plan.Version.Equal(state.Version) {
		numspotRegistry, err = core.UpdateRegistryAttributes(ctx, r.Provider, state.Id.ValueString(), plan.Version.ValueString())
		if err != nil {
			response.Diagnostics.AddError("unable to update registry", err.Error())
			return
		}
	}

	if numspotRegistry == nil {
		numspotRegistry, err = core.ReadRegistry(ctx, r.Provider, state.Id.ValueString())
		if err != nil {
			response.Diagnostics.AddError("unable to read registry", err.Error())
			return
		}
	}

	newState := serializeRegistry(ctx, numspotRegistry, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	newState.AdminPassword = state.AdminPassword

	response.Diagnostics.Append(response.State.Set(ctx, &newState)...)
}

// Delete deletes the resource.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *registryResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state resource_registry.RegistryModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := core.DeleteRegistry(ctx, r.Provider, state.Id.ValueString()); err != nil {
		response.Diagnostics.AddError("unable to delete registry", err.Error())
		return
	}
}

func serializeRegistry(ctx context.Context, http *api.Registry, diags *diag.Diagnostics) resource_registry.RegistryModel {
	if http == nil {
		diags.AddError("nil Registry response", "the API returned an empty Registry")
		return resource_registry.RegistryModel{}
	}

	return resource_registry.RegistryModel{
		CreatedOn:  utils.TimeToTfString(http.CreatedOn),
		Host:       types.StringValue(http.Host),
		Id:         types.StringValue(http.Id.String()),
		Name:       types.StringValue(http.Name),
		Status:     serializeStatu(ctx, &http.Status, diags),
		Version:    types.StringValue(string(http.Version)),
		Visibility: types.StringValue(string(http.Visibility)),
	}
}

func deserializeCreateRegistryRequest(tf *resource_registry.RegistryModel) *api.CreateRegistryJSONRequestBody {
	return &api.CreateRegistryJSONRequestBody{
		Name:       tf.Name.ValueString(),
		Version:    api.RegistryVersion(tf.Version.ValueString()),
		Visibility: api.RegistryVisibility(tf.Visibility.ValueString()),
	}
}

func serializeStatu(ctx context.Context, item *api.RegistryStatus, diags *diag.Diagnostics) resource_registry.StatusValue {
	if item == nil {
		return resource_registry.NewStatusValueNull()
	}
	value, d := resource_registry.NewStatusValue(resource_registry.StatusValue{}.AttributeTypes(ctx), map[string]attr.Value{
		"message": types.StringValue(item.Message),
		"state":   types.StringValue(string(item.State)),
	})
	diags.Append(d...)
	return value
}
