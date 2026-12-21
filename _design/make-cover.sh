#!/usr/bin/env bash
# Usage: _design/make-cover.sh <out.png> "<kicker>" "<title>" "<subtitle>"
set -euo pipefail
D="$(cd "$(dirname "$0")" && pwd)"
enc(){ python3 -I -c 'import sys,urllib.parse;print(urllib.parse.quote(sys.argv[1]))' "$1"; }
timeout 60 chromium --headless=new --no-sandbox --disable-gpu --hide-scrollbars \
  --window-size=1200,630 --virtual-time-budget=3000 --screenshot="$1" \
  "file://$D/cover.html?k=$(enc "$2")&t=$(enc "$3")&s=$(enc "$4")" >/dev/null 2>&1
echo "wrote $1"
