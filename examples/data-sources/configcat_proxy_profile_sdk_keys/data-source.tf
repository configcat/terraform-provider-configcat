variable "proxy_profile_id" {
  type = string
}

data "configcat_proxy_profile_sdk_keys" "my_sdk_keys" {
  proxy_profile_id = var.proxy_profile_id
}

output "sdk_ids" {
  value = [for sdk_key in data.configcat_proxy_profile_sdk_keys.my_sdk_keys.sdk_keys : sdk_key.sdk_id]
}
