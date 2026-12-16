#!/usr/bin/env bash
set -euo pipefail

# Regression tests for scripts/generate.sh transactional failure, fixture preservation, and success semantics.
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
real_cp="$(command -v cp)"
real_mv="$(command -v mv)"

work_root="$(mktemp -d "${TMPDIR:-/tmp}/plana-dao-gen-test.XXXXXX")"
trap 'rm -rf "$work_root"' EXIT

# External symlink target outside the repo copy to confirm symlinks are never dereferenced.
external_dir="${work_root}/external_target"
mkdir -p "$external_dir"
printf 'external-secret\n' > "${external_dir}/outside.txt"

# Build a minimal archive satisfying unzip DiffableCs/BlueArchive/**.
mkdir -p "${work_root}/zipsrc/DiffableCs/BlueArchive/MX"
printf '// fixture\n' > "${work_root}/zipsrc/DiffableCs/BlueArchive/MX/Fixture.cs"
(cd "${work_root}/zipsrc" && zip -qr "${work_root}/archive.zip" DiffableCs)

snapshot_dir() {
  local dir="$1"
  python3 - "$dir" <<'PY'
import hashlib, os, sys
from pathlib import Path

root = Path(sys.argv[1])
entries = []
ver = root / "version.txt"
if ver.exists():
    entries.append(f"F version.txt {hashlib.sha256(ver.read_bytes()).hexdigest()}")
battle = root / "battle"
for cur, dirs, files in os.walk(battle, followlinks=False):
    cur_p = Path(cur)
    dirs.sort()
    files.sort()
    for name in list(dirs) + files:
        p = cur_p / name
        rel = p.relative_to(root).as_posix()
        if p.is_symlink():
            entries.append(f"L {rel} -> {os.readlink(p)}")
            if name in dirs:
                dirs.remove(name)
        elif p.is_file():
            entries.append(f"F {rel} {hashlib.sha256(p.read_bytes()).hexdigest()}")
print("\n".join(sorted(entries)))
PY
}

setup_copy() {
  local name="$1"
  local dst="${work_root}/${name}"
  mkdir -p "${dst}/scripts" "${dst}/battle/testdata/extra samples"
  "$real_cp" -p "${repo_root}/scripts/generate.sh" "${dst}/scripts/generate.sh"
  "$real_cp" -p "${repo_root}/version.txt" "${dst}/version.txt"
  "$real_cp" -p "${repo_root}/battle/decode.go" "${dst}/battle/decode.go"
  "$real_cp" -p "${repo_root}/battle/AutoUseRuleDAO.go" "${dst}/battle/AutoUseRuleDAO.go"
  "$real_cp" -p "${repo_root}/battle/smoke_test.go" "${dst}/battle/smoke_test.go"
  printf 'package battle\n' > "${dst}/battle/obsolete_fixture.go"
  printf '2\n' > "${dst}/battle/testdata/attack.json"
  printf 'package fixture\n' > "${dst}/battle/testdata/extra samples/nested.go"
  printf 'test\0bytes' > "${dst}/battle/golden.txt"
  printf 'preserve me' > "${dst}/battle/.fixture"
  ln -s "$external_dir" "${dst}/battle/ext_link"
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
"${real_cp}" -p "${repo_root}/battle/decode.go" "\$out/decode.go"
"${real_cp}" -p "${repo_root}/battle/AutoUseRuleDAO.go" "\$out/AutoUseRuleDAO.go"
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

assert_fixtures_preserved() {
  local copy="$1"
  local orig_smoke="$2"
  test ! -e "${copy}/battle/obsolete_fixture.go"
  test "$(cat "${copy}/version.txt")" = "1.2.3456"
  test "$(shasum -a 256 "${copy}/battle/smoke_test.go" | awk '{print $1}')" = "$orig_smoke"
  test "$(cat "${copy}/battle/testdata/attack.json")" = "2"
  test "$(cat "${copy}/battle/testdata/extra samples/nested.go")" = "package fixture"
  cmp -s <(printf 'test\0bytes') "${copy}/battle/golden.txt"
  test "$(cat "${copy}/battle/.fixture")" = "preserve me"
  test -L "${copy}/battle/ext_link"
  test "$(readlink "${copy}/battle/ext_link")" = "$external_dir"
  test "$(cat "${external_dir}/outside.txt")" = "external-secret"
  grep -q '// regenerated' "${copy}/battle/decode.go"
}

# 1. Converter failure preserves prior battle/, fixtures, and version.txt.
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

# 2. Candidate copy failure on AutoUseRuleDAO.go (after converter succeeds) preserves prior battle/ and version.txt.
copy="$(setup_copy case_copy)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_copy"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_copy" 0
copy_hit="${work_root}/candidate_copy_hit"
cat > "${bin_dir}/cp" <<EOF
#!/usr/bin/env bash
dest="\${!#}"
if [[ "\$dest" == */candidate/battle/AutoUseRuleDAO.go ]]; then
  echo hit > "${copy_hit}"
  exit 19
fi
exec "${real_cp}" "\$@"
EOF
chmod 700 "${bin_dir}/cp"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9; then
  echo "FAIL [copy]: expected nonzero exit" >&2
  exit 1
fi
test -f "$copy_hit"
test ! -e "${work_root}/lint_copy"
assert_unchanged copy "$before" "$(snapshot_dir "$copy")"
echo "PASS [copy]"

# 3. Post-conversion lint failure rolls back battle/, fixtures, and preserves version.txt.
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
ver_hit="${work_root}/version_mv_hit"
cat > "${bin_dir}/mv" <<EOF
#!/usr/bin/env bash
if [[ "\${!#}" == "version.txt" ]]; then
  echo hit > "${ver_hit}"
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
test -f "$ver_hit"
assert_unchanged version_install "$before" "$(snapshot_dir "$copy")"
echo "PASS [version_install]"

# 5. CI SKIP_LINT=1 path succeeds, removes obsolete files, preserves smoke tests & fixtures, updates version.
copy="$(setup_copy case_skip_lint)"
orig_smoke="$(shasum -a 256 "${copy}/battle/smoke_test.go" | awk '{print $1}')"
bin_dir="${work_root}/bin_skip_lint"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_skip" 23
BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=1 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 1.2.3456
test ! -e "${work_root}/lint_skip"
assert_fixtures_preserved "$copy" "$orig_smoke"
echo "PASS [skip_lint]"

# 6. Normal success invokes lint, removes obsolete files, preserves smoke tests & fixtures, updates version.
copy="$(setup_copy case_success)"
orig_smoke="$(shasum -a 256 "${copy}/battle/smoke_test.go" | awk '{print $1}')"
bin_dir="${work_root}/bin_success"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_ok" 0
BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 1.2.3456
test -f "${work_root}/lint_ok"
assert_fixtures_preserved "$copy" "$orig_smoke"
echo "PASS [success]"

# 7. Directory occupying a generated target path fails cleanly and leaves local data intact.
copy="$(setup_copy case_dir_collision)"
rm -f "${copy}/battle/decode.go"
mkdir -p "${copy}/battle/decode.go"
printf 'keep-me\n' > "${copy}/battle/decode.go/keep.txt"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_dir_collision"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_dir_collision" 0
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [dir_collision]: expected nonzero exit" >&2
  exit 1
fi
test ! -e "${work_root}/lint_dir_collision"
test -d "${copy}/battle/decode.go"
test ! -e "${copy}/battle/decode.go/decode.go"
assert_unchanged dir_collision "$before" "$(snapshot_dir "$copy")"
echo "PASS [dir_collision]"

# 8. Symlink occupying a generated target path fails cleanly without redirecting writes outside.
copy="$(setup_copy case_symlink_collision)"
rm -f "${copy}/battle/decode.go"
outside_target="${work_root}/outside_collision_target.txt"
printf 'ORIGINAL_OUTSIDE\n' > "$outside_target"
ln -s "$outside_target" "${copy}/battle/decode.go"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_symlink_collision"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" 0
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_symlink_collision" 0
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [symlink_collision]: expected nonzero exit" >&2
  exit 1
fi
test ! -e "${work_root}/lint_symlink_collision"
test -L "${copy}/battle/decode.go"
test "$(cat "$outside_target")" = "ORIGINAL_OUTSIDE"
assert_unchanged symlink_collision "$before" "$(snapshot_dir "$copy")"
echo "PASS [symlink_collision]"
