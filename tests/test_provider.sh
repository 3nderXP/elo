#!/usr/bin/env bash

set -euo pipefail

PROJECT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
export ELO_LANG=en
TEMPORARY_ROOT="${TMPDIR:-/tmp}"
# macOS ends TMPDIR with a slash, and Elo writes paths without repeated ones.
TEST_ROOT="$(mktemp -d "${TEMPORARY_ROOT%/}/elo-provider-tests.XXXXXX")"
# shellcheck source=program.sh
source "$PROJECT_DIR/tests/program.sh"
REQUESTS="$TEST_ROOT/requests.log"
export ELO_HOME="$TEST_ROOT/elo-home"
mkdir -p "$TEST_ROOT/minecraft"

fail() { printf 'not ok - %s\n' "$1" >&2; exit 1; }
assert_contains() { [[ "$1" == *"$2"* ]] || fail "missing text: $2"; }
assert_file() { [[ -f "$1" ]] || fail "missing file: $1"; }
assert_absent() { [[ ! -e "$1" && ! -L "$1" ]] || fail "unexpected path: $1"; }

start_provider() {
  python3 "$PROJECT_DIR/tests/fake_modrinth.py" "$TEST_ROOT/address" "$REQUESTS" &
  PROVIDER_PROCESS=$!
  trap 'kill "$PROVIDER_PROCESS"; rm -rf -- "$TEST_ROOT"' EXIT
  for _ in {1..100}; do
    [[ -f "$TEST_ROOT/address" ]] && break
    sleep 0.1
  done
  ELO_MODRINTH_API="$(cat "$TEST_ROOT/address")"
  export ELO_MODRINTH_API
}

test_addons() {
  local output
  "$ELO" instances create fabric --version 1.21.1 --loader fabric >/dev/null

  output="$("$ELO" addons provider)"
  assert_contains "$output" "Preferred provider: modrinth"
  output="$("$ELO" addons provider list)"
  assert_contains "$output" "modrinth"
  "$ELO" addons provider set modrinth --yes >/dev/null
  assert_contains "$(cat "$ELO_HOME/config.conf")" "PREFERRED_PROVIDER=modrinth"
  if "$ELO" addons provider set unavailable --yes >/dev/null 2>&1; then
    fail "provider set should refuse an unavailable provider"
  fi

  output="$("$ELO" addons search sodium --type mod --instance fabric)"
  assert_contains "$output" "sodium01"
  assert_contains "$output" "Sodium"
  assert_contains "$(cat "$REQUESTS")" "limit=10"
  output="$("$ELO" addons search no-results --type mod --instance fabric)"
  assert_contains "$output" "info: No addons found."
  "$ELO" addons search fixture-pack --type modpack --instance fabric >/dev/null
  assert_contains "$(cat "$REQUESTS")" "project_type:modpack"

  : >"$REQUESTS"
  "$ELO" addons search psx-core --type shader --instance fabric >/dev/null
  assert_contains "$(cat "$REQUESTS")" "project_type:shader"
  if grep -F 'categories:fabric' "$REQUESTS" >/dev/null; then
    fail "shader search should not inherit the instance mod loader"
  fi
  output="$("$ELO" addons install fabric psx-core --platform iris --dry-run)"
  assert_contains "$output" "PSX-Core Shader"
  assert_contains "$(cat "$REQUESTS")" 'loaders=["iris"]'
  if "$ELO" addons install fabric psx-core --dry-run >/dev/null 2>&1; then
    fail "shader installation should require an explicit platform"
  fi
  if "$ELO" addons install fabric psx-core --platform forge --dry-run >/dev/null 2>&1; then
    fail "shader platform should accept only iris or optifine"
  fi

  curl -fsS "$ELO_MODRINTH_API/files/fabric-api.jar" -o "$ELO_HOME/instances/fabric/mods/fabric-api.jar"
  output="$("$ELO" addons install fabric sodium --dry-run)"
  assert_contains "$output" "Installation plan for sodium in fabric:"
  assert_contains "$output" "Sodium"
  assert_contains "$output" "Fabric API"
  assert_contains "$output" "reuse verified"
  assert_absent "$ELO_HOME/instances/fabric/mods/sodium.jar"
  output="$("$ELO" addons install fabric sodium --yes 2>&1)"
  assert_contains "$output" "warning: Reusing existing verified addon file: fabric-api.jar"
  assert_file "$ELO_HOME/instances/fabric/mods/sodium.jar"
  assert_file "$ELO_HOME/instances/fabric/mods/fabric-api.jar"
  output="$("$ELO" addons list fabric)"
  assert_contains "$output" "Sodium"
  assert_contains "$output" "Fabric API"
  assert_contains "$output" "managed"
  assert_contains "$(cat "$ELO_HOME/instances/fabric/addons.conf")" "modrinth:fabric01_is_dependency="
  if grep -q 'local:.*fabric-api' "$ELO_HOME/instances/fabric/addons.conf"; then
    fail "a verified file should be managed under the name of its provider"
  fi

  printf 'manual\n' >"$ELO_HOME/instances/fabric/mods/manual.jar"
  output="$("$ELO" addons list fabric)"
  assert_contains "$output" "manual.jar"
  assert_contains "$output" "external"
  printf 'long\n' >"$ELO_HOME/instances/fabric/mods/addon-with-a-name-that-is-much-too-long-for-the-table.jar"
  output="$("$ELO" addons list fabric)"
  assert_contains "$output" "..."
  if printf '%s\n' "$output" | awk 'length($0) > 160 { exit 1 }'; then :; else
    fail "addon table should not exceed 160 characters"
  fi
  "$ELO" addons adopt fabric mods/manual.jar --yes >/dev/null
  output="$("$ELO" addons list fabric)"
  assert_contains "$output" "local:"
  assert_contains "$output" "managed"
  if "$ELO" addons adopt fabric mods/manual.jar --yes >/dev/null 2>&1; then
    fail "adopt should refuse an already managed file"
  fi
  printf 'modified\n' >"$ELO_HOME/instances/fabric/mods/sodium.jar"
  output="$("$ELO" addons list fabric)"
  assert_contains "$output" "modified"
  if "$ELO" addons remove fabric sodium --yes >/dev/null 2>&1; then
    fail "identifier uninstall should refuse a modified file"
  fi
  "$ELO" addons remove fabric --file mods/sodium.jar --yes >/dev/null 2>&1
  assert_absent "$ELO_HOME/instances/fabric/mods/sodium.jar"
  "$ELO" addons remove fabric --file mods/manual.jar --yes >/dev/null 2>&1
  assert_absent "$ELO_HOME/instances/fabric/mods/manual.jar"

  assert_file "$ELO_HOME/instances/fabric/mods/fabric-api.jar"
  rm "$ELO_HOME/instances/fabric/mods/fabric-api.jar"
  output="$("$ELO" addons list fabric)"
  assert_contains "$output" "missing"

  "$ELO" instances create orphan --version 1.21.1 --loader fabric >/dev/null
  "$ELO" addons install orphan sodium --yes >/dev/null
  "$ELO" addons install orphan second --yes >/dev/null
  assert_file "$ELO_HOME/instances/orphan/mods/sodium.jar"
  assert_file "$ELO_HOME/instances/orphan/mods/fabric-api.jar"
  if output="$("$ELO" addons remove orphan fabric-api --yes 2>&1)"; then
    fail "removing a required addon should need --force"
  fi
  assert_contains "$output" "Sodium (modrinth:sodium01)"
  assert_contains "$output" "Second Mod (modrinth:second01)"
  assert_contains "$output" "--force"
  if "$ELO" addons remove orphan --file mods/fabric-api.jar --yes >/dev/null 2>&1; then
    fail "removing a required file should need --force"
  fi
  assert_file "$ELO_HOME/instances/orphan/mods/fabric-api.jar"
  if "$ELO" addons remove orphan fabric-api --force </dev/null >/dev/null 2>&1; then
    fail "--force should not replace the regular confirmation"
  fi
  assert_file "$ELO_HOME/instances/orphan/mods/fabric-api.jar"
  "$ELO" instances create forced --version 1.21.1 --loader fabric >/dev/null
  "$ELO" addons install forced sodium --yes >/dev/null
  output="$("$ELO" addons remove forced fabric-api --force --yes 2>&1)"
  assert_contains "$output" "Sodium (modrinth:sodium01)"
  assert_absent "$ELO_HOME/instances/forced/mods/fabric-api.jar"
  assert_file "$ELO_HOME/instances/forced/mods/sodium.jar"

  "$ELO" addons remove orphan sodium --yes >/dev/null
  assert_absent "$ELO_HOME/instances/orphan/mods/sodium.jar"
  assert_file "$ELO_HOME/instances/orphan/mods/second.jar"
  assert_file "$ELO_HOME/instances/orphan/mods/fabric-api.jar"
  output="$("$ELO" addons remove orphan second --yes 2>&1)"
  assert_contains "$output" "Fabric API"
  assert_absent "$ELO_HOME/instances/orphan/mods/second.jar"
  assert_absent "$ELO_HOME/instances/orphan/mods/fabric-api.jar"
  "$ELO" addons undo orphan --yes >/dev/null 2>&1
  "$ELO" addons remove orphan second --keep-dependencies --yes >/dev/null
  assert_absent "$ELO_HOME/instances/orphan/mods/second.jar"
  assert_file "$ELO_HOME/instances/orphan/mods/fabric-api.jar"
}

test_updates() {
  local output mods="$ELO_HOME/instances/updates/mods"
  "$ELO" instances create updates --version 1.21.1 --loader fabric >/dev/null
  mkdir -p "$ELO_HOME/instances/updates/config"
  printf 'my settings\n' >"$ELO_HOME/instances/updates/config/minimap.json"
  curl -fsS "$ELO_MODRINTH_API/files/minimap-1.0.jar" -o "$mods/minimap-1.0.jar"
  output="$("$ELO" addons adopt updates mods/minimap-1.0.jar --yes 2>&1)"
  assert_contains "$output" "Minimap"
  assert_contains "$(cat "$ELO_HOME/instances/updates/addons.conf")" "modrinth:minimap1"

  output="$("$ELO" addons update updates --changelog 2>&1)"
  assert_contains "$output" "2.0"
  assert_contains "$output" "safe"
  assert_contains "$output" "What is new in 2.0"
  output="$("$ELO" addons update updates --channel beta 2>&1)"
  assert_contains "$output" "3.0"
  assert_file "$mods/minimap-1.0.jar"

  "$ELO" addons install updates addition --yes >/dev/null 2>&1
  output="$("$ELO" addons update updates 2>&1)"
  assert_contains "$output" "breaks"
  if "$ELO" addons update updates minimap --yes >/dev/null 2>&1; then
    fail "an update that breaks another addon should need --force"
  fi
  "$ELO" addons update updates --all --yes >/dev/null 2>&1
  assert_file "$mods/minimap-1.0.jar"
  "$ELO" addons check updates >/dev/null || fail "nothing should be wrong yet"
  "$ELO" addons update updates minimap --force --yes >/dev/null 2>&1
  assert_file "$mods/minimap-2.0.jar"
  assert_absent "$mods/minimap-1.0.jar"
  if output="$("$ELO" addons check updates 2>&1)"; then
    fail "check should fail when a mod cannot work"
  fi
  assert_contains "$output" "Minimap Addition"

  output="$("$ELO" addons history updates)"
  assert_contains "$output" "Minimap"
  "$ELO" addons undo updates --yes >/dev/null 2>&1
  assert_file "$mods/minimap-1.0.jar"
  assert_absent "$mods/minimap-2.0.jar"
  "$ELO" addons remove updates addition --keep-dependencies --yes >/dev/null 2>&1

  "$ELO" addons pin updates minimap >/dev/null
  output="$("$ELO" addons update updates --all --yes 2>&1)"
  assert_contains "$output" "Minimap"
  assert_file "$mods/minimap-1.0.jar"
  "$ELO" addons unpin updates minimap >/dev/null
  "$ELO" addons update updates --all --yes >/dev/null 2>&1
  assert_file "$mods/minimap-2.0.jar"
  assert_contains "$(cat "$ELO_HOME/instances/updates/config/minimap.json")" "my settings"
}

test_migration() {
  local output
  "$ELO" instances create migration --version 1.21.1 --loader fabric >/dev/null
  "$ELO" addons install migration sodium --yes >/dev/null
  output="$("$ELO" instances version migration 1.21.2 --migrate --dry-run 2>&1)"
  assert_contains "$output" "Minecraft version upgrade: 1.21.1 → 1.21.2"
  assert_contains "$output" "update"
  assert_file "$ELO_HOME/instances/migration/mods/sodium.jar"
  assert_contains "$(cat "$ELO_HOME/instances/migration/instance.conf")" "MINECRAFT_VERSION=1.21.1"

  "$ELO" instances version migration 1.21.2 --migrate --yes >/dev/null
  assert_absent "$ELO_HOME/instances/migration/mods/sodium.jar"
  assert_absent "$ELO_HOME/instances/migration/mods/fabric-api.jar"
  assert_file "$ELO_HOME/instances/migration/mods/sodium-new.jar"
  assert_file "$ELO_HOME/instances/migration/mods/fabric-api-new.jar"
  assert_contains "$(cat "$ELO_HOME/instances/migration/instance.conf")" "MINECRAFT_VERSION=1.21.2"
  assert_contains "$(cat "$ELO_HOME/instances/migration/addons.conf")" "modrinth:sodium01_version_id=sodiumver-new"
  find "$ELO_HOME/instances/migration/.elo-history" -type f -name sodium.jar | grep . >/dev/null ||
    fail "migration should back up replaced addons"

  output="$("$ELO" instances version migration 1.21.3 --migrate --dry-run 2>&1)"
  assert_contains "$output" "unavailable"
  printf 'modified\n' >"$ELO_HOME/instances/migration/mods/sodium-new.jar"
  output="$("$ELO" instances version migration 1.21.3 --migrate --dry-run 2>&1)"
  assert_contains "$output" "modified"
  assert_contains "$(cat "$ELO_HOME/instances/migration/instance.conf")" "MINECRAFT_VERSION=1.21.2"
}

start_provider
"$ELO" init --minecraft-path "$TEST_ROOT/minecraft" >/dev/null
if (($# == 0)); then
  set -- test_addons test_updates test_migration
fi
number=0
for name in "$@"; do
  "$name"
  number=$((number + 1))
  printf 'ok %d - %s\n' "$number" "$name"
done
printf '1..%d\n' "$number"
