resource "numspot_secret" "secret" {
  name       = "terraform-secret"
  visibility = "EXTERNAL"
}

data "numspot_secrets" "secrets" {
  depends_on = [numspot_secret.secret]
}
