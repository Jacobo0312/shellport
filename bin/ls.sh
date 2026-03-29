#!/usr/bin/env bash

count=$(store_count)

section_header "shellport  Hosts ($count)"

if [[ "$count" -eq 0 ]]; then
  log_info "No hosts. Run shellport add to get started."
  exit 0
fi

printf "  %-14s%-18s%-24s%s\n" "ID" "Label" "Connection" "Tags"

store_list | jq -r '.[] | [.id, .label, (.user + "@" + .host), (.tags | join(", "))] | @tsv' | while IFS=$'\t' read -r id label conn tags; do
  printf "  %-14s%-18s%-24s%s\n" "$id" "$label" "$conn" "$tags"
done
printf '\n'
