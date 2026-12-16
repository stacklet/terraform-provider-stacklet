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

var _ datasource.DataSource = &userDataSource{}

type userDataSource struct {
	platformAPIDataSource
}

func (d *userDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *userDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about a user by username. This data source provides the role_assignment_principal attribute needed for role assignments.",
		Attributes: map[string]schema.Attribute{
			"id":           schemahelpers.ComputedString("The GraphQL Node ID of the user."),
			"active":       schemahelpers.ComputedBool("Whether the user is active in the system."),
			"display_name": schemahelpers.ComputedString("The display name of the user."),
			"email":        schemahelpers.ComputedString("The email address of the user."),
			"key": schema.Int64Attribute{
				Description: "The numeric key identifier of the user.",
				Computed:    true,
			},
			"name":                      schemahelpers.ComputedString("The name of the user."),
			"role_assignment_principal": schemahelpers.ComputedString("An opaque principal identifier for role assignments. Use this value when creating role assignments."),
			"sso_user":                  schemahelpers.ComputedBool("Whether the user is an SSO user."),
			"username":                  schemahelpers.RequiredString("The username of the user to look up."),
		},
	}
}

func (d *userDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.UserDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Query user by username
	user, err := d.api.User.Read(ctx, data.Username.ValueString())
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(user)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
