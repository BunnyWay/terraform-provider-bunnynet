resource "bunnynet_pullzone_hostname" "bunnynet" {
  pullzone  = bunnynet_pullzone.example.id
  name      = "my-pullzone.b-cdn.net"
  force_ssl = false
}

resource "bunnynet_pullzone_hostname" "custom" {
  pullzone    = bunnynet_pullzone.example.id
  name        = "cdn.example.com"
  tls_enabled = true
  force_ssl   = true

  # Uploads a custom certificate. To use a managed certificate (Let's Encrypt), omit both attributes.
  certificate     = file("cdn.example.com.cert")
  certificate_key = file("cdn.example.com.key")
}

# Keeps the certificate key out of the Terraform state (requires Terraform 1.11 or later).
variable "certificate_key" {
  type      = string
  ephemeral = true
}

resource "bunnynet_pullzone_hostname" "custom_write_only" {
  pullzone    = bunnynet_pullzone.example.id
  name        = "static.example.com"
  tls_enabled = true
  force_ssl   = true

  certificate        = file("static.example.com.cert")
  certificate_key_wo = var.certificate_key

  # Terraform cannot detect changes to certificate_key_wo: change this number to upload the certificate again.
  certificate_key_wo_version = 1
}
