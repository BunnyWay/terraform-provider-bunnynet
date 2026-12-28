resource "bunnynet_account_apikey" "frontend-cache-purge" {
  name       = "Frontend Cache Purge"
  expiration = "2027-06-30"
  ips        = ["203.0.113.136/29"]

  permissions = [
    "pullzone.purge",
  ]

  pullzones = [
    bunnynet_pullzone.frontend.id,
  ]
}
