// Copyright Stacklet, Inc. 2025, 2026

package platform

import (
	"context"

	"github.com/hasura/go-graphql-client"

	"github.com/stacklet/terraform-provider-stacklet/internal/api"
)

// AzureIntegration is the data for an Azure integration.
type AzureIntegration struct {
	ID             graphql.ID                     `graphql:"id"`
	Key            string                         `graphql:"key"`
	CustomerConfig AzureIntegrationCustomerConfig `graphql:"customerConfig"`
	AccessConfig   *AzureIntegrationAccessConfig  `graphql:"accessConfig"`
}

// AzureIntegrationCustomerConfig defines the customer-provided configuration
// for the Azure integration.
type AzureIntegrationCustomerConfig struct {
	Infrastructure   *AzureIntegrationCustomerInfrastructure   `graphql:"infrastructure"`
	Tenant           AzureIntegrationCustomerTenant            `graphql:"tenant"`
	CostSources      []AzureIntegrationCustomerCostSource      `graphql:"costSources"`
	SecurityContexts []AzureIntegrationCustomerSecurityContext `graphql:"securityContexts"`
	TerraformModule  *TerraformModule                          `graphql:"terraformModule"`
}

// AzureIntegrationCustomerInfrastructure defines where the Azure integration
// resources are deployed.
type AzureIntegrationCustomerInfrastructure struct {
	ResourceLocation string `graphql:"resourceLocation"`
	ResourcePrefix   string `graphql:"resourcePrefix"`
}

// AzureIntegrationCustomerTenant identifies the Entra tenant Stacklet will manage.
type AzureIntegrationCustomerTenant struct {
	ID                        string   `graphql:"id"`
	ManagementGroupIDs        []string `graphql:"managementGroupIds"`
	SubscriptionIDs           []string `graphql:"subscriptionIds"`
	ExcludeManagementGroupIDs []string `graphql:"excludeManagementGroupIds"`
	ExcludeSubscriptionIDs    []string `graphql:"excludeSubscriptionIds"`
}

// AzureIntegrationCustomerCostSource identifies a storage container holding cost data exports.
type AzureIntegrationCustomerCostSource struct {
	StorageAccountID string `graphql:"storageAccountId"`
	Container        string `graphql:"container"`
	Path             string `graphql:"path"`
}

// AzureIntegrationCustomerSecurityContext defines additional security context
// to define in the integration.
type AzureIntegrationCustomerSecurityContext struct {
	Name       string   `graphql:"name"`
	ExtraRoles []string `graphql:"extraRoles"`
}

// AzureIntegrationAccessConfig holds the access details from the Azure
// integration.
type AzureIntegrationAccessConfig struct {
	Infrastructure   AzureIntegrationAccessInfrastructure    `graphql:"infrastructure"`
	Tenant           AzureIntegrationAccessTenant            `graphql:"tenant"`
	CostSources      []AzureIntegrationAccessCostSource      `graphql:"costSources"`
	Events           AzureIntegrationAccessEvents            `graphql:"events"`
	SecurityContexts []AzureIntegrationAccessSecurityContext `graphql:"securityContexts"`
	RoundtripDigest  string                                  `graphql:"roundtripDigest"`
}

// AzureIntegrationAccessInfrastructure identifies where the Stacklet resources are deployed.
type AzureIntegrationAccessInfrastructure struct {
	TenantID       string                    `graphql:"tenantId"`
	SubscriptionID string                    `graphql:"subscriptionId"`
	ResourceGroup  string                    `graphql:"resourceGroup"`
	Location       string                    `graphql:"location"`
	WIF            AzureIntegrationAccessWIF `graphql:"wif"`
	BaselineRoles  []string                  `graphql:"baselineRoles"`
}

// AzureIntegrationAccessWIF holds the federation configuration for AWS identities.
type AzureIntegrationAccessWIF struct {
	IssuerURL  string                              `graphql:"issuerUrl"`
	Principals AzureIntegrationAccessWIFPrincipals `graphql:"principals"`
}

// AzureIntegrationAccessWIFPrincipals identifies federated identities by their intended role.
type AzureIntegrationAccessWIFPrincipals struct {
	ReadOnly  string `graphql:"readOnly"`
	CostQuery string `graphql:"costQuery"`
}

// AzureIntegrationAccessTenant identifies an accessible Entra tenant.
type AzureIntegrationAccessTenant struct {
	ID                       string                                        `graphql:"id"`
	Domain                   string                                        `graphql:"domain"`
	ManagementGroups         []AzureIntegrationAccessTenantManagementGroup `graphql:"managementGroups"`
	Subscriptions            []AzureIntegrationAccessTenantSubscription    `graphql:"subscriptions"`
	ExcludedManagementGroups []AzureIntegrationAccessTenantManagementGroup `graphql:"excludedManagementGroups"`
	ExcludedSubscriptions    []AzureIntegrationAccessTenantSubscription    `graphql:"excludedSubscriptions"`
}

// AzureIntegrationAccessTenantManagementGroup provides details about a connected management group.
type AzureIntegrationAccessTenantManagementGroup struct {
	ID   string `graphql:"id"`
	Name string `graphql:"name"`
}

// AzureIntegrationAccessTenantSubscription provides details about a connected subscription.
type AzureIntegrationAccessTenantSubscription struct {
	ID   string `graphql:"id"`
	Name string `graphql:"name"`
}

// AzureIntegrationAccessCostSource identifies a storage container holding cost data exports.
type AzureIntegrationAccessCostSource struct {
	StorageAccountID string `graphql:"storageAccountId"`
	Container        string `graphql:"container"`
	Path             string `graphql:"path"`
	ContainerURL     string `graphql:"containerUrl"`
}

// AzureIntegrationAccessEvents holds the identity with which the relay forwards events.
type AzureIntegrationAccessEvents struct {
	TenantID  string                               `graphql:"tenantId"`
	IssuerURL string                               `graphql:"issuerUrl"`
	Audience  string                               `graphql:"audience"`
	Identity  AzureIntegrationAccessEventsIdentity `graphql:"identity"`
}

// AzureIntegrationAccessEventsIdentity identifies the managed identity of the relay.
type AzureIntegrationAccessEventsIdentity struct {
	ClientID    string `graphql:"clientId"`
	PrincipalID string `graphql:"principalId"`
}

// AzureIntegrationAccessSecurityContext defines a named set of roles granted to a principal.
type AzureIntegrationAccessSecurityContext struct {
	Name       string   `graphql:"name"`
	ExtraRoles []string `graphql:"extraRoles"`
	Principal  string   `graphql:"principal"`
}

// AzureIntegrationInput is the input for creating or updating an Azure integration.
type AzureIntegrationInput struct {
	Key              string                               `json:"key"`
	CustomerConfig   *AzureIntegrationCustomerConfigInput `json:"customerConfig"`
	AccessConfigBlob *string                              `json:"accessConfigBlob"`
}

func (i AzureIntegrationInput) GetGraphQLType() string {
	return "UpsertAzureIntegrationInput"
}

// AzureIntegrationCustomerConfigInput is the input for the customer config of Azure integration.
type AzureIntegrationCustomerConfigInput struct {
	Infrastructure   *AzureIntegrationCustomerInfrastructureInput    `json:"infrastructure"`
	Tenant           *AzureIntegrationCustomerTenantInput            `json:"tenant"`
	CostSources      *[]AzureIntegrationCustomerCostSourceInput      `json:"costSources"`
	SecurityContexts *[]AzureIntegrationCustomerSecurityContextInput `json:"securityContexts"`
}

// AzureIntegrationCustomerInfrastructureInput is the input for infrastructure config of the Azure integration.
type AzureIntegrationCustomerInfrastructureInput struct {
	ResourceLocation *string `json:"resourceLocation"`
	ResourcePrefix   *string `json:"resourcePrefix"`
}

// AzureIntegrationCustomerTenantInput is the input for the tenant config of the Azure integration.
type AzureIntegrationCustomerTenantInput struct {
	ID                        *string   `json:"id"`
	ManagementGroupIDs        *[]string `json:"managementGroupIds"`
	SubscriptionIDs           *[]string `json:"subscriptionIds"`
	ExcludeManagementGroupIDs *[]string `json:"excludeManagementGroupIds"`
	ExcludeSubscriptionIDs    *[]string `json:"excludeSubscriptionIds"`
}

// AzureIntegrationCustomerCostSourceInput is the input for one cost source of the Azure integration.
type AzureIntegrationCustomerCostSourceInput struct {
	StorageAccountID string `json:"storageAccountId"`
	Container        string `json:"container"`
	Path             string `json:"path"`
}

// AzureIntegrationCustomerSecurityContextInput is the input for a security context of the Azure integration.
type AzureIntegrationCustomerSecurityContextInput struct {
	Name       string   `json:"name"`
	ExtraRoles []string `json:"extraRoles"`
}

type azureIntegrationDeleteInput struct {
	Key string `json:"key"`
}

func (i azureIntegrationDeleteInput) GetGraphQLType() string {
	return "DeleteAzureIntegrationInput"
}

type azureIntegrationAPI struct {
	c *client
}

// Read returns data for an Azure integration by key.
func (a azureIntegrationAPI) Read(ctx context.Context, key string) (*AzureIntegration, error) {
	var query struct {
		Payload struct {
			AzureIntegration *AzureIntegration `graphql:"azureIntegration"`
			Problems         []problem
		} `graphql:"azureIntegration(key: $key)"`
	}
	if err := a.c.Query(ctx, &query, map[string]any{"key": graphql.String(key)}); err != nil {
		return nil, err
	}
	if err := fromProblems(ctx, query.Payload.Problems); err != nil {
		return nil, err
	}
	if query.Payload.AzureIntegration == nil {
		return nil, api.NotFound{Message: "Azure integration not found"}
	}
	return query.Payload.AzureIntegration, nil
}

// Upsert creates or updates an Azure integration.
func (a azureIntegrationAPI) Upsert(ctx context.Context, input AzureIntegrationInput) (*AzureIntegration, error) {
	var mutation struct {
		Payload struct {
			AzureIntegration *AzureIntegration `graphql:"azureIntegration"`
			Problems         []problem
		} `graphql:"upsertAzureIntegration(input: $input)"`
	}
	if err := a.c.Mutate(ctx, &mutation, map[string]any{"input": input}); err != nil {
		return nil, err
	}
	if err := fromProblems(ctx, mutation.Payload.Problems); err != nil {
		return nil, err
	}
	if mutation.Payload.AzureIntegration == nil {
		return nil, api.NotFound{Message: "Azure integration not found after upsert"}
	}
	return mutation.Payload.AzureIntegration, nil
}

// Delete removes an Azure integration by key.
func (a azureIntegrationAPI) Delete(ctx context.Context, key string) error {
	var mutation struct {
		Payload struct {
			Problems []problem
		} `graphql:"deleteAzureIntegration(input: $input)"`
	}
	if err := a.c.Mutate(ctx, &mutation, map[string]any{"input": azureIntegrationDeleteInput{Key: key}}); err != nil {
		return err
	}
	return fromProblems(ctx, mutation.Payload.Problems)
}
