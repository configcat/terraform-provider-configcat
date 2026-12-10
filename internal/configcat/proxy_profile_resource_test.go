package configcat

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccProxyProfileResource(t *testing.T) {
	const organizationId = "08d86d63-26dc-4276-86d6-eae122660e51"
	const productId = "08d86d63-2721-4da6-8c06-584521d516bc"
	const configId = "08d86d63-2731-4b8b-823a-56ddda9da038"
	const environmentId = "08d86d63-272c-4355-8027-4b52787bc1bd"
	const testResourceName = "configcat_proxy_profile.test"

	updatedVariables := config.Variables{
		"organization_id":   config.StringVariable(organizationId),
		"name":              config.StringVariable("Terraform proxy profile updated"),
		"description":       config.StringVariable("Terraform proxy profile description"),
		"sdk_poll_interval": config.IntegerVariable(120),
		"webhook_proxy_url": config.StringVariable("https://proxy.example.com/hook"),
		"sdk_key_selection_rules": config.ListVariable(
			config.ObjectVariable(map[string]config.Variable{
				"kind":              config.StringVariable("include"),
				"product_id_filter": config.StringVariable(productId),
			}),
			config.ObjectVariable(map[string]config.Variable{
				"kind":                  config.StringVariable("exclude"),
				"config_id_filter":      config.StringVariable(configId),
				"environment_id_filter": config.StringVariable(environmentId),
			}),
			config.ObjectVariable(map[string]config.Variable{
				"kind":                          config.StringVariable("include"),
				"product_name_match_filter":     config.StringVariable("Terraform*"),
				"config_name_match_filter":      config.StringVariable("*"),
				"environment_name_match_filter": config.StringVariable("Prod*"),
			}),
		),
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationId),
					"name":            config.StringVariable("Terraform proxy profile"),
					"sdk_key_selection_rules": config.ListVariable(
						config.ObjectVariable(map[string]config.Variable{
							"kind": config.StringVariable("invalid"),
						}),
					),
				},
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id":   config.StringVariable(organizationId),
					"name":              config.StringVariable("Terraform proxy profile"),
					"sdk_poll_interval": config.IntegerVariable(10),
				},
				ExpectError: regexp.MustCompile(`value must be between 30 and 2147483647`),
			},
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationId),
					"name":            config.StringVariable("Terraform proxy profile"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(testResourceName, ID),
					resource.TestCheckResourceAttr(testResourceName, OrganizationId, organizationId),
					resource.TestCheckResourceAttr(testResourceName, Name, "Terraform proxy profile"),
					resource.TestCheckNoResourceAttr(testResourceName, Description),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkPollInterval, "60"),
					resource.TestCheckNoResourceAttr(testResourceName, ProxyProfileWebhookProxyUrl),
					resource.TestCheckNoResourceAttr(testResourceName, ProxyProfileWebhookSigningKey1),
					resource.TestCheckNoResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules),
				),
			},
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationId),
					"name":            config.StringVariable("Terraform proxy profile"),
				},
				ResourceName:      testResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigFile:      config.TestNameFile("main.tf"),
				ConfigVariables: updatedVariables,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(testResourceName, ID),
					resource.TestCheckResourceAttr(testResourceName, Name, "Terraform proxy profile updated"),
					resource.TestCheckResourceAttr(testResourceName, Description, "Terraform proxy profile description"),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkPollInterval, "120"),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileWebhookProxyUrl, "https://proxy.example.com/hook"),
					resource.TestCheckResourceAttrSet(testResourceName, ProxyProfileWebhookSigningKey1),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".#", "3"),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".0."+ProxyProfileSelectionRuleKind, "include"),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".0."+ProxyProfileSelectionRuleProductIdFilter, productId),
					resource.TestCheckNoResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".0."+ProxyProfileSelectionRuleConfigIdFilter),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".1."+ProxyProfileSelectionRuleKind, "exclude"),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".1."+ProxyProfileSelectionRuleConfigIdFilter, configId),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".1."+ProxyProfileSelectionRuleEnvironmentIdFilter, environmentId),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".2."+ProxyProfileSelectionRuleProductNameMatchFilter, "Terraform*"),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".2."+ProxyProfileSelectionRuleConfigNameMatchFilter, "*"),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".2."+ProxyProfileSelectionRuleEnvironmentNameMatchFilter, "Prod*"),
				),
			},
			{
				ConfigFile:      config.TestNameFile("main.tf"),
				ConfigVariables: updatedVariables,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ConfigFile:        config.TestNameFile("main.tf"),
				ConfigVariables:   updatedVariables,
				ResourceName:      testResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationId),
					"name":            config.StringVariable("Terraform proxy profile updated"),
					"description":     config.StringVariable("Terraform proxy profile description"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkPollInterval, "60"),
					resource.TestCheckNoResourceAttr(testResourceName, ProxyProfileWebhookProxyUrl),
					resource.TestCheckNoResourceAttr(testResourceName, ProxyProfileWebhookSigningKey1),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".#", "3"),
				),
			},
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id":         config.StringVariable(organizationId),
					"name":                    config.StringVariable("Terraform proxy profile updated"),
					"description":             config.StringVariable("Terraform proxy profile description"),
					"sdk_key_selection_rules": config.ListVariable(),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSdkKeySelectionRules+".#", "0"),
				),
			},
		},
	})
}
