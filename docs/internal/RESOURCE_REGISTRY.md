# Référentiel des ressources Terraform Numspot

> Ce document est **généré automatiquement** depuis [`docs/internal/resources-registry.yaml`](resources-registry.yaml).
> Ne pas éditer manuellement : exécuter `make generate-resource-registry`.

## Vue d'ensemble

Ce référentiel centralise, par catégorie de la console Numspot, les informations suivantes pour chaque ressource exposée par le provider Terraform :

- **Async create/delete** : indique si le provider effectue du *state polling* après l'appel API.
- **États possibles (polling)** : états `pending` → `target` surveillés par le provider.
- **Retry pattern** : fonction(s) de retry utilisées.
- **Timeout configurable** : présence d'un champ `timeouts` ou `timeout` dans le schéma Terraform.
- **Backend statuses** : statuts réels du backend Numspot (à compléter depuis les repos backend).

## Légende

- `Oui` : le provider attend que la ressource atteigne un état final.
- `Non` : pas de polling côté provider (opération considérée comme synchrone par le provider).
- `N/A` : opération non applicable ou non implémentée.

## Services Managés

| Ressource | Scope | Owner | Async create | Async delete | États provider (pending → target) | Retry pattern | Timeout configurable | Backend statuses | Notes |
|---|---|---|---|---|---|---|---|---|---|
| `numspot_kubernetes_cluster` | space | numspot-paas | Oui | Non | PENDING, CREATING, DELETING → RUNNING, FAILED | RetryReadUntilStatusStateValidWithTimeout | Oui | _à compléter_ | Seule ressource avec un timeout configurable via `timeouts.create`. |
| `numspot_kubernetes_nodepool` | space | numspot-paas | Non | Non | — | Appel direct + ParseHTTPError | Non | _à compléter_ | Aucun retry ni state polling actuellement. |
| `numspot_postgres_cluster` | space | numspot-paas | Oui | Non | PENDING, CREATING, DELETING → RUNNING, FAILED | RetryReadUntilStatusStateValid | Non | _à compléter_ |  |
| `numspot_registry` | space | numspot-paas | Oui | Non | PENDING, CREATING, DELETING, UPGRADING, REPAIRING → RUNNING, FAILED | RetryReadUntilStatusStateValid | Non | _à compléter_ | Harbor Container Registry. Read exposes a sensitive computed admin_password (dedicated /password endpoint, re-read on every refresh). Data source: numspot_registries (list). |
| `numspot_secret` | space | numspot-paas | Oui | Non | PENDING, CREATING, DELETING → RUNNING, FAILED | RetryReadUntilStatusStateValid | Non | _à compléter_ |  |
| `numspot_secret` | space | numspot-paas | Oui | Non | PENDING, CREATING, DELETING → RUNNING, FAILED | RetryReadUntilStatusStateValid | Non | _à compléter_ | Secret instance. Read exposes a sensitive computed admin_token returned ONCE by the API at creation and preserved in state (dedicated /token endpoint, never re-fetched on refresh; unavailable after import or state loss). No update endpoint: every attribute is ForceNew. Data source: numspot_secrets (list). |

---

## Notes complémentaires

- Le timeout par défaut des fonctions de retry est fixé à `5m` pour les opérations API et `15m` pour le polling d'état (`TfRequestStateRetryTimeout`).
- La majorité des suppressions utilisent `RetryDeleteUntilResourceAvailable`, qui est actuellement impacté par le bug B1 du plan de standardisation (codes de retry de création utilisés à la place de ceux de suppression).
- Voir également : [RETRY_ASYNC_STANDARDIZATION_PLAN.md](RETRY_ASYNC_STANDARDIZATION_PLAN.md).
