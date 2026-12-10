package configcat

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccProxyProfileSecretResource(t *testing.T) {
	const organizationId = "08d86d63-26dc-4276-86d6-eae122660e51"
	const testResourceName = "configcat_proxy_profile_secret.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationId),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(testResourceName, ID, "configcat_proxy_profile.test", ID),
					resource.TestCheckResourceAttrPair(testResourceName, ProxyProfileId, "configcat_proxy_profile.test", ID),
					resource.TestCheckResourceAttrSet(testResourceName, ProxyProfileSecret),
				),
			},
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationId),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationId),
					"triggers": config.MapVariable(map[string]config.Variable{
						"rotation": config.StringVariable("1"),
					}),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(testResourceName, plancheck.ResourceActionDestroyBeforeCreate),
						plancheck.ExpectResourceAction("configcat_proxy_profile.test", plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(testResourceName, ProxyProfileSecret),
					resource.TestCheckResourceAttr(testResourceName, ProxyProfileSecretTriggers+".rotation", "1"),
				),
			},
		},
	})
}
