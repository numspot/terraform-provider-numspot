//go:build acc

package test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/v2/internal/acctest"
)

func TestAccRegistriesDatasource(t *testing.T) {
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
resource "numspot_registry" "test" {
  name       = "terraform-registry-test"
  version    = "2.14"
  visibility = "EXTERNAL"
}

data "numspot_registries" "test" {
  depends_on = [numspot_registry.test]
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.numspot_registries.test", "items.0.name", "terraform-registry-test"),
					resource.TestCheckResourceAttr("data.numspot_registries.test", "items.0.version", "2.14"),
					resource.TestCheckResourceAttr("data.numspot_registries.test", "items.0.visibility", "EXTERNAL"),
				),
			},
		},
	})
}
