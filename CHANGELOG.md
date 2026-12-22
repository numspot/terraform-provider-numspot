# Changelog

## [2.0.1](https://github.com/numspot/terraform-provider-numspot/compare/v2.0.0...v2.0.1) (2026-12-22)


### Bug Fixes

* derive S3 signing region from object storage endpoint ([36fb9e1](https://github.com/numspot/terraform-provider-numspot/commit/36fb9e13cc8f5e29c59fecb77ff970c75297205a))
* derive S3 signing region from object storage endpoint ([cfb2f05](https://github.com/numspot/terraform-provider-numspot/commit/cfb2f055d0ffe799d3b63a9d02e18f344e735f5d))

## [2.0.0](https://github.com/numspot/terraform-provider-numspot/compare/v1.11.0...v2.0.0) (2026-12-17)


### ⚠ BREAKING CHANGES

* all compute (vm, volume, snapshot, image, flexible_gpu, nic, keypair, public_ip, server_certificate, load_balancer, security_group, security_group_rule, subnet, tags, vpc, openshift_cluster) and connectivity (vpn_connection, client_gateway, virtual_gateway, internet_gateway, nat_gateway, route_table, dhcp_options, compute_bridge, hybrid_bridge) resources and data sources are removed. The Go module path gains a /v2 suffix. These resources remain available in the v1.x provider line (branch release/1.x).
* **sdk:** registry version no longer accepts 2.13 (the API dropped it); the schema now validates OneOf [2.14]. version is a required attribute, so existing configs pinning version = "2.13" fail plan-time validation immediately and must switch to "2.14" (in-place update). Legacy 2.13 registries still refresh fine once the config targets 2.14. Acc tests, examples and cassettes updated to the supported versions (registry 2.14, kubernetes 1.34).

### Features

* add numspot_secret resource and numspot_secrets data source ([d64e5d7](https://github.com/numspot/terraform-provider-numspot/commit/d64e5d7fe0912ea4d203bcec1701d8de5924f588))
* add numspot_secret resource and numspot_secrets data source ([58e9190](https://github.com/numspot/terraform-provider-numspot/commit/58e91902bdfd164338774dc4302b2846e21919ea))
* **kubernetes:** add taints to node pools ([181676d](https://github.com/numspot/terraform-provider-numspot/commit/181676d3fdb76e94070e71f4d47618eaaeb16a5a))
* **kubernetes:** add taints to node pools ([f57bcd2](https://github.com/numspot/terraform-provider-numspot/commit/f57bcd2cf1e7a0ac5af860e668d19da4928ae4c6))
* **kubernetes:** stop offering kubernetes 1.34 for cluster creation ([ffd3ea3](https://github.com/numspot/terraform-provider-numspot/commit/ffd3ea39b6d98742d883fd5f7d96fbd9f2ac8714))
* **kubernetes:** stop offering kubernetes 1.34 for cluster creation ([1d8da7d](https://github.com/numspot/terraform-provider-numspot/commit/1d8da7de5a0130d809d5f771a2964f150fddb915))
* remove compute and connectivity resources and bump module to /v2 ([80f5dc6](https://github.com/numspot/terraform-provider-numspot/commit/80f5dc6ce96e5651a40b361fa805bbf86d91a69c))


### Bug Fixes

* **kubernetes:** address node pool taints review ([2457edc](https://github.com/numspot/terraform-provider-numspot/commit/2457edcc74f4bc06606afbfffe57069f2020c365))
* nodepool taints cassettes ([1ba2a78](https://github.com/numspot/terraform-provider-numspot/commit/1ba2a787c1b53f5c13939058f48c37b9702a10b5))
* **scaffold:** set import attributes individually for parent-key resources ([2c744c7](https://github.com/numspot/terraform-provider-numspot/commit/2c744c78554102f133d34f4271c2f5dd23128086))


### Miscellaneous Chores

* **sdk:** refresh pinned public OAS snapshot to 2026-12-11 ([c24069c](https://github.com/numspot/terraform-provider-numspot/commit/c24069ceb4bef4ac49c41c16e60f29847fac23a5))
* **sdk:** refresh pinned public OAS snapshot to 2026-12-11 ([83896c3](https://github.com/numspot/terraform-provider-numspot/commit/83896c3837bc3a871e149a3cb751ed04fe318acc))
* **tooling:** pin tfplugindocs provider name and bump golangci-lint to v2.15.0 ([6d60976](https://github.com/numspot/terraform-provider-numspot/commit/6d609769cef40c83aef90f8ce1d7cb96bd23baff))

## [1.11.0](https://github.com/numspot/terraform-provider-numspot/compare/v1.10.0...v1.11.0) (2026-12-14)


### Features

* add numspot_registry resource and numspot_registries data source ([03e2e67](https://github.com/numspot/terraform-provider-numspot/commit/03e2e679c369422d491cab9193962aab2fda2a44))
* add numspot_registry resource and numspot_registries data source ([ce475f5](https://github.com/numspot/terraform-provider-numspot/commit/ce475f51104591ca7929cf03dc1c459971cdc720))


### Bug Fixes

* **deps:** bump Go toolchain to 1.27.5 and x/net to v0.64.0 ([f96478d](https://github.com/numspot/terraform-provider-numspot/commit/f96478dde0a9c9688a86e71bcc9a60f45d7adb45))
* **deps:** bump Go toolchain to 1.27.5 and x/net to v0.64.0 ([0431668](https://github.com/numspot/terraform-provider-numspot/commit/043166883d1c13268137766c1f84937719a66cca))

## [1.10.0](https://github.com/numspot/terraform-provider-numspot/compare/v1.9.2...v1.10.0) (2026-11-16)


### Features

* release ([dc918a0](https://github.com/numspot/terraform-provider-numspot/commit/dc918a0489f1295952a9efa37ae8ca9880d7f51b))

## [1.9.2](https://github.com/numspot/terraform-provider-numspot/compare/v1.9.1...v1.9.2) (2026-11-16)


### Bug Fixes

* unblock plan on gone resources & nil-pointer crash on refused cr… ([8262234](https://github.com/numspot/terraform-provider-numspot/commit/8262234ef025f3e84da338ee591a4fb90e8ccb13))
* unblock plan on gone resources & nil-pointer crash on refused create ([090e1fb](https://github.com/numspot/terraform-provider-numspot/commit/090e1fb97dd1713e2b68326ee489c269fb3989fb))

## [1.9.1](https://github.com/numspot/terraform-provider-numspot/compare/v1.9.0...v1.9.1) (2026-11-05)


### Bug Fixes

* lint ([640656f](https://github.com/numspot/terraform-provider-numspot/commit/640656f86e0ef3f3485dcba85e5b6934241d13ba))
* resolve golangci-lint v2.15 findings ([2ab980f](https://github.com/numspot/terraform-provider-numspot/commit/2ab980f2adcdcc9d63d861946edd114c605d60a9))


### Miscellaneous Chores

* bump deps ([8637b60](https://github.com/numspot/terraform-provider-numspot/commit/8637b60d5c3f6ff14379a909a99d3e92d0f0adb6))
* initial public release ([ae0d1b8](https://github.com/numspot/terraform-provider-numspot/commit/ae0d1b807ffbaacf9657c1593c1178b6772df590))
