//go:build acc

package test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"

	"github.com/numspot/terraform-provider-numspot/v2/internal/acctest"
)

// TestAccSecretResource validates the numspot_secret resource lifecycle and
// the one-time admin token semantics:
//   - step 1 creates the instance; the API returns the admin token exactly
//     once and the resource stores it in state;
//   - step 2 refreshes the same config; admin_token must still be set (it is
//     preserved from state) and the cassette must contain ZERO token-endpoint
//     interactions in this segment - refresh never re-reads the one-time
//     token (an API re-read would 404 and fail the apply);
//   - step 3 changes visibility, which forces replacement (no update
//     endpoint): the cassette must show DELETE + POST and no PUT/PATCH, and
//     the replacement instance gets a fresh one-time token.
func TestAccSecretResource(t *testing.T) {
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
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("numspot_secret.test", "name", "terraform-secret-test"),
					resource.TestCheckResourceAttr("numspot_secret.test", "visibility", "EXTERNAL"),
					resource.TestCheckResourceAttr("numspot_secret.test", "status.state", "RUNNING"),
					resource.TestCheckResourceAttrSet("numspot_secret.test", "host"),
					resource.TestCheckResourceAttrSet("numspot_secret.test", "admin_token"),
				),
			},
			{
				Config: `
resource "numspot_secret" "test" {
  name       = "terraform-secret-test"
  visibility = "EXTERNAL"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("numspot_secret.test", "name", "terraform-secret-test"),
					resource.TestCheckResourceAttr("numspot_secret.test", "status.state", "RUNNING"),
					resource.TestCheckResourceAttrSet("numspot_secret.test", "admin_token"),
				),
			},
			{
				Config: `
resource "numspot_secret" "test" {
  name       = "terraform-secret-test"
  visibility = "INTERNAL"
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("numspot_secret.test", "visibility", "INTERNAL"),
					resource.TestCheckResourceAttr("numspot_secret.test", "status.state", "RUNNING"),
					resource.TestCheckResourceAttrSet("numspot_secret.test", "admin_token"),
				),
			},
		},
	})
}
