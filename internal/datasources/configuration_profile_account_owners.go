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

var _ datasource.DataSource = &configurationProfileAccountOwnersDataSource{}

type configurationProfileAccountOwnersDataSource struct {
	platformAPIDataSource
}

func (d *configurationProfileAccountOwnersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_configuration_profile_account_owners"
}

func (d *configurationProfileAccountOwnersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about the account owners configuration profile.",
		Attributes: map[string]schema.Attribute{
			"id":      schemahelpers.ComputedString("The GraphQL Node ID of the configuration profile."),
			"profile": schemahelpers.ComputedString("The profile name."),
			"default": schema.ListNestedAttribute{
				Description: "List of default account owners.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"account": schemahelpers.ComputedString("The account identifier."),
						"owners": schema.ListAttribute{
							Description: "List of owner addresses for this account.",
							ElementType: types.StringType,
							Computed:    true,
						},
					},
				},
			},
			"org_domain":     schemahelpers.ComputedString("The organization domain to append to users for matching."),
			"org_domain_tag": schemahelpers.ComputedString("The name of the tag to look up the organization domain."),
			"tags": schema.ListAttribute{
				Description: "List of tag names to look up the resource owner.",
				ElementType: types.StringType,
				Computed:    true,
			},
		},
	}
}

func (d *configurationProfileAccountOwnersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.ConfigurationProfileAccountOwnersDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	profileConfig, err := d.api.ConfigurationProfile.ReadAccountOwners(ctx)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(*profileConfig)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
