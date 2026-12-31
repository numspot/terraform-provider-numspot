package bridge

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/numspot/terraform-provider-numspot/internal/core"
	"github.com/numspot/terraform-provider-numspot/internal/sdk/api"
	"github.com/numspot/terraform-provider-numspot/internal/services"
	"github.com/numspot/terraform-provider-numspot/internal/services/bridge/datasource_bridge"
	"github.com/numspot/terraform-provider-numspot/internal/utils"
)

var _ datasource.DataSource = &bridgesDataSource{}

// bridgesDataSource is the Terraform data source implementation for numspot_bridges.
type bridgesDataSource struct {
	services.BaseDataSource
}

// NewBridgesDataSource returns a new bridgesDataSource instance.
func NewBridgesDataSource() datasource.DataSource {
	return &bridgesDataSource{}
}

// Metadata sets the data source type name.
func (d *bridgesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_bridges"
}

// Schema defines the schema for the data source.
func (d *bridgesDataSource) Schema(ctx context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_bridge.BridgeDataSourceSchema(ctx)
}

// Read reads the data source items.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (d *bridgesDataSource) Read(ctx context.Context, request datasource.ReadRequest, response *datasource.ReadResponse) {
	var state, plan datasource_bridge.BridgeModel
	response.Diagnostics.Append(request.Config.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}
	result, err := core.ReadBridges(ctx, d.Provider)
	if err != nil {
		response.Diagnostics.AddError("unable to read bridges", err.Error())
		return
	}

	objectItems, serializeDiags := utils.SerializeDatasourceItems(ctx, *result, mappingItemsValue)
	if serializeDiags.HasError() {
		response.Diagnostics.Append(serializeDiags...)
		return
	}

	listValueItems := utils.CreateListValueItems(ctx, objectItems, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	state = plan
	state.Items = listValueItems

	response.Diagnostics.Append(response.State.Set(ctx, &state)...)
}

func mappingItemsValue(ctx context.Context, item *api.Bridge) (datasource_bridge.ItemsValue, diag.Diagnostics) {
	var diags diag.Diagnostics
	value, valueDiags := datasource_bridge.NewItemsValue(datasource_bridge.ItemsValue{}.AttributeTypes(ctx), map[string]attr.Value{
		"id":     types.StringValue(item.Id.String()),
		"left":   bridgeItemsLeft(ctx, item.Left.Id, item.Left.Type, &diags),
		"right":  bridgeItemsRight(ctx, item.Right.Id, item.Right.Type, &diags),
		"routes": bridgeItemsRoutes(ctx, item, &diags),
		"state":  bridgeStateToTf(item.State),
	})
	diags.Append(valueDiags...)
	return value, diags
}
