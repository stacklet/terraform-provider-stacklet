// Copyright Stacklet, Inc. 2025, 2026

package models

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/stacklet/terraform-provider-stacklet/internal/api/platform"
	"github.com/stacklet/terraform-provider-stacklet/internal/errors"
	"github.com/stacklet/terraform-provider-stacklet/internal/typehelpers"
)

// AzureIntegrationDataSource is the model for the Azure integration data source.
type AzureIntegrationDataSource struct {
	ID             types.String `tfsdk:"id"`
	Key            types.String `tfsdk:"key"`
	CustomerConfig types.Object `tfsdk:"customer_config"`
	AccessConfig   types.Object `tfsdk:"access_config"`
}

func (m *AzureIntegrationDataSource) Update(integration *platform.AzureIntegration) diag.Diagnostics {
	var diags diag.Diagnostics

	m.ID = typehelpers.GraphQLIDValue(integration.ID)
	m.Key = types.StringValue(integration.Key)

	customerConfig, d := m.buildCustomerConfig(integration.CustomerConfig)
	errors.AddAttributeDiags(&diags, d, "customer_config")
	m.CustomerConfig = customerConfig

	accessConfig, d := m.buildAccessConfig(integration.AccessConfig)
	errors.AddAttributeDiags(&diags, d, "access_config")
	m.AccessConfig = accessConfig

	return diags
}

func (m AzureIntegrationDataSource) buildCustomerConfig(config platform.AzureIntegrationCustomerConfig) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	nullObj := types.ObjectNull(AzureIntegrationCustomerConfigModel{}.AttributeTypes())

	infrastructure := types.ObjectNull(AzureIntegrationCustomerInfraModel{}.AttributeTypes())
	if config.Infrastructure != nil {
		var d diag.Diagnostics
		infrastructure, d = types.ObjectValue(
			AzureIntegrationCustomerInfraModel{}.AttributeTypes(),
			map[string]attr.Value{
				"resource_location": types.StringValue(config.Infrastructure.ResourceLocation),
				"resource_prefix":   types.StringValue(config.Infrastructure.ResourcePrefix),
			},
		)
		diags.Append(d...)
		if diags.HasError() {
			return nullObj, diags
		}
	}

	tenant, d := types.ObjectValue(
		AzureIntegrationCustomerTenantModel{}.AttributeTypes(),
		map[string]attr.Value{
			"id":                   types.StringValue(config.Tenant.ID),
			"management_group_ids": typehelpers.StringsList(config.Tenant.ManagementGroupIDs),
			"subscription_ids":     typehelpers.StringsList(config.Tenant.SubscriptionIDs),

			"exclude_management_group_ids": typehelpers.StringsList(config.Tenant.ExcludeManagementGroupIDs),
			"exclude_subscription_ids":     typehelpers.StringsList(config.Tenant.ExcludeSubscriptionIDs),
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	costSources, d := typehelpers.ObjectList[AzureIntegrationCustomerCostSourceModel](
		config.CostSources,
		func(cs platform.AzureIntegrationCustomerCostSource) (map[string]attr.Value, diag.Diagnostics) {
			return map[string]attr.Value{
				"storage_account_id": types.StringValue(cs.StorageAccountID),
				"container":          types.StringValue(cs.Container),
				"path":               types.StringValue(cs.Path),
			}, nil
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	securityContexts, d := typehelpers.ObjectList[AzureIntegrationCustomerSecurityContextModel](
		config.SecurityContexts,
		func(sc platform.AzureIntegrationCustomerSecurityContext) (map[string]attr.Value, diag.Diagnostics) {
			return map[string]attr.Value{
				"name":        types.StringValue(sc.Name),
				"extra_roles": typehelpers.StringsList(sc.ExtraRoles),
			}, nil
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	terraformModule, d := m.buildTerraformModule(config.TerraformModule)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	return types.ObjectValue(
		AzureIntegrationCustomerConfigModel{}.AttributeTypes(),
		map[string]attr.Value{
			"infrastructure":    infrastructure,
			"tenant":            tenant,
			"cost_sources":      costSources,
			"security_contexts": securityContexts,
			"terraform_module":  terraformModule,
		},
	)
}

func (m AzureIntegrationDataSource) buildTerraformModule(tm *platform.TerraformModule) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	nullObj := types.ObjectNull(TerraformModule{}.AttributeTypes())

	if tm == nil {
		return nullObj, diags
	}

	return types.ObjectValue(
		TerraformModule{}.AttributeTypes(),
		map[string]attr.Value{
			"repository_url": types.StringValue(tm.RepositoryURL),
			"source":         types.StringValue(tm.Source),
			"version":        types.StringPointerValue(tm.Version),
			"variables_json": types.StringValue(tm.VariablesJSON),
		},
	)
}

func (m AzureIntegrationDataSource) buildAccessConfig(config *platform.AzureIntegrationAccessConfig) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	nullObj := types.ObjectNull(AzureIntegrationAccessConfigModel{}.AttributeTypes())

	if config == nil {
		return nullObj, diags
	}

	infrastructure, d := m.buildAccessInfra(config.Infrastructure)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	tenant, d := m.buildAccessTenant(config.Tenant)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	costSources, d := typehelpers.ObjectList[AzureIntegrationAccessCostSourceModel](
		config.CostSources,
		func(cs platform.AzureIntegrationAccessCostSource) (map[string]attr.Value, diag.Diagnostics) {
			return map[string]attr.Value{
				"storage_account_id": types.StringValue(cs.StorageAccountID),
				"container":          types.StringValue(cs.Container),
				"path":               types.StringValue(cs.Path),
				"container_url":      types.StringValue(cs.ContainerURL),
			}, nil
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	identity, d := types.ObjectValue(
		AzureIntegrationAccessEventsIdentityModel{}.AttributeTypes(),
		map[string]attr.Value{
			"client_id":    types.StringValue(config.Events.Identity.ClientID),
			"principal_id": types.StringValue(config.Events.Identity.PrincipalID),
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	events, d := types.ObjectValue(
		AzureIntegrationAccessEventsModel{}.AttributeTypes(),
		map[string]attr.Value{
			"tenant_id":  types.StringValue(config.Events.TenantID),
			"issuer_url": types.StringValue(config.Events.IssuerURL),
			"audience":   types.StringValue(config.Events.Audience),
			"identity":   identity,
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	securityContexts, d := typehelpers.ObjectList[AzureIntegrationAccessSecurityContextModel](
		config.SecurityContexts,
		func(sc platform.AzureIntegrationAccessSecurityContext) (map[string]attr.Value, diag.Diagnostics) {
			return map[string]attr.Value{
				"name":        types.StringValue(sc.Name),
				"extra_roles": typehelpers.StringsList(sc.ExtraRoles),
				"principal":   types.StringValue(sc.Principal),
			}, nil
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	return types.ObjectValue(
		AzureIntegrationAccessConfigModel{}.AttributeTypes(),
		map[string]attr.Value{
			"infrastructure":    infrastructure,
			"tenant":            tenant,
			"cost_sources":      costSources,
			"events":            events,
			"security_contexts": securityContexts,
			"roundtrip_digest":  types.StringValue(config.RoundtripDigest),
		},
	)
}

func (m AzureIntegrationDataSource) buildAccessInfra(infra platform.AzureIntegrationAccessInfrastructure) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	nullObj := types.ObjectNull(AzureIntegrationAccessInfraModel{}.AttributeTypes())

	principals, d := types.ObjectValue(
		AzureIntegrationAccessWIFPrincipalsModel{}.AttributeTypes(),
		map[string]attr.Value{
			"read_only":  types.StringValue(infra.WIF.Principals.ReadOnly),
			"cost_query": types.StringValue(infra.WIF.Principals.CostQuery),
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	wif, d := types.ObjectValue(
		AzureIntegrationAccessWIFModel{}.AttributeTypes(),
		map[string]attr.Value{
			"issuer_url": types.StringValue(infra.WIF.IssuerURL),
			"principals": principals,
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	return types.ObjectValue(
		AzureIntegrationAccessInfraModel{}.AttributeTypes(),
		map[string]attr.Value{
			"tenant_id":       types.StringValue(infra.TenantID),
			"subscription_id": types.StringValue(infra.SubscriptionID),
			"resource_group":  types.StringValue(infra.ResourceGroup),
			"location":        types.StringValue(infra.Location),
			"wif":             wif,
			"baseline_roles":  typehelpers.StringsList(infra.BaselineRoles),
		},
	)
}

func (m AzureIntegrationDataSource) buildAccessTenant(tenant platform.AzureIntegrationAccessTenant) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	nullObj := types.ObjectNull(AzureIntegrationAccessTenantModel{}.AttributeTypes())

	managementGroups, d := typehelpers.ObjectList[AzureIntegrationAccessTenantEntryModel](
		tenant.ManagementGroups,
		func(mg platform.AzureIntegrationAccessTenantManagementGroup) (map[string]attr.Value, diag.Diagnostics) {
			return map[string]attr.Value{
				"id":   types.StringValue(mg.ID),
				"name": types.StringValue(mg.Name),
			}, nil
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	subscriptions, d := typehelpers.ObjectList[AzureIntegrationAccessTenantEntryModel](
		tenant.Subscriptions,
		func(s platform.AzureIntegrationAccessTenantSubscription) (map[string]attr.Value, diag.Diagnostics) {
			return map[string]attr.Value{
				"id":   types.StringValue(s.ID),
				"name": types.StringValue(s.Name),
			}, nil
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	excludedManagementGroups, d := typehelpers.ObjectList[AzureIntegrationAccessTenantEntryModel](
		tenant.ExcludedManagementGroups,
		func(mg platform.AzureIntegrationAccessTenantManagementGroup) (map[string]attr.Value, diag.Diagnostics) {
			return map[string]attr.Value{
				"id":   types.StringValue(mg.ID),
				"name": types.StringValue(mg.Name),
			}, nil
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	excludedSubscriptions, d := typehelpers.ObjectList[AzureIntegrationAccessTenantEntryModel](
		tenant.ExcludedSubscriptions,
		func(s platform.AzureIntegrationAccessTenantSubscription) (map[string]attr.Value, diag.Diagnostics) {
			return map[string]attr.Value{
				"id":   types.StringValue(s.ID),
				"name": types.StringValue(s.Name),
			}, nil
		},
	)
	diags.Append(d...)
	if diags.HasError() {
		return nullObj, diags
	}

	return types.ObjectValue(
		AzureIntegrationAccessTenantModel{}.AttributeTypes(),
		map[string]attr.Value{
			"id":                         types.StringValue(tenant.ID),
			"domain":                     types.StringValue(tenant.Domain),
			"management_groups":          managementGroups,
			"subscriptions":              subscriptions,
			"excluded_management_groups": excludedManagementGroups,
			"excluded_subscriptions":     excludedSubscriptions,
		},
	)
}

func objectListType(attrTypes map[string]attr.Type) attr.Type {
	return types.ListType{ElemType: types.ObjectType{AttrTypes: attrTypes}}
}

// AzureIntegrationCustomerConfigModel is the model for Azure integration customer configuration.
type AzureIntegrationCustomerConfigModel struct {
	Infrastructure   types.Object `tfsdk:"infrastructure"`
	Tenant           types.Object `tfsdk:"tenant"`
	CostSources      types.List   `tfsdk:"cost_sources"`
	SecurityContexts types.List   `tfsdk:"security_contexts"`
	TerraformModule  types.Object `tfsdk:"terraform_module"`
}

func (m AzureIntegrationCustomerConfigModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"infrastructure":    types.ObjectType{AttrTypes: AzureIntegrationCustomerInfraModel{}.AttributeTypes()},
		"tenant":            types.ObjectType{AttrTypes: AzureIntegrationCustomerTenantModel{}.AttributeTypes()},
		"cost_sources":      objectListType(AzureIntegrationCustomerCostSourceModel{}.AttributeTypes()),
		"security_contexts": objectListType(AzureIntegrationCustomerSecurityContextModel{}.AttributeTypes()),
		"terraform_module":  types.ObjectType{AttrTypes: TerraformModule{}.AttributeTypes()},
	}
}

// AzureIntegrationCustomerInfraModel is the model for Azure integration customer infrastructure.
type AzureIntegrationCustomerInfraModel struct {
	ResourceLocation types.String `tfsdk:"resource_location"`
	ResourcePrefix   types.String `tfsdk:"resource_prefix"`
}

func (m AzureIntegrationCustomerInfraModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"resource_location": types.StringType,
		"resource_prefix":   types.StringType,
	}
}

// AzureIntegrationCustomerTenantModel is the model for the Azure customer tenant.
type AzureIntegrationCustomerTenantModel struct {
	ID                        types.String `tfsdk:"id"`
	ManagementGroupIDs        types.List   `tfsdk:"management_group_ids"`
	SubscriptionIDs           types.List   `tfsdk:"subscription_ids"`
	ExcludeManagementGroupIDs types.List   `tfsdk:"exclude_management_group_ids"`
	ExcludeSubscriptionIDs    types.List   `tfsdk:"exclude_subscription_ids"`
}

func (m AzureIntegrationCustomerTenantModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                   types.StringType,
		"management_group_ids": types.ListType{ElemType: types.StringType},
		"subscription_ids":     types.ListType{ElemType: types.StringType},

		"exclude_management_group_ids": types.ListType{ElemType: types.StringType},
		"exclude_subscription_ids":     types.ListType{ElemType: types.StringType},
	}
}

// AzureIntegrationCustomerCostSourceModel is the model for an Azure customer cost source.
type AzureIntegrationCustomerCostSourceModel struct {
	StorageAccountID types.String `tfsdk:"storage_account_id"`
	Container        types.String `tfsdk:"container"`
	Path             types.String `tfsdk:"path"`
}

func (m AzureIntegrationCustomerCostSourceModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"storage_account_id": types.StringType,
		"container":          types.StringType,
		"path":               types.StringType,
	}
}

// AzureIntegrationCustomerSecurityContextModel is the model for an Azure customer security context.
type AzureIntegrationCustomerSecurityContextModel struct {
	Name       types.String `tfsdk:"name"`
	ExtraRoles types.List   `tfsdk:"extra_roles"`
}

func (m AzureIntegrationCustomerSecurityContextModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":        types.StringType,
		"extra_roles": types.ListType{ElemType: types.StringType},
	}
}

// AzureIntegrationAccessConfigModel is the model for Azure integration access configuration.
type AzureIntegrationAccessConfigModel struct {
	Infrastructure   types.Object `tfsdk:"infrastructure"`
	Tenant           types.Object `tfsdk:"tenant"`
	CostSources      types.List   `tfsdk:"cost_sources"`
	Events           types.Object `tfsdk:"events"`
	SecurityContexts types.List   `tfsdk:"security_contexts"`
	RoundtripDigest  types.String `tfsdk:"roundtrip_digest"`
}

func (m AzureIntegrationAccessConfigModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"infrastructure":    types.ObjectType{AttrTypes: AzureIntegrationAccessInfraModel{}.AttributeTypes()},
		"tenant":            types.ObjectType{AttrTypes: AzureIntegrationAccessTenantModel{}.AttributeTypes()},
		"cost_sources":      objectListType(AzureIntegrationAccessCostSourceModel{}.AttributeTypes()),
		"events":            types.ObjectType{AttrTypes: AzureIntegrationAccessEventsModel{}.AttributeTypes()},
		"security_contexts": objectListType(AzureIntegrationAccessSecurityContextModel{}.AttributeTypes()),
		"roundtrip_digest":  types.StringType,
	}
}

// AzureIntegrationAccessInfraModel is the model for Azure integration access infrastructure.
type AzureIntegrationAccessInfraModel struct {
	TenantID       types.String `tfsdk:"tenant_id"`
	SubscriptionID types.String `tfsdk:"subscription_id"`
	ResourceGroup  types.String `tfsdk:"resource_group"`
	Location       types.String `tfsdk:"location"`
	WIF            types.Object `tfsdk:"wif"`
	BaselineRoles  types.List   `tfsdk:"baseline_roles"`
}

func (m AzureIntegrationAccessInfraModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tenant_id":       types.StringType,
		"subscription_id": types.StringType,
		"resource_group":  types.StringType,
		"location":        types.StringType,
		"wif":             types.ObjectType{AttrTypes: AzureIntegrationAccessWIFModel{}.AttributeTypes()},
		"baseline_roles":  types.ListType{ElemType: types.StringType},
	}
}

// AzureIntegrationAccessWIFModel is the model for Azure federation configuration.
type AzureIntegrationAccessWIFModel struct {
	IssuerURL  types.String `tfsdk:"issuer_url"`
	Principals types.Object `tfsdk:"principals"`
}

func (m AzureIntegrationAccessWIFModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"issuer_url": types.StringType,
		"principals": types.ObjectType{AttrTypes: AzureIntegrationAccessWIFPrincipalsModel{}.AttributeTypes()},
	}
}

// AzureIntegrationAccessWIFPrincipalsModel is the model for federated identity principals.
type AzureIntegrationAccessWIFPrincipalsModel struct {
	ReadOnly  types.String `tfsdk:"read_only"`
	CostQuery types.String `tfsdk:"cost_query"`
}

func (m AzureIntegrationAccessWIFPrincipalsModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"read_only":  types.StringType,
		"cost_query": types.StringType,
	}
}

// AzureIntegrationAccessTenantModel is the model for the Azure accessible tenant.
type AzureIntegrationAccessTenantModel struct {
	ID               types.String `tfsdk:"id"`
	Domain           types.String `tfsdk:"domain"`
	ManagementGroups types.List   `tfsdk:"management_groups"`
	Subscriptions    types.List   `tfsdk:"subscriptions"`

	ExcludedManagementGroups types.List `tfsdk:"excluded_management_groups"`
	ExcludedSubscriptions    types.List `tfsdk:"excluded_subscriptions"`
}

func (m AzureIntegrationAccessTenantModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                types.StringType,
		"domain":            types.StringType,
		"management_groups": objectListType(AzureIntegrationAccessTenantEntryModel{}.AttributeTypes()),
		"subscriptions":     objectListType(AzureIntegrationAccessTenantEntryModel{}.AttributeTypes()),

		"excluded_management_groups": objectListType(AzureIntegrationAccessTenantEntryModel{}.AttributeTypes()),
		"excluded_subscriptions":     objectListType(AzureIntegrationAccessTenantEntryModel{}.AttributeTypes()),
	}
}

// AzureIntegrationAccessTenantEntryModel is the model for a connected management group or subscription.
type AzureIntegrationAccessTenantEntryModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func (m AzureIntegrationAccessTenantEntryModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":   types.StringType,
		"name": types.StringType,
	}
}

// AzureIntegrationAccessCostSourceModel is the model for an Azure access cost source.
type AzureIntegrationAccessCostSourceModel struct {
	StorageAccountID types.String `tfsdk:"storage_account_id"`
	Container        types.String `tfsdk:"container"`
	Path             types.String `tfsdk:"path"`
	ContainerURL     types.String `tfsdk:"container_url"`
}

func (m AzureIntegrationAccessCostSourceModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"storage_account_id": types.StringType,
		"container":          types.StringType,
		"path":               types.StringType,
		"container_url":      types.StringType,
	}
}

// AzureIntegrationAccessEventsModel is the model for the Azure events relay configuration.
type AzureIntegrationAccessEventsModel struct {
	TenantID  types.String `tfsdk:"tenant_id"`
	IssuerURL types.String `tfsdk:"issuer_url"`
	Audience  types.String `tfsdk:"audience"`
	Identity  types.Object `tfsdk:"identity"`
}

func (m AzureIntegrationAccessEventsModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"tenant_id":  types.StringType,
		"issuer_url": types.StringType,
		"audience":   types.StringType,
		"identity":   types.ObjectType{AttrTypes: AzureIntegrationAccessEventsIdentityModel{}.AttributeTypes()},
	}
}

// AzureIntegrationAccessEventsIdentityModel is the model for the relay managed identity.
type AzureIntegrationAccessEventsIdentityModel struct {
	ClientID    types.String `tfsdk:"client_id"`
	PrincipalID types.String `tfsdk:"principal_id"`
}

func (m AzureIntegrationAccessEventsIdentityModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"client_id":    types.StringType,
		"principal_id": types.StringType,
	}
}

// AzureIntegrationAccessSecurityContextModel is the model for an Azure access security context.
type AzureIntegrationAccessSecurityContextModel struct {
	Name       types.String `tfsdk:"name"`
	ExtraRoles types.List   `tfsdk:"extra_roles"`
	Principal  types.String `tfsdk:"principal"`
}

func (m AzureIntegrationAccessSecurityContextModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":        types.StringType,
		"extra_roles": types.ListType{ElemType: types.StringType},
		"principal":   types.StringType,
	}
}

// AzureIntegrationCustomerConfigInputModel is the model for user-provided Azure integration customer configuration.
type AzureIntegrationCustomerConfigInputModel struct {
	Infrastructure   types.Object `tfsdk:"infrastructure"`
	Tenant           types.Object `tfsdk:"tenant"`
	CostSources      types.List   `tfsdk:"cost_sources"`
	SecurityContexts types.List   `tfsdk:"security_contexts"`
}

func (m AzureIntegrationCustomerConfigInputModel) AttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"infrastructure":    types.ObjectType{AttrTypes: AzureIntegrationCustomerInfraModel{}.AttributeTypes()},
		"tenant":            types.ObjectType{AttrTypes: AzureIntegrationCustomerTenantModel{}.AttributeTypes()},
		"cost_sources":      objectListType(AzureIntegrationCustomerCostSourceModel{}.AttributeTypes()),
		"security_contexts": objectListType(AzureIntegrationCustomerSecurityContextModel{}.AttributeTypes()),
	}
}

// AzureIntegrationResource is the model for the Azure integration resource.
type AzureIntegrationResource struct {
	AzureIntegrationDataSource

	CustomerConfigInput   types.Object `tfsdk:"customer_config_input"`
	AccessConfigBlobInput types.String `tfsdk:"access_config_blob_input"`
}
