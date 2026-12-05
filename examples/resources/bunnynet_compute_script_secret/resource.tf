resource "bunnynet_compute_script_secret" "APP_SECRET" {
  script = bunnynet_compute_script.test.id
  name   = "APP_ENV"
  value  = ""
}

# Keeps the value out of the Terraform state (requires Terraform 1.11 or later).
variable "app_token" {
  type      = string
  ephemeral = true
}

resource "bunnynet_compute_script_secret" "APP_TOKEN" {
  script = bunnynet_compute_script.test.id
  name   = "APP_TOKEN"

  value_wo = var.app_token

  # Terraform cannot detect changes to value_wo: change this number to send a new value.
  value_wo_version = 1
}
