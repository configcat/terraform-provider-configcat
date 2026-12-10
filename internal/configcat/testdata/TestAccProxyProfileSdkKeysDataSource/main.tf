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
  name            = "Terraform proxy profile sdk keys test"

  sdk_key_selection_rules = [
    {
      kind                  = "include"
      config_id_filter      = var.config_id
      environment_id_filter = var.environment_id
    }
  ]
}

data "configcat_proxy_profile_sdk_keys" "test" {
  proxy_profile_id = configcat_proxy_profile.test.id
}

output "sdk_keys" {
  value     = data.configcat_proxy_profile_sdk_keys.test.sdk_keys
  sensitive = true
}
