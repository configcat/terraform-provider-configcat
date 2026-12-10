package configcat

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccProxyProfileConfigEnvironmentResource(t *testing.T) {
	const organizationId = "08d86d63-26dc-4276-86d6-eae122660e51"
	const configId = "08d86d63-2731-4b8b-823a-56ddda9da038"
	const environment1Id = "08d86d63-272c-4355-8027-4b52787bc1bd"
	const environment2Id = "08d86d63-2726-47cd-8bfc-59608ecb91e2"
	const testResourceName = "configcat_proxy_profile_config_environment.test"
	const proxyProfileResourceName = "configcat_proxy_profile.test"
	const sdkKeysDataSourceName = "data.configcat_proxy_profile_sdk_keys.test"

	variables := func(environmentId string) config.Variables {
		return config.Variables{
			"organization_id": config.StringVariable(organizationId),
			"config_id":       config.StringVariable(configId),
			"environment_id":  config.StringVariable(environmentId),
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.TestNameFile("main.tf"),
				ConfigVariables: variables("invalidguid"),
				ExpectError:     regexp.MustCompile(`value must be a valid GUID`),
			},
			{
				ConfigFile:      config.TestNameFile("main.tf"),
				ConfigVariables: variables(environment1Id),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(testResourceName, ProxyProfileId, proxyProfileResourceName, ID),
					resource.TestCheckResourceAttr(testResourceName, ConfigId, configId),
					resource.TestCheckResourceAttr(testResourceName, EnvironmentId, environment1Id),
					resource.TestMatchResourceAttr(testResourceName, ID, regexp.MustCompile("^[0-9a-f-]{36}:"+configId+":"+environment1Id+"$")),
					resource.TestCheckResourceAttr(sdkKeysDataSourceName, ProxyProfileSdkKeys+".#", "1"),
					resource.TestCheckResourceAttr(sdkKeysDataSourceName, ProxyProfileSdkKeys+".0."+ConfigId, configId),
					resource.TestCheckResourceAttr(sdkKeysDataSourceName, ProxyProfileSdkKeys+".0."+EnvironmentId, environment1Id),
				),
			},
			{
				ConfigFile:      config.TestNameFile("main.tf"),
				ConfigVariables: variables(environment1Id),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ConfigFile:        config.TestNameFile("main.tf"),
				ConfigVariables:   variables(environment1Id),
				ResourceName:      testResourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ConfigFile:      config.TestNameFile("main.tf"),
				ConfigVariables: variables(environment2Id),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(testResourceName, plancheck.ResourceActionDestroyBeforeCreate),
						plancheck.ExpectResourceAction(proxyProfileResourceName, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(testResourceName, EnvironmentId, environment2Id),
					resource.TestCheckResourceAttr(sdkKeysDataSourceName, ProxyProfileSdkKeys+".#", "1"),
					resource.TestCheckResourceAttr(sdkKeysDataSourceName, ProxyProfileSdkKeys+".0."+EnvironmentId, environment2Id),
				),
			},
		},
	})
}
