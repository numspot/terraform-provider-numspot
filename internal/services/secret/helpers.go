package secret

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/numspot/terraform-provider-numspot/v2/internal/client"
	"github.com/numspot/terraform-provider-numspot/v2/internal/core"
	"github.com/numspot/terraform-provider-numspot/v2/internal/services/secret/resource_secret"
)

// readAdminToken fetches the Secret administrator token via
// GET /secrets/spaces/{spaceId}/instances/{instanceId}/token and assigns it to
// the model's admin_token attribute. The API enforces a one-time read: the
// token is returned only once, so this helper is called at Create only — Read
// never re-fetches it (the state value is preserved instead) and the token is
// unavailable after import or state loss. A failure is an explicit error
// diagnostic naming the underlying instance (which keeps running and must be
// deleted manually): the token is never silently zeroed, and a create whose
// token cannot be read fails the operation.
func readAdminToken(
	ctx context.Context,
	provider *client.NumspotSDK,
	state *resource_secret.SecretModel,
	diags *diag.Diagnostics,
) {
	token, err := core.ReadSecretInstanceToken(ctx, provider, state.Id.ValueString())
	if err != nil {
		diags.AddError(
			"unable to read secret admin token",
			fmt.Sprintf("%s (instance %s may be orphaned - delete it manually before re-applying)", err, state.Id.ValueString()),
		)
		state.AdminToken = types.StringNull()
		return
	}
	state.AdminToken = types.StringValue(token)
}
