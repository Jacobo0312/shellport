#!/usr/bin/env bash

store_init() {
  mkdir -p "$SHELLPORT_DIR"
  chmod 700 "$SHELLPORT_DIR"
  if [[ ! -f "$HOSTS_FILE" ]]; then
    (umask 077 && printf '{"hosts":[]}\n' > "$HOSTS_FILE")
  fi
}

slugify() {
  local input="$1"
  printf '%s' "$input" | tr '[:upper:]' '[:lower:]' | tr ' ' '-' | tr -cd 'a-z0-9-'
}

store_exists() {
  local id="$1"
  local count
  count=$(jq --arg id "$id" '[.hosts[] | select(.id == $id)] | length' "$HOSTS_FILE")
  [[ "$count" -gt 0 ]]
}

store_count() {
  jq '.hosts | length' "$HOSTS_FILE"
}

store_list() {
  jq '.hosts' "$HOSTS_FILE"
}

store_get() {
  local id="$1"
  local result
  result=$(jq --arg id "$id" '.hosts[] | select(.id == $id)' "$HOSTS_FILE")
  if [[ -z "$result" ]]; then
    return 1
  fi
  printf '%s\n' "$result"
}

store_add() {
  local id="$1"
  local label="$2"
  local host="$3"
  local user="$4"
  local port="$5"
  local identity="$6"
  local tags_csv="$7"
  local note="$8"
  local now
  now=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

  local tags_json
  if [[ -n "$tags_csv" ]]; then
    tags_json=$(printf '%s' "$tags_csv" | jq -R 'split(",") | map(gsub("^\\s+|\\s+$"; "")) | map(select(. != ""))')
  else
    tags_json="[]"
  fi

  local tmp_file="${HOSTS_FILE}.tmp"

  # Reject symlinks to prevent symlink attacks
  if [[ -L "$HOSTS_FILE" ]]; then
    log_error "Refusing to write: $HOSTS_FILE is a symlink"
    return 1
  fi

  (umask 077 && jq --arg id "$id" \
     --arg label "$label" \
     --arg host "$host" \
     --arg user "$user" \
     --arg port "$port" \
     --arg identity "$identity" \
     --argjson tags "$tags_json" \
     --arg note "$note" \
     --arg now "$now" \
     '.hosts += [{
        id: $id,
        label: $label,
        host: $host,
        user: $user,
        port: $port,
        identity_file: $identity,
        tags: $tags,
        note: $note,
        created_at: $now,
        updated_at: $now
     }]' "$HOSTS_FILE" > "$tmp_file") && mv "$tmp_file" "$HOSTS_FILE"
}

store_update() {
  local id="$1"
  shift
  local now
  now=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

  local tmp_file="${HOSTS_FILE}.tmp"
  local jq_expr='.hosts = [.hosts[] | if .id == $id then'
  local jq_args=(--arg id "$id" --arg now "$now")

  while [[ $# -ge 2 ]]; do
    local field="$1"
    local value="$2"
    shift 2

    if [[ "$field" == "tags" ]]; then
      local tags_json
      tags_json=$(printf '%s' "$value" | jq -R 'split(",") | map(gsub("^\\s+|\\s+$"; "")) | map(select(. != ""))')
      jq_expr="$jq_expr .${field} = \$tags_val |"
      jq_args+=(--argjson tags_val "$tags_json")
    else
      jq_expr="$jq_expr .${field} = \$field_${field} |"
      jq_args+=(--arg "field_${field}" "$value")
    fi
  done

  jq_expr="$jq_expr .updated_at = \$now else . end]"

  if [[ -L "$HOSTS_FILE" ]]; then
    log_error "Refusing to write: $HOSTS_FILE is a symlink"
    return 1
  fi

  (umask 077 && jq "${jq_args[@]}" "$jq_expr" "$HOSTS_FILE" > "$tmp_file") && mv "$tmp_file" "$HOSTS_FILE"
}

store_delete() {
  local id="$1"
  local tmp_file="${HOSTS_FILE}.tmp"

  if [[ -L "$HOSTS_FILE" ]]; then
    log_error "Refusing to write: $HOSTS_FILE is a symlink"
    return 1
  fi

  (umask 077 && jq --arg id "$id" '.hosts = [.hosts[] | select(.id != $id)]' "$HOSTS_FILE" > "$tmp_file") && mv "$tmp_file" "$HOSTS_FILE"
}
