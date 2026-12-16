resource "numspot_secret" "secret" {
  name       = "terraform-secret"
  visibility = "EXTERNAL"
}

# The secret instance's endpoint is exposed through the "host" attribute and
# administered with the "admin_token" attribute. IMPORTANT: admin_token is
# returned ONCE by the API at creation and preserved only in Terraform state;
# it cannot be re-read afterwards, so it is unavailable after import or state
# loss. Replacing the instance is the only way to obtain a new token.
# Note: if Numspot IAM later denies read access to the instance (HTTP 403),
# Terraform treats the instance as deleted and removes it from state; since
# admin_token cannot be re-read, restoring access requires replacing the
# instance.
# Note: a failed create (e.g. an error while reading the one-time admin_token)
# may leave the underlying instance running and unadopted by Terraform —
# delete it manually before re-applying.
# Note: changing "name" or "visibility" replaces the instance (a new admin_token
# is generated). An INTERNAL secret instance is not exposed publicly.
# Reachability requirements (e.g. from on-premises networks) depend on the space
# network configuration — see the Numspot documentation.
