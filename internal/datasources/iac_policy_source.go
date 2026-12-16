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

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &iacPolicySourceDataSource{}

// iacPolicySourceDataSource defines the data source implementation.
type iacPolicySourceDataSource struct {
	iacAPIDataSource
}

func (d *iacPolicySourceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_iac_policy_source"
}

func (d *iacPolicySourceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetch a Stacklet IaC policy source, a repository containing IaC policies.",
		Attributes: map[string]schema.Attribute{
			"name":   schemahelpers.RequiredString("The name of the policy source."),
			"url":    schemahelpers.ComputedString("The URL of the remote repository."),
			"branch": schemahelpers.ComputedString("The branch scanned for policies. If null, the default branch is used."),
			"paths": schema.SetAttribute{
				Description: "The directories scanned for policies. If null, the whole repository is scanned.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"extensions": schema.SetAttribute{
				Description: "The extensions of policy files.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"auto_scan":   schemahelpers.ComputedBool("Whether the repository is periodically scanned for policy changes."),
			"webhook_url": schemahelpers.ComputedString("The URL of the webhook which triggers repository scans."),
			"token_auth": schema.SingleNestedAttribute{
				Description: "Authentication to the remote repository with a user and password or token, if configured.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"user": schemahelpers.ComputedString("The user with access to the remote repository."),
				},
			},
			"ssh_auth": schema.SingleNestedAttribute{
				Description: "Authentication to the remote repository with an SSH key, if configured.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"user":           schemahelpers.ComputedString("The user with access to the remote repository."),
					"has_passphrase": schemahelpers.ComputedBool("Whether the SSH private key has a passphrase."),
				},
			},
		},
	}
}

func (d *iacPolicySourceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.IaCPolicySourceDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	source, err := d.api.PolicySource.Read(ctx, data.Name.ValueString())
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(ctx, source)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
