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

      exclude_management_group_ids = ["mg-1-sandbox"]
      exclude_subscription_ids     = ["33333333-3333-3333-3333-333333333333"]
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
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.exclude_management_group_ids.0", "mg-1-sandbox"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.exclude_subscription_ids.0", "33333333-3333-3333-3333-333333333333"),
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

      exclude_management_group_ids = ["mg-1-sandbox", "mg-2-sandbox"]
      exclude_subscription_ids     = ["33333333-3333-3333-3333-333333333333"]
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
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.exclude_management_group_ids.#", "2"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.exclude_subscription_ids.#", "1"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.security_contexts.0.extra_roles.#", "2"),
			),
		},
		// Remove optional values, which must clear them
		{
			Config: `
resource "stacklet_azure_integration" "test" {
  key = "{{.Prefix}}-azure-integration"
  customer_config_input = {
    infrastructure = {
      resource_location = "westus"
    }
    tenant = {
      id               = "11111111-1111-1111-1111-111111111111"
      subscription_ids = ["22222222-2222-2222-2222-222222222222"]
    }
    cost_sources = [
      {
        storage_account_id = "/subscriptions/22222222-2222-2222-2222-222222222222/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/costexports"
        container          = "exports"
        path               = "/monthly"
      }
    ]
    security_contexts = [
      {
        name = "custom-ctx"
      }
    ]
  }
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.infrastructure.resource_prefix", ""),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.management_group_ids.#", "0"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.subscription_ids.#", "1"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.exclude_management_group_ids.#", "0"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.tenant.exclude_subscription_ids.#", "0"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.cost_sources.#", "1"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "customer_config.security_contexts.0.extra_roles.#", "0"),
			),
		},
		// Set access_config_blob_input, as output by the Terraform module
		{
			Config: `
locals {
  tenant_id       = "11111111-1111-1111-1111-111111111111"
  subscription_id = "22222222-2222-2222-2222-222222222222"
  storage_account = "/subscriptions/22222222-2222-2222-2222-222222222222/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/costexports"
}

resource "stacklet_azure_integration" "test" {
  key = "{{.Prefix}}-azure-integration"
  customer_config_input = {
    infrastructure = {
      resource_location = "westus"
      resource_prefix   = "stacklet"
    }
    tenant = {
      id                   = local.tenant_id
      management_group_ids = ["mg-1", "mg-2"]
      subscription_ids     = [local.subscription_id]

      exclude_management_group_ids = ["mg-1-sandbox"]
      exclude_subscription_ids     = ["33333333-3333-3333-3333-333333333333"]
    }
    cost_sources = [
      {
        storage_account_id = local.storage_account
        container          = "exports"
        path               = "/monthly"
      },
      {
        storage_account_id = local.storage_account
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
  access_config_blob_input = base64encode(jsonencode({
    infrastructure = {
      tenantId       = local.tenant_id
      subscriptionId = local.subscription_id
      resourceGroup  = "stacklet-rg"
      location       = "westus"
      wif = {
        issuerUrl = "https://issuer.example.com"
        principals = {
          readOnly  = "33333333-3333-3333-3333-333333333333"
          costQuery = "44444444-4444-4444-4444-444444444444"
        }
      }
      baselineRoles = ["Reader"]
    }
    tenant = {
      id     = local.tenant_id
      domain = "example.onmicrosoft.com"
      managementGroups = [
        { id = "mg-1", name = "Management group 1" },
        { id = "mg-2", name = "Management group 2" },
      ]
      subscriptions = [
        { id = local.subscription_id, name = "Subscription" },
      ]
      excludedManagementGroups = [
        { id = "mg-1-sandbox", name = "Sandbox" },
      ]
      excludedSubscriptions = [
        { id = "33333333-3333-3333-3333-333333333333", name = "Scratch" },
      ]
    }
    costSources = [
      {
        storageAccountId = local.storage_account
        container        = "exports"
        path             = "/monthly"
        containerUrl     = "https://costexports.blob.core.windows.net/exports"
      },
      {
        storageAccountId = local.storage_account
        container        = "raw"
        path             = ""
        containerUrl     = "https://costexports.blob.core.windows.net/raw"
      },
    ]
    events = {
      tenantId  = local.tenant_id
      issuerUrl = "https://events.example.com"
      audience  = "api://events"
      identity = {
        clientId    = "55555555-5555-5555-5555-555555555555"
        principalId = "66666666-6666-6666-6666-666666666666"
      }
    }
    securityContexts = [
      {
        name       = "custom-ctx"
        extraRoles = ["Reader", "Contributor"]
        principal  = "77777777-7777-7777-7777-777777777777"
      },
    ]
    roundtripDigest = "test-digest"
  }))
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.roundtrip_digest", "test-digest"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.infrastructure.resource_group", "stacklet-rg"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.infrastructure.wif.issuer_url", "https://issuer.example.com"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.infrastructure.wif.principals.read_only", "33333333-3333-3333-3333-333333333333"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.infrastructure.wif.principals.cost_query", "44444444-4444-4444-4444-444444444444"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.tenant.domain", "example.onmicrosoft.com"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.tenant.management_groups.#", "2"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.tenant.subscriptions.0.name", "Subscription"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.tenant.excluded_management_groups.0.name", "Sandbox"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.tenant.excluded_subscriptions.0.id", "33333333-3333-3333-3333-333333333333"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.cost_sources.#", "2"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.cost_sources.1.container_url", "https://costexports.blob.core.windows.net/raw"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.events.identity.principal_id", "66666666-6666-6666-6666-666666666666"),
				resource.TestCheckResourceAttr("stacklet_azure_integration.test", "access_config.security_contexts.0.principal", "77777777-7777-7777-7777-777777777777"),
			),
		},
	}
	runRecordedAccTest(t, "TestAccAzureIntegrationResource", steps)
}
