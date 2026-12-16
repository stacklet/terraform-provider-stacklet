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

var _ datasource.DataSource = &configurationProfileServiceNowDataSource{}

type configurationProfileServiceNowDataSource struct {
	platformAPIDataSource
}

func (d *configurationProfileServiceNowDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_configuration_profile_servicenow"
}

func (d *configurationProfileServiceNowDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about the ServiceNow configuration profile.",
		Attributes: map[string]schema.Attribute{
			"id":           schemahelpers.ComputedString("The GraphQL Node ID of the configuration profile."),
			"profile":      schemahelpers.ComputedString("The profile name."),
			"endpoint":     schemahelpers.ComputedString("The ServiceNow instance endpoint."),
			"username":     schemahelpers.ComputedString("The ServiceNow instance authentication username."),
			"password":     schemahelpers.ComputedString("The encrypted value for the ServiceNow instance authentication password."),
			"issue_type":   schemahelpers.ComputedString("The type of issue to use for tickets."),
			"closed_state": schemahelpers.ComputedString("The state for closed tickets."),
		},
	}
}

func (d *configurationProfileServiceNowDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.ConfigurationProfileServiceNowDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, err := d.api.ConfigurationProfile.ReadServiceNow(ctx)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(*config)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
