#!/usr/bin/env bash

section_header "Add SSH Host"

label=$(prompt_field "Name" "")
printf '\n'

if [[ -z "$label" ]]; then
  log_error "Name is required."
  exit 1
fi

default_id=$(slugify "$label")
id=$(prompt_field "ID / slug" "$default_id")
printf '\n'

if store_exists "$id"; then
  log_error "Host '$id' already exists."
  exit 1
fi

host=$(prompt_field "Host / IP" "")
printf '\n'

if [[ -z "$host" ]]; then
  log_error "Host is required."
  exit 1
fi

user=$(prompt_field "SSH user" "ec2-user")
printf '\n'

port=$(prompt_field "Port" "22")
printf '\n'

# Validate port is numeric and in range
if ! [[ "$port" =~ ^[0-9]+$ ]] || (( port < 1 || port > 65535 )); then
  log_error "Port must be a number between 1 and 65535."
  exit 1
fi

identity=$(prompt_field "Identity file" "")
printf '\n'

# Reject identity paths with dangerous characters
if [[ -n "$identity" ]] && [[ "$identity" =~ [\;\&\|\`\$\(\)] ]]; then
  log_error "Identity file path contains dangerous characters."
  exit 1
fi

tags=$(prompt_field "Tags (comma)" "")
printf '\n'

note=$(prompt_field "Note" "")
printf '\n'

store_add "$id" "$label" "$host" "$user" "$port" "$identity" "$tags" "$note"

printf '\n'
log_success "Host '$label' saved."
