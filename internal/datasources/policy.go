// Copyright Stacklet, Inc. 2025, 2026

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/stacklet/terraform-provider-stacklet/internal/datasources/schemahelpers"
	"github.com/stacklet/terraform-provider-stacklet/internal/errors"
	"github.com/stacklet/terraform-provider-stacklet/internal/models"
	"github.com/stacklet/terraform-provider-stacklet/internal/schemavalidate"
)

var _ datasource.DataSource = &policyDataSource{}

type policyDataSource struct {
	platformAPIDataSource
}

func (d *policyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_policy"
}

func (d *policyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about a policy, by UUID or name.",
		Attributes: map[string]schema.Attribute{
			"id":   schemahelpers.ComputedString("The GraphQL Node ID of the policy."),
			"uuid": schemahelpers.OptionalString("The UUID of the policy, alternative to the name."),
			"name": schemahelpers.OptionalString("The name of the policy, alternative to the UUID."),
			"version": schema.Int32Attribute{
				Description: "The version policy. If not specified, the latest is used.",
				Optional:    true,
			},
			"description": schemahelpers.ComputedString("The description of the policy."),
			"cloud_provider": schema.StringAttribute{
				Description: "The cloud provider for the policy (aws, azure, gcp, kubernetes, or tencentcloud).",
				Computed:    true,
				Validators: []validator.String{
					schemavalidate.OneOfCloudProviders(),
				},
			},
			"category": schema.ListAttribute{
				ElementType: types.StringType,
				Description: "The list of categories the policy belongs to.",
				Computed:    true,
			},
			"mode":             schemahelpers.ComputedString("The policy mode."),
			"resource_type":    schemahelpers.ComputedString("The resource type that the policy applies to."),
			"path":             schemahelpers.ComputedString("The path of the policy in the source repository."),
			"source_json":      schemahelpers.ComputedString("The policy source in JSON format."),
			"source_yaml":      schemahelpers.ComputedString("The policy source in YAML format."),
			"system":           schemahelpers.ComputedBool("Whether this is a system policy."),
			"unqualified_name": schemahelpers.ComputedString("The policy name without namespace prefix."),
		},
	}
}

func (d *policyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.PolicyDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !data.UUID.IsNull() && !data.Name.IsNull() {
		resp.Diagnostics.AddError("Invalid configuration", "Only one of UUID and name must be set")
	}

	policy, err := d.api.Policy.Read(ctx, data.UUID.ValueString(), data.Name.ValueString(), int(data.Version.ValueInt32()))
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(ctx, policy)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
