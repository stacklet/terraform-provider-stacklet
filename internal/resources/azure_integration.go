// Copyright Stacklet, Inc. 2025, 2026

package resources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/stacklet/terraform-provider-stacklet/internal/api/platform"
	"github.com/stacklet/terraform-provider-stacklet/internal/errors"
	"github.com/stacklet/terraform-provider-stacklet/internal/models"
	"github.com/stacklet/terraform-provider-stacklet/internal/resources/schemahelpers"
)

var (
	_ resource.Resource                = &azureIntegrationResource{}
	_ resource.ResourceWithConfigure   = &azureIntegrationResource{}
	_ resource.ResourceWithImportState = &azureIntegrationResource{}
)

type azureIntegrationResource struct {
	platformAPIResource
}

func (r *azureIntegrationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_azure_integration"
}

// computedIDNameList returns a computed-only list of objects with id and name.
func computedIDNameList(description string) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Description: description,
		Computed:    true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"id":   schemahelpers.ComputedString("The ID."),
				"name": schemahelpers.ComputedString("The name."),
			},
		},
	}
}

func (r *azureIntegrationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Azure integration.",
		Attributes: map[string]schema.Attribute{
			"id": schemahelpers.ID("The GraphQL Node ID of the Azure integration."),
			"key": schema.StringAttribute{
				Description: "The key identifying the Azure integration.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"customer_config_input": schema.SingleNestedAttribute{
				Description: "Customer-provided configuration defining the desired scope and surfaces Terraform to deploy it.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"infrastructure": schema.SingleNestedAttribute{
						Description: "Where Stacklet resources will be deployed.",
						Optional:    true,
						Attributes: map[string]schema.Attribute{
							"resource_location": schemahelpers.RequiredString("The Azure location for Stacklet resources."),
							"resource_prefix":   schemahelpers.OptionalString("The prefix prepended to all Stacklet-managed resource names."),
						},
					},
					"tenant": schema.SingleNestedAttribute{
						Description: "The Entra tenant Stacklet will manage, and the scope within it. If neither management groups nor subscriptions are set, the whole tenant is connected. Required when creating the integration.",
						Optional:    true,
						Attributes: map[string]schema.Attribute{
							"id": schemahelpers.RequiredString("The Entra tenant ID."),
							"management_group_ids": schema.ListAttribute{
								Description: "Management groups to manage within the tenant.",
								Optional:    true,
								ElementType: types.StringType,
							},
							"subscription_ids": schema.ListAttribute{
								Description: "Individual subscriptions to manage within the tenant.",
								Optional:    true,
								ElementType: types.StringType,
							},
							"exclude_management_group_ids": schema.ListAttribute{
								Description: "Management groups to leave out of the scope, with everything under them. Each must be under one of the management groups to manage, or anywhere in the tenant if the whole tenant is connected. Azure can't deny a role assignment inherited from a management group, so account discovery skips what is excluded.",
								Optional:    true,
								ElementType: types.StringType,
							},
							"exclude_subscription_ids": schema.ListAttribute{
								Description: "Subscriptions to leave out of the scope. Each must be under one of the management groups to manage, or anywhere in the tenant if the whole tenant is connected.",
								Optional:    true,
								ElementType: types.StringType,
							},
						},
					},
					"cost_sources": schema.ListNestedAttribute{
						Description: "Storage containers holding cost data exports.",
						Optional:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"storage_account_id": schemahelpers.RequiredString("The resource ID of the storage account."),
								"container":          schemahelpers.RequiredString("The name of the blob container."),
								"path":               schemahelpers.OptionalString("The location of the exports within the container; empty, or starting with a slash."),
							},
						},
					},
					"security_contexts": schema.ListNestedAttribute{
						Description: "Named sets of extra roles to grant beyond the integration defaults.",
						Optional:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name": schemahelpers.RequiredString("The security context name."),
								"extra_roles": schema.ListAttribute{
									Description: "Additional Azure roles to grant for this context.",
									Optional:    true,
									ElementType: types.StringType,
								},
							},
						},
					},
				},
			},
			"access_config_blob_input": schemahelpers.OptionalString("Base64-encoded JSON access config as output by the Terraform module."),
			"customer_config": schema.SingleNestedAttribute{
				Description: "Customer-provided configuration returned by the API.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"infrastructure": schema.SingleNestedAttribute{
						Description: "Where Stacklet resources will be deployed.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"resource_location": schemahelpers.ComputedString("The Azure location for Stacklet resources."),
							"resource_prefix":   schemahelpers.ComputedString("The prefix prepended to all Stacklet-managed resource names."),
						},
					},
					"tenant": schema.SingleNestedAttribute{
						Description: "The Entra tenant Stacklet will manage, and the scope within it.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"id":                   schemahelpers.ComputedString("The Entra tenant ID."),
							"management_group_ids": schemahelpers.ComputedStrings("Management groups to manage within the tenant."),
							"subscription_ids":     schemahelpers.ComputedStrings("Individual subscriptions to manage within the tenant."),

							"exclude_management_group_ids": schemahelpers.ComputedStrings("Management groups to leave out of the scope, with everything under them."),
							"exclude_subscription_ids":     schemahelpers.ComputedStrings("Subscriptions to leave out of the scope."),
						},
					},
					"cost_sources": schema.ListNestedAttribute{
						Description: "Storage containers holding cost data exports.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"storage_account_id": schemahelpers.ComputedString("The resource ID of the storage account."),
								"container":          schemahelpers.ComputedString("The name of the blob container."),
								"path":               schemahelpers.ComputedString("The location of the exports within the container."),
							},
						},
					},
					"security_contexts": schema.ListNestedAttribute{
						Description: "Named sets of extra roles to grant beyond the integration defaults.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name":        schemahelpers.ComputedString("The security context name."),
								"extra_roles": schemahelpers.ComputedStrings("Additional Azure roles to grant for this context."),
							},
						},
					},
					"terraform_module": schema.SingleNestedAttribute{
						Description: "Terraform module to deploy this integration, computed by Stacklet.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"repository_url": schemahelpers.ComputedString("The Terraform module repository URL."),
							"source":         schemahelpers.ComputedString("The Terraform module source."),
							"version":        schemahelpers.ComputedString("The Terraform module version."),
							"variables_json": schemahelpers.ComputedString("The Terraform module variables as JSON."),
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
							"tenant_id":       schemahelpers.ComputedString("The Entra tenant hosting Stacklet infrastructure."),
							"subscription_id": schemahelpers.ComputedString("The subscription hosting Stacklet infrastructure."),
							"resource_group":  schemahelpers.ComputedString("The resource group holding Stacklet infrastructure."),
							"location":        schemahelpers.ComputedString("The Azure location of Stacklet infrastructure."),
							"wif": schema.SingleNestedAttribute{
								Description: "Federation configuration for AWS identities.",
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"issuer_url": schemahelpers.ComputedString("The issuer of the AWS identity tokens that the federated credentials trust."),
									"principals": schema.SingleNestedAttribute{
										Description: "Federated identity client IDs by role.",
										Computed:    true,
										Attributes: map[string]schema.Attribute{
											"read_only":  schemahelpers.ComputedString("Client ID of the identity assumed for read-only resource sync."),
											"cost_query": schemahelpers.ComputedString("Client ID of the identity assumed for cost queries."),
										},
									},
								},
							},
							"baseline_roles": schemahelpers.ComputedStrings("Roles applied to all security contexts."),
						},
					},
					"tenant": schema.SingleNestedAttribute{
						Description: "The accessible Entra tenant.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"id":                schemahelpers.ComputedString("The Entra tenant ID."),
							"domain":            schemahelpers.ComputedString("The primary domain of the tenant."),
							"management_groups": computedIDNameList("Accessible management groups."),
							"subscriptions":     computedIDNameList("Accessible subscriptions."),

							"excluded_management_groups": computedIDNameList("Management groups left out of the scope."),
							"excluded_subscriptions":     computedIDNameList("Subscriptions left out of the scope."),
						},
					},
					"cost_sources": schema.ListNestedAttribute{
						Description: "Storage containers holding cost data exports.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"storage_account_id": schemahelpers.ComputedString("The resource ID of the storage account."),
								"container":          schemahelpers.ComputedString("The name of the blob container."),
								"path":               schemahelpers.ComputedString("The location of the exports within the container."),
								"container_url":      schemahelpers.ComputedString("The URL of the blob container."),
							},
						},
					},
					"events": schema.SingleNestedAttribute{
						Description: "The identity with which the relay forwards events.",
						Computed:    true,
						Attributes: map[string]schema.Attribute{
							"tenant_id":  schemahelpers.ComputedString("The Entra tenant issuing the relay's tokens."),
							"issuer_url": schemahelpers.ComputedString("The issuer of the relay's identity tokens."),
							"audience":   schemahelpers.ComputedString("The audience of the relay's identity tokens."),
							"identity": schema.SingleNestedAttribute{
								Description: "The managed identity of the relay.",
								Computed:    true,
								Attributes: map[string]schema.Attribute{
									"client_id":    schemahelpers.ComputedString("The client ID of the identity."),
									"principal_id": schemahelpers.ComputedString("The object ID of the identity."),
								},
							},
						},
					},
					"security_contexts": schema.ListNestedAttribute{
						Description: "Named sets of roles granted to principals.",
						Computed:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"name":        schemahelpers.ComputedString("The security context name."),
								"extra_roles": schemahelpers.ComputedStrings("Azure roles granted in addition to the baseline ones."),
								"principal":   schemahelpers.ComputedString("The Azure identity granted these roles."),
							},
						},
					},
					"roundtrip_digest": schemahelpers.ComputedString("Digest of the customer config at deployment time."),
				},
			},
		},
	}
}

func (r *azureIntegrationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan models.AzureIntegrationResource
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input, d := buildAzureIntegrationInput(ctx, plan)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	integration, err := r.api.AzureIntegration.Upsert(ctx, input)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(plan.Update(integration)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *azureIntegrationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state models.AzureIntegrationResource
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	integration, err := r.api.AzureIntegration.Read(ctx, state.Key.ValueString())
	if err != nil {
		handleAPIError(ctx, &resp.State, &resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(state.Update(integration)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *azureIntegrationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan models.AzureIntegrationResource
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input, d := buildAzureIntegrationInput(ctx, plan)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	integration, err := r.api.AzureIntegration.Upsert(ctx, input)
	if err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
		return
	}

	resp.Diagnostics.Append(plan.Update(integration)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *azureIntegrationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state models.AzureIntegrationResource
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.api.AzureIntegration.Delete(ctx, state.Key.ValueString()); err != nil {
		errors.AddDiagError(&resp.Diagnostics, err)
	}
}

func (r *azureIntegrationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importState(ctx, req, resp, []string{"key"})
}

func buildAzureIntegrationInput(ctx context.Context, plan models.AzureIntegrationResource) (platform.AzureIntegrationInput, diag.Diagnostics) {
	var diags diag.Diagnostics
	customerConfig, d := buildAzureCustomerConfigInput(ctx, plan.CustomerConfigInput)
	diags.Append(d...)

	input := platform.AzureIntegrationInput{
		Key:              plan.Key.ValueString(),
		AccessConfigBlob: plan.AccessConfigBlobInput.ValueStringPointer(),
		CustomerConfig:   customerConfig,
	}
	return input, diags
}

func buildAzureCustomerConfigInput(ctx context.Context, obj types.Object) (*platform.AzureIntegrationCustomerConfigInput, diag.Diagnostics) {
	var diags diag.Diagnostics

	if obj.IsNull() || obj.IsUnknown() {
		return nil, diags
	}

	var m models.AzureIntegrationCustomerConfigInputModel
	diags.Append(obj.As(ctx, &m, objectAsOptions)...)
	if diags.HasError() {
		return nil, diags
	}

	infrastructure, d := buildAzureInfrastructureInput(ctx, m.Infrastructure)
	diags.Append(d...)
	tenant, d := buildAzureTenantInput(ctx, m.Tenant)
	diags.Append(d...)
	costSources, d := buildAzureCostSourcesInput(ctx, m.CostSources)
	diags.Append(d...)
	securityContexts, d := buildAzureSecurityContextsInput(ctx, m.SecurityContexts)
	diags.Append(d...)

	if diags.HasError() {
		return nil, diags
	}

	return &platform.AzureIntegrationCustomerConfigInput{
		Infrastructure:   infrastructure,
		Tenant:           tenant,
		CostSources:      costSources,
		SecurityContexts: securityContexts,
	}, diags
}

func buildAzureInfrastructureInput(ctx context.Context, obj types.Object) (*platform.AzureIntegrationCustomerInfrastructureInput, diag.Diagnostics) {
	var diags diag.Diagnostics

	if obj.IsNull() || obj.IsUnknown() {
		return nil, diags
	}

	var m models.AzureIntegrationCustomerInfraModel
	diags.Append(obj.As(ctx, &m, objectAsOptions)...)
	if diags.HasError() {
		return nil, diags
	}

	// An omitted prefix means no prefix: send it explicitly, so that removing it
	// from the config clears it rather than leaving the previous value.
	return &platform.AzureIntegrationCustomerInfrastructureInput{
		ResourceLocation: m.ResourceLocation.ValueStringPointer(),
		ResourcePrefix:   ptr(m.ResourcePrefix.ValueString()),
	}, diags
}

func buildAzureTenantInput(ctx context.Context, obj types.Object) (*platform.AzureIntegrationCustomerTenantInput, diag.Diagnostics) {
	var diags diag.Diagnostics

	if obj.IsNull() || obj.IsUnknown() {
		return nil, diags
	}

	var m models.AzureIntegrationCustomerTenantModel
	diags.Append(obj.As(ctx, &m, objectAsOptions)...)
	if diags.HasError() {
		return nil, diags
	}

	// Omitted lists mean empty: send them explicitly, so that removing a value
	// from the config removes it from the integration, instead of leaving it as is.
	managementGroupIDs := nonNilStrings(platform.StringsList(m.ManagementGroupIDs))
	subscriptionIDs := nonNilStrings(platform.StringsList(m.SubscriptionIDs))
	excludeManagementGroupIDs := nonNilStrings(platform.StringsList(m.ExcludeManagementGroupIDs))
	excludeSubscriptionIDs := nonNilStrings(platform.StringsList(m.ExcludeSubscriptionIDs))
	input := &platform.AzureIntegrationCustomerTenantInput{
		ID:                        m.ID.ValueStringPointer(),
		ManagementGroupIDs:        &managementGroupIDs,
		SubscriptionIDs:           &subscriptionIDs,
		ExcludeManagementGroupIDs: &excludeManagementGroupIDs,
		ExcludeSubscriptionIDs:    &excludeSubscriptionIDs,
	}
	return input, diags
}

func buildAzureCostSourcesInput(ctx context.Context, l types.List) (*[]platform.AzureIntegrationCustomerCostSourceInput, diag.Diagnostics) {
	var diags diag.Diagnostics

	if l.IsUnknown() {
		return nil, diags
	}
	if l.IsNull() {
		// Omitted means empty, so that removing the sources clears them.
		return &[]platform.AzureIntegrationCustomerCostSourceInput{}, diags
	}

	var ms []models.AzureIntegrationCustomerCostSourceModel
	diags.Append(l.ElementsAs(ctx, &ms, false)...)
	if diags.HasError() {
		return nil, diags
	}

	result := make([]platform.AzureIntegrationCustomerCostSourceInput, len(ms))
	for i, m := range ms {
		result[i] = platform.AzureIntegrationCustomerCostSourceInput{
			StorageAccountID: m.StorageAccountID.ValueString(),
			Container:        m.Container.ValueString(),
			Path:             m.Path.ValueString(), // unset means the root, and the API rejects null
		}
	}
	return &result, diags
}

func buildAzureSecurityContextsInput(ctx context.Context, l types.List) (*[]platform.AzureIntegrationCustomerSecurityContextInput, diag.Diagnostics) {
	var diags diag.Diagnostics

	if l.IsUnknown() {
		return nil, diags
	}
	if l.IsNull() {
		// Omitted means empty, so that removing the contexts clears them.
		return &[]platform.AzureIntegrationCustomerSecurityContextInput{}, diags
	}

	var ms []models.AzureIntegrationCustomerSecurityContextModel
	diags.Append(l.ElementsAs(ctx, &ms, false)...)
	if diags.HasError() {
		return nil, diags
	}

	result := make([]platform.AzureIntegrationCustomerSecurityContextInput, len(ms))
	for i, m := range ms {
		result[i] = platform.AzureIntegrationCustomerSecurityContextInput{
			Name:       m.Name.ValueString(),
			ExtraRoles: nonNilStrings(platform.StringsList(m.ExtraRoles)),
		}
	}
	return &result, diags
}

// nonNilStrings returns an empty list instead of nil, so that it's sent as [] and not null.
func nonNilStrings(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

func ptr[T any](v T) *T {
	return &v
}
