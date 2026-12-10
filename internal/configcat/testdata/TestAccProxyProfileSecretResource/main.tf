variable "organization_id" {
  type = string
}

variable "triggers" {
  type    = map(string)
  default = null
}

resource "configcat_proxy_profile" "test" {
  organization_id = var.organization_id
  name            = "Terraform proxy profile secret test"
}

resource "configcat_proxy_profile_secret" "test" {
  proxy_profile_id = configcat_proxy_profile.test.id
  triggers         = var.triggers
}
