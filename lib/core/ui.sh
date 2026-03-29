#!/usr/bin/env bash

log_success() { printf "  %s%s %s%s\n" "$GREEN$BOLD" "$ICON_OK" "$1" "$NC"; }
log_error()   { printf "  %s%s %s%s\n" "$RED$BOLD"   "$ICON_ERR" "$1" "$NC" >&2; }
log_info()    { printf "  %s%s%s\n"    "$DIM"         "$1"        "$NC"; }
log_warn()    { printf "  %s%s %s%s\n" "$YELLOW$BOLD" "$ICON_DOT" "$1" "$NC"; }

section_header() {
  printf "\n  %s%s%s\n" "$BOLD$CYAN" "$1" "$NC"
  printf "  %s%s%s\n\n" "$DIM" "$(printf '─%.0s' $(seq 1 40))" "$NC"
}

prompt_field() {
  local label="$1"
  local default="${2:-}"
  local value

  if [[ -n "$default" ]]; then
    printf "  %s%-20s%s [%s]: " "$BOLD" "$label" "$NC" "$default" >&2
  else
    printf "  %s%-20s%s " "$BOLD" "$label" "$NC" >&2
  fi

  read -r value < /dev/tty
  if [[ -z "$value" ]]; then
    value="$default"
  fi
  printf '%s' "$value"
}
