package registry

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/numspot/terraform-provider-numspot/v2/internal/core"
	"github.com/numspot/terraform-provider-numspot/v2/internal/sdk/api"
	"github.com/numspot/terraform-provider-numspot/v2/internal/services"
	"github.com/numspot/terraform-provider-numspot/v2/internal/services/registry/datasource_registry"
	"github.com/numspot/terraform-provider-numspot/v2/internal/utils"
)

var _ datasource.DataSource = &registrysDataSource{}

// registrysDataSource is the Terraform data source implementation for numspot_registries.
type registrysDataSource struct {
	services.BaseDataSource
}

// NewRegistriesDataSource returns a new registrysDataSource instance.
func NewRegistriesDataSource() datasource.DataSource {
	return &registrysDataSource{}
}

// Metadata sets the data source type name.
func (d *registrysDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_registries"
}

// Schema defines the schema for the data source.
func (d *registrysDataSource) Schema(ctx context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_registry.RegistryDataSourceSchema(ctx)
}

// Read reads the data source items.
//
//nolint:gocritic // Terraform plugin framework interface requires value receiver
func (d *registrysDataSource) Read(ctx context.Context, request datasource.ReadRequest, response *datasource.ReadResponse) {
	var state, plan datasource_registry.RegistryModel
	response.Diagnostics.Append(request.Config.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}
	result, err := core.ReadRegistries(ctx, d.Provider)
	if err != nil {
		response.Diagnostics.AddError("unable to read registries", err.Error())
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

func mappingItemsValue(ctx context.Context, item *api.Registry) (datasource_registry.ItemsValue, diag.Diagnostics) {
	var diags diag.Diagnostics
	value, valueDiags := datasource_registry.NewItemsValue(datasource_registry.ItemsValue{}.AttributeTypes(ctx), map[string]attr.Value{
		"created_on": utils.TimeToTfString(item.CreatedOn),
		"host":       types.StringValue(item.Host),
		"id":         types.StringValue(item.Id.String()),
		"name":       types.StringValue(item.Name),
		"status":     mappingStatu(ctx, &item.Status, &diags),
		"version":    types.StringValue(string(item.Version)),
		"visibility": types.StringValue(string(item.Visibility)),
	})
	diags.Append(valueDiags...)
	return value, diags
}

func mappingStatu(ctx context.Context, item *api.RegistryStatus, diags *diag.Diagnostics) types.Object {
	if item == nil {
		return types.ObjectNull(datasource_registry.StatusValue{}.AttributeTypes(ctx))
	}
	value, d := datasource_registry.NewStatusValue(datasource_registry.StatusValue{}.AttributeTypes(ctx), map[string]attr.Value{
		"message": types.StringValue(item.Message),
		"state":   types.StringValue(string(item.State)),
	})
	diags.Append(d...)
	obj, d2 := value.ToObjectValue(ctx)
	diags.Append(d2...)
	return obj
}
