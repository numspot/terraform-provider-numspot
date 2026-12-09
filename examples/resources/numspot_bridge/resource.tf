resource "numspot_vpc" "vpc-left" {
  ip_range = "10.101.1.0/24"
}

resource "numspot_vpc" "vpc-right" {
  ip_range = "10.101.2.0/24"
}

resource "numspot_bridge" "bridge" {
  left = {
    id   = numspot_vpc.vpc-left.id
    type = "compute"
  }
  right = {
    id   = numspot_vpc.vpc-right.id
    type = "compute"
  }
}
