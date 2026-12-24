# ocpi-gateway

[![CI](https://github.com/evcorehq/ocpi-gateway/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpi-gateway/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpi-gateway.svg)](https://pkg.go.dev/github.com/evcorehq/ocpi-gateway)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpi-gateway?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpi-gateway` carries every OCPI request between the EVCore OCPI engine and
other parties, in both directions.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

The gateway is the only part of the engine that talks to other parties.

For an incoming request it checks the credentials token with the core, finds
the module by its path and forwards the request with the party headers of the
[contract](https://github.com/evcorehq/ocpi-contract).

For an outgoing request it takes the request of a module, gets the token of
the target party from the core, adds it and sends the request. A module never
sees a token.

The gateway serves nothing yet: it comes with milestone M3. Today the
repository holds only its tooling.

| It does | It never does, and where that lives |
| --- | --- |
| Terminate TLS and check the credentials token with the core | Store parties or tokens: [ocpi-core](https://github.com/evcorehq/ocpi-core) |
| Route each path to the module of the configuration file | Read or change the body of a request: the modules |
| Send the requests of modules to other parties, with the right token | Define the party headers: [ocpi-contract](https://github.com/evcorehq/ocpi-contract) |

`ocpi-gateway` is one piece of the EVCore OCPI engine. Every piece can be
used alone, by any project.

## Requirements

- Go 1.26 or later.
- Docker, only to run the integration and end-to-end tests.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| None | `ocpi-gateway` uses the standard library only. |

## Documentation

- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
