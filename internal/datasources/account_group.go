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

var _ datasource.DataSource = &accountGroupDataSource{}

type accountGroupDataSource struct {
	platformAPIDataSource
}

func (d *accountGroupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_account_group"
}

func (d *accountGroupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve an account group by UUID or name.",
		Attributes: map[string]schema.Attribute{
			"id":                     schemahelpers.ComputedString("The GraphQL Node ID of the account group."),
			"uuid":                   schemahelpers.OptionalString("The UUID of the account group, alternative to the name."),
			"name":                   schemahelpers.OptionalString("The name of the account group, alternative to the UUID."),
			"description":            schemahelpers.ComputedString("The description of the account group."),
			"dynamic_filter":         schemahelpers.ComputedString("Dynamic filter for accounts matching. Null means not dynamic, empty string matches all accounts."),
			"cloud_provider":         schemahelpers.ComputedString("The cloud provider for the account group."),
			"regions":                schemahelpers.ComputedStrings("The regions for the account group."),
			"role_assignment_target": schemahelpers.ComputedString("An opaque identifier for role assignments. Use this value when assigning roles to this resource."),
		},
	}
}

func (d *accountGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.AccountGroupDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !data.UUID.IsNull() && !data.Name.IsNull() {
		resp.Diagnostics.AddError("Invalid configuration", "Only one of UUID and name must be set")
		return
	}

	account_group, err := d.api.AccountGroup.Read(ctx, data.UUID.ValueString(), data.Name.ValueString())
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append((*models.AccountGroupResource)(&data).Update(account_group)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
