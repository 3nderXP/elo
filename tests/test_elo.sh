#!/usr/bin/env bash

set -euo pipefail

PROJECT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
export ELO_LANG=en
TEMPORARY_ROOT="${TMPDIR:-/tmp}"
# macOS ends TMPDIR with a slash, and Elo writes paths without repeated ones.
TEST_ROOT="$(mktemp -d "${TEMPORARY_ROOT%/}/elo-tests.XXXXXX")"
trap 'rm -rf -- "$TEST_ROOT"' EXIT
# shellcheck source=program.sh
source "$PROJECT_DIR/tests/program.sh"

pass_count=0

pass() {
  pass_count=$((pass_count + 1))
  printf 'ok %d - %s\n' "$pass_count" "$1"
}

fail() {
  printf 'not ok - %s\n' "$1" >&2
  exit 1
}

assert_file() {
  [[ -f "$1" ]] || fail "expected file: $1"
}

assert_absent() {
  [[ ! -e "$1" && ! -L "$1" ]] || fail "path should be absent: $1"
}

assert_contains() {
  local text="$1"
  local expected="$2"
  [[ "$text" == *"$expected"* ]] || fail "text does not contain '$expected'"
}

assert_link_target() {
  local link="$1"
  local expected="$2"
  [[ -L "$link" ]] || fail "expected symlink: $link"
  [[ "$(readlink "$link")" == "$expected" ]] || fail "incorrect target for $link"
}

setup_environment() {
  local name="$1"
  export ELO_HOME="$TEST_ROOT/$name/elo-home"
  MINECRAFT_PATH="$TEST_ROOT/$name/minecraft"
  mkdir -p -- "$MINECRAFT_PATH"
  "$ELO" init --minecraft-path "$MINECRAFT_PATH" >/dev/null
}

test_instance_lifecycle() {
  local output
  setup_environment lifecycle

  mkdir -p -- "$MINECRAFT_PATH/mods"
  printf 'original\n' >"$MINECRAFT_PATH/mods/original.txt"
  mkdir -p -- "$MINECRAFT_PATH/saves/OriginalWorld"
  printf 'level\n' >"$MINECRAFT_PATH/saves/OriginalWorld/level.dat"

  "$ELO" instances create alpha --version 1.20.1 --loader fabric >/dev/null
  "$ELO" instances create beta --version 1.21 --loader neoforge >/dev/null
  printf 'alpha\n' >"$ELO_HOME/instances/alpha/mods/alpha.txt"
  printf 'beta\n' >"$ELO_HOME/instances/beta/mods/beta.txt"

  output="$("$ELO" instances list)"
  assert_contains "$output" "alpha"
  assert_contains "$output" "1.20.1"

  "$ELO" instances activate alpha --yes >/dev/null
  assert_link_target "$MINECRAFT_PATH/mods" "$ELO_HOME/instances/alpha/mods"
  assert_file "$ELO_HOME/backups/original/mods.bak/original.txt"
  assert_link_target "$MINECRAFT_PATH/saves" "$ELO_HOME/instances/alpha/saves"
  assert_file "$ELO_HOME/backups/original/saves.bak/OriginalWorld/level.dat"

  "$ELO" instances activate beta --yes >/dev/null
  assert_link_target "$MINECRAFT_PATH/mods" "$ELO_HOME/instances/beta/mods"
  assert_file "$ELO_HOME/backups/original/mods.bak/original.txt"

  output="$("$ELO" status)"
  assert_contains "$output" "Active instance: beta"
  assert_contains "$output" "kept safe"

  "$ELO" instances reset --yes >/dev/null
  assert_file "$MINECRAFT_PATH/mods/original.txt"
  assert_file "$MINECRAFT_PATH/saves/OriginalWorld/level.dat"
  [[ ! -L "$MINECRAFT_PATH/mods" ]] || fail "mods should no longer be a symlink"
  assert_absent "$MINECRAFT_PATH/resourcepacks"

  pass "link, switch, and reset preserve the original state"
}

test_switch_releases_old_paths() {
  local output
  setup_environment old-paths
  printf 'original\n' >"$MINECRAFT_PATH/options.txt"
  "$ELO" instances create modpack >/dev/null
  "$ELO" instances create plain >/dev/null
  printf 'modpack\n' >"$ELO_HOME/instances/modpack/options.txt"
  printf 'MANAGED_PATHS=options.txt\n' >>"$ELO_HOME/instances/modpack/instance.conf"

  "$ELO" instances activate modpack --yes >/dev/null
  assert_link_target "$MINECRAFT_PATH/options.txt" "$ELO_HOME/instances/modpack/options.txt"
  "$ELO" instances activate plain --yes >/dev/null
  assert_link_target "$MINECRAFT_PATH/options.txt" "$ELO_HOME/instances/plain/options.txt"
  printf 'plain\n' >"$MINECRAFT_PATH/options.txt"
  [[ "$(cat "$ELO_HOME/instances/modpack/options.txt")" == "modpack" ]] || fail "each instance should have its own options.txt"
  "$ELO" status >/dev/null || fail "status should be consistent after a switch"
  "$ELO" instances reset --yes >/dev/null
  [[ "$(cat "$MINECRAFT_PATH/options.txt")" == "original" ]] || fail "options.txt should be the original"

  # What earlier versions left behind after a switch and a reset.
  mv -- "$MINECRAFT_PATH/options.txt" "$ELO_HOME/backups/original/options.txt.bak"
  ln -s -- "$ELO_HOME/instances/modpack/options.txt" "$MINECRAFT_PATH/options.txt"
  printf 'ORIGINAL_options.txt=backed_up\nLINKED_options.txt=modpack\n' >"$ELO_HOME/state.conf"
  output="$("$ELO" instances reset --yes)"
  assert_contains "$output" "Your files are back in Minecraft"
  [[ "$(cat "$MINECRAFT_PATH/options.txt")" == "original" ]] || fail "reset should restore options.txt"

  pass "switch and reset release paths of earlier instances"
}

test_reset_requires_minecraft_directory() {
  local records
  setup_environment unmounted
  mkdir -p -- "$MINECRAFT_PATH/saves/World"
  "$ELO" instances create alpha >/dev/null
  "$ELO" instances activate alpha --yes >/dev/null
  records="$(cat "$ELO_HOME/state.conf")"

  mv -- "$MINECRAFT_PATH" "$MINECRAFT_PATH-unmounted"
  if "$ELO" instances reset --yes >/dev/null 2>&1; then
    fail "reset should refuse a missing Minecraft directory"
  fi
  [[ "$(cat "$ELO_HOME/state.conf")" == "$records" ]] || fail "a refused reset should keep the records"

  mv -- "$MINECRAFT_PATH-unmounted" "$MINECRAFT_PATH"
  "$ELO" instances reset --yes >/dev/null
  [[ -d "$MINECRAFT_PATH/saves/World" ]] || fail "saves should be restored"

  pass "reset keeps its records while the Minecraft directory is missing"
}

test_instance_records() {
  local output config
  setup_environment records

  output="$("$ELO" instances list)"
  assert_contains "$output" "No instances found."

  "$ELO" instances create alpha --version 1.20.1 --loader fabric >/dev/null
  "$ELO" instances create beta >/dev/null
  config="$(cat "$ELO_HOME/instances/alpha/instance.conf")"
  assert_contains "$config" "INSTANCE_NAME=alpha"
  assert_contains "$config" "MINECRAFT_VERSION=1.20.1"
  assert_contains "$config" "LOADER=fabric"
  output="$("$ELO" instances list)"
  assert_contains "$output" "alpha                    1.20.1       fabric       -"
  assert_contains "$output" "beta                     unknown      vanilla      -"

  for name in alpha "two words" ../escape a/b ""; do
    if "$ELO" instances create "$name" >/dev/null 2>&1; then
      fail "instance name should be refused: '$name'"
    fi
  done
  assert_absent "$ELO_HOME/escape"

  if "$ELO" instances remove alpha </dev/null >/dev/null 2>&1; then
    fail "non-interactive removal should require --yes"
  fi
  assert_file "$ELO_HOME/instances/alpha/instance.conf"
  "$ELO" instances remove alpha --yes >/dev/null
  assert_absent "$ELO_HOME/instances/alpha"
  assert_file "$ELO_HOME/instances/beta/instance.conf"

  if "$ELO" init --minecraft-path "$MINECRAFT_PATH" >/dev/null 2>&1; then
    fail "a second initialization should be refused"
  fi
  export ELO_HOME="$TEST_ROOT/records/other-home"
  if "$ELO" init --minecraft-path "$TEST_ROOT/records/missing" >/dev/null 2>&1; then
    fail "a missing Minecraft directory should be refused"
  fi
  assert_absent "$ELO_HOME"

  pass "instances are created, listed, and removed safely"
}

test_replace_mode() {
  setup_environment replace
  mkdir -p -- "$MINECRAFT_PATH/config"
  printf 'original\n' >"$MINECRAFT_PATH/config/options.txt"
  "$ELO" instances create replace-test >/dev/null

  "$ELO" instances activate replace-test --mode replace --yes >/dev/null
  assert_link_target "$MINECRAFT_PATH/config" "$ELO_HOME/instances/replace-test/config"
  assert_absent "$ELO_HOME/backups/original/config.bak"

  "$ELO" instances reset --yes >/dev/null
  assert_absent "$MINECRAFT_PATH/config"

  pass "replace mode does not create unavailable restoration data"
}

test_foreign_symlink_is_protected() {
  local foreign="$TEST_ROOT/foreign-target"
  setup_environment foreign-link
  mkdir -p -- "$foreign"
  ln -s -- "$foreign" "$MINECRAFT_PATH/mods"
  "$ELO" instances create alpha >/dev/null

  if "$ELO" instances activate alpha --yes >/dev/null 2>&1; then
    fail "external symlink should prevent activation"
  fi
  assert_link_target "$MINECRAFT_PATH/mods" "$foreign"

  pass "external symlink is never removed"
}

test_remove_requires_reset() {
  setup_environment remove
  "$ELO" instances create alpha >/dev/null
  "$ELO" instances activate alpha --yes >/dev/null

  if "$ELO" instances remove alpha --yes >/dev/null 2>&1; then
    fail "active instance should not be removed without --reset"
  fi
  "$ELO" instances remove alpha --reset --yes >/dev/null
  assert_absent "$ELO_HOME/instances/alpha"

  pass "removing an active instance requires reset"
}

test_paths_with_spaces() {
  setup_environment "paths with spaces"
  mkdir -p -- "$MINECRAFT_PATH/mods"
  printf 'original\n' >"$MINECRAFT_PATH/mods/original.txt"
  "$ELO" instances create alpha >/dev/null

  "$ELO" instances activate alpha --yes >/dev/null
  assert_link_target "$MINECRAFT_PATH/mods" "$ELO_HOME/instances/alpha/mods"
  "$ELO" instances reset --yes >/dev/null
  assert_file "$MINECRAFT_PATH/mods/original.txt"

  pass "paths containing spaces are preserved"
}

test_version_command() {
  local output

  output="$("$ELO" version)"
  assert_contains "$output" "Elo "

  [[ "$output" == "$("$ELO" --version)" ]] || fail "--version should match version"
  [[ "$output" == "$("$ELO" -v)" ]] || fail "-v should match version"

  output="$("$ELO" help version)"
  assert_contains "$output" "elo version"
  assert_contains "$output" "elo -v"

  if "$ELO" version extra-arg >/dev/null 2>&1; then
    fail "version should reject unexpected arguments"
  fi

  pass "version prints the installed release with -v/--version aliases"
}

test_instance_version_change() {
  local output config
  setup_environment version-change
  "$ELO" instances create alpha --version 1.21.1 --loader fabric >/dev/null

  output="$("$ELO" instances version alpha 1.20.1 --dry-run 2>&1)"
  assert_contains "$output" "Minecraft version downgrade: 1.21.1 → 1.20.1"
  config="$(cat "$ELO_HOME/instances/alpha/instance.conf")"
  assert_contains "$config" "MINECRAFT_VERSION=1.21.1"

  if "$ELO" instances version alpha 1.20.1 >/dev/null 2>&1; then
    fail "version change should require confirmation"
  fi
  "$ELO" instances version alpha 1.20.1 --yes >/dev/null 2>&1
  config="$(cat "$ELO_HOME/instances/alpha/instance.conf")"
  assert_contains "$config" "MINECRAFT_VERSION=1.20.1"

  pass "instance version changes classify direction and require confirmation"
}

test_legacy_commands_are_removed() {
  local output

  if output="$("$ELO" new alpha 2>&1)"; then
    fail "legacy instance command should be rejected"
  fi
  assert_contains "$output" "Unknown command: new"
  if output="$("$ELO" install alpha sodium 2>&1)"; then
    fail "legacy addon command should be rejected"
  fi
  assert_contains "$output" "Unknown command: install"
  if output="$("$ELO" uninstall alpha sodium 2>&1)"; then
    fail "root uninstall should never accept addon arguments"
  fi
  if output="$("$ELO" uninstall --yes 2>&1)"; then
    fail "self-uninstall should refuse a source checkout"
  fi
  assert_contains "$output" "did not come from the installer"

  pass "legacy flat commands are rejected"
}

test_interactive_mode_requires_terminal() {
  local output

  if output="$("$ELO" 2>&1)"; then
    fail "interactive mode should refuse non-terminal input"
  fi
  assert_contains "$output" "Interactive mode requires a terminal"

  pass "no-argument mode is reserved for an interactive terminal"
}

test_confirmation_is_required() {
  setup_environment confirmation
  "$ELO" instances create alpha >/dev/null

  if "$ELO" instances activate alpha >/dev/null 2>&1; then
    fail "non-interactive activation should require --yes"
  fi
  assert_absent "$MINECRAFT_PATH/mods"

  "$ELO" instances activate alpha --yes >/dev/null
  if "$ELO" instances reset >/dev/null 2>&1; then
    fail "non-interactive reset should require --yes"
  fi
  assert_link_target "$MINECRAFT_PATH/mods" "$ELO_HOME/instances/alpha/mods"
  "$ELO" instances reset --yes >/dev/null

  pass "state-changing operations require confirmation"
}

test_play_opens_the_launcher() {
  local launcher output
  setup_environment play
  launcher="$TEST_ROOT/play/my launcher"
  printf '#!/bin/sh\necho opened >>"%s.log"\n' "$launcher" >"$launcher"
  chmod +x "$launcher"
  "$ELO" instances create alpha --version 1.21.1 --loader fabric >/dev/null
  mkdir -p "$MINECRAFT_PATH/versions/Fabric 1.21.1"
  printf '{"id": "Fabric 1.21.1", "jar": "1.21.1"}\n' >"$MINECRAFT_PATH/versions/Fabric 1.21.1/Fabric 1.21.1.json"

  if "$ELO" instances play alpha --yes --launcher "$launcher-typo" >/dev/null 2>&1; then
    fail "a launcher that does not exist was accepted"
  fi
  assert_absent "$MINECRAFT_PATH/mods"

  output="$("$ELO" instances play alpha --yes --launcher "$launcher")"
  assert_contains "$output" 'Play opens my launcher, and you start the game there'
  assert_contains "$output" 'Minecraft 1.21.1 with Fabric'
  assert_link_target "$MINECRAFT_PATH/mods" "$ELO_HOME/instances/alpha/mods"
  "$ELO" instances play alpha --yes >/dev/null
  [[ "$(wc -l <"$launcher.log")" -eq 2 ]] || fail "the launcher was not remembered"

  pass "play activates the instance and opens the launcher"
}

all_tests=(
  test_instance_records
  test_instance_lifecycle
  test_switch_releases_old_paths
  test_play_opens_the_launcher
  test_reset_requires_minecraft_directory
  test_replace_mode
  test_foreign_symlink_is_protected
  test_remove_requires_reset
  test_paths_with_spaces
  test_version_command
  test_confirmation_is_required
  test_instance_version_change
  test_interactive_mode_requires_terminal
  test_legacy_commands_are_removed
)

if (($# == 0)); then
  set -- "${all_tests[@]}"
fi
for test_name in "$@"; do
  "$test_name"
done

printf '1..%d\n' "$pass_count"
