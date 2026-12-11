resource "numspot_registry" "registry" {
  name       = "terraform-registry"
  version    = "2.14"
  visibility = "EXTERNAL"
}

data "numspot_registries" "registries" {
  depends_on = [numspot_registry.registry]
}
