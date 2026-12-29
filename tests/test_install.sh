#!/usr/bin/env bash

set -euo pipefail

unset ELO_TERMINAL ELO_REPOSITORY ELO_REF ELO_INSTALL_DIR ELO_BIN_DIR ELO_INSTALL_DELEGATED
PROJECT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)"
TEMPORARY_ROOT="${TMPDIR:-/tmp}"
TEST_ROOT="$(mktemp -d "${TEMPORARY_ROOT%/}/elo-install-tests.XXXXXX")"
TEST_ROOT="$(cd -- "$TEST_ROOT" && pwd -P)"
# A terminal that a test opened stays open, as a real one does.
trap 'pkill -f -- "$TEST_ROOT" || true; rm -rf -- "$TEST_ROOT"' EXIT

fail() { printf 'not ok - %s\n' "$1" >&2; exit 1; }
assert_file() { [[ -f "$1" ]] || fail "missing file: $1"; }
assert_absent() { [[ ! -e "$1" && ! -L "$1" ]] || fail "unexpected path: $1"; }
assert_line() { grep -Fx -- "$2" "$1" >/dev/null || fail "missing line in $1: $2"; }
assert_version() {
  local found
  found="$("$COMMAND" --version)"
  [[ "$found" == "Elo $1" ]] || fail "expected Elo $1, found $found"
}

case "$(uname -s)" in Darwin) SYSTEM=darwin ;; *) SYSTEM=linux ;; esac
case "$(uname -m)" in arm64 | aarch64) MACHINE=arm64 ;; *) MACHINE=amd64 ;; esac
ARCHIVE="elo_${SYSTEM}_$MACHINE.tar.gz"
REMOTE="$TEST_ROOT/remote"
FAKE_BIN="$TEST_ROOT/fake bin"
export REMOTE
mkdir -p "$FAKE_BIN" "$REMOTE/scripts"

checksum() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1"; else shasum -a 256 "$1"; fi
}

# Publishes a version in the place that the fake curl reads.
publish() {
  local version="$1" folder="$REMOTE/$1" program="$TEST_ROOT/build/$1"
  mkdir -p "$folder" "$program" "$REMOTE/scripts/$version"
  (cd "$PROJECT_DIR" && go build -ldflags "-X main.version=$version" -o "$program/elo" ./cmd/elo)
  tar -czf "$folder/$ARCHIVE" -C "$program" elo
  (cd "$folder" && checksum "$ARCHIVE" >checksums.txt)
  cp "$PROJECT_DIR/install.sh" "$REMOTE/scripts/$version/install.sh"
}

cat >"$FAKE_BIN/curl" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
output="" format="" address=""
while (($# > 0)); do
  case "$1" in
    -o) output="$2"; shift 2 ;;
    -w) format="$2"; shift 2 ;;
    -*) shift ;;
    *) address="$1"; shift ;;
  esac
done
case "$address" in
  */releases/latest)
    printf 'https://github.com/3nderXP/elo/releases/tag/%s\n' "$(cat "$REMOTE/newest")"
    exit
    ;;
  https://github.com/3nderXP/elo/releases/download/*) file="$REMOTE/${address#*/download/}" ;;
  https://raw.githubusercontent.com/3nderXP/elo/*) file="$REMOTE/scripts/${address#*3nderXP/elo/}" ;;
  *) exit 6 ;;
esac
status=200
if [[ -f "$file" ]]; then cp "$file" "$output"; else status=404; fi
[[ -z "$format" ]] || printf '%s\n' "$status"
[[ "$status" == 200 || -n "$format" ]]
EOF
cat >"$FAKE_BIN/kitty" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$@" >"$TERMINAL_LOG"
EOF
cp "$FAKE_BIN/kitty" "$FAKE_BIN/warp-terminal"
# Only opens a program after an option that Elo cannot guess.
cat >"$FAKE_BIN/myterm" <<'EOF'
#!/usr/bin/env bash
[[ "$1" == --run ]] || exit 1
exec python3 -c 'import pty, sys; pty.spawn(sys.argv[1:])' "$2"
EOF
chmod +x "$FAKE_BIN"/*
export TERMINAL_LOG="$TEST_ROOT/terminal.log"
export PATH="$FAKE_BIN:$PATH"
export ELO_LANG=en
# Answers must never come from the terminal of whoever runs the tests.
export TERM_PROGRAM=kitty
# HOME changes for each test, and Go would download everything again.
GOPATH="$(go env GOPATH)" GOCACHE="$(go env GOCACHE)" GOMODCACHE="$(go env GOMODCACHE)"
export GOPATH GOCACHE GOMODCACHE

publish v9.0.0
publish v9.1.0
printf 'v9.0.0\n' >"$REMOTE/newest"

use_new_home() {
  export HOME="$TEST_ROOT/$1 home"
  export XDG_DATA_HOME="$HOME/data"
  export ELO_HOME="$HOME/.elo"
  export ELO_APPLICATIONS_DIR="$HOME/applications"
  INSTALL_DIR="$XDG_DATA_HOME/elo"
  BIN_DIR="$HOME/.local/bin"
  COMMAND="$BIN_DIR/elo"
  MINECRAFT="$HOME/.minecraft"
  SHORTCUT="$ELO_APPLICATIONS_DIR/elo.desktop"
  LAUNCHER="$INSTALL_DIR/current/elo"
  [[ "$SYSTEM" != darwin ]] || SHORTCUT="$ELO_APPLICATIONS_DIR/Elo.app"
  mkdir -p "$MINECRAFT/mods"
  printf 'original\n' >"$MINECRAFT/mods/original.txt"
}

install_elo() { "$PROJECT_DIR/install.sh" "$@" </dev/null; }

count_releases() {
  find "$INSTALL_DIR/releases" -mindepth 1 -maxdepth 1 -name '[0-9]*' | wc -l | tr -d ' '
}

# The last version in Bash, as its installer leaves it. Its code comes from the tag.
make_bash_installation() {
  local release="$INSTALL_DIR/releases/20260101000000-1"
  mkdir -p "$release" "$BIN_DIR" "$ELO_APPLICATIONS_DIR" "$INSTALL_DIR/tools/gum-0.17.0"
  git -C "$PROJECT_DIR" archive v0.6.3 elo.sh lib assets | tar -x -C "$release" ||
    fail "this test needs the tag: git fetch origin tag v0.6.3"
  printf '#!/usr/bin/env bash\nprintf "gum\\n"\n' >"$INSTALL_DIR/tools/gum-0.17.0/gum"
  chmod +x "$INSTALL_DIR/tools/gum-0.17.0/gum"
  ln -s "$release" "$INSTALL_DIR/current"
  ln -s "$INSTALL_DIR/current/elo.sh" "$COMMAND"
  cat >"$INSTALL_DIR/install.conf" <<EOF
REPOSITORY=3nderXP/elo
BIN_DIR=$BIN_DIR
GUM_PATH=$INSTALL_DIR/tools/gum-0.17.0/gum
SHORTCUT_ENABLED=1
SHORTCUT_PATH=$ELO_APPLICATIONS_DIR/elo.desktop
TERMINAL_ID=kitty
TERMINAL_COMMAND=$FAKE_BIN/kitty
TERMINAL_MODE=direct
WARP_CONFIG_PATH=
CURRENT_VERSION=v0.6.3
EOF
  printf '[Desktop Entry]\nExec="%s"\nX-Elo-Managed=true\n' \
    "$INSTALL_DIR/current/lib/launcher.sh" >"$ELO_APPLICATIONS_DIR/elo.desktop"
}

test_first_installation() {
  use_new_home first
  install_elo >/dev/null 2>&1
  assert_version v9.0.0
  assert_file "$INSTALL_DIR/current/assets/branding/shortcut-icon.png"
  assert_line "$INSTALL_DIR/install.conf" "BIN_DIR=$BIN_DIR"
  assert_line "$INSTALL_DIR/install.conf" "CURRENT_VERSION=v9.0.0"
  [[ -e "$SHORTCUT" ]] || fail "the shortcut was not created"
  "$COMMAND" launch
  # The terminal in use comes first, except on macOS, where TERM_PROGRAM decides too.
  assert_line "$TERMINAL_LOG" "$LAUNCHER"
}

# The script comes through a pipe, as in the command of the README.
test_guide_opens_only_for_who_arrives() {
  local install='cat "$0" | bash'
  use_new_home guide
  python3 "$PROJECT_DIR/tests/in_terminal.py" "Setup guide" bash -c "$install" "$PROJECT_DIR/install.sh" ||
    fail "the first installation should open the guide"
  assert_absent "$ELO_HOME/config.conf"
  if python3 "$PROJECT_DIR/tests/in_terminal.py" "Setup guide" bash -c "$install" "$PROJECT_DIR/install.sh" 2>/dev/null; then
    fail "another installation should not open the guide"
  fi
}

test_shortcut_choices() {
  install_elo --no-shortcut >/dev/null 2>&1
  assert_absent "$SHORTCUT"
  install_elo >/dev/null 2>&1
  assert_absent "$SHORTCUT"
  install_elo --terminal warp-terminal >/dev/null 2>&1
  local warp="$XDG_DATA_HOME/warp-terminal/launch_configurations/elo-cli.yaml"
  [[ "$SYSTEM" != darwin ]] || warp="$HOME/.warp/launch_configurations/elo-cli.yaml"
  assert_file "$warp"
  "$COMMAND" launch
  assert_line "$TERMINAL_LOG" 'warp://launch/Elo%20CLI'
  "$COMMAND" shortcut set kitty >/dev/null
  assert_absent "$warp"
  "$COMMAND" launch
  assert_line "$TERMINAL_LOG" "$LAUNCHER"
  install_elo --configure-shortcut --terminal kitty >/dev/null 2>&1
  [[ "$(count_releases)" == 2 ]] || fail "old releases should be deleted"
}

# The window of the test has to be a real terminal, and Ctrl+C keeps the last choice.
test_unknown_terminals_are_tested() {
  local try='"$0" shortcut set "$1" || true'
  python3 "$PROJECT_DIR/tests/in_terminal.py" "Did a window of myterm open" bash -c "$try" "$COMMAND" "myterm --run {cmd}" ||
    fail "the test window should open"
  python3 "$PROJECT_DIR/tests/in_terminal.py" "there you type elo" bash -c "$try" "$COMMAND" myterm ||
    fail "a terminal that does not open programs should open alone"
  assert_line "$INSTALL_DIR/install.conf" "TERMINAL_MODE=by-hand"
  "$COMMAND" shortcut set "myterm --run {cmd}" >/dev/null 2>&1
  assert_line "$INSTALL_DIR/install.conf" "TERMINAL_ARGUMENTS=--run {cmd}"
  [[ -z "$(find "$INSTALL_DIR" -maxdepth 1 -name '.trial-*')" ]] || fail "the test left its files"
  "$COMMAND" shortcut set kitty >/dev/null
}

test_bash_version_updates_to_go() {
  use_new_home upgrade
  make_bash_installation
  mkdir -p "$INSTALL_DIR/releases/user-data"
  ln -s "$INSTALL_DIR/tools/gum-0.17.0/gum" "$BIN_DIR/gum"
  "$COMMAND" init --minecraft-path "$MINECRAFT" >/dev/null
  "$COMMAND" instances create alpha >/dev/null
  printf 'world\n' >"$ELO_HOME/instances/alpha/saves/world.txt"
  "$COMMAND" instances activate alpha --yes >/dev/null 2>&1

  "$COMMAND" update --yes >/dev/null 2>&1 || fail "the Bash version could not update"
  assert_version v9.0.0
  "$COMMAND" status >/dev/null || fail "the links should still be right"
  assert_file "$MINECRAFT/saves/world.txt"
  assert_file "$ELO_HOME/backups/original/mods.bak/original.txt"
  [[ -d "$INSTALL_DIR/releases/user-data" ]] || fail "unknown folders should be kept"
  [[ -d "$INSTALL_DIR/releases/20260101000000-1" ]] || fail "the previous release should be kept"
  assert_file "$INSTALL_DIR/tools/gum-0.17.0/gum"
}

test_gum_leaves_with_the_last_bash_release() {
  install_elo --ref v9.1.0 >/dev/null 2>&1
  assert_absent "$INSTALL_DIR/releases/20260101000000-1"
  assert_absent "$INSTALL_DIR/tools"
  [[ "$("$BIN_DIR/gum")" == gum ]] || fail "the shared Gum command should still work"
  install_elo --ref v9.0.0 >/dev/null 2>&1
}

test_old_shortcuts_still_open() {
  rm -f "$TERMINAL_LOG"
  "$INSTALL_DIR/current/lib/launcher.sh"
  assert_line "$TERMINAL_LOG" "$LAUNCHER"
  "$INSTALL_DIR/current/elo.sh" --version >/dev/null || fail "current/elo.sh should still work"
}

test_corrupt_download_changes_nothing() {
  local before after
  before="$(readlink "$INSTALL_DIR/current")"
  cp "$REMOTE/v9.1.0/$ARCHIVE" "$TEST_ROOT/good.tar.gz"
  printf 'corrupt' >>"$REMOTE/v9.1.0/$ARCHIVE"
  if install_elo --ref v9.1.0 >/dev/null 2>&1; then fail "a corrupt download was accepted"; fi
  after="$(readlink "$INSTALL_DIR/current")"
  [[ "$before" == "$after" ]] || fail "the previous version should stay in use"
  assert_version v9.0.0
  mv "$TEST_ROOT/good.tar.gz" "$REMOTE/v9.1.0/$ARCHIVE"
}

test_foreign_files_are_kept() {
  use_new_home foreign
  mkdir -p "$BIN_DIR"
  printf 'mine\n' >"$COMMAND"
  if install_elo >/dev/null 2>&1; then fail "a foreign command was replaced"; fi
  assert_line "$COMMAND" mine
  assert_absent "$INSTALL_DIR/current"
}

test_older_version_uses_its_own_script() {
  use_new_home older
  mkdir -p "$REMOTE/scripts/v0.6.3"
  printf 'printf "%%s\\n" "$@" >"$HOME/arguments"\n' >"$REMOTE/scripts/v0.6.3/install.sh"
  install_elo --ref v0.6.3 --no-shortcut >/dev/null
  assert_line "$HOME/arguments" v0.6.3
  assert_line "$HOME/arguments" --no-shortcut
  if install_elo --ref v0.0.1 >/dev/null 2>&1; then fail "a missing version was accepted"; fi
}

test_uninstall_keeps_instances() {
  use_new_home upgrade
  "$COMMAND" uninstall --yes >/dev/null 2>&1
  assert_absent "$COMMAND"
  assert_absent "$SHORTCUT"
  assert_absent "$INSTALL_DIR/current"
  [[ -d "$INSTALL_DIR/releases/user-data" ]] || fail "unknown folders should be kept"
  assert_file "$MINECRAFT/mods/original.txt"
  assert_file "$ELO_HOME/instances/alpha/saves/world.txt"
  [[ "$("$BIN_DIR/gum")" == gum ]] || fail "the shared Gum command should still work"
}

test_purge_deletes_instances() {
  use_new_home first
  "$COMMAND" init --minecraft-path "$MINECRAFT" >/dev/null
  "$COMMAND" instances create alpha >/dev/null
  "$COMMAND" uninstall --purge --yes >/dev/null
  assert_absent "$COMMAND"
  assert_absent "$INSTALL_DIR"
  assert_absent "$ELO_HOME"
  assert_file "$MINECRAFT/mods/original.txt"
}

tests=(
  test_first_installation
  test_guide_opens_only_for_who_arrives
  test_shortcut_choices
  test_unknown_terminals_are_tested
  test_bash_version_updates_to_go
  test_gum_leaves_with_the_last_bash_release
  test_old_shortcuts_still_open
  test_corrupt_download_changes_nothing
  test_foreign_files_are_kept
  test_older_version_uses_its_own_script
  test_uninstall_keeps_instances
  test_purge_deletes_instances
)
number=0
for name in "${tests[@]}"; do
  "$name"
  number=$((number + 1))
  printf 'ok %d - %s\n' "$number" "$name"
done
printf '1..%d\n' "$number"
