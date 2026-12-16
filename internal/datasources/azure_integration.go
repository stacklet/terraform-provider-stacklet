// Copyright Stacklet, Inc. 2025, 2026

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/stacklet/terraform-provider-stacklet/internal/errors"
	"github.com/stacklet/terraform-provider-stacklet/internal/models"
)

var _ datasource.DataSource = &azureIntegrationDataSource{}

type azureIntegrationDataSource struct {
	platformAPIDataSource
}

func (d *azureIntegrationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_azure_integration"
}

// computedString returns a computed-only string attribute.
func computedString(description string) schema.StringAttribute {
	return schema.StringAttribute{Description: description, Computed: true}
}

// computedStrings returns a computed-only list of strings attribute.
func computedStrings(description string) schema.ListAttribute {
	return schema.ListAttribute{Description: description, Computed: true, ElementType: types.StringType}
}

// computedIDNameList returns a computed-only list of objects with id and name.
func computedIDNameList(description string) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Description: description,
		Computed:    true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"id":   computedString("The ID."),
				"name": computedString("The name."),
			},
		},
	}
}

func (d *azureIntegrationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieve information about an Azure integration.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The GraphQL Node ID of the Azure integration.",
				Computed:    true,
			},
			"key": schema.StringAttribute{
				Description: "The key identifying the Azure integration.",
				Required:    true,
			},
			"customer_config": schema.SingleNestedAttribute{
				Description: "Customer-provided configuration returned by the API.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"infrastructure": schema.SingleNestedAttribute{
						Description: "Where Stacklet resources will be deployed.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"resource_location": computedString("The Azure location for Stacklet resources."),
							"resource_prefix":   computedString("The prefix prepended to all Stacklet-managed resource names."),
						},
					},
					"tenant": schema.SingleNestedAttribute{
						Description: "The Entra tenant Stacklet will manage, and the scope within it.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"id":                   computedString("The Entra tenant ID."),
							"management_group_ids": computedStrings("Management groups to manage within the tenant."),
							"subscription_ids":     computedStrings("Individual subscriptions to manage within the tenant."),
						},
					},
					"cost_sources": schema.ListNestedAttribute{
						Description: "Storage containers holding cost data exports.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"storage_account_id": computedString("The resource ID of the storage account."),
								"container":          computedString("The name of the blob container."),
								"path":               computedString("The location of the exports within the container."),
							},
						},
					},
					"security_contexts": schema.ListNestedAttribute{
						Description: "Named sets of extra roles to grant beyond the integration defaults.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name":        computedString("The security context name."),
								"extra_roles": computedStrings("Additional Azure roles to grant for this context."),
							},
						},
					},
					"terraform_module": schema.SingleNestedAttribute{
						Description: "Terraform module to deploy this integration, computed by Stacklet.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"repository_url": computedString("The Terraform module repository URL."),
							"source":         computedString("The Terraform module source."),
							"version":        computedString("The Terraform module version."),
							"variables_json": computedString("The Terraform module variables as JSON."),
						},
					},
				},
			},
			"access_config": schema.SingleNestedAttribute{
				Description: "Live connection details populated after Terraform has been applied; null until then.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"infrastructure": schema.SingleNestedAttribute{
						Description: "Where the Stacklet resources are deployed, and their federation.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"tenant_id":       computedString("The Entra tenant hosting Stacklet infrastructure."),
							"subscription_id": computedString("The subscription hosting Stacklet infrastructure."),
							"resource_group":  computedString("The resource group holding Stacklet infrastructure."),
							"location":        computedString("The Azure location of Stacklet infrastructure."),
							"wif": schema.SingleNestedAttribute{
								Description: "Federation configuration for AWS identities.",
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"issuer_url": computedString("The issuer of the AWS identity tokens that the federated credentials trust."),
									"principals": schema.SingleNestedAttribute{
										Description: "Federated identity client IDs by role.",
										Computed:    true,
										Attributes: map[string]schema.Attribute{
											"read_only":  computedString("Client ID of the identity assumed for read-only resource sync."),
											"cost_query": computedString("Client ID of the identity assumed for cost queries."),
										},
									},
								},
							},
							"baseline_roles": computedStrings("Roles applied to all security contexts."),
						},
					},
					"tenant": schema.SingleNestedAttribute{
						Description: "The accessible Entra tenant.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"id":                computedString("The Entra tenant ID."),
							"domain":            computedString("The primary domain of the tenant."),
							"management_groups": computedIDNameList("Accessible management groups."),
							"subscriptions":     computedIDNameList("Accessible subscriptions."),
						},
					},
					"cost_sources": schema.ListNestedAttribute{
						Description: "Storage containers holding cost data exports.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"storage_account_id": computedString("The resource ID of the storage account."),
								"container":          computedString("The name of the blob container."),
								"path":               computedString("The location of the exports within the container."),
								"container_url":      computedString("The URL of the blob container."),
							},
						},
					},
					"events": schema.SingleNestedAttribute{
						Description: "The identity with which the relay forwards events.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"tenant_id":  computedString("The Entra tenant issuing the relay's tokens."),
							"issuer_url": computedString("The issuer of the relay's identity tokens."),
							"audience":   computedString("The audience of the relay's identity tokens."),
							"identity": schema.SingleNestedAttribute{
								Description: "The managed identity of the relay.",
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"client_id":    computedString("The client ID of the identity."),
									"principal_id": computedString("The object ID of the identity."),
								},
							},
						},
					},
					"security_contexts": schema.ListNestedAttribute{
						Description: "Named sets of roles granted to principals.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name":        computedString("The security context name."),
								"extra_roles": computedStrings("Azure roles granted in addition to the baseline ones."),
								"principal":   computedString("The Azure identity granted these roles."),
							},
						},
					},
					"roundtrip_digest": computedString("Digest of the customer config at deployment time."),
				},
			},
		},
	}
}

func (d *azureIntegrationDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data models.AzureIntegrationDataSource
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	integration, err := d.api.AzureIntegration.Read(ctx, data.Key.ValueString())
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(data.Update(integration)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
