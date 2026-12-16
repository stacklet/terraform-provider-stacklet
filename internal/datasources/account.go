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

var _ datasource.DataSource = &accountDataSource{}

type accountDataSource struct {
	platformAPIDataSource
}

func (d *accountDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_account"
}

func (d *accountDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about a cloud account in Stacklet across different cloud providers.",
		Attributes: map[string]schema.Attribute{
			"id":               schemahelpers.ComputedString("The GraphQL Node ID of the account."),
			"key":              schemahelpers.RequiredString("The cloud specific identifier for the account (e.g., AWS account ID, GCP project ID, Azure subscription UUID)."),
			"name":             schemahelpers.ComputedString("The display name for the account."),
			"short_name":       schemahelpers.ComputedString("The short name for the account."),
			"description":      schemahelpers.ComputedString("More detailed information about the account."),
			"cloud_provider":   schemahelpers.RequiredString("The cloud provider for the account (aws, azure, gcp, kubernetes, or tencentcloud)."),
			"path":             schemahelpers.ComputedString("The path used to group accounts in a hierarchy."),
			"email":            schemahelpers.ComputedString("The email contact address for the account."),
			"security_context": schemahelpers.ComputedString("The security context for the account."),
			"variables":        schemahelpers.ComputedString("JSON encoded dict of values used for policy templating."),
		},
	}
}

func (d *accountDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.AccountDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	account, err := d.api.Account.Read(ctx, data.CloudProvider.ValueString(), data.Key.ValueString())
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(account)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
