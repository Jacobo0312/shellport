#!/usr/bin/env bash

id="${1:-}"

if [[ -z "$id" ]]; then
  log_error "Usage: shellport edit <id>"
  exit 1
fi

host_json=$(store_get "$id") || {
  log_error "Host '$id' not found."
  exit 1
}

current_label=$(printf '%s' "$host_json" | jq -r '.label')
current_host=$(printf '%s' "$host_json" | jq -r '.host')
current_user=$(printf '%s' "$host_json" | jq -r '.user')
current_port=$(printf '%s' "$host_json" | jq -r '.port')
current_identity=$(printf '%s' "$host_json" | jq -r '.identity_file // ""')
current_tags=$(printf '%s' "$host_json" | jq -r '.tags | join(", ")')
current_note=$(printf '%s' "$host_json" | jq -r '.note // ""')

section_header "Edit Host: $id"

label=$(prompt_field "Name" "$current_label")
printf '\n'
host=$(prompt_field "Host / IP" "$current_host")
printf '\n'
user=$(prompt_field "SSH user" "$current_user")
printf '\n'
port=$(prompt_field "Port" "$current_port")
printf '\n'
identity=$(prompt_field "Identity file" "$current_identity")
printf '\n'
tags=$(prompt_field "Tags (comma)" "$current_tags")
printf '\n'
note=$(prompt_field "Note" "$current_note")
printf '\n'

store_update "$id" \
  "label" "$label" \
  "host" "$host" \
  "user" "$user" \
  "port" "$port" \
  "identity_file" "$identity" \
  "tags" "$tags" \
  "note" "$note"

printf '\n'
log_success "Host '$id' updated."
