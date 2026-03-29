#!/usr/bin/env bash

id="${1:-}"

if [[ -z "$id" ]]; then
  log_error "Usage: shellport show <id>"
  exit 1
fi

host_json=$(store_get "$id") || {
  log_error "Host '$id' not found."
  exit 1
}

label=$(printf '%s' "$host_json" | jq -r '.label')
host=$(printf '%s' "$host_json" | jq -r '.host')
user=$(printf '%s' "$host_json" | jq -r '.user')
port=$(printf '%s' "$host_json" | jq -r '.port')
identity=$(printf '%s' "$host_json" | jq -r '.identity_file')
tags=$(printf '%s' "$host_json" | jq -r '.tags | join(", ")')
note=$(printf '%s' "$host_json" | jq -r '.note')
created=$(printf '%s' "$host_json" | jq -r '.created_at' | cut -c1-16 | tr 'T' ' ')

printf "\n  %s%s%s\n\n" "$BOLD" "$label" "$NC"
printf "  %-14s%s\n" "ID" "$id"
printf "  %-14s%s\n" "Host" "$host"
printf "  %-14s%s\n" "User" "$user"
printf "  %-14s%s\n" "Port" "$port"

if [[ -n "$identity" && "$identity" != "null" && "$identity" != "" ]]; then
  printf "  %-14s%s\n" "Identity" "$identity"
fi

if [[ -n "$tags" ]]; then
  printf "  %-14s%s\n" "Tags" "$tags"
fi

if [[ -n "$note" && "$note" != "null" && "$note" != "" ]]; then
  printf "  %-14s%s\n" "Note" "$note"
fi

printf "  %-14s%s\n" "Created" "$created"

# Build connect command as an array to prevent injection
connect_parts=("ssh-watch")
if [[ -n "$identity" && "$identity" != "null" && "$identity" != "" ]]; then
  connect_parts+=("-i" "$identity")
fi
if [[ "$port" != "22" ]]; then
  connect_parts+=("-p" "$port")
fi
connect_parts+=("${user}@${host}")

# Display with proper quoting for copy-paste safety
connect_display=""
for part in "${connect_parts[@]}"; do
  if [[ "$part" =~ [[:space:]\&\;\|\>\<\$\`\\\"\'\(\)] ]]; then
    connect_display+="'${part//\'/\'\\\'\'}' "
  else
    connect_display+="$part "
  fi
done

printf "\n  %-14s%s\n\n" "Connect" "${connect_display% }"
