resource "numspot_registry" "registry" {
  name       = "terraform-registry"
  version    = "2.14"
  visibility = "EXTERNAL"
}

# The registry's Docker endpoint is exposed through the "host" attribute.
# The administrator username is "admin" (default Harbor administrator user):
# echo "<admin_password>" | docker login "$(numspot_registry.registry.host)" -u admin --password-stdin
# Note: an INTERNAL registry is only reachable from inside the space (a
# connectivity bridge is required to reach it from on-premises networks).
