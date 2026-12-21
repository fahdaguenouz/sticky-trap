#!/usr/bin/env bash
# Build cowrie/build/fs.pickle (Cowrie's custom fake filesystem) from the
# default one in the Cowrie image plus the files in cowrie/honeyfs/.
# Run before `docker compose up` (locally and on the server), and again
# after changing cowrie/honeyfs/ or updating the Cowrie image.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$ROOT/cowrie/build"
docker run --rm --network none \
  --user "$(id -u):$(id -g)" \
  --entrypoint /cowrie/cowrie-env/bin/python \
  -v "$ROOT/cowrie:/work" \
  cowrie/cowrie:latest /work/build_fs.py /work/honeyfs /work/build/fs.pickle
