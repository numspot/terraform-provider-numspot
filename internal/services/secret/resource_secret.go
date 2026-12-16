package secret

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
	"github.com/numspot/terraform-provider-numspot/v2/internal/services/secret/resource_secret"
	"github.com/numspot/terraform-provider-numspot/v2/internal/utils"
)

var (
	_ resource.Resource                = &secretResource{}
	_ resource.ResourceWithConfigure   = &secretResource{}
	_ resource.ResourceWithImportState = &secretResource{}
)

// secretResource is the Terraform resource implementation for numspot_secret.
type secretResource struct {
	services.BaseResource
}

// NewSecretResource returns a new secretResource instance.
func NewSecretResource() resource.Resource {
	return &secretResource{}
}

// Metadata sets the resource type name.
func (r *secretResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_secret"
}

// Schema defines the schema for the resource.
func (r *secretResource) Schema(ctx context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = resource_secret.SecretResourceSchema(ctx)
}

// Create creates the resource.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *secretResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan resource_secret.SecretModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}
	numspotSecret, err := core.CreateSecretInstance(ctx, r.Provider, deserializeCreateSecretInstanceRequest(&plan))
	if err != nil {
		response.Diagnostics.AddError("unable to create secret", err.Error())
		return
	}

	state := serializeSecretInstance(ctx, numspotSecret, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	state.AdminToken = utils.PreserveFromState(plan.AdminToken)
	readAdminToken(ctx, r.Provider, &state, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &state)...)
}

// Read reads the current resource state.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *secretResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state resource_secret.SecretModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	numspotSecret, err := core.ReadSecretInstance(ctx, r.Provider, state.Id.ValueString())
	if err != nil {
		if utils.IsResourceGone(err) {
			tflog.Warn(ctx, "unable to read secret (not found or access forbidden); removing from state")
			response.State.RemoveResource(ctx)
			return
		}
		response.Diagnostics.AddError("unable to read secret", err.Error())
		return
	}

	newState := serializeSecretInstance(ctx, numspotSecret, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	newState.AdminToken = state.AdminToken

	response.Diagnostics.Append(response.State.Set(ctx, &newState)...)
}

// Update updates the resource.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *secretResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var state, plan resource_secret.SecretModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	numspotSecret, err := core.ReadSecretInstance(ctx, r.Provider, state.Id.ValueString())
	if err != nil {
		response.Diagnostics.AddError("unable to read secret", err.Error())
		return
	}

	newState := serializeSecretInstance(ctx, numspotSecret, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	newState.AdminToken = state.AdminToken

	response.Diagnostics.Append(response.State.Set(ctx, &newState)...)
}

// Delete deletes the resource.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *secretResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state resource_secret.SecretModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := core.DeleteSecretInstance(ctx, r.Provider, state.Id.ValueString()); err != nil {
		response.Diagnostics.AddError("unable to delete secret", err.Error())
		return
	}
}

func serializeSecretInstance(ctx context.Context, http *api.SecretInstance, diags *diag.Diagnostics) resource_secret.SecretModel {
	if http == nil {
		diags.AddError("nil Secret response", "the API returned an empty Secret")
		return resource_secret.SecretModel{}
	}

	return resource_secret.SecretModel{
		CreatedOn:   utils.TimeToTfString(http.CreatedOn),
		FullVersion: types.StringValue(http.FullVersion),
		Host:        types.StringValue(http.Host),
		Id:          types.StringValue(http.Id.String()),
		Name:        types.StringValue(http.Name),
		Status:      serializeStatu(ctx, &http.Status, diags),
		Version:     types.StringValue(http.Version),
		Visibility:  types.StringValue(string(http.Visibility)),
	}
}

func deserializeCreateSecretInstanceRequest(tf *resource_secret.SecretModel) *api.CreateSecretInstanceJSONRequestBody {
	return &api.CreateSecretInstanceJSONRequestBody{
		Name:       tf.Name.ValueString(),
		Visibility: api.Visibility(tf.Visibility.ValueString()),
	}
}

func serializeStatu(ctx context.Context, item *api.SecretStatus, diags *diag.Diagnostics) resource_secret.StatusValue {
	if item == nil {
		return resource_secret.NewStatusValueNull()
	}
	value, d := resource_secret.NewStatusValue(resource_secret.StatusValue{}.AttributeTypes(ctx), map[string]attr.Value{
		"message": types.StringValue(item.Message),
		"state":   types.StringValue(string(item.State)),
	})
	diags.Append(d...)
	return value
}
