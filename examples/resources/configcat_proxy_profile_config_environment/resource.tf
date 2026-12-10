variable "proxy_profile_id" {
  type = string
}

variable "config_id" {
  type = string
}

variable "environment_id" {
  type = string
}

resource "configcat_proxy_profile_config_environment" "my_proxy_profile_config_environment" {
  proxy_profile_id = var.proxy_profile_id
  config_id        = var.config_id
  environment_id   = var.environment_id
}
