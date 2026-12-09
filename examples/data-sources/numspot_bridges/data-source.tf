resource "numspot_vpc" "vpc_source" {
  ip_range = "10.101.1.0/24"
  tags = [{
    key   = "name"
    value = "vpc a"
  }]
}

resource "numspot_vpc" "vpc_dest" {
  ip_range = "10.101.2.0/24"
  tags = [{
    key   = "name"
    value = "vpc b"
  }]
}

resource "numspot_bridge" "bridge" {
  left = {
    id   = numspot_vpc.vpc_source.id
    type = "compute"
  }
  right = {
    id   = numspot_vpc.vpc_dest.id
    type = "compute"
  }
}

data "numspot_bridges" "datasource-bridge" {
  depends_on = [numspot_bridge.bridge]
}
