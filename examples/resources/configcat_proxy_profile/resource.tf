variable "organization_id" {
  type = string
}

variable "product_id" {
  type = string
}

resource "configcat_proxy_profile" "my_proxy_profile" {
  organization_id   = var.organization_id
  name              = "Production Proxy"
  description       = "Proxy profile for the production environments"
  sdk_poll_interval = 60
  webhook_proxy_url = "https://configcat-proxy.example.com/hook"

  sdk_key_selection_rules = [
    {
      kind                          = "include"
      product_id_filter             = var.product_id
      environment_name_match_filter = "Production*"
    },
    {
      kind                     = "exclude"
      config_name_match_filter = "Legacy*"
    }
  ]
}

output "proxy_profile_key" {
  value = configcat_proxy_profile.my_proxy_profile.id
}
