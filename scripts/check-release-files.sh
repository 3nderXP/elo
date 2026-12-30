#!/usr/bin/env bash

# Checks what GoReleaser left in dist/: every system, valid checksums, a program that
# starts, and the package for winget.

set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../dist"

expected="checksums.txt
elo_darwin_amd64.tar.gz
elo_darwin_arm64.tar.gz
elo_linux_amd64.tar.gz
elo_linux_arm64.tar.gz
elo_windows_amd64.zip
elo_windows_arm64.zip"
found="$(find . -maxdepth 1 \( -name 'elo_*.tar.gz' -o -name 'elo_*.zip' -o -name checksums.txt \) -printf '%f\n' | sort)"
diff <(printf '%s\n' "$expected") <(printf '%s\n' "$found")

sha256sum --check --strict checksums.txt
[[ "$(wc -l <checksums.txt)" == 6 ]]

# winget refuses a package whose files are not the published ones.
manifest="$(find winget -name '*.installer.yaml')"
for archive in elo_windows_*.zip; do
  unzip -l "$archive" elo.exe >/dev/null
  grep -qiF "$(sha256sum "$archive" | cut -d ' ' -f 1)" "$manifest"
done

program="$(mktemp -d)"
trap 'rm -rf -- "$program"' EXIT
tar -xzf elo_linux_amd64.tar.gz -C "$program"
version="$("$program/elo" --version)"
printf '%s\n' "$version"
[[ "$version" == "Elo v"* ]]
