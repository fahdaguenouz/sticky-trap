#!/usr/bin/env bash
# One command to start everything for analysis:
#   1. loads your SSH key (asks for the passphrase once),
#   2. starts the dashboard (Loki + Alloy + Grafana),
#   3. runs the "Pull new logs" button helper.
#
# Usage:  ./scripts/start.sh        Leave this terminal open; Ctrl+C stops the button.
#         (Grafana keeps running; stop it with: docker compose -f dashboard.yml down)
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
KEY="${SSH_KEY:-$HOME/.ssh/sticky-trap}"

# 1. SSH key: reuse a loaded one, otherwise start an agent just for this run.
if ! ssh-add -l >/dev/null 2>&1; then
  eval "$(ssh-agent -s)" >/dev/null
  trap 'ssh-agent -k >/dev/null 2>&1' EXIT   # forget the key when we stop
  echo "Loading your SSH key (enter its passphrase):"
  ssh-add -t 4h "$KEY"
fi

# 2. Dashboard.
echo "Starting the dashboard ..."
docker compose -f dashboard.yml up -d >/dev/null 2>&1 || docker compose -f dashboard.yml up -d
echo
echo "  Dashboard:  http://127.0.0.1:3000"
echo "  Pull data:  click 'Pull new logs from server' in the dashboard"
echo "              (or open http://127.0.0.1:8099/)"
echo

# 3. The pull button helper (stays in the foreground).
python3 -I scripts/refresh-server.py
