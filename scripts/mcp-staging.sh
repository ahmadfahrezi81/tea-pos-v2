#!/usr/bin/env bash
# Connects Claude Code to staging's tools (task 131): signs in a test- backoffice user and adds the
# MCP server to this machine's Claude Code only (local scope: never .mcp.json, the repo is public).
# Usage: scripts/mcp-staging.sh [email] (default admin@test-a.test). Run it again when the session ends.
set -euo pipefail
email="${1:-admin@test-a.test}"
tenant="${email#*@}"
tenant="${tenant%.test}"
origin="https://tea-office-staging.lykostech.app"
if [ -z "${TEST_LOGIN_KEY:-}" ]; then
    exec infisical run --env=staging --path=/app --silent -- "$0" "$@"
fi
cookie=$(curl -sS -o /dev/null -D - -X POST "$origin/api/auth/test" \
    -H "Content-Type: application/json" -H "X-Test-Key: $TEST_LOGIN_KEY" \
    -d "{\"email\":\"$email\"}" | tr -d '\r' | sed -n 's/^[Ss]et-[Cc]ookie: \(session=[^;]*\).*/\1/p' | head -1)
if [ -z "$cookie" ]; then
    echo "Sign-in as $email failed: staging only, test- tenants only." >&2
    exit 1
fi
claude mcp remove --scope local tea-pos-staging >/dev/null 2>&1 || true
claude mcp add --transport http --scope local tea-pos-staging "$origin/api/mcp/$tenant" --header "Cookie: $cookie" >/dev/null
echo "Claude Code now reaches $tenant's tools as $email (tea-pos-staging). Start a new session to use them."
