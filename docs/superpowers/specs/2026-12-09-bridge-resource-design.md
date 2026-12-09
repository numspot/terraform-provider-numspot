# Design — Ressource `numspot_bridge` (API unifiée /bridges)

- **Ticket** : CLOS-2784 ([Terraform] Migrer les ressources compute/hybrid bridge vers l'API unifiée /bridges) — épic CLOS-3187 *Make Connectivity Great Again*
- **Date** : 2026-12-09
- **Statut** : proposition validée en discussion, en attente d'approbation finale

## Intent & pourquoi

Les endpoints `computeBridges` et `hybridBridges` sont `deprecated: true` dans l'API
publique ; leur retrait effectif est planifié (CLOS-3230, retrait groupé, prérequis
CLOS-3231 — deadline CRE). Le provider (v1.10.0) n'expose que les anciens endpoints :
sans migration, tout `numspot_compute_bridge` / `numspot_hybrid_bridge` casse au retrait,
et la suppression de la spec casserait la compilation du provider.

Objectif de ce ticket : ajouter la ressource **`numspot_bridge`** et la datasource
**`numspot_bridges`**, mappées sur l'API unifiée `/connectivity/spaces/{spaceId}/bridges`.
La dépréciation des anciennes ressources + guide de migration = release dédiée suivante.

## Goals / non-goals / anti-goals

- **Goals**
  - `numspot_bridge` (create/read/delete + import) et `numspot_bridges` (list), 100 % sur `/bridges`.
  - Schéma TF fidèle à l'API unifiée (blocs `left`/`right`, `routes` computed, `state` computed).
  - Scaffold drift-guarded autant que possible ; core `202-aware` écrit main et préservé.
  - Registre (resources-registry.yaml), docs, exemples, tests d'acceptance.
- **Non-goals**
  - Dépréciation (`DeprecationMessage`) des anciennes ressources — release suivante.
  - Suppression des anciens endpoints — côté API (CLOS-3230).
  - Backfill/import des bridges existants créés via les anciens endpoints : **ils ne
    remonteront pas obligatoirement dans `GET /bridges`** (confirmé 09/12) → le guide de
    migration dira « recréer », pas « importer ».
- **Anti-goals**
  - Modifier les utils partagés (`retry_utils.go`) pour le 202 — le core écrit main suffit ;
    ne pas risquer de changer le comportement des 27 autres ressources.

## Contraintes

- Chaîne d'outils pinnée (`tfplugingen-openapi @v0.3.0`, `tfplugingen-framework @v0.4.1`,
  `oapi-codegen @v2.5.1`) — ne pas bump.
- Snapshot OAS pinné = API de **prod**. `Bridge.state` (enum `pending-acceptance`,
  `active`, `failed`, `rejected`, `expired`, `deleted`) existe en **preprod** seulement
  (vérifié 09/12) ; absent de la prod ce jour. Le bump OAS + la release provider se font
  **après** la dispo du champ en prod ; le développement et les tests d'acceptance
  peuvent cibler la preprod (`WithHost`).
- Les états custom d'async sont portés par le core écrit main : le générateur préserve
  un `internal/core/bridge.go` existant (mécanisme `shouldGenerateCore`, déjà utilisé
  par `image`).

## Approches

| Approche | Verdict | Raison |
|---|---|---|
| **A. Scaffold + core écrit main** (choisie) | ✅ | Pipeline standard pour schema/resource/datasource ; seul le core (create 202 + polling state) est écrit main puis préservé par le générateur. Convention scaffold-first respectée. |
| B. Descripteur 100 % générée (`is_async` standard) | ❌ | Le template create déréférence `JSON201` — absent de `CreateBridgeResponse` (`JSON202 *Bridge`). Exigerait de toucher les utils partagés (anti-goal). |
| C. Ressource entièrement hand-written | ❌ | Contre la convention du repo (26/28 générées) ; perd les guards audit/drift. |

**Schéma** : blocs imbriqués `left`/`right` (fidèles à l'API, auto-mappés par le
type_mapper, précédents vm/bsu) — préféré à un aplatissement `left_id`/`left_type`/
`right_id`/`right_type` qui alourdirait les mapping_overrides sans gain (les `routes`
resteraient de toute façon nested).

## Design

### API visée (déjà dans le snapshot OAS, sauf `state` — attendu au bump)

```
POST   /connectivity/spaces/{spaceId}/bridges       → 202 (body: Bridge, header Location)
GET    /connectivity/spaces/{spaceId}/bridges       → 200 Bridges{items[]}   (datasource)
GET    /connectivity/spaces/{spaceId}/bridges/{id}  → 200 Bridge
DELETE /connectivity/spaces/{spaceId}/bridges/{id}  → 204
Bridge  = {id, left{id,type}, right{id,type}, routes[{gatewayId,ipRange}], state?}
Create  = {left, right}
```

### Schéma Terraform

```hcl
resource "numspot_bridge" "example" {
  left {
    id   = numspot_vpc.vpc.id          # vpc-xxxx ou uuid (managed service)
    type = "compute"                   # compute | managedservice
  }
  right {
    id   = numspot_managed_service.db.id
    type = "managedservice"
  }
  # computed : id, state, routes (set : gateway_id + ip_range)
}
```

- `left`/`right` : single nested, `required`, `RequiresReplace` (l'API n'a pas d'update
  ; un changement d'endpoint = recréation).
- `routes`, `state`, `id` : `computed`.
- Datasource `numspot_bridges` : list, items = le même schéma.

### Descripteur & core

```yaml
name: bridge
go_name: Bridge
singular: Bridge
plural: Bridges
scope: space
has_tags: false
is_async: true          # polling GET sur state
has_update: false
create_direct: false    # create → POST 202 → JSON202 → RetryRead
has_resource: true
has_datasource: true
scaffold_check: false   # core écrit main (create 202) ; le reste est généré
reason: "create 202 (JSON202) + readiness sur Bridge.state non exprimables par le template core standard"
computed_fields: [Routes, State]
spec_check: true
```

- `core/bridge.go` écrit main (préservé par le générateur) :
  - **Create** : `POST` (retry sur 409/429 via les codes standard) → parse
    `JSON202.Id` → `RetryReadUntilStateValid` avec
    `bridgePendingStates = ["pending-acceptance"]`, `bridgeTargetStates = ["active"]`
    (les états `failed`/`rejected`/`expired` ne sont ni pending ni target → erreur
    immédiate, sans timeout).
  - **Read / ReadList** : directs (comportement standard).
  - **Delete** : `RetryDeleteUntilResourceAvailable` (204, helper standard).
- `resource_bridge.go` / `datasource_bridges.go` : générés par le scaffold, TODO résiduels
  à vérifier ; `left`/`right`/`routes` auto-mappés (nested supporté).

### Workflow (steps ADDING_A_FEATURE)

1. `make scaffold-init RESOURCE_NAME=bridge` → éditer `descriptor.yaml` + `bridge_spec.yaml`
   (create POST /bridges, read GET /bridges/{id}, delete DELETE /bridges/{id}, datasource
   GET /bridges ; `ignores: [spaceId]`).
2. `make generate-spec` → `make generate-framework` → `make scaffold`.
3. Écrire `internal/core/bridge.go` (create 202 + états) ; résoudre les TODO résiduels.
4. `make fmt && go build ./... && make audit` + `make check-scaffold-drift` (spec_check).
5. Tests d'acceptance ciblant la preprod (`WithHost`) : create compute↔compute (parité
   CLOS-3255 livrée), compute↔managedservice, read, list, delete, import.
6. Registry : entrée `bridge` dans `docs/internal/resources-registry.yaml`
   (`owner_team: numspot-iaas`, async, polling states) + `make generate-resource-registry`.

### Séquencement release

1. **Immédiat (dev)** : backport chirurgical de `Bridge.state` dans le snapshot OAS
   (copie du schéma preprod, un seul champ) + `make sdk` — le polling sur `state`
   compile et se teste contre la preprod (`WithHost` / cassettes). Décision
   d'implémentation (09/12) : un `make bump-oas` depuis l'OAS preprod embarquerait
   28 paths / 82 schémas sans rapport et ferait dériver les spec_check existants ;
   `VERSION.md` reste pinné sur 2026-10-13, le prochain `make bump-oas` (prod,
   champ `state` disponible) réconcilie le snapshot.
2. **Cette MR** : `numspot_bridge` + `numspot_bridges` (mergeable dès vérifications vertes).
3. **Release provider** : uniquement quand `state` est en prod (sinon le polling
   attendrait un champ jamais renvoyé).
4. **Release suivante** : `DeprecationMessage` sur `numspot_compute_bridge` /
   `numspot_hybrid_bridge` (+ datasources) pointant vers `numspot_bridge` + guide de
   migration (« recréer, pas importer », datasource pour lister les bridges, teardown
   des anciens avant retrait CLOS-3230).

## Ce qui reste au builder

- Résoudre les éventuels TODO résiduels du scaffold (nested left/right sur le create body).
- Vérifier le comportement de `state` dans les items de datasource après bump OAS.
- Rédiger les exemples Terraform + la doc `docs/resources/bridge.md` et
  `docs/data-sources/bridges.md`.
