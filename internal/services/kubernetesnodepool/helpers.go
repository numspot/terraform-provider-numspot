package kubernetesnodepool

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/numspot/terraform-provider-numspot/v2/internal/sdk/api"
	"github.com/numspot/terraform-provider-numspot/v2/internal/services/kubernetesnodepool/resource_kubernetes_nodepool"
	"github.com/numspot/terraform-provider-numspot/v2/internal/utils"
)

// createTimeout extracts the optional create timeout from the synthetic
// timeouts {} block and returns it as a *time.Duration for
// core.CreateKubernetesNodePool. It returns nil when the value is unset/unknown
// or malformed, in which case the core falls back to its default retry timeout
// (1h — node pools provision their underlying machines for up to ~1h).
func createTimeout(plan *resource_kubernetes_nodepool.KubernetesNodepoolModel) *time.Duration {
	if plan == nil || plan.Timeouts.IsNull() || plan.Timeouts.Create.IsNull() || plan.Timeouts.Create.IsUnknown() {
		return nil
	}
	d, err := time.ParseDuration(plan.Timeouts.Create.ValueString())
	if err != nil {
		return nil
	}
	return &d
}

func serializeTaints(ctx context.Context, taints []api.KubernetesTaint, diags *diag.Diagnostics) types.Set {
	if len(taints) == 0 {
		return types.SetNull(resource_kubernetes_nodepool.TaintsValue{}.Type(ctx))
	}
	return utils.GenericSetToTfSetValue(ctx, serializeTaint, taints, diags)
}

func serializeTaint(ctx context.Context, t *api.KubernetesTaint, diags *diag.Diagnostics) resource_kubernetes_nodepool.TaintsValue {
	v, d := resource_kubernetes_nodepool.NewTaintsValue(resource_kubernetes_nodepool.TaintsValue{}.AttributeTypes(ctx), map[string]attr.Value{
		"effect": types.StringValue(string(t.Effect)),
		"key":    types.StringValue(t.Key),
		"value":  types.StringPointerValue(t.Value),
	})
	diags.Append(d...)
	return v
}
