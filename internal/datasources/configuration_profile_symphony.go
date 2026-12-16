// Copyright Stacklet, Inc. 2025, 2026

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/stacklet/terraform-provider-stacklet/internal/datasources/schemahelpers"
	"github.com/stacklet/terraform-provider-stacklet/internal/errors"
	"github.com/stacklet/terraform-provider-stacklet/internal/models"
)

var _ datasource.DataSource = &configurationProfileSymphonyDataSource{}

type configurationProfileSymphonyDataSource struct {
	platformAPIDataSource
}

func (d *configurationProfileSymphonyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_configuration_profile_symphony"
}

func (d *configurationProfileSymphonyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about the Symphony configuration profile.",
		Attributes: map[string]schema.Attribute{
			"id":              schemahelpers.ComputedString("The GraphQL Node ID of the configuration profile."),
			"profile":         schemahelpers.ComputedString("The profile name."),
			"agent_domain":    schemahelpers.ComputedString("The Symphony agent domain."),
			"service_account": schemahelpers.ComputedString("The Symphony service account."),
			"private_key":     schemahelpers.ComputedString("The encrypted value for the account private key."),
		},
	}
}

func (d *configurationProfileSymphonyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.ConfigurationProfileSymphonyDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, err := d.api.ConfigurationProfile.ReadSymphony(ctx)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(*config)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
