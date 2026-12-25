#!/usr/bin/env bash
set -euo pipefail

context=${1:-kind-woohoosvcs}
namespace=personal-ascender-mcp
umask 077
secret_dir=$(mktemp -d)
trap 'rm -f "$secret_dir/tunnel-id" "$secret_dir/runtime-api-key"; rmdir "$secret_dir"' EXIT

read -r -p 'OpenAI tunnel ID: ' tunnel_id
if [[ ! "$tunnel_id" =~ ^tunnel_([a-z0-9]{4}_)?[a-z0-9]{32}$ ]]; then
  printf 'Enter the full tunnel ID from OpenAI Platform.\n' >&2
  exit 1
fi
read -r -s -p 'Restricted OpenAI tunnel runtime API key: ' runtime_key
printf '\n' >&2
if [[ -z "$runtime_key" ]]; then
  printf 'A runtime key is required.\n' >&2
  exit 1
fi

printf '%s' "$tunnel_id" > "$secret_dir/tunnel-id"
printf '%s' "$runtime_key" > "$secret_dir/runtime-api-key"
unset tunnel_id runtime_key
kubectl --context "$context" -n "$namespace" create secret generic openai-mcp-tunnel \
  --from-file="tunnel-id=$secret_dir/tunnel-id" \
  --from-file="runtime-api-key=$secret_dir/runtime-api-key"
