// Copyright Stacklet, Inc. 2025, 2026

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/stacklet/terraform-provider-stacklet/internal/datasources/schemahelpers"
	"github.com/stacklet/terraform-provider-stacklet/internal/errors"
	"github.com/stacklet/terraform-provider-stacklet/internal/models"
)

var _ datasource.DataSource = &configurationProfileSlackDataSource{}

type configurationProfileSlackDataSource struct {
	platformAPIDataSource
}

func (d *configurationProfileSlackDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_configuration_profile_slack"
}

func (d *configurationProfileSlackDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about the Slack configuration profile.",
		Attributes: map[string]schema.Attribute{
			"id": schemahelpers.ComputedString("The GraphQL Node ID of the configuration profile."),

			"profile": schemahelpers.ComputedString("The profile name."),
			"user_fields": schema.ListAttribute{
				Description: "Fields to use for identifying users for notification delivery.",
				ElementType: types.StringType,
				Computed:    true,
			},
			"token": schemahelpers.ComputedString("The encrypted value for the token."),
		},
		Blocks: map[string]schema.Block{
			"webhook": schema.ListNestedBlock{
				Description: "Webhook configuration.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"name": schemahelpers.ComputedString("The webook name."),
						"url":  schemahelpers.ComputedString("The encrypted webhook URL."),
					},
				},
			},
		},
	}
}

func (d *configurationProfileSlackDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.ConfigurationProfileSlackDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, err := d.api.ConfigurationProfile.ReadSlack(ctx)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(*config)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
