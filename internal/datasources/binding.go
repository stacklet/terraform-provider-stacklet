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

var _ datasource.DataSource = &bindingDataSource{}

type bindingDataSource struct {
	platformAPIDataSource
}

func (d *bindingDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_binding"
}

func (d *bindingDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetch a binding by UUID or name.",
		Attributes: map[string]schema.Attribute{
			"id":                     schemahelpers.ComputedString("The GraphQL Node ID of the binding."),
			"uuid":                   schemahelpers.OptionalString("The UUID of the binding."),
			"name":                   schemahelpers.OptionalString("The name of the binding."),
			"description":            schemahelpers.ComputedString("The description of the binding."),
			"auto_deploy":            schemahelpers.ComputedBool("Whether the binding automatically deploys when the policy collection changes."),
			"schedule":               schemahelpers.ComputedString("The schedule for the binding (e.g., 'rate(1 hour)', 'rate(2 hours)', or cron expression)."),
			"account_group_uuid":     schemahelpers.ComputedString("The UUID of the account group this binding applies to."),
			"policy_collection_uuid": schemahelpers.ComputedString("The UUID of the policy collection this binding applies."),
			"system":                 schemahelpers.ComputedBool("Whether this is a system binding."),
			"dry_run": schema.BoolAttribute{
				Description: "Whether the binding is run in with action disabled (in information mode).",
				Optional:    true,
				Computed:    true,
			},
			"resource_limits": schema.SingleNestedAttribute{
				Description: "Default resource limits for binding execution.",
				Optional:    true,
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"max_count": schema.Int32Attribute{
						Description: "Max count of affected resources.",
						Optional:    true,
						Computed:    true,
					},
					"max_percentage": schema.Float32Attribute{
						Description: "Max percentage of affected resources.",
						Optional:    true,
						Computed:    true,
					},
					"requires_both": schema.BoolAttribute{
						Description: "If set, only applies limits when both thresholds are exceeded.",
						Optional:    true,
						Computed:    true,
					},
				},
			},
			"security_context": schema.StringAttribute{
				Description: "The binding execution security context.",
				Optional:    true,
				Computed:    true,
			},
			"variables": schema.StringAttribute{
				Description: "JSON-encoded dictionary of values used for policy templating.",
				Optional:    true,
				Computed:    true,
			},
		},
		Blocks: map[string]schema.Block{
			"policy_resource_limit": schema.ListNestedBlock{
				Description: "Per-policy overrides for resource limits for binding execution. Map keys are policy unqualified names.",
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"policy_name": schemahelpers.ComputedString("Unqualified name of the policy for the limit override."),
						"max_count": schema.Int32Attribute{
							Description: "Max count of affected resources.",
							Optional:    true,
							Computed:    true,
						},
						"max_percentage": schema.Float32Attribute{
							Description: "Max percentage of affected resources.",
							Optional:    true,
							Computed:    true,
						},
						"requires_both": schemahelpers.ComputedBool("If set, only applies limits when both thresholds are exceeded."),
					},
				},
			},
		},
	}
}

func (d *bindingDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.BindingDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	binding, err := d.api.Binding.Read(ctx, data.UUID.ValueString(), data.Name.ValueString())
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(ctx, binding)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
