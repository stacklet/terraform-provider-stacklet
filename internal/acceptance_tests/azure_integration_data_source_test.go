// Copyright Stacklet, Inc. 2025, 2026

package acceptance_tests

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAzureIntegrationDataSource(t *testing.T) {
	steps := []resource.TestStep{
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
      id               = "11111111-1111-1111-1111-111111111111"
      subscription_ids = ["22222222-2222-2222-2222-222222222222"]

      exclude_subscription_ids = ["33333333-3333-3333-3333-333333333333"]
    }
    cost_sources = [
      {
        storage_account_id = "/subscriptions/22222222-2222-2222-2222-222222222222/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/costexports"
        container          = "exports"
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

data "stacklet_azure_integration" "test" {
  key = stacklet_azure_integration.test.key
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrPair("data.stacklet_azure_integration.test", "id", "stacklet_azure_integration.test", "id"),
				resource.TestCheckResourceAttr("data.stacklet_azure_integration.test", "key", prefixName("azure-integration")),
				resource.TestCheckResourceAttr("data.stacklet_azure_integration.test", "customer_config.infrastructure.resource_location", "eastus"),
				resource.TestCheckResourceAttr("data.stacklet_azure_integration.test", "customer_config.tenant.id", "11111111-1111-1111-1111-111111111111"),
				resource.TestCheckResourceAttr("data.stacklet_azure_integration.test", "customer_config.tenant.subscription_ids.0", "22222222-2222-2222-2222-222222222222"),
				resource.TestCheckResourceAttr("data.stacklet_azure_integration.test", "customer_config.tenant.exclude_subscription_ids.0", "33333333-3333-3333-3333-333333333333"),
				resource.TestCheckResourceAttr("data.stacklet_azure_integration.test", "customer_config.cost_sources.0.container", "exports"),
				resource.TestCheckResourceAttr("data.stacklet_azure_integration.test", "customer_config.security_contexts.0.name", "custom-ctx"),
			),
		},
	}
	runRecordedAccTest(t, "TestAccAzureIntegrationDataSource", steps)
}
