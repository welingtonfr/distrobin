#!/usr/bin/env bash
# Publish a file as a new version. Needs curl and jq.
# Env: DISTROBIN_URL, DISTROBIN_TOKEN, TAG, PLATFORM, FILE, and optionally CHANGELOG, ARCH and
# DISTROBIN_SIGNING_KEY (Ed25519 private key in PEM; signing needs OpenSSL 3).
set -euo pipefail

: "${DISTROBIN_URL:?}" "${DISTROBIN_TOKEN:?}" "${TAG:?}" "${PLATFORM:?}" "${FILE:?}"
[ -f "$FILE" ] || { echo "file not found: $FILE" >&2; exit 1; }

# the token goes in a private file so it never shows up in the process list
headers=$(mktemp)
key=$(mktemp)
message=$(mktemp)
trap 'rm -f "$headers" "$key" "$message"' EXIT
printf 'Authorization: Bearer %s\n' "$DISTROBIN_TOKEN" >"$headers"

api() {
  curl --silent --show-error --fail-with-body -H "@$headers" -H 'Content-Type: application/json' \
    -X POST "${DISTROBIN_URL%/}$1" "${@:2}"
}
# --fail-with-body prints the API message; show it instead of swallowing it in a variable
call() {
  local out
  out=$(api "$@") || { echo "distrobin: $out" >&2; exit 1; }
  printf '%s' "$out"
}

sign() {
  printf '%s\n' "$DISTROBIN_SIGNING_KEY" >"$key"
  {
    echo distrobin-update-v1
    jq -er '.identifier, (.version | .tag, .platform, .arch)' <<<"$created"
    openssl dgst -sha256 -r "$FILE" | cut -d ' ' -f 1
  } | tr -d '\r' >"$message"
  openssl pkeyutl -sign -rawin -inkey "$key" -in "$message" | openssl base64 -A
}

body=$(jq -n --arg tag "$TAG" --arg platform "$PLATFORM" --arg arch "${ARCH:-universal}" \
  --arg filename "$(basename "$FILE")" --arg changelog "${CHANGELOG:-}" --arg stable "${STABLE:-}" \
  '{tag: $tag, platform: $platform, arch: $arch, filename: $filename, changelog: $changelog}
    + (if $stable == "true" then {stable: true} else {} end)')
created=$(call /publish/versions --data-binary "$body")
id=$(jq -er .version.id <<<"$created")

completion=()
if [ -n "${DISTROBIN_SIGNING_KEY:-}" ]; then
  signature=$(sign)
  completion=(--data-binary "$(jq -n --arg signature "$signature" '{signature: $signature}')")
fi

curl --silent --show-error --fail -o /dev/null -T "$FILE" "$(jq -er .uploadUrl <<<"$created")"

done_=$(call "/publish/versions/$id/complete" ${completion[@]+"${completion[@]}"})
echo "published $TAG ($PLATFORM): $(jq -r .status <<<"$done_")"
