# Proxy Profile Config Environments can be imported using a combined ProxyProfileId:ConfigId:EnvironmentId ID.
# Get the ProxyProfileId using e.g. the [List Proxy Profiles API](https://api.configcat.com/docs/#tag/Proxy-Profiles/operation/get-proxy-profiles).
# Get the ConfigId using e.g. the [List Configs API](https://api.configcat.com/docs/#tag/Configs/operation/get-configs).
# Get the EnvironmentId using e.g. the [List Environments API](https://api.configcat.com/docs/#tag/Environments/operation/get-environments).

terraform import configcat_proxy_profile_config_environment.example 08dd1234-1234-1234-1234-123456789abc:08d86d63-2731-4b8b-823a-56ddda9da038:08d86d63-272c-4355-8027-4b52787bc1bd
