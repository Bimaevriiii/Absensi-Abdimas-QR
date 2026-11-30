#!/bin/sh
set -eu
web=${1:?usage: sh frontend/smoke.sh FRONTEND_ORIGIN API_ORIGIN}
api=${2:?set API_ORIGIN}
web=${web%/}
api=${api%/}
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM
curl -fsS --max-time 15 "$web/healthz" | grep -q '^ok'
curl -fsS --max-time 15 "$web/" | grep -q 'id="root"'
curl -fsS --max-time 15 "$web/runtime-config.js" | grep -Fq "\"apiOrigin\":\"$api\""
curl -fsS --max-time 15 "$web/manifest.webmanifest" | grep -q '"short_name"'
curl -fsS --max-time 15 "$web/sw.js" | grep -q 'addEventListener'
curl -fsS --max-time 15 "$web/icon-192.png" > /dev/null
curl -fsS --max-time 15 "$web/icon-512.png" > /dev/null
code=$(curl -sS --max-time 15 -o /dev/null -w '%{http_code}' "$web/api/auth/me")
[ "$code" = 404 ]
echo "Frontend smoke test passed"
