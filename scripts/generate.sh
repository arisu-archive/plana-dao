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
tx_dir="$(mktemp -d "${repo_root}/.generate-tx.XXXXXX")"
swapped=0
had_battle=0
had_version=0

cleanup() {
  local exit_code=$?
  set +e
  if [[ "$swapped" -eq 1 ]]; then
    if [[ "$had_battle" -eq 1 ]]; then
      if [[ -d "${tx_dir}/backup/battle" ]]; then
        rm -rf "${repo_root}/battle"
        mv "${tx_dir}/backup/battle" "${repo_root}/battle"
      fi
    else
      rm -rf "${repo_root}/battle"
    fi

    if [[ "$had_version" -eq 1 ]]; then
      if [[ -f "${tx_dir}/backup/version.txt" ]] && ! cmp -s "${tx_dir}/backup/version.txt" "${repo_root}/version.txt" 2>/dev/null; then
        cp -p "${tx_dir}/backup/version.txt" "${repo_root}/version.txt"
      fi
    else
      rm -f "${repo_root}/version.txt"
    fi
  fi
  rm -rf "$tx_dir" "$tmp_dir"
  exit "$exit_code"
}
trap cleanup EXIT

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

candidate_battle="${tx_dir}/candidate/battle"
candidate_version="${tx_dir}/candidate/version.txt"
mkdir -p "$candidate_battle" "${tx_dir}/backup"

if [[ -d battle ]]; then
  had_battle=1
  cp -RpP battle/. "${candidate_battle}/"
  find "$candidate_battle" -maxdepth 1 -type f -name '*.go' ! -name '*_test.go' -delete
fi

copied_generated=0
for file in "${generated_files[@]}"; do
  base="$(basename "$file")"
  if [[ "$base" == *_test.go ]]; then
    continue
  fi
  dest="${candidate_battle}/${base}"
  if [[ -e "$dest" || -L "$dest" ]]; then
    echo "Refusing to overwrite non-regular preserved path occupying generated target: battle/${base}" >&2
    exit 1
  fi
  cp "$file" "${candidate_battle}/${base}"
  copied_generated=$((copied_generated + 1))
done

if [[ "$copied_generated" -eq 0 ]]; then
  echo "Generator produced no non-test Go files; aborting without modifying battle/" >&2
  exit 1
fi

if [[ -f version.txt ]]; then
  had_version=1
  cp -p version.txt "${tx_dir}/backup/version.txt"
fi

printf '%s' "$version" > "$candidate_version"

swapped=1
if [[ "$had_battle" -eq 1 ]]; then
  mv battle "${tx_dir}/backup/battle"
fi
mv "$candidate_battle" battle

if [[ "${SKIP_LINT:-0}" != "1" ]] && command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run --fix ./...
fi

mv "$candidate_version" version.txt
swapped=0
