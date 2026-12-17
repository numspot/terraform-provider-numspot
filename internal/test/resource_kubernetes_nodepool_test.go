//go:build acc

package test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/v2/internal/acctest"
)

func TestAccKubernetesNodePoolResource(t *testing.T) {
	acct := acctest.NewAccTest(t)
	defer func() {
		err := acct.Cleanup()
		require.NoError(t, err)
	}()

	pr := acct.TestProvider

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: pr,
		Steps: []resource.TestStep{
			{
				Config: kubernetesNodePoolConfig("NoSchedule"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(
						"numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest",
						"name",
						"terraform-kubernetes-np-acctest",
					),
					resource.TestCheckResourceAttr("numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest", "availability_zone", "eu-west-2c"),
					resource.TestCheckResourceAttr("numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest", "node_profile", "small"),
					resource.TestCheckResourceAttr("numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest", "replicas", "3"),
					resource.TestCheckResourceAttr("numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest", "taints.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(
						"numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest",
						"taints.*",
						map[string]string{
							"key":    "nvidia.com/gpu",
							"value":  "ai",
							"effect": "NoSchedule",
						},
					),
				),
			},
			{
				ResourceName: "numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest",
				ImportState:  true,
				ImportStateIdFunc: resource.ImportStateIdFunc(func(state *terraform.State) (string, error) {
					clusterId := state.RootModule().Resources["numspot_kubernetes_cluster.terraform_kubernetes_cluster_acctest"].Primary.ID
					nodepoolId := state.RootModule().Resources["numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest"].Primary.ID
					return clusterId + "/" + nodepoolId, nil
				}),
				ImportStateVerify: true,
				// status/autoscaling are not returned by the nodepool read,
				// and replicas returns the *current* count (0 while the pool
				// is provisioning), so none can be verified after import.
				ImportStateVerifyIgnore: []string{"status", "autoscaling", "replicas"},
			},
			{
				Config: kubernetesNodePoolConfig("PreferNoSchedule"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(
							"numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest",
							plancheck.ResourceActionReplace,
						),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest", "taints.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(
						"numspot_kubernetes_nodepool.terraform_kubernetes_np_acctest",
						"taints.*",
						map[string]string{
							"key":    "nvidia.com/gpu",
							"value":  "ai",
							"effect": "PreferNoSchedule",
						},
					),
				),
			},
		},
	})
}

func kubernetesNodePoolConfig(taintEffect string) string {
	return fmt.Sprintf(`
resource "numspot_kubernetes_cluster" "terraform_kubernetes_cluster_acctest" {
  cidr       = "10.10.0.0/16"
  name       = "terraform-kubernetes-cluster-test"
  profile    = "xsmall"
  version    = "1.35"
  visibility = "EXTERNAL"
}

resource "numspot_kubernetes_nodepool" "terraform_kubernetes_np_acctest" {
  cluster_id        = numspot_kubernetes_cluster.terraform_kubernetes_cluster_acctest.id
  name              = "terraform-kubernetes-np-acctest"
  availability_zone = "eu-west-2c"
  node_profile      = "small"
  replicas          = 3
  autoscaling = {
    max = 6
    min = 3
  }
  root_disk = {
    size = 30
    iops = 1000
    type = "enterprise"
  }
  taints = [
    { key = "nvidia.com/gpu", value = "ai", effect = %q }
  ]
}`, taintEffect)
}
