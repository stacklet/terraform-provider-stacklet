// Copyright Stacklet, Inc. 2025, 2026

package models

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/stacklet/terraform-provider-stacklet/internal/api/platform"
)

// AzureIntegrationSurfaceTrustAWS holds details for the AWS trust configuration for Azure integration.
type AzureIntegrationSurfaceTrustAWS struct {
	AccountID         types.String `tfsdk:"account_id"`
	AssetDBRoleName   types.String `tfsdk:"assetdb_role_name"`
	CostQueryRoleName types.String `tfsdk:"cost_query_role_name"`
	ExecutionRoleName types.String `tfsdk:"execution_role_name"`
	IssuerURL         types.String `tfsdk:"issuer_url"`
	PlatformRoleName  types.String `tfsdk:"platform_role_name"`
	RolePath          types.String `tfsdk:"role_path"`
}

// AzureIntegrationSurfaceAWSRelay holds details for the AWS relay configuration for Azure integration.
type AzureIntegrationSurfaceAWSRelay struct {
	BusARN  types.String `tfsdk:"bus_arn"`
	RoleARN types.String `tfsdk:"role_arn"`
}

// AzureIntegrationSurfaceDataSource is the model for the Azure integration surface data source.
type AzureIntegrationSurfaceDataSource struct {
	TrustAWS *AzureIntegrationSurfaceTrustAWS `tfsdk:"trust_aws"`
	AWSRelay *AzureIntegrationSurfaceAWSRelay `tfsdk:"aws_relay"`
}

func (m *AzureIntegrationSurfaceDataSource) Update(_ context.Context, surface *platform.AzureIntegrationSurface) diag.Diagnostics {
	var diags diag.Diagnostics

	m.TrustAWS = &AzureIntegrationSurfaceTrustAWS{
		AccountID:         types.StringValue(surface.TrustAws.AccountID),
		AssetDBRoleName:   types.StringValue(surface.TrustAws.AssetdbRoleName),
		CostQueryRoleName: types.StringValue(surface.TrustAws.CostQueryRoleName),
		ExecutionRoleName: types.StringValue(surface.TrustAws.ExecutionRoleName),
		IssuerURL:         types.StringValue(surface.TrustAws.IssuerURL),
		PlatformRoleName:  types.StringValue(surface.TrustAws.PlatformRoleName),
		RolePath:          types.StringValue(surface.TrustAws.RolePath),
	}
	m.AWSRelay = &AzureIntegrationSurfaceAWSRelay{
		BusARN:  types.StringValue(surface.AwsRelay.BusArn),
		RoleARN: types.StringValue(surface.AwsRelay.RoleArn),
	}

	return diags
}
