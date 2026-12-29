#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "Usage: $0 <package_name> <version>" >&2
  echo "Optional env vars:" >&2
  echo "  BA_TOGO_BIN     Path to a locally built ba-togo binary" >&2
  echo "  DECOMPILED_ZIP  Path to a local decompiled.zip archive" >&2
  echo "  SKIP_LINT=1     Skip running golangci-lint fmt/run after generation" >&2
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

for pkg in battle stage; do
  if [[ -L "$pkg" || ( -e "$pkg" && ! -d "$pkg" ) ]]; then
    echo "Refusing to proceed: non-directory path occupies ${pkg}" >&2
    exit 1
  fi
done

if [[ -L version.txt || ( -e version.txt && ! -f version.txt ) ]]; then
  echo "Refusing to proceed: non-regular path occupies version.txt" >&2
  exit 1
fi

tmp_dir=""
tx_dir=""
tx_active=0

restore_entry() {
  local name="$1"
  local live="${repo_root}/${name}"
  local cand="${tx_dir}/candidate/${name}"
  local bak="${tx_dir}/backup/${name}"

  if [[ -e "$bak" || -L "$bak" ]]; then
    if [[ -e "$live" || -L "$live" ]]; then
      if ! rm -rf "$live"; then
        echo "ERROR: Failed to remove live ${name} during rollback; backup preserved at ${bak}" >&2
        return 1
      fi
    fi
    if ! mv "$bak" "$live"; then
      echo "ERROR: Failed to restore ${name} from ${bak}; backup preserved at ${bak}" >&2
      return 1
    fi
  elif [[ ! -e "$cand" && ! -L "$cand" ]]; then
    if [[ -e "$live" || -L "$live" ]]; then
      if ! rm -rf "$live"; then
        echo "ERROR: Failed to remove newly installed ${name} during rollback; transaction preserved at ${tx_dir}" >&2
        return 1
      fi
    fi
  fi
  return 0
}

cleanup() {
  local exit_code=$?
  set +e
  local restore_failed=0

  if [[ "$tx_active" -eq 1 && -n "$tx_dir" ]]; then
    if ! restore_entry version.txt; then
      restore_failed=1
    fi
    if ! restore_entry stage; then
      restore_failed=1
    fi
    if ! restore_entry battle; then
      restore_failed=1
    fi
  fi

  if [[ "$restore_failed" -eq 1 ]]; then
    echo "ERROR: Rollback failed; transaction backup directory preserved at: ${tx_dir}" >&2
    if [[ "$exit_code" -eq 0 ]]; then
      exit_code=1
    fi
  elif [[ -n "$tx_dir" ]]; then
    rm -rf "$tx_dir"
  fi

  if [[ -n "$tmp_dir" ]]; then
    rm -rf "$tmp_dir"
  fi
  exit "$exit_code"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

tmp_base="${TMPDIR:-/tmp}"
tmp_base="${tmp_base%/}"
tmp_dir="$(mktemp -d "${tmp_base}/plana-dao-gen.XXXXXX")"
tx_dir="$(mktemp -d "${repo_root}/.generate-tx.XXXXXX")"
mkdir -p "${tx_dir}/candidate" "${tx_dir}/backup"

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
gen_dir="${tmp_dir}/gen"
mkdir -p "$decompiled_dir" "${gen_dir}/battle" "${gen_dir}/stage"

unzip -oq "$zip_path" "DiffableCs/BlueArchive/**" -d "$decompiled_dir"

if [[ ! -d "${decompiled_dir}/DiffableCs/BlueArchive" ]]; then
  echo "Expected DiffableCs/BlueArchive directory in archive" >&2
  exit 1
fi

ba_togo_bin=""
if [[ -n "${BA_TOGO_BIN:-}" ]]; then
  if [[ ! -f "$BA_TOGO_BIN" || ! -x "$BA_TOGO_BIN" ]]; then
    echo "BA_TOGO_BIN is not executable: $BA_TOGO_BIN" >&2
    exit 1
  fi
  ba_togo_bin="$BA_TOGO_BIN"
else
  mkdir -p "${tmp_dir}/bin"
  GOBIN="${tmp_dir}/bin" go install github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest
  ba_togo_bin="${tmp_dir}/bin/ba-togo"
  if [[ ! -f "$ba_togo_bin" || ! -x "$ba_togo_bin" ]]; then
    echo "Failed to install ba-togo binary at: $ba_togo_bin" >&2
    exit 1
  fi
fi

run_convert() {
  local pkg="$1"
  local roots="$2"
  "$ba_togo_bin" \
    convert \
    -i "${decompiled_dir}/DiffableCs/BlueArchive" \
    -o "${gen_dir}/${pkg}" \
    --roots "$roots" \
    --map "FlatData=github.com/arisu-archive/plana-flatbuffers/go/flatdata" \
    --target go-memorypack \
    -m "github.com/arisu-archive/plana-dao"
}

run_convert battle "MX.GameData.DAO.Battle.LogicEffectDAO,MX.GameData.DAO.Battle.SkillLogicDAO,MX.AppData.DAO.Battle.SkillVisualDAO"
run_convert stage "MX.Logic.Battles.StageSaveData.StageSaveData"

fmt_dir="${tmp_dir}/fmt"

stage_generated_non_test() {
  local pkg="$1"
  local gen_pkg_dir="${gen_dir}/${pkg}"
  local fmt_pkg_dir="${fmt_dir}/${pkg}"

  shopt -s nullglob
  local generated_files=("${gen_pkg_dir}"/*.go)
  shopt -u nullglob

  if [[ ${#generated_files[@]} -eq 0 ]]; then
    echo "Generator produced no Go files for ${pkg}; aborting without modifying repository" >&2
    exit 1
  fi

  mkdir -p "$fmt_pkg_dir"

  local staged_generated=0
  local file base
  for file in "${generated_files[@]}"; do
    base="$(basename "$file")"
    if [[ "$base" == *_test.go ]]; then
      continue
    fi
    cp "$file" "${fmt_pkg_dir}/${base}"
    staged_generated=$((staged_generated + 1))
  done

  if [[ "$staged_generated" -eq 0 ]]; then
    echo "Generator produced no non-test Go files for ${pkg}; aborting without modifying repository" >&2
    exit 1
  fi
}

stage_generated_non_test battle
stage_generated_non_test stage

if [[ "${SKIP_LINT:-0}" != "1" ]] && command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint fmt "${fmt_dir}/battle" "${fmt_dir}/stage"
fi

prepare_package() {
  local pkg="$1"
  local fmt_pkg_dir="${fmt_dir}/${pkg}"
  local candidate_pkg="${tx_dir}/candidate/${pkg}"

  shopt -s nullglob
  local generated_files=("${fmt_pkg_dir}"/*.go)
  shopt -u nullglob

  mkdir -p "$candidate_pkg"

  if [[ -d "${repo_root}/${pkg}" ]]; then
    cp -RpP "${repo_root}/${pkg}/." "${candidate_pkg}/"
    find "$candidate_pkg" -maxdepth 1 -type f -name '*.go' ! -name '*_test.go' -delete
  fi

  local file base dest
  for file in "${generated_files[@]}"; do
    base="$(basename "$file")"
    dest="${candidate_pkg}/${base}"
    if [[ -e "$dest" || -L "$dest" ]]; then
      echo "Refusing to overwrite non-regular preserved path occupying generated target: ${pkg}/${base}" >&2
      exit 1
    fi
    cp "$file" "$dest"
  done
}

prepare_package battle
prepare_package stage

printf '%s' "$version" > "${tx_dir}/candidate/version.txt"

install_entry() {
  local name="$1"
  local live="${repo_root}/${name}"
  local cand="${tx_dir}/candidate/${name}"
  local bak="${tx_dir}/backup/${name}"

  if [[ -e "$live" || -L "$live" ]]; then
    mv "$live" "$bak"
  fi
  mv "$cand" "$live"
}

tx_active=1
install_entry battle
install_entry stage

if [[ "${SKIP_LINT:-0}" != "1" ]] && command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run ./...
fi

install_entry version.txt
tx_active=0
