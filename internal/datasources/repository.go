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

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &repositoryDataSource{}

// repositoryDataSource defines the data source implementation.
type repositoryDataSource struct {
	platformAPIDataSource
}

func (d *repositoryDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_repository"
}

func (d *repositoryDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetch a Stacklet repository.",
		Attributes: map[string]schema.Attribute{
			"id": schemahelpers.ComputedString("The GraphQL ID of the repository."),
			"uuid": schema.StringAttribute{
				Description: "The UUID of the repository.",
				Optional:    true,
				Computed:    true,
			},
			"url": schema.StringAttribute{
				Description: "The URL of the repository.",
				Optional:    true,
				Computed:    true,
			},
			"name":                   schemahelpers.ComputedString("The name of the repository."),
			"webhook_url":            schemahelpers.ComputedString("The URL of the webhook which triggers repository scans."),
			"description":            schemahelpers.ComputedString("A description of the repository."),
			"auth_user":              schemahelpers.ComputedString("The user used to access the repository."),
			"has_auth_token":         schemahelpers.ComputedBool("Whether the repository has an auth token configured."),
			"ssh_public_key":         schemahelpers.ComputedString("If has_ssh_private_key, identifies that SSH private key."),
			"has_ssh_private_key":    schemahelpers.ComputedBool("Whether the repository has an SSH private key configured."),
			"has_ssh_passphrase":     schemahelpers.ComputedBool("Whether the repository has an SSH passphrase configured."),
			"system":                 schemahelpers.ComputedBool("Whether this is a system repository (not user editable)."),
			"role_assignment_target": schemahelpers.ComputedString("An opaque identifier for role assignments. Use this value when assigning roles to this resource."),
		},
	}
}

func (d *repositoryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.RepositoryDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Find by UUID, looking that up by URL if necessary.
	var uuid string
	if data.UUID.IsNull() || data.UUID.IsUnknown() {
		var err error
		uuid, err = d.api.Repository.FindByURL(ctx, data.URL.ValueString())
		if err != nil {
			errors.AddDiagError(&resp.Diagnostics, err)
			return
		}
	} else {
		uuid = data.UUID.ValueString()
	}
	repo, err := d.api.Repository.Read(ctx, uuid)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(repo)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
