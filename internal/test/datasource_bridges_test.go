//go:build acc

package test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/internal/acctest"
)

func TestAccBridgesDatasource(t *testing.T) {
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
resource "numspot_vpc" "vpc-source-bridge-datasource-acctest" {
  ip_range = "10.101.1.0/24"
  tags = [{
    key   = "name"
    value = "terraform-bridge-acctest"
  }]
}

resource "numspot_vpc" "vpc-destination-bridge-datasource-acctest" {
  ip_range = "10.101.2.0/24"
  tags = [{
    key   = "name"
    value = "terraform-bridge-acctest"
  }]
}

resource "numspot_bridge" "resource-bridge-datasource-acctest" {
  left = {
    id   = numspot_vpc.vpc-source-bridge-datasource-acctest.id
    type = "compute"
  }
  right = {
    id   = numspot_vpc.vpc-destination-bridge-datasource-acctest.id
    type = "compute"
  }
}

data "numspot_bridges" "datasource-bridge-acctest" {
  depends_on = [numspot_bridge.resource-bridge-datasource-acctest]
}

output "selected_bridge" {
  value = data.numspot_bridges.datasource-bridge-acctest
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					// The space may hold other bridges (shared acctest space):
					// assert at least the one this test created.
					resource.TestMatchResourceAttr(
						"data.numspot_bridges.datasource-bridge-acctest", "items.#",
						regexp.MustCompile(`^[1-9][0-9]*$`),
					),
					resource.TestCheckTypeSetElemNestedAttrs(
						"data.numspot_bridges.datasource-bridge-acctest",
						"items.*",
						map[string]string{
							"left.type":  "compute",
							"right.type": "compute",
							"state":      "active",
						},
					),
				),
			},
		},
	})
}
