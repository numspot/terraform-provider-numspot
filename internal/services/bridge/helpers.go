package bridge

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/numspot/terraform-provider-numspot/internal/sdk/api"
	"github.com/numspot/terraform-provider-numspot/internal/services/bridge/datasource_bridge"
	"github.com/numspot/terraform-provider-numspot/internal/services/bridge/resource_bridge"
)

// The unified Bridge API inlines left/right (and the routes elements) as
// anonymous structs in the generated SDK — there is no named nested type for
// the scaffold field mapper to resolve, so the nested fields are mapped by
// hand here and referenced from descriptor.yaml mapping_overrides.

// bridgeLeftToModel maps a read response left endpoint into the TF model.
func bridgeLeftToModel(ctx context.Context, id string, typ api.BridgeLeftType, diags *diag.Diagnostics) resource_bridge.LeftValue {
	value, d := resource_bridge.NewLeftValue(
		resource_bridge.LeftValue{}.AttributeTypes(ctx),
		map[string]attr.Value{
			"id":   types.StringValue(id),
			"type": types.StringValue(string(typ)),
		},
	)
	diags.Append(d...)
	return value
}

// bridgeRightToModel maps a read response right endpoint into the TF model.
func bridgeRightToModel(ctx context.Context, id string, typ api.BridgeRightType, diags *diag.Diagnostics) resource_bridge.RightValue {
	value, d := resource_bridge.NewRightValue(
		resource_bridge.RightValue{}.AttributeTypes(ctx),
		map[string]attr.Value{
			"id":   types.StringValue(id),
			"type": types.StringValue(string(typ)),
		},
	)
	diags.Append(d...)
	return value
}

// bridgeRoutesToModel maps the computed routes into the TF set. The element
// struct is anonymous in the SDK, so the loop iterates the pointer directly.
func bridgeRoutesToModel(ctx context.Context, http *api.Bridge, diags *diag.Diagnostics) types.Set {
	if http == nil || http.Routes == nil {
		return types.SetNull(resource_bridge.RoutesValue{}.Type(ctx))
	}

	values := make([]resource_bridge.RoutesValue, 0, len(*http.Routes))
	for i := range *http.Routes {
		route := (*http.Routes)[i]
		value, d := resource_bridge.NewRoutesValue(
			resource_bridge.RoutesValue{}.AttributeTypes(ctx),
			map[string]attr.Value{
				"gateway_id": types.StringValue(route.GatewayId),
				"ip_range":   types.StringValue(route.IpRange),
			},
		)
		diags.Append(d...)
		values = append(values, value)
	}

	set, d := types.SetValueFrom(ctx, resource_bridge.RoutesValue{}.Type(ctx), values)
	diags.Append(d...)
	return set
}

// bridgeStateToTf maps the named-enum state pointer to a TF string.
func bridgeStateToTf(state *api.BridgeState) types.String {
	return types.StringPointerValue((*string)(state))
}

// bridgeLeftEndpoint builds the create body's left endpoint. The return type
// mirrors the anonymous struct generated for api.CreateBridge.Left (fields,
// order and tags) so the assignment type-checks.
func bridgeLeftEndpoint(v resource_bridge.LeftValue) struct {
	Id   string                   `json:"id"`
	Type api.CreateBridgeLeftType `json:"type"`
} {
	return struct {
		Id   string                   `json:"id"`
		Type api.CreateBridgeLeftType `json:"type"`
	}{
		Id:   v.Id.ValueString(),
		Type: api.CreateBridgeLeftType(v.LeftType.ValueString()),
	}
}

// bridgeRightEndpoint builds the create body's right endpoint.
func bridgeRightEndpoint(v resource_bridge.RightValue) struct {
	Id   string                    `json:"id"`
	Type api.CreateBridgeRightType `json:"type"`
} {
	return struct {
		Id   string                    `json:"id"`
		Type api.CreateBridgeRightType `json:"type"`
	}{
		Id:   v.Id.ValueString(),
		Type: api.CreateBridgeRightType(v.RightType.ValueString()),
	}
}

// bridgeItemsLeft maps a read response left endpoint into a datasource item.
func bridgeItemsLeft(ctx context.Context, id string, typ api.BridgeLeftType, diags *diag.Diagnostics) types.Object {
	value, d := datasource_bridge.NewLeftValue(
		datasource_bridge.LeftValue{}.AttributeTypes(ctx),
		map[string]attr.Value{
			"id":   types.StringValue(id),
			"type": types.StringValue(string(typ)),
		},
	)
	diags.Append(d...)
	obj, d2 := value.ToObjectValue(ctx)
	diags.Append(d2...)
	return obj
}

// bridgeItemsRight maps a read response right endpoint into a datasource item.
func bridgeItemsRight(ctx context.Context, id string, typ api.BridgeRightType, diags *diag.Diagnostics) types.Object {
	value, d := datasource_bridge.NewRightValue(
		datasource_bridge.RightValue{}.AttributeTypes(ctx),
		map[string]attr.Value{
			"id":   types.StringValue(id),
			"type": types.StringValue(string(typ)),
		},
	)
	diags.Append(d...)
	obj, d2 := value.ToObjectValue(ctx)
	diags.Append(d2...)
	return obj
}

// bridgeItemsRoutes maps the computed routes into a datasource list. The
// datasource schema derives routes from the OAS array (list_nested); the
// set conversion is resource-side only (inject-schema-overrides).
func bridgeItemsRoutes(ctx context.Context, item *api.Bridge, diags *diag.Diagnostics) types.List {
	if item == nil || item.Routes == nil {
		return types.ListNull(datasource_bridge.RoutesValue{}.Type(ctx))
	}

	values := make([]datasource_bridge.RoutesValue, 0, len(*item.Routes))
	for i := range *item.Routes {
		route := (*item.Routes)[i]
		value, d := datasource_bridge.NewRoutesValue(
			datasource_bridge.RoutesValue{}.AttributeTypes(ctx),
			map[string]attr.Value{
				"gateway_id": types.StringValue(route.GatewayId),
				"ip_range":   types.StringValue(route.IpRange),
			},
		)
		diags.Append(d...)
		values = append(values, value)
	}

	list, d := types.ListValueFrom(ctx, datasource_bridge.RoutesValue{}.Type(ctx), values)
	diags.Append(d...)
	return list
}
