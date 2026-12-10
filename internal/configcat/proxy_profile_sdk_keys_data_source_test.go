package configcat

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProxyProfileSdkKeysDataSource(t *testing.T) {
	const organizationId = "08d86d63-26dc-4276-86d6-eae122660e51"
	const configId = "08d86d63-2731-4b8b-823a-56ddda9da038"
	const environmentId = "08d86d63-272c-4355-8027-4b52787bc1bd"
	const testResourceName = "data.configcat_proxy_profile_sdk_keys.test"
	const listAttribute = ProxyProfileSdkKeys

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationId),
					"config_id":       config.StringVariable(configId),
					"environment_id":  config.StringVariable(environmentId),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(testResourceName, ID),
					resource.TestCheckResourceAttrPair(testResourceName, ProxyProfileId, "configcat_proxy_profile.test", ID),
					resource.TestCheckResourceAttr(testResourceName, listAttribute+".#", "1"),
					resource.TestCheckResourceAttr(testResourceName, listAttribute+".0."+ConfigId, configId),
					resource.TestCheckResourceAttr(testResourceName, listAttribute+".0."+EnvironmentId, environmentId),
					resource.TestCheckResourceAttrSet(testResourceName, listAttribute+".0."+ProxyProfileSdkKeySdkId),
					resource.TestCheckResourceAttr(testResourceName, listAttribute+".0."+ProxyProfilePrimarySdkKey, "Y23YCCEnpk2MBlhFIdUWvA/nJmlkmynTE-t3GUMoJjOAQ"),
					resource.TestCheckNoResourceAttr(testResourceName, listAttribute+".0."+ProxyProfileSecondarySdkKey),
				),
			},
			{
				ConfigFile: config.TestNameFile("main.tf"),
				ConfigVariables: config.Variables{
					"organization_id": config.StringVariable(organizationId),
					"config_id":       config.StringVariable(configId),
					"environment_id":  config.StringVariable("invalidguid"),
				},
				ExpectError: regexp.MustCompile(`value must be a valid GUID`),
			},
		},
	})
}
