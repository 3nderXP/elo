#!/usr/bin/env bash

# Calls functions in lib/ directly, so it can test only the Bash version.

set -euo pipefail

PROJECT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
ELO="$PROJECT_DIR/elo.sh"
TEST_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/elo-addon-cache-tests.XXXXXX")"
trap 'rm -rf -- "$TEST_ROOT"' EXIT
export ELO_HOME="$TEST_ROOT/elo-home"
MODS_DIR="$ELO_HOME/instances/cache-test/mods"
ELO_HASH_LOG="$TEST_ROOT/hash.log"
inventory_file="$TEST_ROOT/inventory"
mkdir -p "$TEST_ROOT/minecraft"

fail() { printf 'not ok - %s\n' "$1" >&2; exit 1; }

"$ELO" init --minecraft-path "$TEST_ROOT/minecraft" >/dev/null
"$ELO" instances create cache-test >/dev/null
for addon in first second; do
  printf '%s\n' "$addon" >"$MODS_DIR/$addon.jar"
  "$ELO" addons adopt cache-test "mods/$addon.jar" --yes >/dev/null
done

for module in utils config instance provider_modrinth provider; do
  # shellcheck source=/dev/null
  source "$PROJECT_DIR/lib/$module.sh"
done

elo_file_sha512() {
  printf 'hash\n' >>"$ELO_HASH_LOG"
  if command -v sha512sum >/dev/null 2>&1; then
    sha512sum "$1" | awk '{print $1}'
  else
    shasum -a 512 "$1" | awk '{print $1}'
  fi
}

list_page() {
  : >"$ELO_HASH_LOG"
  elo_addons_list_inventory_page cache-test "$inventory_file" "$1" "$2"
}

hash_count() { wc -l <"$ELO_HASH_LOG" | tr -d ' '; }

elo_addons_list_inventory cache-test >"$inventory_file"
list_page 0 100 >/dev/null
[[ "$(hash_count)" == "2" ]] || fail "first listing should hash every managed file"

list_page 0 100 >/dev/null
[[ "$(hash_count)" == "0" ]] || fail "unchanged listing should not repeat hashes"

printf 'changed addon content\n' >"$MODS_DIR/first.jar"
output="$(list_page 0 100)"
[[ "$(hash_count)" == "1" ]] || fail "only the changed addon should be rehashed"
[[ "$output" == *modified* ]] || fail "changed addon should be listed as modified"

inventory_count="$(wc -l <"$inventory_file")"
list_page "$((inventory_count - 1))" 10 >/dev/null ||
  fail "a partial final addon page should return success"

[[ -d "$ELO_ADDON_CACHE_DIR/cache-test" ]] || fail "cache should be stored per instance"
"$ELO" instances remove cache-test --yes >/dev/null
[[ ! -e "$ELO_ADDON_CACHE_DIR/cache-test" ]] || fail "removing an instance should remove its cache"

printf 'ok 1 - addon integrity cache\n'
printf '1..1\n'
