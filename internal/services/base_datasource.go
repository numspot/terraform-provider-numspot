package services

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"

	"github.com/numspot/terraform-provider-numspot/v2/internal/client"
)

// BaseDataSource is the Terraform data source implementation.
type BaseDataSource struct {
	Provider *client.NumspotSDK
}

// Configure configures the provider data.
func (b *BaseDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	b.Provider = ConfigureProviderDatasource(req, resp)
}
