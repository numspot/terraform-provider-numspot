package registry

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/numspot/terraform-provider-numspot/v2/internal/client"
	"github.com/numspot/terraform-provider-numspot/v2/internal/core"
	"github.com/numspot/terraform-provider-numspot/v2/internal/services/registry/resource_registry"
)

// readAdminPassword fetches the Harbor administrator password via
// GET /registry/spaces/{spaceId}/registries/{registryId}/password and assigns it
// to the model's admin_password attribute. A failure is an explicit error
// diagnostic: the password is never silently zeroed, and a create whose password
// cannot be read fails the operation.
func readAdminPassword(
	ctx context.Context,
	provider *client.NumspotSDK,
	state *resource_registry.RegistryModel,
	diags *diag.Diagnostics,
) {
	password, err := core.ReadRegistryPassword(ctx, provider, state.Id.ValueString())
	if err != nil {
		diags.AddError("unable to read registry admin password", err.Error())
		state.AdminPassword = types.StringNull()
		return
	}
	state.AdminPassword = types.StringValue(password)
}
