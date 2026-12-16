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

var _ datasource.DataSource = &policyCollectionDataSource{}

type policyCollectionDataSource struct {
	platformAPIDataSource
}

func (d *policyCollectionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_policy_collection"
}

func (d *policyCollectionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve a policy collection by UUID or name.",
		Attributes: map[string]schema.Attribute{
			"id":             schemahelpers.ComputedString("The GraphQL Node ID of the policy collection."),
			"uuid":           schemahelpers.OptionalString("The UUID of the policy collection."),
			"name":           schemahelpers.OptionalString("The name of the policy collection."),
			"description":    schemahelpers.ComputedString("The description of the policy collection."),
			"cloud_provider": schemahelpers.ComputedString("The cloud provider for the policy collection."),
			"auto_update":    schemahelpers.ComputedBool("Whether the policy collection automatically updates policy versions."),
			"system":         schemahelpers.ComputedBool("Whether this is a system policy collection."),
			"dynamic":        schemahelpers.ComputedBool("Whether this is a dynamic policy collection."),
			"dynamic_config": schema.SingleNestedAttribute{
				Description: "Configuration for dynamic behavior.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"repository_uuid":      schemahelpers.ComputedString("The UUID of the repository the collection is linked to."),
					"namespace":            schemahelpers.ComputedString("The namespace for policies from the repository."),
					"branch_name":          schemahelpers.ComputedString("The repository branch from which policies are imported."),
					"policy_directories":   schemahelpers.ComputedStrings("Optional list of subdirectory to limit the scan to."),
					"policy_file_suffixes": schemahelpers.ComputedStrings("Optional list of suffixes for policy files to limit the scan to."),
				},
			},
			"role_assignment_target": schemahelpers.ComputedString("An opaque identifier for role assignments. Use this value when assigning roles to this resource."),
		},
	}
}

func (d *policyCollectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.PolicyCollectionDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	policyCollection, err := d.api.PolicyCollection.Read(ctx, data.UUID.ValueString(), data.Name.ValueString())
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(ctx, policyCollection)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
