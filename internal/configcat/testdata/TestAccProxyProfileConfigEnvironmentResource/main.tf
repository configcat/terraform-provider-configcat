variable "organization_id" {
  type = string
}

variable "config_id" {
  type = string
}

variable "environment_id" {
  type = string
}

resource "configcat_proxy_profile" "test" {
  organization_id = var.organization_id
  name            = "Terraform proxy profile config environment test"
}

resource "configcat_proxy_profile_config_environment" "test" {
  proxy_profile_id = configcat_proxy_profile.test.id
  config_id        = var.config_id
  environment_id   = var.environment_id
}

data "configcat_proxy_profile_sdk_keys" "test" {
  proxy_profile_id = configcat_proxy_profile.test.id
  depends_on       = [configcat_proxy_profile_config_environment.test]
}
