<div align="center">

# Plana DAO

[![Yostar Version](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Farisu-archive%2Fplana-dao%2Fmaster%2Fversion.txt&query=%24&prefix=v&style=for-the-badge&logo=googleplay&label=Yostar&color=7d3cc8)](version.txt) [![Latest Release](https://img.shields.io/github/v/release/arisu-archive/plana-dao?style=for-the-badge&logo=github&label=Release)](https://github.com/arisu-archive/plana-dao/releases)
[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://pkg.go.dev/github.com/arisu-archive/plana-dao/battle) [![License](https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge)](LICENSE)

**Generated Go battle DAO models for the Japanese Blue Archive client.**

[Features](#features) • [Installation](#installation) • [Quick start](#quick-start) • [Data model](#data-model) • [Updating generated sources](#updating-generated-sources) • [Release prerequisites](#release-prerequisites) • [Testing](#testing) • [Related projects](#related-projects) • [License](#license)

</div>

---

## Features

- Typed MemoryPack battle DAO structs, polymorphic union interfaces, and decoders (`DecodeLogicEffect`, `DecodeSkillLogic`, `DecodeSkillVisual`) for the Japanese game client.
- Typed Go enum constants that marshal to and from numeric JSON values.
- FlatBuffers enum references backed by [`plana-flatbuffers`](https://github.com/arisu-archive/plana-flatbuffers).
- Binary MemoryPack decoding built on [`memorypack-go/v2`](https://github.com/arisu-archive/memorypack-go).
- Automated regeneration and dependency updates as new game client versions are published.

## Installation

Install the latest release with Go modules:

```bash
go get github.com/arisu-archive/plana-dao@latest
```

Then import the generated package:

```go
import "github.com/arisu-archive/plana-dao/battle"
```

## Quick start

Decode a MemoryPack battle DAO payload and serialize it with Go's standard JSON package:

```go
effect, err := battle.DecodeLogicEffect(rawBytes)
if err != nil {
	panic(err)
}

payload, err := json.Marshal(effect)
if err != nil {
	panic(err)
}

fmt.Println(string(payload))
```

The package supplies generated data models and decoders rather than asset extraction, database decryption, or game client transport.

## Data model

The `battle` package is generated from the transitive type closure of three root battle DAO types in the decompiled `com.YostarJP.BlueArchive` client:

- `MX.GameData.DAO.Battle.LogicEffectDAO` (`battle.DecodeLogicEffect`)
- `MX.GameData.DAO.Battle.SkillLogicDAO` (`battle.DecodeSkillLogic`)
- `MX.AppData.DAO.Battle.SkillVisualDAO` (`battle.DecodeSkillVisual`)

Polymorphic MemoryPack unions decode into Go interfaces backed by concrete DAO structs, and C# enums are emitted as typed Go integer constants so JSON serialization preserves numeric enum IDs.

## Updating generated sources

The [generation workflow](.github/workflows/generate.yml) downloads the decompiled `com.YostarJP.BlueArchive` client, converts the battle DAO roots with [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) (`--target go-memorypack`), and refreshes [`version.txt`](version.txt).

Maintainers can run the conversion locally with Bash, `curl`, `unzip`, Go, and `golangci-lint` installed:

```bash
./scripts/generate.sh com.YostarJP.BlueArchive <client-version>
```

For offline verification with a locally built `ba-togo` binary and a local `decompiled.zip` archive:

```bash
BA_TOGO_BIN=/path/to/ba-togo DECOMPILED_ZIP=/path/to/decompiled.zip ./scripts/generate.sh com.YostarJP.BlueArchive <client-version>
```

`scripts/generate.sh` stages generated files and preserved `*_test.go` smoke tests in a same-filesystem transaction directory, backs up the previous `battle/` directory and `version.txt`, and rolls both back cleanly if conversion, copy, `golangci-lint`, or version installation fails.

Generated APIs track the game client and can change between module releases. Pin a module version when reproducible builds matter.

## Release prerequisites

Current prerelease module pins in `go.mod` and `go.sum` point to genuine upstream commits via Go pseudo-versions (`github.com/arisu-archive/memorypack-go/v2` `v2.0.1-0.20261215223231-49d3fb79fb81` and `github.com/arisu-archive/plana-flatbuffers` `v0.19.1-0.20261216040710-344ff61b6fc7`) with verified checksums, so standalone `go mod tidy` and the [CI workflow](.github/workflows/ci.yml) run without a local `go.work` override.

Before tagging a stable release of `plana-dao`:

1. Release tagged versions of `github.com/arisu-archive/memorypack-go/v2` (including the `/v2` module path, unmanaged struct support, embedded struct flattening, and union/member ordering fixes) and `github.com/arisu-archive/plana-flatbuffers` (with the battle `FlatData.StatType` enum), then replace the prerelease pseudo-version pins in `go.mod`, run `go mod tidy`, and commit the updated `go.sum` entries. The [CI workflow](.github/workflows/ci.yml) also materializes missing checksums for both modules via `go mod download` when absent.
2. Merge and publish the `go-memorypack` target and DiffableCs member-ordering support in `github.com/arisu-archive/bluearchive-togo` so `generate.yml` (`go run github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest`) reproduces the same output in CI.

## Testing

Compile and test the module with:

```bash
go build ./...
go vet ./...
go test -race ./...
```

Run the configured lint suite with:

```bash
golangci-lint run --timeout 5m ./...
```

## Related projects

- [`plana-flatbuffers`](https://github.com/arisu-archive/plana-flatbuffers) contains the generated FlatBuffers models referenced by this module.
- [`plana-protos`](https://github.com/arisu-archive/plana-protos) contains the generated network protocol models for the Japanese game client.
- [`memorypack-go`](https://github.com/arisu-archive/memorypack-go) provides the Go MemoryPack runtime used to decode battle DAO payloads.
- [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) converts decompiled Blue Archive C# models into Go.

## License

Plana DAO is available under the [MIT License](LICENSE).
