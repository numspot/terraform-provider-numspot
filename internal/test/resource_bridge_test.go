//go:build acc

package test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/internal/acctest"
)

func TestAccBridgeResource(t *testing.T) {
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
				Config: `
resource "numspot_vpc" "vpc-source" {
  ip_range = "10.101.1.0/24"
}

resource "numspot_vpc" "vpc-dest" {
  ip_range = "10.101.2.0/24"
}

resource "numspot_bridge" "resource-bridge-resource-acctest" {
  left = {
    id   = numspot_vpc.vpc-source.id
    type = "compute"
  }
  right = {
    id   = numspot_vpc.vpc-dest.id
    type = "compute"
  }
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"numspot_bridge.resource-bridge-resource-acctest",
						"left.id",
						"numspot_vpc.vpc-source",
						"id",
					),
					resource.TestCheckResourceAttrPair(
						"numspot_bridge.resource-bridge-resource-acctest",
						"right.id",
						"numspot_vpc.vpc-dest",
						"id",
					),
					resource.TestCheckResourceAttr(
						"numspot_bridge.resource-bridge-resource-acctest",
						"state",
						"active",
					),
				),
			},
			{
				// The unified API has no update: the bridge id must be stable
				// across a refresh, and an import must resolve by id.
				ResourceName:      "numspot_bridge.resource-bridge-resource-acctest",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
