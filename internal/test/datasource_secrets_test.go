//go:build acc

package test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/v2/internal/acctest"
)

func TestAccSecretsDatasource(t *testing.T) {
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
resource "numspot_secret" "test" {
  name       = "terraform-secret-test"
  visibility = "EXTERNAL"
}

data "numspot_secrets" "test" {
  depends_on = [numspot_secret.test]
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.numspot_secrets.test", "items.0.name", "terraform-secret-test"),
					resource.TestCheckResourceAttr("data.numspot_secrets.test", "items.0.visibility", "EXTERNAL"),
					resource.TestCheckResourceAttr("data.numspot_secrets.test", "items.0.status.state", "RUNNING"),
				),
			},
		},
	})
}
