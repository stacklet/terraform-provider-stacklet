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

var _ datasource.DataSource = &gcpIntegrationSurfaceDataSource{}

type gcpIntegrationSurfaceDataSource struct {
	platformAPIDataSource
}

func (d *gcpIntegrationSurfaceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gcp_integration_surface"
}

func (d *gcpIntegrationSurfaceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve GCP integration configuration details.",
		Attributes: map[string]schema.Attribute{
			"trust_aws": schema.SingleNestedAttribute{
				Description: "AWS trust configuration for GCP integration.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"account_id":           schemahelpers.ComputedString("The Stacklet deployment AWS account ID that GCP should integrate with."),
					"assetdb_role_name":    schemahelpers.ComputedString("The name of the IAM role used for AssetDB access."),
					"cost_query_role_name": schemahelpers.ComputedString("The name of the IAM role used for cost queries access."),
					"execution_role_name":  schemahelpers.ComputedString("The name of the IAM role used for execution."),
					"platform_role_name":   schemahelpers.ComputedString("The name of the IAM role used for platform access."),
				},
			},
			"aws_relay": schema.SingleNestedAttribute{
				Description: "AWS relay configuration for GCP integration.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"bus_arn":  schemahelpers.ComputedString("The ARN of the AWS EventBridge bus to relay events to."),
					"role_arn": schemahelpers.ComputedString("The ARN of the AWS IAM role used for the relay."),
				},
			},
		},
	}
}

func (d *gcpIntegrationSurfaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.GCPIntegrationSurfaceDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	surface, err := d.api.System.GCPIntegrationSurface(ctx)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(ctx, surface)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
