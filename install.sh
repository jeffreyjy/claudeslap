#!/usr/bin/env bash
#
# claudeslap installer
# usage:
#   curl -fsSL <your-host>/install.sh | bash
#   or, locally: bash install.sh
#
set -euo pipefail

REPO_URL="${CLAUDESLAP_REPO_URL:-https://github.com/jeffreyyang/claudeslap.git}"
INSTALL_DIR="${CLAUDESLAP_INSTALL_DIR:-/usr/local/bin}"
BIN_NAME="claudeslap"

say()  { printf 'claudeslap: %s\n' "$*"; }
warn() { printf 'claudeslap: warning: %s\n' "$*" >&2; }
die()  { printf 'claudeslap: error: %s\n' "$*" >&2; exit 1; }

[[ "$(uname)" == "Darwin"  ]] || die "macOS only"
[[ "$(uname -m)" == "arm64" ]] || die "Apple Silicon only (the IMU library does not support Intel Macs)"

command -v go  >/dev/null || die "go not found. install with: brew install go"
command -v sudo >/dev/null || die "sudo not found"

# Decide where to build from. If install.sh is sitting next to main.go, build
# in place. Otherwise clone fresh into a tempdir.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" 2>/dev/null && pwd || true)"
if [[ -n "${SCRIPT_DIR}" && -f "${SCRIPT_DIR}/main.go" && -f "${SCRIPT_DIR}/go.mod" ]]; then
    SRC_DIR="$SCRIPT_DIR"
    say "building from local checkout: $SRC_DIR"
else
    command -v git >/dev/null || die "git not found"
    SRC_DIR="$(mktemp -d)"
    trap 'rm -rf "$SRC_DIR"' EXIT
    say "cloning $REPO_URL"
    git clone --depth 1 "$REPO_URL" "$SRC_DIR" >/dev/null
fi

say "fetching deps"
( cd "$SRC_DIR" && go mod tidy >/dev/null )

say "compiling"
BUILD_OUT="$(mktemp -d)/$BIN_NAME"
( cd "$SRC_DIR" && go build -o "$BUILD_OUT" . )

say "installing to $INSTALL_DIR/$BIN_NAME (sudo, for setuid root)"
sudo install -m 0755 "$BUILD_OUT" "$INSTALL_DIR/$BIN_NAME"
sudo chown root:wheel "$INSTALL_DIR/$BIN_NAME"
sudo chmod 4755       "$INSTALL_DIR/$BIN_NAME"

rm -f "$BUILD_OUT"
rmdir "$(dirname "$BUILD_OUT")" 2>/dev/null || true

say "installed: $INSTALL_DIR/$BIN_NAME"
echo
echo "  run it:           $BIN_NAME"
echo "  more sensitive:   $BIN_NAME -threshold 1.0"
echo "  ignore claude:    $BIN_NAME -require-claude=false"
echo
echo "first run will prompt for Accessibility permission so it can post the"
echo "Escape keypress. grant it in System Settings > Privacy & Security >"
echo "Accessibility, then re-run."
