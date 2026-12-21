#!/usr/bin/env bash
# Download the free DB-IP Lite GeoIP databases (country + ASN) for the
# dashboard. No account needed. Licence: CC BY 4.0, so credit
# "IP geolocation by DB-IP (https://db-ip.com)" when publishing results.
# Re-run once a month to get the latest data.
set -euo pipefail
DIR="$(cd "$(dirname "$0")/.." && pwd)/dashboard/geoip"
mkdir -p "$DIR"
MONTH="$(date -u +%Y-%m)"
for db in country asn; do
  url="https://download.db-ip.com/free/dbip-$db-lite-$MONTH.mmdb.gz"
  echo "Downloading $url"
  curl -fsSL "$url" | gunzip > "$DIR/dbip-$db-lite.mmdb.tmp"
  mv "$DIR/dbip-$db-lite.mmdb.tmp" "$DIR/dbip-$db-lite.mmdb"
done
ls -lh "$DIR"
