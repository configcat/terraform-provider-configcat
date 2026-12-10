variable "organization_id" {
  type = string
}

variable "name" {
  type = string
}

variable "description" {
  type    = string
  default = null
}

variable "sdk_poll_interval" {
  type    = number
  default = null
}

variable "webhook_proxy_url" {
  type    = string
  default = null
}

variable "sdk_key_selection_rules" {
  type = list(object({
    kind                          = string
    product_id_filter             = optional(string)
    config_id_filter              = optional(string)
    environment_id_filter         = optional(string)
    product_name_match_filter     = optional(string)
    config_name_match_filter      = optional(string)
    environment_name_match_filter = optional(string)
  }))
  default = null
}

resource "configcat_proxy_profile" "test" {
  organization_id         = var.organization_id
  name                    = var.name
  description             = var.description
  sdk_poll_interval       = var.sdk_poll_interval
  webhook_proxy_url       = var.webhook_proxy_url
  sdk_key_selection_rules = var.sdk_key_selection_rules
}
