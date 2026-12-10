variable "proxy_profile_id" {
  type = string
}

resource "configcat_proxy_profile_secret" "my_proxy_profile_secret" {
  proxy_profile_id = var.proxy_profile_id

  # Change this value to generate a new secret.
  triggers = {
    rotation = "2026-12"
  }
}

output "proxy_profile_secret" {
  value     = configcat_proxy_profile_secret.my_proxy_profile_secret.secret
  sensitive = true
}
