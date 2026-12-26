#!/usr/bin/env bash

set -euo pipefail

PROJECT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
export ELO_LANG=en
TEMPORARY_ROOT="${TMPDIR:-/tmp}"
TEST_ROOT="$(mktemp -d "${TEMPORARY_ROOT%/}/elo-ftb-tests.XXXXXX")"
trap 'rm -rf -- "$TEST_ROOT"' EXIT
# shellcheck source=program.sh
source "$PROJECT_DIR/tests/program.sh"
export ELO_HOME="$TEST_ROOT/elo-home"
INSTANCE="$ELO_HOME/instances/evolution"

fail() { printf 'not ok - %s\n' "$1" >&2; exit 1; }
assert_contains() { [[ "$1" == *"$2"* ]] || fail "missing text: $2"; }
assert_absent() { [[ ! -e "$1" && ! -L "$1" ]] || fail "unexpected path: $1"; }
assert_content() { [[ "$(cat "$1")" == "$2" ]] || fail "$1 is not '$2'"; }

add_file() {
  mkdir -p "$(dirname -- "$TEST_ROOT/files/$1")"
  printf '%s\n' "$2" >"$TEST_ROOT/files/$1"
}

add_file 1.0/mods/example-1.jar "example 1"
add_file 1.0/mods/server.jar "server"
add_file 1.0/config/example.txt "config 1"
add_file 1.0/config/mine.txt "config 1"
add_file 1.0/logs/latest.log "log"
add_file 2.0/mods/example-2.jar "example 2"
add_file 2.0/config/example.txt "config 2"
add_file 2.0/config/mine.txt "config 2"
add_file 2.0/kubejs/main.js "script"

python3 "$PROJECT_DIR/tests/fake_ftb.py" "$TEST_ROOT/address" "$TEST_ROOT/files" &
PROVIDER_PROCESS=$!
trap 'kill "$PROVIDER_PROCESS"; rm -rf -- "$TEST_ROOT"' EXIT
for _ in {1..100}; do
  [[ -f "$TEST_ROOT/address" ]] && break
  sleep 0.1
done
ELO_FTB_API="$(cat "$TEST_ROOT/address")"
export ELO_FTB_API

mkdir -p "$TEST_ROOT/minecraft"
"$ELO" init --minecraft-path "$TEST_ROOT/minecraft" >/dev/null

output="$("$ELO" addons provider list)"
assert_contains "$output" "modrinth"
assert_contains "$output" "ftb (only modpacks)"
if output="$("$ELO" addons provider set ftb --yes 2>&1)"; then
  fail "a provider without mods became the preferred one"
fi
assert_contains "$output" "'ftb' only has modpacks"

output="$("$ELO" addons search evolution --provider ftb)"
assert_contains "$output" "fixture-evolution"
assert_contains "$output" "Fixture Evolution"
output="$("$ELO" addons search evolution --provider ftb --type mod 2>&1)"
assert_contains "$output" "No addons found."

output="$("$ELO" instances import evolution fixture-evolution --provider ftb --pack-version 1.0 --yes 2>&1)"
assert_contains "$output" "Fixture Evolution (1.0)"
assert_contains "$output" ": logs"
assert_content "$INSTANCE/mods/example-1.jar" "example 1"
assert_absent "$INSTANCE/mods/server.jar"
assert_absent "$INSTANCE/logs"
config="$(cat "$INSTANCE/instance.conf")"
assert_contains "$config" "LOADER=neoforge"
assert_contains "$config" "LOADER_VERSION=21.1.2"
assert_contains "$config" "MODPACK_SOURCE=ftb:125"
assert_contains "$config" "MODPACK_SOURCE_VERSION=125-11"

printf 'mine\n' >"$INSTANCE/config/mine.txt"
output="$("$ELO" instances update evolution --yes 2>&1)"
assert_contains "$output" "Fixture Evolution updated to 2.0."
assert_absent "$INSTANCE/mods/example-1.jar"
assert_content "$INSTANCE/mods/example-2.jar" "example 2"
assert_content "$INSTANCE/config/example.txt" "config 2"
assert_content "$INSTANCE/config/mine.txt" "mine"
assert_content "$INSTANCE/kubejs/main.js" "script"
output="$("$ELO" instances update evolution --yes 2>&1)"
assert_contains "$output" "already at the newest version"

"$ELO" addons undo evolution --yes >/dev/null 2>&1
assert_content "$INSTANCE/mods/example-1.jar" "example 1"
assert_content "$INSTANCE/config/mine.txt" "mine"

"$ELO" instances create together --version 1.21.1 --loader neoforge >/dev/null
"$ELO" addons install together 125 --provider ftb --yes >/dev/null 2>&1
assert_content "$ELO_HOME/instances/together/mods/example-2.jar" "example 2"

printf 'ok - modpacks of Feed The Beast\n'
