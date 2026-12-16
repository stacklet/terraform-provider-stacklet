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

var _ datasource.DataSource = &gcpIntegrationDataSource{}

type gcpIntegrationDataSource struct {
	platformAPIDataSource
}

func (d *gcpIntegrationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gcp_integration"
}

func (d *gcpIntegrationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about a GCP integration.",
		Attributes: map[string]schema.Attribute{
			"id":  schemahelpers.ComputedString("The GraphQL Node ID of the GCP integration."),
			"key": schemahelpers.RequiredString("The key identifying the GCP integration."),
			"customer_config": schema.SingleNestedAttribute{
				Description: "Customer-provided configuration defining the desired scope and surfaces Terraform to deploy it.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"infrastructure": schema.SingleNestedAttribute{
						Description: "The GCP project where Stacklet resources will be deployed.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"project_id":        schemahelpers.ComputedString("The GCP project ID for Stacklet infrastructure."),
							"resource_location": schemahelpers.ComputedString("The GCP location for Stacklet resources."),
							"resource_prefix":   schemahelpers.ComputedString("The prefix prepended to all Stacklet-managed resource names."),
							"create_project": schema.SingleNestedAttribute{
								Description: "Configuration for creating the Stacklet infrastructure project, if applicable.",
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"billing_account_id": schemahelpers.ComputedString("The billing account to associate with the created project."),
									"org_id":             schemahelpers.ComputedString("The organization in which to create the project."),
									"folder_id":          schemahelpers.ComputedString("The folder in which to create the project."),
									"labels": schema.MapAttribute{
										Description: "Labels applied to the created project.",
										Optional:    true,
										ElementType: types.StringType,
									},
								},
							},
						},
					},
					"organizations": schema.ListNestedAttribute{
						Description: "GCP organizations, folders, and projects Stacklet will manage.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"org_id":      schemahelpers.ComputedString("The GCP organization ID."),
								"folder_ids":  schemahelpers.ComputedStrings("Folders to manage within the organization."),
								"project_ids": schemahelpers.ComputedStrings("Individual projects to manage within the organization."),
							},
						},
					},
					"cost_sources": schema.ListNestedAttribute{
						Description: "Billing export tables to use for cost data.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"billing_table": schemahelpers.ComputedString("The BigQuery table containing billing export data."),
							},
						},
					},
					"security_contexts": schema.ListNestedAttribute{
						Description: "Named sets of extra roles to grant beyond the integration defaults.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name":        schemahelpers.ComputedString("The security context name."),
								"extra_roles": schemahelpers.ComputedStrings("Additional GCP roles to grant for this context."),
							},
						},
					},
					"terraform_module": models.TerraformModule{}.DataSourceSchemaAttribute(),
				},
			},
			"access_config": schema.SingleNestedAttribute{
				Description: "Live connection details populated after Terraform has been applied; null until then.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"infrastructure": schema.SingleNestedAttribute{
						Description: "The GCP infrastructure project and its relay and WIF configuration.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"project_id": schemahelpers.ComputedString("The GCP project hosting Stacklet infrastructure."),
							"relay": schema.SingleNestedAttribute{
								Description: "Event relay identity credential.",
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"oauth_id": schemahelpers.ComputedString("The numeric unique_id of the events-relay Google Service Account."),
								},
							},
							"wif": schema.SingleNestedAttribute{
								Description: "Workload Identity Federation configuration.",
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"audience": schemahelpers.ComputedString("The full resource name URI of the GCP WIF pool provider."),
									"principals": schema.SingleNestedAttribute{
										Description: "WIF service account principals by role.",
										Computed:    true,
										Attributes: map[string]schema.Attribute{
											"read_only":  schemahelpers.ComputedString("Service account email for read-only resource sync."),
											"cost_query": schemahelpers.ComputedString("Service account email for cost queries."),
										},
									},
								},
							},
							"baseline_roles": schemahelpers.ComputedStrings("Roles applied to all security contexts."),
						},
					},
					"organizations": schema.ListNestedAttribute{
						Description: "Accessible GCP organizations.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"id":   schemahelpers.ComputedString("The GCP organization ID."),
								"name": schemahelpers.ComputedString("The GCP organization name."),
								"folders": schema.ListNestedAttribute{
									Description: "Accessible folders within the organization.",
									Computed:    true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"id": schema.StringAttribute{
												Computed: true,
											},
											"name": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
								"projects": schema.ListNestedAttribute{
									Description: "Accessible projects within the organization.",
									Computed:    true,
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"id": schema.StringAttribute{
												Computed: true,
											},
											"number": schema.StringAttribute{
												Computed: true,
											},
										},
									},
								},
							},
						},
					},
					"cost_sources": schema.ListNestedAttribute{
						Description: "Billing export tables and their locations.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"billing_table": schemahelpers.ComputedString("The BigQuery table containing billing export data."),
								"location":      schemahelpers.ComputedString("The BigQuery dataset location."),
							},
						},
					},
					"security_contexts": schema.ListNestedAttribute{
						Description: "Named sets of roles granted to principals.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name":        schemahelpers.ComputedString("The security context name."),
								"extra_roles": schemahelpers.ComputedStrings("GCP roles granted in addition to the baseline ones."),
								"principal":   schemahelpers.ComputedString("The GCP identity granted these roles."),
							},
						},
					},
					"roundtrip_digest": schemahelpers.ComputedString("Digest of the customer config at deployment time."),
				},
			},
		},
	}
}

func (d *gcpIntegrationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.GCPIntegrationDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	integration, err := d.api.GCPIntegration.Read(ctx, data.Key.ValueString())
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(integration)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
