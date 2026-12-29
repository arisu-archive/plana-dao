#!/usr/bin/env bash
set -euo pipefail

# Regression tests for scripts/generate.sh two-package transactional failure,
# fixture preservation, rollback safety, and success semantics.
repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
real_cp="$(command -v cp)"
real_mv="$(command -v mv)"
real_unzip="$(command -v unzip)"

tmp_base="${TMPDIR:-/tmp}"
tmp_base="${tmp_base%/}"
work_root="$(mktemp -d "${tmp_base}/plana-dao-gen-test.XXXXXX")"
work_root="$(cd "$work_root" && pwd)"
trap 'rm -rf "$work_root"' EXIT

# External symlink target outside the repo copy to confirm symlinks are never dereferenced.
external_dir="${work_root}/external_target"
mkdir -p "$external_dir"
printf 'external-secret\n' > "${external_dir}/outside.txt"

# Build a minimal archive satisfying unzip DiffableCs/BlueArchive/** without requiring zip CLI.
python3 -B - "${work_root}/archive.zip" <<'PY'
import sys, zipfile

with zipfile.ZipFile(sys.argv[1], "w") as zf:
    zf.writestr("DiffableCs/BlueArchive/MX/Fixture.cs", "// fixture\n")
PY

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

snapshot_dir() {
  local dir="$1"
  python3 -B - "$dir" <<'PY'
import hashlib, os, sys
from pathlib import Path

root = Path(sys.argv[1])
entries = []

def record_path(p: Path):
    rel = p.relative_to(root).as_posix()
    if p.is_symlink():
        entries.append(f"L {rel} -> {os.readlink(p)}")
    elif p.is_dir():
        entries.append(f"D {rel}")
    elif p.is_file():
        entries.append(f"F {rel} {hashlib.sha256(p.read_bytes()).hexdigest()}")

ver = root / "version.txt"
if os.path.lexists(ver):
    record_path(ver)

for pkg_name in ("battle", "stage"):
    pkg = root / pkg_name
    if not os.path.lexists(pkg):
        continue
    record_path(pkg)
    if pkg.is_symlink() or not pkg.is_dir():
        continue
    for cur, dirs, files in os.walk(pkg, followlinks=False):
        cur_p = Path(cur)
        dirs.sort()
        files.sort()
        for name in list(dirs) + files:
            p = cur_p / name
            record_path(p)
            if p.is_symlink() and name in dirs:
                dirs.remove(name)

for child in sorted(root.iterdir()):
    if child.name.startswith(".generate-tx."):
        entries.append(f"TX {child.name}")

print("\n".join(sorted(entries)))
PY
}

setup_copy() {
  local name="$1"
  local with_stage="${2:-1}"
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

  if [[ "$with_stage" -eq 1 ]]; then
    mkdir -p "${dst}/stage/testdata/extra samples"
    printf 'package stage\n// original stage decode\n' > "${dst}/stage/decode.go"
    printf 'package stage\n// original stage model\n' > "${dst}/stage/StageSaveData.go"
    printf 'package stage_test\n// original stage smoke test\n' > "${dst}/stage/smoke_test.go"
    printf 'package stage\n' > "${dst}/stage/obsolete_stage.go"
    printf '{"stage":1}\n' > "${dst}/stage/testdata/level.json"
    printf 'package fixture\n' > "${dst}/stage/testdata/extra samples/nested.go"
    printf 'stage\0bytes' > "${dst}/stage/golden.bin"
    printf 'preserve stage' > "${dst}/stage/.fixture"
    ln -s "$external_dir" "${dst}/stage/ext_link"
  fi

  echo "$dst"
}

make_stub_converter() {
  local path="$1"
  local battle_mode="$2"
  local stage_mode="$3"
  local log_file="${4:-}"
  cat > "$path" <<EOF
#!/usr/bin/env bash
set -euo pipefail
subcmd="\${1:-}"
shift || true
in_dir=""
out_dir=""
roots=""
map_arg=""
target=""
mod=""
while [[ \$# -gt 0 ]]; do
  case "\$1" in
    -i) in_dir="\$2"; shift 2 ;;
    -o) out_dir="\$2"; shift 2 ;;
    --roots) roots="\$2"; shift 2 ;;
    --map) map_arg="\$2"; shift 2 ;;
    --target) target="\$2"; shift 2 ;;
    -m) mod="\$2"; shift 2 ;;
    *) shift ;;
  esac
done
pkg="\$(basename "\$out_dir")"
if [[ -n "${log_file}" ]]; then
  printf '%s|%s|%s|%s|%s|%s|%s\n' "\$subcmd" "\$pkg" "\$in_dir" "\$roots" "\$map_arg" "\$target" "\$mod" >> "${log_file}"
fi
mode=""
if [[ "\$pkg" == "battle" ]]; then
  mode="${battle_mode}"
elif [[ "\$pkg" == "stage" ]]; then
  mode="${stage_mode}"
else
  echo "Unexpected output package dir: \$out_dir" >&2
  exit 99
fi
mkdir -p "\$out_dir"
case "\$mode" in
  ok)
    if [[ "\$pkg" == "battle" ]]; then
      "${real_cp}" -p "${repo_root}/battle/decode.go" "\$out_dir/decode.go"
      "${real_cp}" -p "${repo_root}/battle/AutoUseRuleDAO.go" "\$out_dir/AutoUseRuleDAO.go"
    else
      printf 'package stage\n' > "\$out_dir/decode.go"
      printf 'package stage\n' > "\$out_dir/StageSaveData.go"
    fi
    printf '// regenerated %s\n' "\$pkg" >> "\$out_dir/decode.go"
    ;;
  empty)
    ;;
  test_only)
    printf 'package %s_test\n' "\$pkg" > "\$out_dir/generated_test.go"
    ;;
  fail:*)
    printf 'package %s\n// partial output before failure\n' "\$pkg" > "\$out_dir/decode.go"
    exit "\${mode#fail:}"
    ;;
  *)
    echo "Unknown stub mode: \$mode" >&2
    exit 98
    ;;
esac
EOF
  chmod 700 "$path"
}

make_stub_lint() {
  local path="$1"
  local marker="$2"
  local fail_code="$3"
  local mutate_root="${4:-}"
  cat > "$path" <<EOF
#!/usr/bin/env bash
set -euo pipefail
subcmd="\${1:-}"
shift || true
printf '%s\n' "\$subcmd" >> "${marker}"
if [[ "\$subcmd" == "fmt" ]]; then
  for arg in "\$@"; do
    if [[ "\$arg" == -* ]]; then
      continue
    fi
    if [[ -d "\$arg" ]]; then
      for f in "\$arg"/*.go; do
        [[ -e "\$f" || -L "\$f" ]] || continue
        printf '// formatted-by-stub-fmt\n' >> "\$f"
      done
    elif [[ -e "\$arg" || -L "\$arg" ]]; then
      printf '// formatted-by-stub-fmt\n' >> "\$arg"
    fi
  done
  exit 0
fi
has_fix=0
for arg in "\$@"; do
  if [[ "\$arg" == "--fix" ]]; then
    has_fix=1
  fi
done
if [[ "\$has_fix" -eq 1 ]]; then
  # Simulate real golangci-lint --fix writing through preserved Go symlinks.
  for pkg in battle stage; do
    if [[ -d "\$pkg" ]]; then
      for f in "\$pkg"/*.go; do
        [[ -e "\$f" || -L "\$f" ]] || continue
        printf '// mutated-by-fix\n' >> "\$f"
      done
    fi
  done
fi
if [[ -n "${mutate_root}" ]]; then
  if [[ -f "${mutate_root}/battle/decode.go" ]]; then
    printf '// mutated by lint\n' >> "${mutate_root}/battle/decode.go"
  fi
  if [[ -f "${mutate_root}/stage/decode.go" ]]; then
    printf '// mutated by lint\n' >> "${mutate_root}/stage/decode.go"
  fi
fi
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
    echo "FAIL [${case_name}]: live battle/, stage/, version.txt, or tx dirs mutated on failure" >&2
    exit 1
  fi
}

assert_lint_run_not_called() {
  local marker="$1"
  local case_name="$2"
  if [[ -f "$marker" ]] && grep -qx 'run' "$marker"; then
    echo "FAIL [${case_name}]: unexpected golangci-lint run invocation" >&2
    exit 1
  fi
}

assert_no_tx_dirs() {
  local copy="$1"
  shopt -s nullglob
  local tx_dirs=("${copy}"/.generate-tx.*)
  shopt -u nullglob
  if [[ ${#tx_dirs[@]} -ne 0 ]]; then
    echo "FAIL: leftover transaction directories found: ${tx_dirs[*]}" >&2
    exit 1
  fi
}

assert_success_state() {
  local copy="$1"
  local orig_battle_smoke="$2"
  local with_stage="$3"
  local orig_stage_smoke="${4:-}"

  assert_no_tx_dirs "$copy"
  cmp -s <(printf '1.2.3456') "${copy}/version.txt"

  test ! -e "${copy}/battle/obsolete_fixture.go"
  test "$(sha256_file "${copy}/battle/smoke_test.go")" = "$orig_battle_smoke"
  test "$(cat "${copy}/battle/testdata/attack.json")" = "2"
  test "$(cat "${copy}/battle/testdata/extra samples/nested.go")" = "package fixture"
  cmp -s <(printf 'test\0bytes') "${copy}/battle/golden.txt"
  test "$(cat "${copy}/battle/.fixture")" = "preserve me"
  test -L "${copy}/battle/ext_link"
  test "$(readlink "${copy}/battle/ext_link")" = "$external_dir"
  grep -q '// regenerated battle' "${copy}/battle/decode.go"
  test -f "${copy}/battle/AutoUseRuleDAO.go"

  grep -q '// regenerated stage' "${copy}/stage/decode.go"
  test -f "${copy}/stage/StageSaveData.go"
  if [[ "$with_stage" -eq 1 ]]; then
    test ! -e "${copy}/stage/obsolete_stage.go"
    test "$(sha256_file "${copy}/stage/smoke_test.go")" = "$orig_stage_smoke"
    test "$(cat "${copy}/stage/testdata/level.json")" = '{"stage":1}'
    test "$(cat "${copy}/stage/testdata/extra samples/nested.go")" = "package fixture"
    cmp -s <(printf 'stage\0bytes') "${copy}/stage/golden.bin"
    test "$(cat "${copy}/stage/.fixture")" = "preserve stage"
    test -L "${copy}/stage/ext_link"
    test "$(readlink "${copy}/stage/ext_link")" = "$external_dir"
  fi
  test "$(cat "${external_dir}/outside.txt")" = "external-secret"
}

# 1. Battle converter failure preserves prior battle/, stage/, fixtures, and version.txt.
copy="$(setup_copy case_battle_converter 1)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_battle_converter"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "fail:22" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_battle_converter" 0
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [battle_converter]: expected nonzero exit" >&2
  exit 1
fi
assert_unchanged battle_converter "$before" "$(snapshot_dir "$copy")"
test ! -e "${work_root}/lint_battle_converter"
echo "PASS [battle_converter]"

# 2. Stage converter failure (after battle succeeds) leaves live battle/, stage/, and version.txt untouched.
copy="$(setup_copy case_stage_converter 1)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_stage_converter"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "fail:23"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_stage_converter" 0
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [stage_converter]: expected nonzero exit" >&2
  exit 1
fi
assert_unchanged stage_converter "$before" "$(snapshot_dir "$copy")"
test ! -e "${work_root}/lint_stage_converter"
echo "PASS [stage_converter]"

# 3. Empty or test-only generator output for stage fails before modifying live battle/ or stage/.
for empty_mode in empty test_only; do
  copy="$(setup_copy "case_empty_stage_${empty_mode}" 1)"
  before="$(snapshot_dir "$copy")"
  bin_dir="${work_root}/bin_empty_stage_${empty_mode}"
  mkdir -p "$bin_dir"
  make_stub_converter "${bin_dir}/ba-togo" "ok" "$empty_mode"
  make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_empty_stage_${empty_mode}" 0
  if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
    "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
    echo "FAIL [empty_stage_${empty_mode}]: expected nonzero exit" >&2
    exit 1
  fi
  assert_unchanged "empty_stage_${empty_mode}" "$before" "$(snapshot_dir "$copy")"
  test ! -e "${work_root}/lint_empty_stage_${empty_mode}"
done
echo "PASS [empty_stage_output]"

# 4. Candidate copy failure on stage/StageSaveData.go preserves live battle/, stage/, and version.txt.
copy="$(setup_copy case_copy 1)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_copy"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_copy" 0
copy_hit="${work_root}/candidate_copy_hit"
cat > "${bin_dir}/cp" <<EOF
#!/usr/bin/env bash
dest="\${!#}"
if [[ "\$dest" == */candidate/stage/StageSaveData.go ]]; then
  echo hit > "${copy_hit}"
  exit 19
fi
exec "${real_cp}" "\$@"
EOF
chmod 700 "${bin_dir}/cp"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [copy]: expected nonzero exit" >&2
  exit 1
fi
test -f "$copy_hit"
assert_lint_run_not_called "${work_root}/lint_copy" copy
assert_unchanged copy "$before" "$(snapshot_dir "$copy")"
echo "PASS [copy]"

# 5. Non-directory file or symlink occupying live stage/battle root fails fast before modifying anything.
copy="$(setup_copy case_stage_root_file 0)"
printf 'not-a-directory\n' > "${copy}/stage"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_stage_root_file"
mkdir -p "$bin_dir"
conv_log="${work_root}/conv_stage_root_file.log"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok" "$conv_log"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_stage_root_file" 0
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [stage_root_file]: expected nonzero exit" >&2
  exit 1
fi
test ! -e "$conv_log"
test ! -e "${work_root}/lint_stage_root_file"
assert_unchanged stage_root_file "$before" "$(snapshot_dir "$copy")"

copy="$(setup_copy case_stage_root_symlink 0)"
ln -s "$external_dir" "${copy}/stage"
before="$(snapshot_dir "$copy")"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [stage_root_symlink]: expected nonzero exit" >&2
  exit 1
fi
test ! -e "$conv_log"
test -L "${copy}/stage"
test "$(cat "${external_dir}/outside.txt")" = "external-secret"
assert_unchanged stage_root_symlink "$before" "$(snapshot_dir "$copy")"
echo "PASS [root_non_directory]"

# 6. Directory occupying a generated target path fails cleanly and leaves local data intact.
copy="$(setup_copy case_dir_collision 1)"
rm -f "${copy}/stage/decode.go"
mkdir -p "${copy}/stage/decode.go"
printf 'keep-me\n' > "${copy}/stage/decode.go/keep.txt"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_dir_collision"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_dir_collision" 0
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [dir_collision]: expected nonzero exit" >&2
  exit 1
fi
assert_lint_run_not_called "${work_root}/lint_dir_collision" dir_collision
test -d "${copy}/stage/decode.go"
test ! -e "${copy}/stage/decode.go/decode.go"
assert_unchanged dir_collision "$before" "$(snapshot_dir "$copy")"
echo "PASS [dir_collision]"

# 7. Symlink occupying a generated target path fails cleanly without redirecting writes outside.
copy="$(setup_copy case_symlink_collision 1)"
rm -f "${copy}/battle/decode.go"
outside_target="${work_root}/outside_collision_target.txt"
printf 'ORIGINAL_OUTSIDE\n' > "$outside_target"
ln -s "$outside_target" "${copy}/battle/decode.go"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_symlink_collision"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_symlink_collision" 0
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [symlink_collision]: expected nonzero exit" >&2
  exit 1
fi
assert_lint_run_not_called "${work_root}/lint_symlink_collision" symlink_collision
test -L "${copy}/battle/decode.go"
test "$(cat "$outside_target")" = "ORIGINAL_OUTSIDE"
assert_unchanged symlink_collision "$before" "$(snapshot_dir "$copy")"
echo "PASS [symlink_collision]"

# 8. Stage install failure AFTER live battle/ has already been swapped rolls back both battle/ and stage/.
copy="$(setup_copy case_stage_install_fail 1)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_stage_install_fail"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_stage_install_fail" 0
stage_mv_hit="${work_root}/stage_install_mv_hit"
cat > "${bin_dir}/mv" <<EOF
#!/usr/bin/env bash
if [[ "\$1" == */candidate/stage ]]; then
  echo hit > "${stage_mv_hit}"
  exit 26
fi
exec "${real_mv}" "\$@"
EOF
chmod 700 "${bin_dir}/mv"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [stage_install_fail]: expected nonzero exit" >&2
  exit 1
fi
test -f "$stage_mv_hit"
assert_lint_run_not_called "${work_root}/lint_stage_install_fail" stage_install_fail
assert_unchanged stage_install_fail "$before" "$(snapshot_dir "$copy")"
echo "PASS [stage_install_fail]"

# 9. Post-conversion lint failure with existing stage/ rolls back both battle/ and stage/ (including lint edits).
copy="$(setup_copy case_lint_existing_stage 1)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_lint_existing"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_fail_existing" 23 "$copy"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [lint_existing_stage]: expected nonzero exit" >&2
  exit 1
fi
test -f "${work_root}/lint_fail_existing"
assert_unchanged lint_existing_stage "$before" "$(snapshot_dir "$copy")"
test "$(cat "${external_dir}/outside.txt")" = "external-secret"
echo "PASS [lint_existing_stage]"

# 10. Post-conversion lint failure when stage/ did NOT originally exist removes newly created stage/ completely.
copy="$(setup_copy case_lint_absent_stage 0)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_lint_absent"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_fail_absent" 23 "$copy"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [lint_absent_stage]: expected nonzero exit" >&2
  exit 1
fi
test -f "${work_root}/lint_fail_absent"
test ! -e "${copy}/stage"
test ! -L "${copy}/stage"
assert_unchanged lint_absent_stage "$before" "$(snapshot_dir "$copy")"
echo "PASS [lint_absent_stage]"

# 11. Version-install failure rolls back battle/, stage/, and version.txt.
copy="$(setup_copy case_version_install 1)"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_ver"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_ver" 0
ver_hit="${work_root}/version_mv_hit"
cat > "${bin_dir}/mv" <<EOF
#!/usr/bin/env bash
if [[ "\$1" == */candidate/version.txt ]]; then
  echo hit > "${ver_hit}"
  exit 24
fi
exec "${real_mv}" "\$@"
EOF
chmod 700 "${bin_dir}/mv"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [version_install]: expected nonzero exit" >&2
  exit 1
fi
test -f "$ver_hit"
assert_unchanged version_install "$before" "$(snapshot_dir "$copy")"
echo "PASS [version_install]"

# 12. Rollback failure preserves the transaction backup directory and prints an explicit recovery path.
copy="$(setup_copy case_rollback_fail 1)"
orig_battle_decode="$(sha256_file "${copy}/battle/decode.go")"
orig_stage_decode="$(sha256_file "${copy}/stage/decode.go")"
bin_dir="${work_root}/bin_rollback_fail"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_rollback_fail" 23
rollback_hit="${work_root}/rollback_mv_hit"
rollback_stderr="${work_root}/rollback_stderr.txt"
cat > "${bin_dir}/mv" <<EOF
#!/usr/bin/env bash
if [[ "\$1" == */backup/battle ]]; then
  echo hit > "${rollback_hit}"
  exit 25
fi
exec "${real_mv}" "\$@"
EOF
chmod 700 "${bin_dir}/mv"
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>"$rollback_stderr"; then
  echo "FAIL [rollback_fail]: expected nonzero exit" >&2
  exit 1
fi
test -f "$rollback_hit"
shopt -s nullglob
preserved_tx=("${copy}"/.generate-tx.*)
shopt -u nullglob
if [[ ${#preserved_tx[@]} -ne 1 ]]; then
  echo "FAIL [rollback_fail]: expected exactly 1 preserved .generate-tx.* dir, got ${#preserved_tx[@]}" >&2
  exit 1
fi
grep -Fq "${preserved_tx[0]}" "$rollback_stderr"
test "$(sha256_file "${preserved_tx[0]}/backup/battle/decode.go")" = "$orig_battle_decode"
test "$(sha256_file "${copy}/stage/decode.go")" = "$orig_stage_decode"
echo "PASS [rollback_fail]"

# 13. CI SKIP_LINT=1 path with existing stage/ succeeds, removes obsolete files, preserves fixtures, updates version.
copy="$(setup_copy case_skip_lint 1)"
orig_battle_smoke="$(sha256_file "${copy}/battle/smoke_test.go")"
orig_stage_smoke="$(sha256_file "${copy}/stage/smoke_test.go")"
bin_dir="${work_root}/bin_skip_lint"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_skip" 23
BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=1 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 1.2.3456
test ! -e "${work_root}/lint_skip"
assert_success_state "$copy" "$orig_battle_smoke" 1 "$orig_stage_smoke"
echo "PASS [skip_lint]"

# 14. Normal success with existing stage/ invokes lint once, updates both packages and version.txt.
copy="$(setup_copy case_success_existing 1)"
orig_battle_smoke="$(sha256_file "${copy}/battle/smoke_test.go")"
orig_stage_smoke="$(sha256_file "${copy}/stage/smoke_test.go")"
bin_dir="${work_root}/bin_success_existing"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_ok_existing" 0
BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 1.2.3456
test "$(printf 'fmt\nrun\n')" = "$(cat "${work_root}/lint_ok_existing")"
grep -q '// formatted-by-stub-fmt' "${copy}/battle/decode.go"
grep -q '// formatted-by-stub-fmt' "${copy}/stage/decode.go"
assert_success_state "$copy" "$orig_battle_smoke" 1 "$orig_stage_smoke"
echo "PASS [success_existing_stage]"

# 15. Absent stage/ + unset BA_TOGO_BIN: single unzip, single go install @latest reused for battle & stage.
copy="$(setup_copy case_success_absent_go_install 0)"
orig_battle_smoke="$(sha256_file "${copy}/battle/smoke_test.go")"
bin_dir="${work_root}/bin_go_install"
mkdir -p "$bin_dir"
unzip_log="${work_root}/unzip_calls.log"
go_log="${work_root}/go_calls.log"
conv_log="${work_root}/conv_go_install.log"
stub_template="${work_root}/ba_togo_template"
make_stub_converter "$stub_template" "ok" "ok" "$conv_log"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_ok_absent" 0
cat > "${bin_dir}/unzip" <<EOF
#!/usr/bin/env bash
set -euo pipefail
echo called >> "${unzip_log}"
exec "${real_unzip}" "\$@"
EOF
chmod 700 "${bin_dir}/unzip"
cat > "${bin_dir}/go" <<EOF
#!/usr/bin/env bash
set -euo pipefail
printf '%s|%s\n' "\${GOBIN:-}" "\$*" >> "${go_log}"
if [[ "\$1" != "install" ]]; then
  echo "Unexpected go subcommand: \$*" >&2
  exit 91
fi
if [[ -z "\${GOBIN:-}" || "\${GOBIN}" != */plana-dao-gen.*/bin ]]; then
  echo "Expected GOBIN to point inside temp dir, got: \${GOBIN:-}" >&2
  exit 92
fi
mkdir -p "\$GOBIN"
"${real_cp}" -p "${stub_template}" "\${GOBIN}/ba-togo"
EOF
chmod 700 "${bin_dir}/go"
BA_TOGO_BIN="" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 1.2.3456
test "$(wc -l < "$unzip_log" | tr -d ' ')" = "1"
test "$(wc -l < "$go_log" | tr -d ' ')" = "1"
grep -Fq '|install github.com/arisu-archive/bluearchive-togo/cmd/ba-togo@latest' "$go_log"
test "$(wc -l < "$conv_log" | tr -d ' ')" = "2"
python3 -B - "$conv_log" <<'PY'
import sys

lines = [line.strip().split("|") for line in open(sys.argv[1], encoding="utf-8") if line.strip()]
assert len(lines) == 2, lines
b, s = lines
assert b[0] == "convert" and b[1] == "battle", b
assert s[0] == "convert" and s[1] == "stage", s
assert b[2] == s[2] and b[2].endswith("/DiffableCs/BlueArchive"), (b[2], s[2])
assert b[3] == "MX.GameData.DAO.Battle.LogicEffectDAO,MX.GameData.DAO.Battle.SkillLogicDAO,MX.AppData.DAO.Battle.SkillVisualDAO", b[3]
assert s[3] == "MX.Logic.Battles.StageSaveData.StageSaveData", s[3]
for row in (b, s):
    assert row[4] == "FlatData=github.com/arisu-archive/plana-flatbuffers/go/flatdata", row
    assert row[5] == "go-memorypack", row
    assert row[6] == "github.com/arisu-archive/plana-dao", row
PY
test "$(printf 'fmt\nrun\n')" = "$(cat "${work_root}/lint_ok_absent")"
grep -q '// formatted-by-stub-fmt' "${copy}/battle/decode.go"
grep -q '// formatted-by-stub-fmt' "${copy}/stage/decode.go"
assert_success_state "$copy" "$orig_battle_smoke" 0
echo "PASS [success_absent_stage_and_go_install]"

# 16. Symlinked Go test targets stay unmodified under both lint failure and lint success.
ext_go_orig="${work_root}/ext_go_orig.go"
printf 'package stage_test\n\nimport "testing"\n\nfunc TestSample( t *testing.T ) { t.Parallel() }\n' > "$ext_go_orig"

# 16a. Stub linter failure: read-only lint run fails and external Go symlink target stays untouched.
copy="$(setup_copy case_symlink_go_lint_fail 1)"
ext_go_fail="${work_root}/ext_go_fail_test.go"
"$real_cp" -p "$ext_go_orig" "$ext_go_fail"
ln -s "$ext_go_fail" "${copy}/stage/check_test.go"
before="$(snapshot_dir "$copy")"
bin_dir="${work_root}/bin_symlink_go_fail"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_symlink_go_fail" 23
if BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 9.9.9 2>/dev/null; then
  echo "FAIL [symlink_go_lint_fail]: expected nonzero exit" >&2
  exit 1
fi
test "$(printf 'fmt\nrun\n')" = "$(cat "${work_root}/lint_symlink_go_fail")"
cmp -s "$ext_go_orig" "$ext_go_fail"
assert_unchanged symlink_go_lint_fail "$before" "$(snapshot_dir "$copy")"

# 16b. Stub linter success: generated non-test files are formatted, preserved Go symlink target stays untouched.
copy="$(setup_copy case_symlink_go_lint_ok 1)"
orig_battle_smoke="$(sha256_file "${copy}/battle/smoke_test.go")"
orig_stage_smoke="$(sha256_file "${copy}/stage/smoke_test.go")"
ext_go_ok="${work_root}/ext_go_ok_test.go"
"$real_cp" -p "$ext_go_orig" "$ext_go_ok"
ln -s "$ext_go_ok" "${copy}/stage/check_test.go"
bin_dir="${work_root}/bin_symlink_go_ok"
mkdir -p "$bin_dir"
make_stub_converter "${bin_dir}/ba-togo" "ok" "ok"
make_stub_lint "${bin_dir}/golangci-lint" "${work_root}/lint_symlink_go_ok" 0
BA_TOGO_BIN="${bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 PATH="${bin_dir}:$PATH" \
  "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 1.2.3456
test "$(printf 'fmt\nrun\n')" = "$(cat "${work_root}/lint_symlink_go_ok")"
grep -q '// formatted-by-stub-fmt' "${copy}/battle/decode.go"
grep -q '// formatted-by-stub-fmt' "${copy}/stage/decode.go"
test -L "${copy}/stage/check_test.go"
cmp -s "$ext_go_orig" "$ext_go_ok"
assert_success_state "$copy" "$orig_battle_smoke" 1 "$orig_stage_smoke"
echo "PASS [symlink_go_lint_preservation]"

# 17. Real golangci-lint (when available) formats generated output and leaves symlinked Go targets untouched on failure and success.
if command -v golangci-lint >/dev/null 2>&1; then
  real_bin_dir="${work_root}/bin_real_lint"
  mkdir -p "$real_bin_dir"
  cat > "${real_bin_dir}/ba-togo" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
out_dir=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    -o) out_dir="$2"; shift 2 ;;
    *) shift ;;
  esac
done
pkg="$(basename "$out_dir")"
mkdir -p "$out_dir"
printf 'package %s\n\n// Sample returns the input value.\nfunc Sample( x int )  int { return x }\n' "$pkg" > "$out_dir/decode.go"
EOF
  chmod 700 "${real_bin_dir}/ba-togo"

  # 17a. Real linter failure (unformatted symlinked Go test + unused helper).
  copy="${work_root}/case_real_lint_fail"
  mkdir -p "${copy}/scripts" "${copy}/battle" "${copy}/stage"
  "$real_cp" -p "${repo_root}/scripts/generate.sh" "${copy}/scripts/generate.sh"
  "$real_cp" -p "${repo_root}/.golangci.yml" "${copy}/.golangci.yml"
  "$real_cp" -p "${repo_root}/go.mod" "${copy}/go.mod"
  "$real_cp" -p "${repo_root}/go.sum" "${copy}/go.sum"
  printf '2.0' > "${copy}/version.txt"
  printf 'package battle\n// Prior battle.\n' > "${copy}/battle/decode.go"
  printf 'package stage\n// Prior stage.\n' > "${copy}/stage/decode.go"
  printf 'package stage_test\n\nfunc staleHelper() {}\n' > "${copy}/stage/extra_test.go"
  real_fail_target="${work_root}/real_fail_shared_test.go"
  "$real_cp" -p "$ext_go_orig" "$real_fail_target"
  ln -s "$real_fail_target" "${copy}/stage/check_test.go"
  before="$(snapshot_dir "$copy")"
  if GOMAXPROCS=2 GOFLAGS=-p=2 GOWORK=off BA_TOGO_BIN="${real_bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 \
    "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 3.0 >/dev/null 2>&1; then
    echo "FAIL [real_lint_fail]: expected nonzero exit" >&2
    exit 1
  fi
  cmp -s "$ext_go_orig" "$real_fail_target"
  assert_unchanged real_lint_fail "$before" "$(snapshot_dir "$copy")"

  # 17b. Real linter success (formatted generated files + symlinked Go test untouched).
  copy="${work_root}/case_real_lint_ok"
  mkdir -p "${copy}/scripts" "${copy}/battle" "${copy}/stage"
  "$real_cp" -p "${repo_root}/scripts/generate.sh" "${copy}/scripts/generate.sh"
  "$real_cp" -p "${repo_root}/.golangci.yml" "${copy}/.golangci.yml"
  "$real_cp" -p "${repo_root}/go.mod" "${copy}/go.mod"
  "$real_cp" -p "${repo_root}/go.sum" "${copy}/go.sum"
  printf '2.0' > "${copy}/version.txt"
  printf 'package battle\n// Prior battle.\n' > "${copy}/battle/decode.go"
  printf 'package stage\n// Prior stage.\n' > "${copy}/stage/decode.go"
  real_ok_orig="${work_root}/real_ok_orig_test.go"
  printf 'package stage_test\n\nimport "testing"\n\nfunc TestPreserved(t *testing.T) {\n\tt.Parallel()\n}\n' > "$real_ok_orig"
  real_ok_target="${work_root}/real_ok_shared_test.go"
  "$real_cp" -p "$real_ok_orig" "$real_ok_target"
  ln -s "$real_ok_target" "${copy}/stage/check_test.go"
  GOMAXPROCS=2 GOFLAGS=-p=2 GOWORK=off BA_TOGO_BIN="${real_bin_dir}/ba-togo" DECOMPILED_ZIP="${work_root}/archive.zip" SKIP_LINT=0 \
    "${copy}/scripts/generate.sh" com.YostarJP.BlueArchive 3.0
  cmp -s <(printf '3.0') "${copy}/version.txt"
  grep -Fq 'func Sample(x int) int' "${copy}/battle/decode.go"
  grep -Fq 'func Sample(x int) int' "${copy}/stage/decode.go"
  test -L "${copy}/stage/check_test.go"
  cmp -s "$real_ok_orig" "$real_ok_target"
  assert_no_tx_dirs "$copy"
  echo "PASS [real_golangci_lint_symlink_preservation]"
fi
