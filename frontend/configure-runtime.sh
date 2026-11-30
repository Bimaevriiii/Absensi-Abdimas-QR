#!/bin/sh
set -eu

: "${API_ORIGIN:?set API_ORIGIN to the public API origin}"
API_ORIGIN=${API_ORIGIN%/}
export API_ORIGIN
case "$API_ORIGIN" in
    *[[:space:]]*) echo "API_ORIGIN must be a single origin without whitespace" >&2; exit 1 ;;
esac
if ! printf '%s\n' "$API_ORIGIN" | grep -Eq '^https?://([A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?|\[[0-9A-Fa-f:]+\])(:[0-9]{1,5})?$'; then
    echo "API_ORIGIN must be an http(s) origin without path, credentials, query, or fragment" >&2
    exit 1
fi
case "$API_ORIGIN" in
    https://*|http://localhost|http://localhost:*|http://127.0.0.1|http://127.0.0.1:*|http://\[::1\]|http://\[::1\]:*) ;;
    *) echo "API_ORIGIN requires HTTPS, except for loopback development" >&2; exit 1 ;;
esac

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
mkdir -p /tmp/hadir-web
envsubst '${API_ORIGIN}' < "$script_dir/security-headers.inc.template" > /tmp/hadir-web/security-headers.inc
printf 'window.HADIR_CONFIG = {"apiOrigin":"%s"};\n' "$API_ORIGIN" > /tmp/hadir-web/runtime-config.js
