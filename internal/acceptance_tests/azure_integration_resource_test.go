// Copyright Stacklet, Inc. 2025, 2026

package acceptance_tests

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAzureIntegrationResource(t *testing.T) {
	steps := []resource.TestStep{
		// Create and Read
		{
			Config: `
resource "stacklet_azure_integration" "test" {
  key = "{{.Prefix}}-azure-integration"
  customer_config_input = {
    infrastructure = {
      resource_location = "eastus"
      resource_prefix   = "stacklet"
    }
    tenant = {
      id                   = "11111111-1111-1111-1111-111111111111"
      management_group_ids = ["mg-1"]
      subscription_ids     = ["22222222-2222-2222-2222-222222222222"]
    }
    cost_sources = [
      {
        storage_account_id = "/subscriptions/22222222-2222-2222-2222-222222222222/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/costexports"
        container          = "exports"
        path               = "/monthly"
      },
      {
        # path is omitted on purpose, to check that it's sent as empty
        storage_account_id = "/subscriptions/22222222-2222-2222-2222-222222222222/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/costexports"
        container          = "raw"
      }
    ]
    security_contexts = [
      {
        name        = "custom-ctx"
        extra_roles = ["Reader"]
      }
    ]
  }
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("stacklet_azure_integration.test", "id"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "key", prefixName("azure-integration")),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.infrastructure.resource_location", "eastus"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.infrastructure.resource_prefix", "stacklet"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.id", "11111111-1111-1111-1111-111111111111"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.management_group_ids.0", "mg-1"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.subscription_ids.0", "22222222-2222-2222-2222-222222222222"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.cost_sources.#", "2"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.cost_sources.0.container", "exports"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.cost_sources.0.path", "/monthly"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.cost_sources.1.container", "raw"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.cost_sources.1.path", ""),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.security_contexts.#", "1"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.security_contexts.0.name", "custom-ctx"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.security_contexts.0.extra_roles.0", "Reader"),
			),
		},
		// ImportState
		{
			ResourceName:      "stacklet_azure_integration.test",
			ImportState:       true,
			ImportStateVerify: true,
			ImportStateIdFunc: importStateIDFuncFromAttrs("stacklet_azure_integration.test.key"),
			ImportStateVerifyIgnore: []string{
				"access_config_blob_input",
				"customer_config_input",
			},
		},
		// Update customer_config_input
		{
			Config: `
resource "stacklet_azure_integration" "test" {
  key = "{{.Prefix}}-azure-integration"
  customer_config_input = {
    infrastructure = {
      resource_location = "westus"
      resource_prefix   = "stacklet"
    }
    tenant = {
      id                   = "11111111-1111-1111-1111-111111111111"
      management_group_ids = ["mg-1", "mg-2"]
      subscription_ids     = ["22222222-2222-2222-2222-222222222222"]
    }
    cost_sources = [
      {
        storage_account_id = "/subscriptions/22222222-2222-2222-2222-222222222222/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/costexports"
        container          = "exports"
        path               = "/monthly"
      },
      {
        # path is omitted on purpose, to check that it's sent as empty
        storage_account_id = "/subscriptions/22222222-2222-2222-2222-222222222222/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/costexports"
        container          = "raw"
      }
    ]
    security_contexts = [
      {
        name        = "custom-ctx"
        extra_roles = ["Reader", "Contributor"]
      }
    ]
  }
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.infrastructure.resource_location", "westus"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.management_group_ids.#", "2"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.security_contexts.0.extra_roles.#", "2"),
			),
		},
	}
	runRecordedAccTest(t, "TestAccAzureIntegrationResource", steps)
}
