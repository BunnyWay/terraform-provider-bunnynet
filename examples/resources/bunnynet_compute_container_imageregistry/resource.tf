resource "bunnynet_compute_container_imageregistry" "github" {
  registry = "GitHub"
  username = "my-github-username"
  token    = "ghp_abc1234d"
}

# Keeps the token out of the Terraform state (requires Terraform 1.11 or later).
variable "dockerhub_token" {
  type      = string
  ephemeral = true
}

resource "bunnynet_compute_container_imageregistry" "dockerhub" {
  registry = "DockerHub"
  username = "my-dockerhub-username"

  token_wo = var.dockerhub_token

  # Terraform cannot detect changes to token_wo: change this number to send a new token.
  token_wo_version = 1
}
