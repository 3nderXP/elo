#!/usr/bin/env bash
# Downloads Elo, checks the download, and lets the program install itself.

set -euo pipefail

DEFAULT_REPOSITORY="3nderXP/elo"

usage() {
  cat <<'EOF'
Usage: install.sh [options]

  --ref <version>          Install an exact version instead of the newest one
  --terminal <command>     Terminal that the shortcut opens
  --configure-shortcut     Choose the terminal of the shortcut again
  --no-shortcut            Do not create a shortcut
  --install-dir <folder>   Default: ${XDG_DATA_HOME:-~/.local/share}/elo
  --bin-dir <folder>       Default: ~/.local/bin
  --repo <owner/name>      GitHub repository with the releases
  --source <folder>        Build a copy of the repository, which needs Go
  --help

The same choices can come from ELO_REF, ELO_TERMINAL, ELO_INSTALL_DIR, ELO_BIN_DIR, and
ELO_REPOSITORY.
EOF
}

die() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || die "Elo needs '$1' to be installed."
}

read_options() {
  REPOSITORY="${ELO_REPOSITORY:-$DEFAULT_REPOSITORY}"
  VERSION="${ELO_REF:-}"
  INSTALL_DIR="${ELO_INSTALL_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/elo}"
  BIN_DIR="${ELO_BIN_DIR:-$HOME/.local/bin}"
  TERMINAL="${ELO_TERMINAL:-}"
  SOURCE=""
  SHORTCUT=""

  while (($# > 0)); do
    case "$1" in
      --ref | --terminal | --install-dir | --bin-dir | --repo | --source)
        (($# >= 2)) || die "$1 needs a value."
        ;;
    esac
    case "$1" in
      --ref) VERSION="$2"; shift 2 ;;
      --terminal) TERMINAL="$2"; shift 2 ;;
      --install-dir) INSTALL_DIR="$2"; shift 2 ;;
      --bin-dir) BIN_DIR="$2"; shift 2 ;;
      --repo) REPOSITORY="$2"; shift 2 ;;
      --source) SOURCE="$2"; shift 2 ;;
      --configure-shortcut | --no-shortcut) SHORTCUT="$1"; shift ;;
      --help | -h) usage; exit 0 ;;
      *) die "Unknown option: $1" ;;
    esac
  done
}

detect_system() {
  local system machine
  system="$(uname -s)"
  machine="$(uname -m)"
  case "$system" in
    Linux) system=linux ;;
    Darwin) system=darwin ;;
    *) die "This installer does not support $system yet." ;;
  esac
  case "$machine" in
    x86_64 | amd64) machine=amd64 ;;
    arm64 | aarch64) machine=arm64 ;;
    *) die "There is no Elo for $machine processors." ;;
  esac
  printf '%s_%s\n' "$system" "$machine"
}

find_newest_version() {
  local address version
  address="$(curl -fsSL -o /dev/null -w '%{url_effective}\n' "https://github.com/$REPOSITORY/releases/latest")" ||
    die "Could not reach the releases of $REPOSITORY."
  version="${address##*/tag/}"
  [[ "$version" != "$address" ]] || die "$REPOSITORY has no published version."
  printf '%s\n' "$version"
}

# Prints the HTTP status, because a missing file is not always a problem.
download() {
  curl -sSL -o "$2" -w '%{http_code}\n' "$1" || die "Could not download $1"
}

check_archive() {
  local archive="$1" expected found
  expected="$(awk -v name="$archive" '$2 == name { print $1 }' checksums.txt)"
  [[ -n "$expected" ]] || die "The release has no checksum for $archive."
  if command -v sha256sum >/dev/null 2>&1; then
    found="$(sha256sum "$archive")"
  else
    found="$(shasum -a 256 "$archive")"
  fi
  [[ "${found%% *}" == "$expected" ]] ||
    die "$archive was refused because it does not match what was published."
}

# Versions before v0.7.0 have no archives, and install themselves with their own script.
run_older_installer() {
  local status arguments
  [[ -z "${ELO_INSTALL_DELEGATED:-}" ]] || die "Version $VERSION has no files to install."
  status="$(download "https://raw.githubusercontent.com/$REPOSITORY/$VERSION/install.sh" install.sh)" || exit 1
  [[ "$status" == 200 ]] || die "Version $VERSION does not exist."
  arguments=(--repo "$REPOSITORY" --ref "$VERSION" --install-dir "$INSTALL_DIR" --bin-dir "$BIN_DIR")
  [[ -z "$TERMINAL" ]] || arguments+=(--terminal "$TERMINAL")
  [[ -z "$SHORTCUT" ]] || arguments+=("$SHORTCUT")
  ELO_INSTALL_DELEGATED=1 bash ./install.sh "${arguments[@]}"
}

download_program() {
  local release archive status
  require_command curl
  require_command tar
  require_command awk
  archive="elo_$(detect_system).tar.gz" || exit 1
  if [[ -z "$VERSION" ]]; then
    VERSION="$(find_newest_version)" || exit 1
  fi
  release="https://github.com/$REPOSITORY/releases/download/$VERSION"

  printf 'Downloading Elo %s...\n' "$VERSION"
  status="$(download "$release/checksums.txt" checksums.txt)" || exit 1
  if [[ "$status" == 404 ]]; then
    run_older_installer
    exit
  fi
  [[ "$status" == 200 ]] || die "GitHub answered with HTTP $status."
  status="$(download "$release/$archive" "$archive")" || exit 1
  [[ "$status" == 200 ]] || die "Could not download $archive: HTTP $status."
  check_archive "$archive"
  tar -xzf "$archive" elo
}

build_program() {
  require_command go
  VERSION="${VERSION:-development}"
  (cd -- "$SOURCE" && go build -trimpath -ldflags "-X main.version=$VERSION" -o "$WORKPLACE/elo" ./cmd/elo)
}

# When the script comes through a pipe, the answers of the user do not.
set_up() {
  local arguments
  arguments=(--repo "$REPOSITORY" --ref "$VERSION" --install-dir "$INSTALL_DIR" --bin-dir "$BIN_DIR")
  [[ -z "$TERMINAL" ]] || arguments+=(--terminal "$TERMINAL")
  [[ -z "$SHORTCUT" ]] || arguments+=("$SHORTCUT")
  if [[ ! -t 0 ]] && (: </dev/tty) 2>/dev/null; then
    ./elo setup "${arguments[@]}" </dev/tty
    return
  fi
  ./elo setup "${arguments[@]}"
}

# The guide is only for who has just arrived, and only where there is someone to answer.
is_first_installation() {
  [[ ! -L "$INSTALL_DIR/current" && ! -f "${ELO_HOME:-$HOME/.elo}/config.conf" ]]
}

open_guide() {
  if [[ -t 1 ]] && (: </dev/tty) 2>/dev/null; then
    cd -- "$START_DIR"
    "$BIN_DIR/elo" init </dev/tty || printf 'Run "elo init" to configure Elo later.\n'
  fi
}

main() {
  local is_first=""
  START_DIR="$PWD"
  read_options "$@"
  if [[ -n "$SOURCE" ]]; then
    SOURCE="$(cd -- "$SOURCE" && pwd -P)" || exit 1
  fi
  mkdir -p -- "$INSTALL_DIR" "$BIN_DIR"
  INSTALL_DIR="$(cd -- "$INSTALL_DIR" && pwd -P)"
  BIN_DIR="$(cd -- "$BIN_DIR" && pwd -P)"
  WORKPLACE="$(mktemp -d "${TMPDIR:-/tmp}/elo-install.XXXXXX")"
  trap 'rm -rf -- "$WORKPLACE"' EXIT
  cd -- "$WORKPLACE"

  if [[ -n "$SOURCE" ]]; then
    build_program
  else
    download_program
  fi
  ! is_first_installation || is_first=yes
  set_up
  [[ -z "$is_first" ]] || open_guide
}

# The last line, so that nothing runs when the download of this script stops halfway.
main "$@"
