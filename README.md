<div align="center">

# Plana DAO

[![Yostar Version](https://img.shields.io/badge/dynamic/yaml?url=https%3A%2F%2Fraw.githubusercontent.com%2Farisu-archive%2Fplana-dao%2Fmaster%2Fversion.txt&query=%24&prefix=v&style=for-the-badge&logo=googleplay&label=Yostar&color=7d3cc8)](version.txt) [![Latest Release](https://img.shields.io/github/v/release/arisu-archive/plana-dao?style=for-the-badge&logo=github&label=Release)](https://github.com/arisu-archive/plana-dao/releases)
[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://pkg.go.dev/github.com/arisu-archive/plana-dao) [![License](https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge)](LICENSE)

**Generated Go battle and stage DAO models for the Japanese Blue Archive client.**

[Features](#features) • [Installation](#installation) • [Quick start](#quick-start) • [Data model](#data-model) • [Semantic notes](#semantic-notes) • [Updating generated sources](#updating-generated-sources) • [Release prerequisites](#release-prerequisites) • [Testing](#testing) • [Related projects](#related-projects) • [License](#license)

</div>

---

## Features

- Typed MemoryPack `battle` DAO structs, polymorphic union interfaces, and decoders (`battle.DecodeLogicEffect`, `battle.DecodeSkillLogic`, `battle.DecodeSkillVisual`) for `com.YostarJP.BlueArchive`.
- Typed MemoryPack `stage` DAO structs, unmanaged structs, polymorphic ground-command unions, and `stage.DecodeStageSaveData` for stage save-data payloads.
- Typed Go enum constants that marshal to and from numeric JSON values.
- FlatBuffers enum references backed by [`plana-flatbuffers`](https://github.com/arisu-archive/plana-flatbuffers).
- Binary MemoryPack decoding built on [`memorypack-go/v2`](https://github.com/arisu-archive/memorypack-go), rejecting trailing unread bytes and non-finite floats (`NaN`, `+Inf`, `-Inf`).
- Automated dual-package regeneration and dependency updates as new Japanese game client versions are published.

## Installation

Install the generated package(s) you need with Go modules:

```bash
go get github.com/arisu-archive/plana-dao/battle@latest
go get github.com/arisu-archive/plana-dao/stage@latest
```

Then import one or both packages:

```go
import (
	"github.com/arisu-archive/plana-dao/battle"
	"github.com/arisu-archive/plana-dao/stage"
)
```

If you install the module root or add package imports manually, run `go mod tidy` so Go records the transitive `go.sum` entries required by `battle` and `stage`.

## Quick start

Decode a MemoryPack `battle` DAO payload and serialize it with Go's standard JSON package:

```go
effect, err := battle.DecodeLogicEffect(rawBattleBytes)
if err != nil {
	panic(err)
}

payload, err := json.Marshal(effect)
if err != nil {
	panic(err)
}

fmt.Println(string(payload))
```

Decode a MemoryPack `stage` save-data payload with `stage.DecodeStageSaveData`:

```go
saveData, err := stage.DecodeStageSaveData(rawStageBytes)
if err != nil {
	panic(err)
}

payload, err := json.Marshal(saveData)
if err != nil {
	panic(err)
}

fmt.Println(string(payload))
```

This module supplies generated data models and decoders rather than asset extraction, database decryption, or game client transport.

## Data model

Both packages are generated from the transitive type closures of their root types in the decompiled `com.YostarJP.BlueArchive` client:

| Package | C# Root Type | Go Decoder |
| :--- | :--- | :--- |
| `battle` | `MX.GameData.DAO.Battle.LogicEffectDAO` | `battle.DecodeLogicEffect([]byte) (battle.LogicEffectDAO, error)` |
| `battle` | `MX.GameData.DAO.Battle.SkillLogicDAO` | `battle.DecodeSkillLogic([]byte) (battle.SkillLogicDAO, error)` |
| `battle` | `MX.AppData.DAO.Battle.SkillVisualDAO` | `battle.DecodeSkillVisual([]byte) (*battle.SkillVisualDAO, error)` |
| `stage` | `MX.Logic.Battles.StageSaveData.StageSaveData` | `stage.DecodeStageSaveData([]byte) (*stage.StageSaveData, error)` |

Polymorphic MemoryPack unions decode into Go interfaces backed by concrete DAO structs, and C# enums are emitted as typed Go integer constants so JSON serialization preserves numeric enum IDs.

## Semantic notes

- **Opaque `stage.Shape` collections**: Non-empty `[]stage.Shape` lists (such as `MovingArea.WalkableMovingAreaList`) return an error when decoded because the game client does not register a MemoryPack formatter for the abstract `Shape` base type. A MemoryPack `null` list decodes to `nil`, and an empty list decodes to a non-`nil` empty slice.
- **Independent types across packages**: `battle` and `stage` are independent Go packages. Types that share a name in both packages (for example `ShapeType`) are distinct Go types and are not directly assignable to each other.
- **MemoryPack null root payloads (`0xFF`)**: Following the generated decoder contract, a single-byte `0xFF` (MemoryPack null) root payload returns `nil, nil` without error. Empty inputs, truncated payloads, unknown union tags, trailing unread bytes, and non-finite float values (`NaN`, `+Inf`, `-Inf`) return an error.
- **Wire-order-restored `decompiled.zip` required**: Regenerating accurate decoders requires a `decompiled.zip` whose MemoryPack member order has been verified and restored by [`bluearchive-workflow`](https://github.com/arisu-archive/bluearchive-workflow) (for example Japanese client `1.76.490871` and newer). Older unrestored archives (such as `1.76.488433`) misorder computed get-only properties and fail the `stage` smoke tests.

## Updating generated sources

The [generation workflow](.github/workflows/generate.yml) downloads the wire-order-restored `decompiled.zip` for `com.YostarJP.BlueArchive`, runs [`scripts/generate.sh`](scripts/generate.sh) to convert both the `battle` and `stage` roots with [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) (`--target go-memorypack`), and refreshes [`version.txt`](version.txt).

Maintainers can run the conversion locally with Bash, `curl`, `unzip`, Go, and `golangci-lint` installed (replace `CLIENT_VERSION` with the target Japanese client version, for example `1.76.490871`):

```bash
./scripts/generate.sh com.YostarJP.BlueArchive CLIENT_VERSION
```

For offline verification with a locally built `ba-togo` binary and a local `decompiled.zip` archive:

```bash
BA_TOGO_BIN=/path/to/ba-togo DECOMPILED_ZIP=/path/to/decompiled.zip ./scripts/generate.sh com.YostarJP.BlueArchive CLIENT_VERSION
```

| Environment Variable | Description |
| :--- | :--- |
| `BA_TOGO_BIN` | Path to a locally built executable `ba-togo` binary. When unset, `scripts/generate.sh` installs `github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest` once into a temporary `GOBIN` and reuses it for both packages. |
| `DECOMPILED_ZIP` | Path to a local wire-order-restored `decompiled.zip` archive. When unset, `scripts/generate.sh` downloads the archive for the requested package and version. |
| `SKIP_LINT` | Set to `1` to skip running `golangci-lint fmt` on staged generated files and read-only `golangci-lint run ./...` after installing both packages (default: `0`). |

`scripts/generate.sh` extracts `DiffableCs/BlueArchive` once, converts `battle` and `stage` with the same `ba-togo` binary, formats the staged generated `.go` files with `golangci-lint fmt` (when `golangci-lint` is installed and `SKIP_LINT` is not `1`), and stages candidate `battle/`, `stage/` (preserving `*_test.go` smoke tests and non-generated fixtures), and `version.txt` inside a same-filesystem transaction directory (`.generate-tx.*`) before replacing any live path. It rejects non-directory live roots, empty package output, and non-regular or symlink target collisions. After installing `battle/` and `stage/`, it runs read-only `golangci-lint run ./...` (unless `SKIP_LINT=1` or `golangci-lint` is absent) before installing `version.txt`; [`.github/workflows/generate.yml`](.github/workflows/generate.yml) instead passes `SKIP_LINT=1` and runs `golangci-lint --fix ./...` in its own CI step. If switching, `golangci-lint`, or `version.txt` installation fails, `scripts/generate.sh` rolls back `version.txt`, `stage/` (removing a newly created `stage/` directory if none existed beforehand), and `battle/` in reverse order; if rollback itself fails, it preserves the `.generate-tx.*` backup directory and prints its path for manual recovery.

Generated APIs track the game client and can change between module releases. Pin a module version when reproducible builds matter.

## Release prerequisites

Module pins in [`go.mod`](go.mod) and `go.sum` target the tagged upstream releases `github.com/arisu-archive/memorypack-go/v2` `v2.1.0` and `github.com/arisu-archive/plana-flatbuffers` `v0.21.0` with verified checksums, so standalone `go mod tidy` and the [CI workflow](.github/workflows/ci.yml) run without a local `go.work` override.

Release requirements for `plana-dao`:

1. Keep `go.mod` and `go.sum` pinned to tagged releases of `github.com/arisu-archive/memorypack-go/v2` (`v2.1.0`+, including the `/v2` module path, unmanaged struct support, embedded struct flattening, and union/member ordering fixes) and `github.com/arisu-archive/plana-flatbuffers` (`v0.21.0`+, covering the FlatBuffers enums referenced by `battle` and `stage`). The [CI workflow](.github/workflows/ci.yml) also materializes missing checksums for both modules via `go mod download` when absent.
2. Use the `go-memorypack` generator baseline `github.com/arisu-archive/bluearchive-togo` `v1.10.0`+ (adding unmanaged struct private instance fields with physical alignment layout and opaque abstract collection element interfaces required by `stage`, alongside `DiffableCs` member-ordering support) so [`.github/workflows/generate.yml`](.github/workflows/generate.yml) (via a single temporary `go install github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest` in [`scripts/generate.sh`](scripts/generate.sh)) reproduces the same output in CI.
3. Generate from a wire-order-restored `decompiled.zip` published by [`bluearchive-workflow`](https://github.com/arisu-archive/bluearchive-workflow) so computed get-only properties match the runtime MemoryPack wire order.

## Testing

Compile and test the module with:

```bash
go build ./...
go vet ./...
go test -count=1 -race ./...
```

Run the configured lint suite with:

```bash
golangci-lint run --timeout 5m ./...
```

Run the generator transaction and rollback regression suite (also executed in the CI `verify` job):

```bash
./scripts/generate_test.sh
```

## Related projects

- [`plana-flatbuffers`](https://github.com/arisu-archive/plana-flatbuffers) contains the generated FlatBuffers models referenced by this module.
- [`plana-protos`](https://github.com/arisu-archive/plana-protos) contains the generated network protocol models for the Japanese game client.
- [`memorypack-go`](https://github.com/arisu-archive/memorypack-go) provides the Go MemoryPack runtime used to decode battle and stage DAO payloads.
- [`bluearchive-togo`](https://github.com/arisu-archive/bluearchive-togo) converts decompiled Blue Archive C# models into Go.
- [`bluearchive-workflow`](https://github.com/arisu-archive/bluearchive-workflow) decompiles Blue Archive client releases and verifies MemoryPack wire order in `decompiled.zip`.

## License

Plana DAO is available under the [MIT License](LICENSE).
