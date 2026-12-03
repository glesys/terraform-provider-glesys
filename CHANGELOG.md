# Change Log
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/)
and this project adheres to [Semantic Versioning](http://semver.org/).
## Unreleased
### Added
- `glesys_database_engines` - Implement datasource for the database engines and versions that can be used to create a database.
### Changed
- Update glesys-go to v8.7.0
- `glesys_server` - Without `template`, new servers now use the `debian-stable` template instead of `Debian 11 (Bullseye)`.
- `glesys_database` - Example pins `engineversion` and checks it against `glesys_database_engines`.

## 0.19.0 - 2026-11-04
### Added
- `glesys_blockstorage` - Implement BlockStorage resource.
### Changed
- Bump glesys-go dependency
- glesys_server - Bandwidth updates are now handled on glesys_networkadapter instead.

## 0.18.0 - 2026-09-03
### Added
- `glesys_loadbalancer` - Add import functions for lb/lb_frontend/lb_backend.
### Changed
- `glesys_loadbalancer_backend` - fix read of multible backends on one Loadbalancer.
- `glesys_loadbalancer` - Fix error messages when creating/editing lb and frontend / backend resources.
- `glesys_loadbalancer` - update docs with import examples.
- `glesys_networkadapter` - ForceNew on serverid change.

## 0.17.0 - 2026-07-06
### Added
- Implement datasource `glesys_ip`
### Changed
- glesys_server attribute `keepip` to control whether to keep or release IP from project on server delete.
- glesys_networkadapter Wait for server to be unlocked before creating new adapters
- glesys_server Make the root and user password values sensitive.

## 0.16.1 - 2026-02-26
### Added
### Changed
- `glesys_objectstorage_instance` and `glesys_objectstorage_credential` `secretkey` marked as sensitive
- Chore: bump dependencies and github actions

## 0.16.0 - 2025-11-18
### Added
- `glesys_server` New primary_networkadapter_network attribute
- `glesys_network` acctest
- `glesys_server` acctest with primary_networkadapter_network on vlan
### Changed
- Make users password optional in `glesys_server`
- `glesys_server` refresh state on Update

## [0.15.0] - 2025-10-03
### Added
- `glesys_database` resource added.
### Changed
- Bump various dependencies
- Fix `bandwidth` attribute update in `glesys_server`

## [0.14.2] - 2025-02-06
### Added
### Changed
- Bump dependencies

## [0.14.1] - 2024-12-12
### Added
### Changed
- Bump dependency x/crypto

## [0.14.0] - 2024-11-06
### Added
### Changed
- Support for KVM backups_schedules in `glesys_server`

## [0.13.0] - 2024-10-02
### Added
### Changed
- `glesys_server_disk` - Added `Type` attribute.

## [0.12.0] - 2024-09-23
### Added
- `glesys_privatenetwork` - Manage PrivateNetwork resources.
- `glesys_privatenetwork_segment` - Manage PrivateNetwork segments.

### Changed
- `glesys_networkadapter` - Added Importer function.
- `glesys_server` - `networkadapter` attribute listing attached NICS.

## [0.11.3] - 2024-06-10
### Changed
- Fix goreleaser config

## [0.11.2] - 2024-06-10
### Changed
- Bump dependencies

## [0.11.1] - 2024-03-08
### Changed
- Fix possible race condition when creating multiple `glesys_ip` resources.
- Remove OpenVZ examples
- Bump github.com/hashicorp/terraform-plugin-sdk/v2 from 2.32.0 to 2.33.0
- Bump go version in tests

## [0.11.0] - 2024-01-24
### Added
- Resource `glesys_server_disk` for managing extra disks in the VMware platform.

### Changed
- Update glesys-go to v8.1.0
- Add 'extra_disks' attribute to `glesys_server`

## [0.10.3] - 2024-01-09
### Changed
- Update dependencies with high vulnerability rating
- Update terraform-plugin-sdk/v2 dependency

## [0.10.2] - 2023-12-19
### Changed
- Update github actions dependencies
- Update golang.org/x/crypto dependencies

## [0.10.1] - 2023-11-23
### Changed
- Updated the minimum go version to 1.20

## [0.10.0] - 2023-11-23
### Changed
- Update docs for network resources.
- Update docs for networkadapter resources.
- `glesys_emailaccount` API no longer accept user defined passwords.
- `glesys_loadbalancer_target` requires `targetip` attribute.
- Fix links to API documentation (@stemid)
- Bump glesys-go to v8

### Added
- Add `glesys_emailalias`
- Add docs for `glesys_objectstorage_*`
- Add docs for `glesys_ip`

## [0.9.0] - 2023-05-03
### Changed
- Update context in API calls.
- Handle error when deleting an already deleted DNSDomain Record.
- Update tests to use Go 1.20.
- Various dependency updates.
- Fixed issue when using UUID templates in KVM.
- Fixed issue with missing DNS Records not being recreated. (#126)

### Added
- Implemented `datasource_glesys_network`.

## [0.8.0] - 2022-11-01
### Changed
- Update workflow releaser to use goreleaser-action v3.2.0
- Change `glesys_server` `cloudconfigparams` type to TypeMap.
- Update glesys-go to v6.1.0

### Added
- `api_endpoint` provider configuration variable for setting base URL for the
  API requests.

## [0.7.1] - 2022-10-26
### Added
- Additional linters
### Changed
- Update resources with `CreateContext/ReadContext/UpdateContext/DeleteContext`
  to support request cancellation and warning diagnostics.
- Fixing linter errors
## [0.7.0] - 2022-10-20
### Added
- Implement DataSource for `glesys_dnsdomain`
### Changed
- Bump dependencies (#80)

## [0.6.0] - 2022-10-06
### Added
- Implement `glesys_emailaccount` @norrland (#75)
### Changed
- Loadbalancer deprecate `blacklist` @norrland (#73)
- Support import in `glesys_server` @norrland (#66)
- Support `cloudconfig` and `cloudconfigparams` in `glesys_server`
- Update glesys-go to v5

## [0.5.0] - 2022-09-21
### Changed
- Update to glesys-go/v4 @norrland #59
- Refactor `glesys_server` Create and Delete to wait for attribute.
- Fix typo in resource_glesys_server @norrland
- Fix wrong header in docs/index.md @norrland
- Update `glesys_domain_record` type to Required

## [0.4.6] - 2022-09-13
### Added
- Extended documentation for glesys_dnsdomain_record)
### Changed
- Build on Go 1.18, 1.19. Bump terraform-plugin-sdk/v2 to v2.22.0 (#54)
## [0.4.5] - 2022-09-12
### Added
- Documentation for glesys_server, glesys_dnsdomain(_record)
- Templates for provider and resources docs
## [0.4.4] - 2022-09-09
### Changed
- Skip tests on docs changes
- Fix typo in docs for provider version constraint
## [0.4.3] - 2022-09-08
### Added
- Updated documentation @norrland #51
### Changed
- glesys_servers: Skip updating bandwidth for KVM platform #50
## [0.4.2] - 2022-09-06
### Changed
- Changed the go version in go.mod #47
## [0.4.1] - 2022-09-02
### Added
- Setup goreleaser for Terraform Registry releases
## [0.4.0] - 2022-09-01
### Added
- Support for IP resources @alxbse
### Changed
- Moved to golangci-lint for static analysis
- Updated test and build versions of Go
## [0.3.2] - 2022-01-11
### Changed
- Added check for empty Object Storage Instance credentials list @norrland (#36)
## [0.3.1] - 2021-11-11
### Changed
- Fixed typo in DNS example - (Thanks to simon @ bamze)
- Bumped glesys-go to v3.0.0
## [0.3.0] - 2021-10-15
### Added
- New handling of KVM templates @larsve
### Changed
- Bump Terraform SDK version
- Fixed go test warning in makefile
- Bump Vagrantfile box version
## [0.2.0] - 2021-02-15
### Added
- resource `glesys_objectstorage_credential` @xevz (#13)
- resource `glesys_objectstorage_instance` @xevz (#13)
- Acceptance testing for `glesys_objectstorage_*` @xevz (#13)
- KVM servers in `glesys_server` now can be created with multiple users,
and multiple keys per user. @norrland (#20)
### Changed
- Moved Makefile to GNUMakefile @xevz (#13)
- server: Ignore case sensitivity on hostname (#22)

## [0.1.0] - 2020-12-18
### Added
- Initial release
- Support for `servers`, `dns`, `loadbalancers`, `networks`,
  `networkadapters`.
