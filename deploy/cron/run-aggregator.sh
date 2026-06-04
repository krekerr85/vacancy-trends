#!/bin/sh
set -eu
echo "[cron] aggregator $(date -u +%Y-%m-%dT%H:%M:%SZ)"
exec /usr/local/bin/aggregator
