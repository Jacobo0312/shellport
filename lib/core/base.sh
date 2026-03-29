#!/usr/bin/env bash

RED=$'\033[0;31m';  GREEN=$'\033[0;32m';  YELLOW=$'\033[0;33m'
BLUE=$'\033[0;34m'; CYAN=$'\033[0;36m';   BOLD=$'\033[1m'
DIM=$'\033[2m';     NC=$'\033[0m'

ICON_OK="✓";  ICON_ERR="✗";  ICON_ARR="▶";  ICON_DOT="·"

SHELLPORT_DIR="$HOME/.shellport"
HOSTS_FILE="$SHELLPORT_DIR/hosts.json"
SESSION_FILE="$SHELLPORT_DIR/session.json"
