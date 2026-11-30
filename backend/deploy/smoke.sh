#!/bin/sh
set -eu
api=${1:?usage: sh backend/deploy/smoke.sh API_ORIGIN FRONTEND_ORIGIN}
frontend=${2:?set FRONTEND_ORIGIN}
api=${api%/}
frontend=${frontend%/}
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM
curl -fsS --max-time 15 "$api/readyz" | grep -q '"status":"ok"'
code=$(curl -sS --max-time 15 -D "$tmp_dir/headers" -o /dev/null -w '%{http_code}' -X OPTIONS \
    -H "Origin: $frontend" -H 'Access-Control-Request-Method: POST' -H 'Access-Control-Request-Headers: content-type' "$api/api/auth/login")
[ "$code" = 204 ]
tr -d '\r' < "$tmp_dir/headers" | grep -Fxi "Access-Control-Allow-Origin: $frontend"
grep -qi '^Access-Control-Allow-Credentials: true' "$tmp_dir/headers"
code=$(curl -sS --max-time 15 -o /dev/null -w '%{http_code}' -H "Origin: $frontend" "$api/api/auth/me")
[ "$code" = 401 ]
code=$(curl -sS --max-time 15 -o /dev/null -w '%{http_code}' -H 'Origin: https://untrusted.example' "$api/api/auth/me")
[ "$code" = 403 ]
echo "Backend smoke test passed"
