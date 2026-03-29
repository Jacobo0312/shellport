#!/usr/bin/env bash
set -euo pipefail

REPO="Jacobo0312/shellport"
INSTALL_DIR="$HOME/.local/bin"
SHELLPORT_DIR="$HOME/.shellport"

RED='\033[0;31m'; GREEN='\033[0;32m'; BOLD='\033[1m'; NC='\033[0m'

log_ok()  { printf "  %s✓ %s%s\n" "$GREEN$BOLD" "$1" "$NC"; }
log_err() { printf "  %s✗ %s%s\n" "$RED$BOLD" "$1" "$NC" >&2; }

# Check dependencies
for cmd in go jq ssh; do
  if ! command -v "$cmd" &>/dev/null; then
    log_err "$cmd is required but not installed."
    exit 1
  fi
done

# Create data dir
mkdir -p "$SHELLPORT_DIR"
if [[ ! -f "$SHELLPORT_DIR/hosts.json" ]]; then
  printf '{"hosts":[]}\n' > "$SHELLPORT_DIR/hosts.json"
  chmod 600 "$SHELLPORT_DIR/hosts.json"
fi

# Clone or update
TMPDIR=$(mktemp -d)
trap 'rm -rf "$TMPDIR"' EXIT

printf "\n  Downloading shellport...\n"
if command -v git &>/dev/null; then
  git clone --depth 1 "https://github.com/$REPO.git" "$TMPDIR/shellport" 2>/dev/null || {
    log_err "Failed to clone repository."
    exit 1
  }
  cd "$TMPDIR/shellport"
else
  log_err "git is required."
  exit 1
fi

# Build
printf "  Building...\n"
make build

# Install
mkdir -p "$INSTALL_DIR"
cp shellport "$INSTALL_DIR/shellport"
cp bin/shellport-select "$INSTALL_DIR/shellport-select"
cp bin/ssh-watch "$INSTALL_DIR/ssh-watch"
cp bin/shellport-mcp-server "$INSTALL_DIR/shellport-mcp-server"
chmod +x "$INSTALL_DIR/shellport"

printf "\n"
log_ok "shellport installed to $INSTALL_DIR"
printf "\n"

# Check PATH
if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
  printf "  Add to your shell profile:\n"
  printf "    export PATH=\"\$HOME/.local/bin:\$PATH\"\n\n"
fi
