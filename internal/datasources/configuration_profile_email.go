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

var _ datasource.DataSource = &configurationProfileEmailDataSource{}

type configurationProfileEmailDataSource struct {
	platformAPIDataSource
}

func (d *configurationProfileEmailDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_configuration_profile_email"
}

func (d *configurationProfileEmailDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about the email configuration profile.",
		Attributes: map[string]schema.Attribute{
			"id":         schemahelpers.ComputedString("The GraphQL Node ID of the configuration profile."),
			"profile":    schemahelpers.ComputedString("The profile name."),
			"from":       schemahelpers.ComputedString("The email from field value."),
			"ses_region": schemahelpers.ComputedString("The SES region in use."),
			"smtp": schema.SingleNestedAttribute{
				Description: "SMTP configuration.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"server":   schemahelpers.ComputedString("SMTP server hostname or IP address."),
					"port":     schemahelpers.ComputedString("SMTP server port."),
					"ssl":      schemahelpers.ComputedBool("Whether SSL/TLS is enabled."),
					"username": schemahelpers.ComputedString("Authentication username."),
					"password": schemahelpers.ComputedString("Authentication password (encrypted)."),
				},
			},
		},
	}
}

func (d *configurationProfileEmailDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.ConfigurationProfileEmailDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, err := d.api.ConfigurationProfile.ReadEmail(ctx)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(ctx, *config)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
