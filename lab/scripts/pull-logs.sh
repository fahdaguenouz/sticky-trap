#!/usr/bin/env bash
# Pull honeypot logs from the server into ./logs, only when you run it.
#
# Usage:  ./scripts/pull-logs.sh [ssh-host]     (default: sticky-trap)
#
# Copies Cowrie's JSON logs (including daily rotated files) and the web
# honeypot's web.json and OpenCanary's opencanary.json. It never copies files attackers downloaded (malware).
set -euo pipefail

HOST="${1:-${PULL_HOST:-sticky-trap}}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DEST="$ROOT/logs"
mkdir -p "$DEST/cowrie" "$DEST/web" "$DEST/canary"

echo "Pulling from $HOST ..."

# Cowrie: the image has no shell, so stream the log folder out as a tar.
ssh -o BatchMode=yes "$HOST" \
  "docker cp sticky-trap-ssh:/cowrie/cowrie-git/var/log/cowrie/. - 2>/dev/null || sudo docker cp sticky-trap-ssh:/cowrie/cowrie-git/var/log/cowrie/. -" \
  | tar -x -C "$DEST/cowrie" --wildcards --no-same-owner './cowrie.json*'

# Web honeypot: a single JSON-lines file.
ssh -o BatchMode=yes "$HOST" \
  "docker cp sticky-trap-web:/data/web.json - 2>/dev/null || sudo docker cp sticky-trap-web:/data/web.json -" \
  | tar -x --no-same-owner -C "$DEST/web"

# OpenCanary (fake FTP/MySQL/Redis/RDP): JSON lines.
ssh -o BatchMode=yes "$HOST" \
  "docker cp sticky-trap-canary:/var/log/opencanary/opencanary.json - 2>/dev/null || sudo docker cp sticky-trap-canary:/var/log/opencanary/opencanary.json -" \
  | tar -x --no-same-owner -C "$DEST/canary" \
  || echo "(no canary log yet)"

echo "Done:"
wc -l "$DEST"/cowrie/cowrie.json* "$DEST"/web/web.json "$DEST"/canary/opencanary.json 2>/dev/null | sed 's|'"$ROOT"'/||'
