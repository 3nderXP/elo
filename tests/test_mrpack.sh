#!/usr/bin/env bash

set -euo pipefail

PROJECT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
export ELO_LANG=en
TEMPORARY_ROOT="${TMPDIR:-/tmp}"
# macOS ends TMPDIR with a slash, and Elo writes paths without repeated ones.
TEST_ROOT="$(mktemp -d "${TEMPORARY_ROOT%/}/elo-mrpack-tests.XXXXXX")"
trap 'rm -rf -- "$TEST_ROOT"' EXIT
# shellcheck source=program.sh
source "$PROJECT_DIR/tests/program.sh"
export ELO_HOME="$TEST_ROOT/elo-home"
mkdir -p "$TEST_ROOT/minecraft" "$TEST_ROOT/downloads"

fail() { printf 'not ok - %s\n' "$1" >&2; exit 1; }
assert_contains() { [[ "$1" == *"$2"* ]] || fail "missing text: $2"; }
assert_not_contains() { [[ "$1" != *"$2"* ]] || fail "unexpected text: $2"; }
assert_file() { [[ -f "$1" ]] || fail "missing file: $1"; }
assert_absent() { [[ ! -e "$1" && ! -L "$1" ]] || fail "unexpected path: $1"; }

printf 'fixture addon\n' >"$TEST_ROOT/downloads/example.jar"
printf 'optional pack\n' >"$TEST_ROOT/downloads/optional.zip"
printf 'server only\n' >"$TEST_ROOT/downloads/server.jar"

use_local_server() {
  python3 "$PROJECT_DIR/tests/fake_modrinth.py" \
    "$TEST_ROOT/address" "$TEST_ROOT/requests.log" "$TEST_ROOT/downloads" &
  PROVIDER_PROCESS=$!
  trap 'kill "$PROVIDER_PROCESS"; rm -rf -- "$TEST_ROOT"' EXIT
  for _ in {1..100}; do
    [[ -f "$TEST_ROOT/address" ]] && break
    sleep 0.1
  done
  ELO_MODRINTH_API="$(cat "$TEST_ROOT/address")"
  export ELO_MODRINTH_API
  FILES_ADDRESS="$ELO_MODRINTH_API"
  MISSING_FILE="$ELO_MODRINTH_API/missing.jar"
}

use_local_server

file_sha512() {
  if command -v sha512sum >/dev/null 2>&1; then
    sha512sum "$1" | awk '{print $1}'
  else
    shasum -a 512 "$1" | awk '{print $1}'
  fi
}

create_pack() {
  local directory="$1" output="$2" unsafe_path="${3:-}"
  local example_hash optional_hash server_hash example_size optional_size server_size path
  example_hash="$(file_sha512 "$TEST_ROOT/downloads/example.jar")"
  optional_hash="$(file_sha512 "$TEST_ROOT/downloads/optional.zip")"
  server_hash="$(file_sha512 "$TEST_ROOT/downloads/server.jar")"
  example_size="$(wc -c <"$TEST_ROOT/downloads/example.jar" | tr -d ' ')"
  optional_size="$(wc -c <"$TEST_ROOT/downloads/optional.zip" | tr -d ' ')"
  server_size="$(wc -c <"$TEST_ROOT/downloads/server.jar" | tr -d ' ')"
  path="${unsafe_path:-mods/example.jar}"
  mkdir -p "$directory/overrides/config" "$directory/client-overrides/config" \
    "$directory/server-overrides/config"
  printf 'base config\n' >"$directory/overrides/config/example.txt"
  printf 'client config\n' >"$directory/client-overrides/config/example.txt"
  mkdir -p "$directory/overrides/logs"
  printf 'ignored root\n' >"$directory/overrides/logs/latest.log"
  printf 'server config\n' >"$directory/server-overrides/config/server.txt"
  jq -n --arg files "$FILES_ADDRESS" --arg missing "$MISSING_FILE" --arg path "$path" --arg example_hash "$example_hash" \
    --arg optional_hash "$optional_hash" --arg server_hash "$server_hash" \
    --argjson example_size "$example_size" --argjson optional_size "$optional_size" \
    --argjson server_size "$server_size" '{
      formatVersion: 1, game: "minecraft", versionId: "pack-1.0",
      name: "Fixture Pack",
      dependencies: {minecraft: "1.21.1", "fabric-loader": "0.16.0"},
      files: [
        {path:$path, hashes:{sha512:$example_hash}, fileSize:$example_size,
          downloads:[$missing,
            $files + "/data/project01/versions/version01/example.jar"],
          env:{client:"required",server:"required"}},
        {path:"resourcepacks/optional.zip", hashes:{sha512:$optional_hash}, fileSize:$optional_size,
          downloads:[$files + "/data/project02/versions/version02/optional.zip"],
          env:{client:"optional",server:"unsupported"}},
        {path:"resourcepacks/optional-copy.zip", hashes:{sha512:$optional_hash}, fileSize:$optional_size,
          downloads:[$files + "/data/project02/versions/version02/optional.zip"],
          env:{client:"optional",server:"unsupported"}},
        {path:"mods/server.jar", hashes:{sha512:$server_hash}, fileSize:$server_size,
          downloads:[$files + "/data/project03/versions/version03/server.jar"],
          env:{client:"unsupported",server:"required"}}
      ]
    }' >"$directory/modrinth.index.json"
  (cd "$directory" && zip -qr "$output" .)
}

"$ELO" init --minecraft-path "$TEST_ROOT/minecraft" >/dev/null
PACK_DIR="$TEST_ROOT/pack"
PACK="$TEST_ROOT/Fixture Pack.mrpack"
create_pack "$PACK_DIR" "$PACK"
cp "$PACK" "$TEST_ROOT/downloads/fixture.mrpack"
file_sha512 "$PACK" >"$TEST_ROOT/downloads/fixture.mrpack.sha512"

"$ELO" instances create api-empty --version unknown --loader unknown >/dev/null
output="$("$ELO" addons install api-empty fixture-pack --yes 2>&1)"
assert_not_contains "$output" "is not empty"
assert_contains "$output" "Modpack installed into instance: api-empty"
assert_file "$ELO_HOME/instances/api-empty/mods/example.jar"
api_config="$(cat "$ELO_HOME/instances/api-empty/instance.conf")"
assert_contains "$api_config" "MINECRAFT_VERSION=1.21.1"
assert_contains "$api_config" "LOADER=fabric"
assert_contains "$api_config" "MODPACK_SOURCE=modrinth:pack01"
assert_contains "$api_config" "MODPACK_SOURCE_VERSION=packver"

"$ELO" instances create bad-api --version unknown --loader unknown >/dev/null
printf '%0128d\n' 0 >"$TEST_ROOT/downloads/fixture.mrpack.sha512"
if "$ELO" addons install bad-api fixture-pack --yes >/dev/null 2>&1; then
  fail "provider install should refuse a modpack archive SHA-512 mismatch"
fi
assert_absent "$ELO_HOME/instances/bad-api/mods/example.jar"
file_sha512 "$PACK" >"$TEST_ROOT/downloads/fixture.mrpack.sha512"

"$ELO" instances create local-empty --version unknown --loader unknown >/dev/null
output="$("$ELO" addons install local-empty "$PACK" --yes 2>&1)"
assert_not_contains "$output" "is not empty"
assert_contains "$output" "Modpack installed into instance: local-empty"
assert_file "$ELO_HOME/instances/local-empty/resourcepacks/optional.zip"

"$ELO" instances create populated --version 1.21.1 --loader fabric >/dev/null
printf 'existing addon\n' >"$ELO_HOME/instances/populated/mods/existing.jar"
output="$("$ELO" addons install populated fixture-pack --dry-run 2>&1)"
assert_contains "$output" "Instance 'populated' is not empty"
assert_contains "$output" "using an empty instance is recommended"
assert_absent "$ELO_HOME/instances/populated/mods/example.jar"
printf 'my pack\n' >"$ELO_HOME/instances/populated/resourcepacks/optional.zip"
output="$("$ELO" addons install populated fixture-pack --yes 2>&1)"
assert_contains "$output" "Files to download: 2"
assert_contains "$output" "You already have these, and they stay as they are: "
assert_contains "$output" "Modpack installed into instance: populated"
assert_file "$ELO_HOME/instances/populated/mods/example.jar"
assert_file "$ELO_HOME/instances/populated/mods/existing.jar"
[[ "$(cat "$ELO_HOME/instances/populated/resourcepacks/optional.zip")" == "my pack" ]] || \
  fail "a modpack should not replace a file of the user"

output="$("$ELO" instances import fixture "$PACK" --yes 2>&1)"
assert_contains "$output" "Fixture Pack (pack-1.0)"
assert_contains "$output" "Optional client files included: 2"
assert_contains "$output" ": logs"
assert_contains "$output" "Ignored server-overrides for client instance import."
assert_contains "$output" "Modpack progress: 1/3 (33%): mods/example.jar"
assert_file "$ELO_HOME/instances/fixture/mods/example.jar"
assert_file "$ELO_HOME/instances/fixture/resourcepacks/optional.zip"
assert_absent "$ELO_HOME/instances/fixture/mods/server.jar"
assert_absent "$ELO_HOME/instances/fixture/logs"
[[ "$(cat "$ELO_HOME/instances/fixture/config/example.txt")" == "client config" ]] || \
  fail "client-overrides should replace base overrides"
instance_config="$(cat "$ELO_HOME/instances/fixture/instance.conf")"
assert_contains "$instance_config" "MINECRAFT_VERSION=1.21.1"
assert_contains "$instance_config" "LOADER=fabric"
assert_contains "$instance_config" "MODPACK_NAME=Fixture Pack"
registry="$(cat "$ELO_HOME/instances/fixture/addons.conf")"
assert_contains "$registry" "modrinth:project01"
assert_contains "$registry" "modrinth:project02"
assert_contains "$registry" "local:"

if "$ELO" instances import fixture "$PACK" --yes >/dev/null 2>&1; then
  fail "import should refuse an existing instance"
fi

UNSAFE_DIR="$TEST_ROOT/unsafe-pack"
UNSAFE_PACK="$TEST_ROOT/unsafe.mrpack"
create_pack "$UNSAFE_DIR" "$UNSAFE_PACK" "../escape.jar"
if "$ELO" instances import unsafe "$UNSAFE_PACK" --yes >/dev/null 2>&1; then
  fail "import should refuse traversal in index paths"
fi
assert_absent "$ELO_HOME/instances/unsafe"
assert_absent "$TEST_ROOT/escape.jar"

BAD_DIR="$TEST_ROOT/bad-pack"
BAD_PACK="$TEST_ROOT/bad-hash.mrpack"
create_pack "$BAD_DIR" "$BAD_PACK"
jq '.files[0].hashes.sha512 = ("0" * 128)' "$BAD_DIR/modrinth.index.json" >"$BAD_DIR/index.tmp"
mv "$BAD_DIR/index.tmp" "$BAD_DIR/modrinth.index.json"
rm -f -- "$BAD_PACK"
(cd "$BAD_DIR" && zip -qr "$BAD_PACK" .)
if "$ELO" instances import bad-hash "$BAD_PACK" --yes >/dev/null 2>&1; then
  fail "import should refuse a SHA-512 mismatch"
fi
assert_absent "$ELO_HOME/instances/bad-hash"
if find "$ELO_HOME/instances" -maxdepth 1 -name '.elo-mrpack-*' | grep . >/dev/null; then
  fail "failed import should remove its staging directory"
fi

printf 'ok 1 - safe atomic Modrinth modpack import\n'

UPDATED="$ELO_HOME/instances/updated"
"$ELO" instances import updated --provider modrinth fixture-pack --yes >/dev/null 2>&1
output="$("$ELO" instances update updated --yes 2>&1)"
assert_contains "$output" "newest"
NEXT_DIR="$TEST_ROOT/next-pack"
NEXT_PACK="$TEST_ROOT/downloads/fixture-2.mrpack"
create_pack "$NEXT_DIR" "$NEXT_PACK"
printf 'next config\n' >"$NEXT_DIR/client-overrides/config/example.txt"
printf 'new file\n' >"$NEXT_DIR/overrides/config/added.txt"
jq '.versionId = "pack-2.0" | del(.files[2])' "$NEXT_DIR/modrinth.index.json" >"$NEXT_DIR/index.tmp"
mv "$NEXT_DIR/index.tmp" "$NEXT_DIR/modrinth.index.json"
rm -f -- "$NEXT_PACK"
(cd "$NEXT_DIR" && zip -qr "$NEXT_PACK" .)
file_sha512 "$NEXT_PACK" >"$NEXT_PACK.sha512"
mkdir -p "$UPDATED/saves/world"
printf 'my world\n' >"$UPDATED/saves/world/level.dat"
printf 'my options\n' >"$UPDATED/options.txt"

output="$("$ELO" instances update updated --dry-run 2>&1)"
assert_contains "$output" "pack-1.0 → pack-2.0"
assert_absent "$UPDATED/config/added.txt"
"$ELO" instances update updated --yes >/dev/null 2>&1
assert_contains "$(cat "$UPDATED/instance.conf")" "MODPACK_VERSION=pack-2.0"
assert_file "$UPDATED/config/added.txt"
assert_absent "$UPDATED/resourcepacks/optional-copy.zip"
[[ "$(cat "$UPDATED/config/example.txt")" == "next config" ]] || fail "the update should bring the new settings"
[[ "$(cat "$UPDATED/options.txt")" == "my options" ]] || fail "the update should keep the options"
[[ "$(cat "$UPDATED/saves/world/level.dat")" == "my world" ]] || fail "the update should keep the worlds"

"$ELO" addons undo updated --yes >/dev/null 2>&1
assert_contains "$(cat "$UPDATED/instance.conf")" "MODPACK_VERSION=pack-1.0"
assert_absent "$UPDATED/config/added.txt"
assert_file "$UPDATED/resourcepacks/optional-copy.zip"
printf 'my own config\n' >"$UPDATED/config/example.txt"
output="$("$ELO" instances update updated "$NEXT_PACK" --yes 2>&1)"
assert_contains "$output" "config/example.txt"
[[ "$(cat "$UPDATED/config/example.txt")" == "my own config" ]] || fail "the update should keep what the user changed"

printf 'ok 2 - modpack update that keeps what the user did\n'
printf '1..2\n'
