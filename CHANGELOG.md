# Change Log

All notable changes to this project will be documented in this file.
This project adheres to [Semantic Versioning](http://semver.org/).

## [Unreleased]

## [0.14.0] - 2026-12-10

- Update dependencies and add dockerfile-pin checks ([#107](https://github.com/cybozu-go/nyamber/pull/107))

## [0.13.0] - 2026-11-10

- Use Takumi Guard in Dockerfile builds ([#97](https://github.com/cybozu-go/nyamber/pull/97))
- Update base images ([#98](https://github.com/cybozu-go/nyamber/pull/98))
- Prevent VirtualDC reconciliation from stalling on job watch shutdown ([#99](https://github.com/cybozu-go/nyamber/pull/99))
- Treat a disappeared or failed runner pod as a job failure ([#100](https://github.com/cybozu-go/nyamber/pull/100))
- Bump supported kubernetes from 1.35 to 1.36 ([#102](https://github.com/cybozu-go/nyamber/pull/102))

## [0.12.0] - 2026-09-17

- Bump dependencies version ([#93](https://github.com/cybozu-go/nyamber/pull/93))

## [0.11.2] - 2026-07-03

- Change aqua install path ([#90](https://github.com/cybozu-go/nyamber/pull/90))

## [0.11.1] - 2026-07-01

- Add aqua to runner image for Neco environment setup ([#88](https://github.com/cybozu-go/nyamber/pull/88))

## [0.11.0] - 2026-06-12

- Bump dependencies version ([#86](https://github.com/cybozu-go/nyamber/pull/86))
- Add pinact to update and verify pinned GitHub Actions ([#86](https://github.com/cybozu-go/nyamber/pull/86))
- Introduce a reusable aqua setup action for GitHub Actions workflows ([#86](https://github.com/cybozu-go/nyamber/pull/86))

## [0.10.0] - 2026-05-12

- Verify checksum and digest pinning for external binaries ([#81](https://github.com/cybozu-go/nyamber/pull/81))
- Add github token permissions in workflow ([#82](https://github.com/cybozu-go/nyamber/pull/82))
- Bump supported kubernetes from 1.34 to 1.35 ([#83](https://github.com/cybozu-go/nyamber/pull/83))

## [0.9.0] - 2026-04-15

- Introduce Renovate for automated dependency updates ([#73](https://github.com/cybozu-go/nyamber/pull/73))
- Integrate version management into aqua ([#74](https://github.com/cybozu-go/nyamber/pull/74))
- Bump dependencies version ([#77](https://github.com/cybozu-go/nyamber/pull/77))

## [0.8.0] - 2026-01-14

- Bump supported kubernetes from 1.33 to 1.34 ([#70](https://github.com/cybozu-go/nyamber/pull/70))
- Bump dependencies version ([#69](https://github.com/cybozu-go/nyamber/pull/69))

## [0.7.0] - 2025-07-04

- Bump supported kubernetes from 1.31 to 1.33 ([#66](https://github.com/cybozu-go/nyamber/pull/66))

## [0.6.1] - 2025-06-19

- Add `gh` command to runner image ([#64](https://github.com/cybozu-go/nyamber/pull/64))

## [0.6.0] - 2025-02-28

- Bump supported kubernetes from 1.30 to 1.31 ([#62](https://github.com/cybozu-go/nyamber/pull/59))

## [0.5.0] - 2024-10-04

- Bump supported kubernetes from 1.29 to 1.30 ([#59](https://github.com/cybozu-go/nyamber/pull/59))

## [0.4.0] - 2024-06-20

### Changed

- Support Kubernetes 1.29 ([#57](https://github.com/cybozu-go/nyamber/pull/57))
- Build with go 1.22 ([#57](https://github.com/cybozu-go/nyamber/pull/57))

## [0.3.2] - 2023-10-31

### Changed

- Support Kubernetes 1.27 ([#54](https://github.com/cybozu-go/nyamber/pull/54))
- Build with go 1.21 ([#54](https://github.com/cybozu-go/nyamber/pull/54))

## [0.3.1] - 2023-06-02

### Fixed

- Install lsb-release package to runner container image explicitly ([#49](https://github.com/cybozu-go/nyamber/pull/49))

## [0.3.0] - 2023-05-12

### Changed

- Support Kubernetes 1.26 ([#47](https://github.com/cybozu-go/nyamber/pull/47))
- Build with go 1.20 ([#47](https://github.com/cybozu-go/nyamber/pull/47))

## [0.2.0] - 2023-02-07

### Changed

- Support Kubernetes 1.25 ([#43](https://github.com/cybozu-go/nyamber/pull/43))
- Build with go 1.19 ([#44](https://github.com/cybozu-go/nyamber/pull/44))
- Update Ubuntu base image ([#45](https://github.com/cybozu-go/nyamber/pull/45))

## [0.1.5] - 2023-01-27

This release updates the base image and the packages used by rebuilding the image.
This fixes git vulnerabilities

- USN-5810-1: Git vulnerabilities
- USN-5810-2: Git regression

## [0.1.4] - 2022-12-15

### Fix

- Refer avdc creationTimestamp when next start time is nil (#39)
- Validate avdc template when startSchedule is not set (#40)

## [0.1.3] - 2022-10-19

### Fix

- Replace CMD to ENTRYPOINT in Dockerfile.Runner (#33)
- Defaulting by controller instead admission webhook (#35)

### Added

- Add shorthand `avdc` (#34)

## [0.1.2] - 2022-09-28

### Fix

- Fix config (#32)
- Inherit pod metadata of pod_template (#33)

## [0.1.1] - 2022-09-26

### Removed

- kube-rbac-proxy is removed (#30)

## [0.1.0] - 2022-09-16

### Added

- This is the first public release.

[Unreleased]: https://github.com/cybozu-go/nyamber/compare/v0.14.0...HEAD
[0.14.0]: https://github.com/cybozu-go/nyamber/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/cybozu-go/nyamber/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/cybozu-go/nyamber/compare/v0.11.2...v0.12.0
[0.11.2]: https://github.com/cybozu-go/nyamber/compare/v0.11.1...v0.11.2
[0.11.1]: https://github.com/cybozu-go/nyamber/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/cybozu-go/nyamber/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/cybozu-go/nyamber/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/cybozu-go/nyamber/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/cybozu-go/nyamber/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/cybozu-go/nyamber/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/cybozu-go/nyamber/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/cybozu-go/nyamber/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/cybozu-go/nyamber/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/cybozu-go/nyamber/compare/v0.3.2...v0.4.0
[0.3.2]: https://github.com/cybozu-go/nyamber/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/cybozu-go/nyamber/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/cybozu-go/nyamber/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/cybozu-go/nyamber/compare/v0.1.5...v0.2.0
[0.1.5]: https://github.com/cybozu-go/nyamber/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/cybozu-go/nyamber/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/cybozu-go/nyamber/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/cybozu-go/nyamber/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/cybozu-go/nyamber/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/cybozu-go/nyamber/compare/0b95ddf1810b156fc2bd36edd457b96a18ca0501...v0.1.0
