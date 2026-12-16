//go:build acc

package test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/v2/internal/acctest"
)

func TestAccRegistryResource(t *testing.T) {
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
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("numspot_registry.test", "name", "terraform-registry-test"),
					resource.TestCheckResourceAttr("numspot_registry.test", "version", "2.14"),
					resource.TestCheckResourceAttr("numspot_registry.test", "visibility", "EXTERNAL"),
					resource.TestCheckResourceAttr("numspot_registry.test", "status.state", "RUNNING"),
					resource.TestCheckResourceAttrSet("numspot_registry.test", "host"),
					resource.TestCheckResourceAttrSet("numspot_registry.test", "admin_password"),
				),
			},
			{
				Config: `
resource "numspot_registry" "test" {
  name       = "terraform-registry-test"
  version    = "2.14"
  visibility = "EXTERNAL"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("numspot_registry.test", "version", "2.14"),
					resource.TestCheckResourceAttr("numspot_registry.test", "status.state", "RUNNING"),
				),
			},
		},
	})
}
