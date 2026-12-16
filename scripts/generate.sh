#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "Usage: $0 <package_name> <version>" >&2
  echo "Optional env vars:" >&2
  echo "  BA_TOGO_BIN     Path to a locally built ba-togo binary" >&2
  echo "  DECOMPILED_ZIP  Path to a local decompiled.zip archive" >&2
  echo "  SKIP_LINT=1     Skip running golangci-lint --fix after generation" >&2
  exit 1
fi

package_name="$1"
version="$2"

if [[ ! "$package_name" =~ ^[A-Za-z0-9._-]+$ ]]; then
  echo "Invalid package name: $package_name" >&2
  exit 1
fi

if [[ ! "$version" =~ ^[0-9]+(\.[0-9]+)+$ ]]; then
  echo "Invalid version: $version" >&2
  exit 1
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

tmp_dir="$(mktemp -d "${TMPDIR:-/tmp}/plana-dao-gen.XXXXXX")"
trap 'rm -rf "$tmp_dir"' EXIT

zip_path=""
if [[ -n "${DECOMPILED_ZIP:-}" ]]; then
  if [[ ! -f "$DECOMPILED_ZIP" ]]; then
    echo "DECOMPILED_ZIP does not exist: $DECOMPILED_ZIP" >&2
    exit 1
  fi
  zip_path="$DECOMPILED_ZIP"
else
  zip_path="${tmp_dir}/decompiled.zip"
  curl -sfL --retry 3 "https://ba.pokeguy.dev/${package_name}/${version}/decompiled.zip" -o "$zip_path"
fi

decompiled_dir="${tmp_dir}/decompiled"
stage_dir="${tmp_dir}/stage/battle"
mkdir -p "$decompiled_dir" "$stage_dir"

unzip -oq "$zip_path" "DiffableCs/BlueArchive/**" -d "$decompiled_dir"

if [[ ! -d "${decompiled_dir}/DiffableCs/BlueArchive" ]]; then
  echo "Expected DiffableCs/BlueArchive directory in archive" >&2
  exit 1
fi

convert_args=(
  convert
  -i "${decompiled_dir}/DiffableCs/BlueArchive"
  -o "$stage_dir"
  --roots "MX.GameData.DAO.Battle.LogicEffectDAO,MX.GameData.DAO.Battle.SkillLogicDAO,MX.AppData.DAO.Battle.SkillVisualDAO"
  --map "FlatData=github.com/arisu-archive/plana-flatbuffers/go/flatdata"
  --target go-memorypack
  -m "github.com/arisu-archive/plana-dao"
)

if [[ -n "${BA_TOGO_BIN:-}" ]]; then
  if [[ ! -x "$BA_TOGO_BIN" ]]; then
    echo "BA_TOGO_BIN is not executable: $BA_TOGO_BIN" >&2
    exit 1
  fi
  "$BA_TOGO_BIN" "${convert_args[@]}"
else
  go run github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest "${convert_args[@]}"
fi

shopt -s nullglob
generated_files=("${stage_dir}"/*.go)
shopt -u nullglob

if [[ ${#generated_files[@]} -eq 0 ]]; then
  echo "Generator produced no Go files; aborting without modifying battle/" >&2
  exit 1
fi

mkdir -p battle
find battle -maxdepth 1 -type f -name '*.go' ! -name '*_test.go' -delete

for file in "${generated_files[@]}"; do
  base="$(basename "$file")"
  if [[ "$base" == *_test.go ]]; then
    continue
  fi
  cp "$file" "battle/${base}"
done

printf '%s' "$version" > version.txt

if [[ "${SKIP_LINT:-0}" != "1" ]] && command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run --fix ./...
fi
