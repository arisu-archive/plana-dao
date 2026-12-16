#!/usr/bin/env bash
set -euo pipefail

# Regression tests for scripts/generate.sh transactional failure and success semantics.
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
real_cp="$(command -v cp)"
real_mv="$(command -v mv)"

work_root="$(mktemp -d "${TMPDIR:-/tmp}/plana-dao-gen-test.XXXXXX")"
trap 'rm -rf "$work_root"' EXIT

# Build a minimal archive satisfying unzip DiffableCs/BlueArchive/**.
mkdir -p "${work_root}/zipsrc/DiffableCs/BlueArchive/MX"
printf '// fixture\n' > "${work_root}/zipsrc/DiffableCs/BlueArchive/MX/Fixture.cs"
(cd "${work_root}/zipsrc" && zip -qr "${work_root}/archive.zip" DiffableCs)

snapshot_dir() {
  local dir="$1"
  (cd "$dir" && LC_ALL=C shasum -a 256 version.txt battle/*.go | sort)
}

setup_copy() {
  local name="$1"
  local dst="${work_root}/${name}"
  mkdir -p "${dst}/scripts" "${dst}/battle"
  cp -p "${repo_root}/scripts/generate.sh" "${dst}/scripts/generate.sh"
  cp -p "${repo_root}/version.txt" "${dst}/version.txt"
  cp -p "${repo_root}/battle/decode.go" "${dst}/battle/decode.go"
  cp -p "${repo_root}/battle/AutoUseRuleDAO.go" "${dst}/battle/AutoUseRuleDAO.go"
  cp -p "${repo_root}/battle/smoke_test.go" "${dst}/battle/smoke_test.go"
  printf 'package battle\n' > "${dst}/battle/obsolete_fixture.go"
  echo "$dst"
}

make_stub_converter() {
  local path="$1"
  local fail_code="$2"
  cat > "$path" <<EOF
#!/usr/bin/env bash
set -euo pipefail
while [[ "\$1" != "-o" ]]; do shift; done
out="\$2"
mkdir -p "\$out"
cp -p "${repo_root}/battle/decode.go" "\$out/decode.go"
cp -p "${repo_root}/battle/AutoUseRuleDAO.go" "\$out/AutoUseRuleDAO.go"
printf '// regenerated\n' >> "\$out/decode.go"
if [[ "${fail_code}" -ne 0 ]]; then
  exit ${fail_code}
fi
EOF
  chmod 700 "$path"
}

make_stub_lint() {
  local path="$1"
  local marker="$2"
  local fail_code="$3"
  cat > "$path" <<EOF
#!/usr/bin/env bash
set -euo pipefail
echo called > "${marker}"
if [[ "${fail_code}" -ne 0 ]]; then
  exit ${fail_code}
fi
EOF
  chmod 700 "$path"
}

assert_unchanged() {
  local case_name="$1"
  local before="$2"
  local after="$3"
  if ! diff -u <(printf '%s\n' "$before") <(printf '%s\n' "$after"); then
    echo "FAIL [${case_name}]: live battle/ or version.txt mutated on failure" >&2
    exit 1
  fi
}

# 1. Converter failure preserves prior battle/ and version.txt.
copy="$(setup_copy case_converter)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_converter"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 22
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_converter" 0
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9; then
  echo "FAIL [converter]: expected nonzero exit" >&2
  exit 1
fi
assert_unchanged converter "$before" "$(snapshot_dir "$copy")"
test ! -e "${work_root}/lint_converter"
echo "PASS [converter]"

# 2. Copy failure on AutoUseRuleDAO.go preserves prior battle/ and version.txt.
copy="$(setup_copy case_copy)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_copy"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_copy" 0
cat > "${bin_dir}/cp" <<EOF
#!/usr/bin/env bash
for arg in "\$@"; do
  if [[ "\$arg" == *battle/AutoUseRuleDAO.go ]]; then
    exit 19
  fi
done
exec "${real_cp}" "\$@"
EOF
chmod 700 "${bin_dir}/cp"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9; then
  echo "FAIL [copy]: expected nonzero exit" >&2
  exit 1
fi
assert_unchanged copy "$before" "$(snapshot_dir "$copy")"
echo "PASS [copy]"

# 3. Post-conversion lint failure rolls back battle/ and preserves version.txt.
copy="$(setup_copy case_lint)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_lint"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_fail" 23
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9; then
  echo "FAIL [lint]: expected nonzero exit" >&2
  exit 1
fi
test -f "${work_root}/lint_fail"
assert_unchanged lint "$before" "$(snapshot_dir "$copy")"
echo "PASS [lint]"

# 4. Adjacent version-install failure rolls back both battle/ and version.txt.
copy="$(setup_copy case_version_install)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_ver"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_ver" 0
cat > "${bin_dir}/mv" <<EOF
#!/usr/bin/env bash
if [[ "\${!#}" == "version.txt" ]]; then
  exit 24
fi
exec "${real_mv}" "\$@"
EOF
chmod 700 "${bin_dir}/mv"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9; then
  echo "FAIL [version_install]: expected nonzero exit" >&2
  exit 1
fi
assert_unchanged version_install "$before" "$(snapshot_dir "$copy")"
echo "PASS [version_install]"

# 5. CI SKIP_LINT=1 path succeeds, removes obsolete files, preserves smoke tests, updates version.
copy="$(setup_copy case_skip_lint)"
orig_smoke="$(shasum -a 256 "${copy}/battle/smoke_test.go" | awk '{print $1}')"
bin_dir="${work_root}/bin_skip_lint"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_skip" 23
BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=1 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 1.2.3456
test ! -e "${work_root}/lint_skip"
test ! -e "${copy}/battle/obsolete_fixture.go"
test "$(cat "${copy}/version.txt")" = "1.2.3456"
test "$(shasum -a 256 "${copy}/battle/smoke_test.go" | awk '{print $1}')" = "$orig_smoke"
grep -q '// regenerated' "${copy}/battle/decode.go"
echo "PASS [skip_lint]"

# 6. Normal success invokes lint, removes obsolete files, preserves smoke tests, updates version.
copy="$(setup_copy case_success)"
orig_smoke="$(shasum -a 256 "${copy}/battle/smoke_test.go" | awk '{print $1}')"
bin_dir="${work_root}/bin_success"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_ok" 0
BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 1.2.3456
test -f "${work_root}/lint_ok"
test ! -e "${copy}/battle/obsolete_fixture.go"
test "$(cat "${copy}/version.txt")" = "1.2.3456"
test "$(shasum -a 256 "${copy}/battle/smoke_test.go" | awk '{print $1}')" = "$orig_smoke"
grep -q '// regenerated' "${copy}/battle/decode.go"
echo "PASS [success]"
