# Migration guide — from `numspot_compute_bridge` / `numspot_hybrid_bridge` to `numspot_bridge`

The `computeBridges` and `hybridBridges` API endpoints are **deprecated** and will be
removed (see CLOS-3230). The provider replaces the four deprecated Terraform surfaces
with the unified **`numspot_bridge`** resource and **`numspot_bridges`** data source,
backed by the `/connectivity/spaces/{spaceId}/bridges` API.

As of provider release v1.12.0:

- `numspot_compute_bridge` and `numspot_hybrid_bridge` (and their data sources) are
  **deprecated**: Terraform emits a warning at plan time. They keep working until the
  API endpoints are removed.
- New configurations must use `numspot_bridge`.

## TL;DR

- **Recreate, do not import**: bridges created through the deprecated endpoints do not
  reliably surface on `GET /bridges`, so `terraform import` of an old bridge into
  `numspot_bridge` is not possible. Plan a short maintenance window per bridge:
  create the `numspot_bridge`, then remove the deprecated resource from your
  configuration (which destroys the old bridge).
- The bridge endpoints (`left`/`right`) are immutable: any change recreates the bridge.

## Mapping old attributes to `left` / `right`

`numspot_bridge` models the two endpoints of the bridge as `left` and `right` objects,
each with an `id` and a `type` (`compute` or `managedservice`).

### From `numspot_compute_bridge` (VPC ↔ VPC)

| `numspot_compute_bridge` | `numspot_bridge` |
|---|---|
| `source_vpc_id` | `left { id = ..., type = "compute" }` |
| `destination_vpc_id` | `right { id = ..., type = "compute" }` |
| `gateway_id`, `source_ip_range`, `destination_ip_range` (computed) | `routes` (computed set of `{gateway_id, ip_range}`) |

```terraform
# Before
resource "numspot_compute_bridge" "peering" {
  source_vpc_id      = numspot_vpc.a.id
  destination_vpc_id = numspot_vpc.b.id
}

# After
resource "numspot_bridge" "peering" {
  left = {
    id   = numspot_vpc.a.id
    type = "compute"
  }
  right = {
    id   = numspot_vpc.b.id
    type = "compute"
  }
}
```

### From `numspot_hybrid_bridge` (managed service ↔ VPC)

| `numspot_hybrid_bridge` | `numspot_bridge` |
|---|---|
| `managed_service_id` | `left { id = <space id>, type = "managedservice" }` |
| `vpc_id` | `right { id = <vpc id>, type = "compute" }` |
| `route` (computed) | `routes` (computed set) |

> **Important — `type = "managedservice"`**: the managed-service endpoint of a bridge
> is **the space itself**. The `id` to provide is your **`space_id`** (the same UUID as
> the provider's `space_id`), **not** the identifier of a managed service instance
> (PostgreSQL cluster, etc.). This mirrors the API contract: a bridge links a compute
> VPC to the managed-services platform of the space.

```terraform
# Before
resource "numspot_hybrid_bridge" "hybrid" {
  managed_service_id = var.managed_service_id # deprecated semantics
  vpc_id             = numspot_vpc.db.id
}

# After
resource "numspot_bridge" "hybrid" {
  left = {
    id   = var.space_id # the space IS the managed-service endpoint
    type = "managedservice"
  }
  right = {
    id   = numspot_vpc.db.id
    type = "compute"
  }
}
```

## Step-by-step migration

1. **Add** the `numspot_bridge` resource alongside the deprecated one (both can coexist
   during the transition).
2. **Wait** for the new bridge to reach `state = "active"` (the create is asynchronous;
   Terraform waits for it).
3. **Switch** your references (routes, security rules…) to the new bridge if needed.
4. **Remove** the deprecated resource block from your configuration and run
   `terraform apply`: this destroys the old bridge.
5. Never keep both bridges for the same pair of endpoints longer than necessary: each
   bridge programs routes on the involved gateways.

## Data source

`data "numspot_compute_bridges"` / `data "numspot_hybrid_bridges"` become
`data "numspot_bridges"`, whose `items` expose `left`, `right`, `routes` and `state`
with the same semantics as the resource.

## Timeline

- The deprecated endpoints are scheduled for removal (CLOS-3230, deadline tracked in
  CLOS-3231 with the CRE). After removal, the deprecated resources fail at apply time.
- Migrate before that date; the provider warning is your reminder.
