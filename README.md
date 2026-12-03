[![GitHub release](https://img.shields.io/github/release/cybozu-go/nyamber.svg?maxAge=60)][releases]
[![CI](https://github.com/cybozu-go/nyamber/actions/workflows/ci.yaml/badge.svg)](https://github.com/cybozu-go/nyamber/actions/workflows/ci.yaml)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/cybozu-go/nyamber?tab=overview)](https://pkg.go.dev/github.com/cybozu-go/nyamber?tab=overview)
[![Go Report Card](https://goreportcard.com/badge/github.com/cybozu-go/nyamber)](https://goreportcard.com/report/github.com/cybozu-go/nyamber)

# Nyamber

Nyamber is a custom controller to create Neco environment

## Features

- Run a dctest in a pod
- Created a pod which runs dctest and a service to access the pod corresponding to vdc custom resources
- Run user-defined command
- Reflect status of executed command in the vdc resource.
- Create dctest pods on the specified schedule

## Supported Software

- Kubernetes: 1.34, 1.35, 1.36

## Documentation

[docs](docs/) directory contains documents about designs and specifications.

[releases]: https://github.com/cybozu-go/nyamber/releases

### Update pinned GitHub Actions

This repository uses [pinact](https://github.com/suzuki-shunsuke/pinact) to update and verify pinned GitHub Actions.

```shell
GITHUB_TOKEN="$(gh auth token)" pinact run --update --min-age 14
```

### Verify container image digests

This repository uses [dockerfile-pin](https://github.com/azu/dockerfile-pin) to check image digests in Dockerfiles and supported CI files.

```shell
aqua exec -- dockerfile-pin check
```

Image references in Makefiles and CI matrix values are not checked by dockerfile-pin; Renovate manages those references.
