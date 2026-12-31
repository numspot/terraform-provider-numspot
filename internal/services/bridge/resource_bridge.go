package bridge

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/numspot/terraform-provider-numspot/internal/core"
	"github.com/numspot/terraform-provider-numspot/internal/sdk/api"
	"github.com/numspot/terraform-provider-numspot/internal/services"
	"github.com/numspot/terraform-provider-numspot/internal/services/bridge/resource_bridge"
	"github.com/numspot/terraform-provider-numspot/internal/utils"
)

var (
	_ resource.Resource                = &bridgeResource{}
	_ resource.ResourceWithConfigure   = &bridgeResource{}
	_ resource.ResourceWithImportState = &bridgeResource{}
)

// bridgeResource is the Terraform resource implementation for numspot_bridge.
type bridgeResource struct {
	services.BaseResource
}

// NewBridgeResource returns a new bridgeResource instance.
func NewBridgeResource() resource.Resource {
	return &bridgeResource{}
}

// Metadata sets the resource type name.
func (r *bridgeResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_bridge"
}

// Schema defines the schema for the resource.
func (r *bridgeResource) Schema(ctx context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = resource_bridge.BridgeResourceSchema(ctx)
}

// Create creates the resource.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *bridgeResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan resource_bridge.BridgeModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}
	numspotBridge, err := core.CreateBridge(ctx, r.Provider, deserializeCreateBridgeRequest(&plan))
	if err != nil {
		response.Diagnostics.AddError("unable to create bridge", err.Error())
		return
	}

	state := serializeBridge(ctx, numspotBridge, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &state)...)
}

// Read reads the current resource state.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *bridgeResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state resource_bridge.BridgeModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	numspotBridge, err := core.ReadBridge(ctx, r.Provider, state.Id.ValueString())
	if err != nil {
		if utils.IsResourceGone(err) {
			tflog.Warn(ctx, "unable to read bridge (not found or access forbidden); removing from state")
			response.State.RemoveResource(ctx)
			return
		}
		response.Diagnostics.AddError("unable to read bridge", err.Error())
		return
	}

	newState := serializeBridge(ctx, numspotBridge, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &newState)...)
}

// Update updates the resource.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *bridgeResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
}

// Delete deletes the resource.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (r *bridgeResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state resource_bridge.BridgeModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	if err := core.DeleteBridge(ctx, r.Provider, state.Id.ValueString()); err != nil {
		response.Diagnostics.AddError("unable to delete bridge", err.Error())
		return
	}
}

func serializeBridge(ctx context.Context, http *api.Bridge, diags *diag.Diagnostics) resource_bridge.BridgeModel {
	if http == nil {
		diags.AddError("nil Bridge response", "the API returned an empty Bridge")
		return resource_bridge.BridgeModel{}
	}

	return resource_bridge.BridgeModel{
		Id:     types.StringValue(http.Id.String()),
		Left:   bridgeLeftToModel(ctx, http.Left.Id, http.Left.Type, diags),
		Right:  bridgeRightToModel(ctx, http.Right.Id, http.Right.Type, diags),
		Routes: bridgeRoutesToModel(ctx, http, diags),
		State:  bridgeStateToTf(http.State),
	}
}

func deserializeCreateBridgeRequest(tf *resource_bridge.BridgeModel) *api.CreateBridgeJSONRequestBody {
	return &api.CreateBridgeJSONRequestBody{
		Left:  bridgeLeftEndpoint(tf.Left),
		Right: bridgeRightEndpoint(tf.Right),
	}
}
