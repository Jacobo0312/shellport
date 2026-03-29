#!/usr/bin/env bash

id="${1:-}"

if [[ -z "$id" ]]; then
  log_error "Usage: shellport rm <id>"
  exit 1
fi

if ! store_exists "$id"; then
  log_error "Host '$id' not found."
  exit 1
fi

host_json=$(store_get "$id")
label=$(printf '%s' "$host_json" | jq -r '.label')

printf "  Remove '%s' (%s)? [y/N] " "$label" "$id"
read -r confirm

if [[ "$confirm" != "y" && "$confirm" != "Y" ]]; then
  log_info "Cancelled."
  exit 0
fi

store_delete "$id"
log_success "Host '$id' removed."
