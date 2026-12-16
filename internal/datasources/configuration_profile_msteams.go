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

var _ datasource.DataSource = &configurationProfileMSTeamsDataSource{}

type configurationProfileMSTeamsDataSource struct {
	platformAPIDataSource
}

func (d *configurationProfileMSTeamsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_configuration_profile_msteams"
}

func (d *configurationProfileMSTeamsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about the Microsoft Teams configuration profile.",
		Attributes: map[string]schema.Attribute{
			"id":      schemahelpers.ComputedString("The GraphQL Node ID of the configuration profile."),
			"profile": schemahelpers.ComputedString("The profile name."),
			"access_config": schema.SingleNestedAttribute{
				Description: "Access configuration for Microsoft Teams.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"client_id":        schemahelpers.ComputedString("The client ID."),
					"roundtrip_digest": schemahelpers.ComputedString("The roundtrip digest."),
					"tenant_id":        schemahelpers.ComputedString("The tenant ID."),
					"bot_application": schema.SingleNestedAttribute{
						Description: "Bot application configuration.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"download_url": schemahelpers.ComputedString("The bot application download URL."),
							"version":      schemahelpers.ComputedString("The bot application version."),
						},
					},
					"published_application": schema.SingleNestedAttribute{
						Description: "Published application configuration.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"catalog_id": schemahelpers.ComputedString("The catalog ID."),
							"version":    schemahelpers.ComputedString("The published application version."),
						},
					},
				},
			},
			"customer_config": schema.SingleNestedAttribute{
				Description: "Customer configuration for Microsoft Teams.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"prefix":           schemahelpers.ComputedString("The prefix for resources."),
					"roundtrip_digest": schemahelpers.ComputedString("The roundtrip digest."),
					"tags": schema.MapAttribute{
						Description: "Tags for the configuration as key-value pairs.",
						ElementType: types.StringType,
						Computed:    true,
					},
					"terraform_module": models.TerraformModule{}.DataSourceSchemaAttribute(),
				},
			},
			"entity_details": schema.SingleNestedAttribute{
				Description: "Entity details for Microsoft Teams.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"channels": schema.ListNestedAttribute{
						Description: "Channel details.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id":   schemahelpers.ComputedString("The channel ID."),
								"name": schemahelpers.ComputedString("The channel name."),
							},
						},
					},
					"teams": schema.ListNestedAttribute{
						Description: "Team details.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id":   schemahelpers.ComputedString("The team ID."),
								"name": schemahelpers.ComputedString("The team name."),
							},
						},
					},
				},
			},
		},
		Blocks: map[string]schema.Block{
			"channel_mapping": schema.ListNestedBlock{
				Description: "Channel mapping configuration.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"name":       schemahelpers.ComputedString("The mapping name."),
						"team_id":    schemahelpers.ComputedString("The team ID."),
						"channel_id": schemahelpers.ComputedString("The channel ID."),
					},
				},
			},
		},
	}
}

func (d *configurationProfileMSTeamsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.ConfigurationProfileMSTeamsDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	profileConfig, err := d.api.ConfigurationProfile.ReadMSTeams(ctx)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(*profileConfig)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
