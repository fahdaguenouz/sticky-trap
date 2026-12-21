#!/usr/bin/env bash
# Health check of the server: honeypot containers, outbound firewall, Tailscale.
#
# Usage:  ./scripts/check-server.sh [ssh-host]     (default: sticky-trap)
# Needs your key loaded (ssh-add ~/.ssh/sticky-trap). Read-only: changes nothing.
set -uo pipefail
HOST="${1:-sticky-trap}"

ssh -o BatchMode=yes -o ConnectTimeout=15 "$HOST" 'bash -s' <<'EOF'
t() { # t "label" expected(allowed|blocked) command...
  label=$1 want=$2; shift 2
  if "$@" >/dev/null 2>&1; then got=allowed; else got=blocked; fi
  [ "$got" = "$want" ] && mark=OK || mark="!! UNEXPECTED"
  printf "  %-34s %-8s %s\n" "$label" "$got" "$mark"
}
echo "== Containers"
docker ps --format "  {{.Names}}\t{{.Status}}"
echo "== Outbound firewall (Azure NSG)"
t "DNS (53)"                    allowed getent hosts deb.debian.org
t "HTTPS (443) - updates"       allowed curl -s -m 8 -o /dev/null https://deb.debian.org/
t "HTTP (80) - updates"         allowed curl -s -m 8 -o /dev/null http://archive.ubuntu.com/
t "NTP (123) - clock in sync"   allowed bash -c 'timedatectl show -p NTPSynchronized --value | grep -qx yes'
t "SMTP (25) - spam"            blocked timeout 6 bash -c 'exec 3<>/dev/tcp/1.1.1.1/25'
t "SSH (22) - attacking others" blocked timeout 6 bash -c 'exec 3<>/dev/tcp/1.1.1.1/22'
t "IRC (6667) - botnet control" blocked timeout 6 bash -c 'exec 3<>/dev/tcp/1.1.1.1/6667'
t "62.210.131.144:2535 (proxy)" blocked timeout 6 bash -c 'exec 3<>/dev/tcp/62.210.131.144/2535'
echo "== Tailscale"
tailscale status 2>/dev/null | sed -n '1,3s/^/  /p'
tailscale netcheck 2>/dev/null | grep -E "UDP:|Nearest DERP" | sed 's/^ */  /'
echo "== Memory"
free -m | awk 'NR==2{printf "  used %s MB, available %s MB of %s MB\n",$3,$7,$2}'
EOF
