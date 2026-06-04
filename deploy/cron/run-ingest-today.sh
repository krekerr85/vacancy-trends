#!/bin/sh
set -eu
# Skip if previous ingest still running (fetcher can take 2+ minutes).
exec 9>/var/lock/ingest.lock
if ! flock -n 9; then
	echo "[cron] ingest skipped — already running $(date -u +%Y-%m-%dT%H:%M:%SZ)"
	exit 0
fi
echo "[cron] ingest-today $(date -u +%Y-%m-%dT%H:%M:%SZ)"
/usr/local/bin/fetcher -today
/usr/local/bin/aggregator
echo "[cron] ingest done $(date -u +%Y-%m-%dT%H:%M:%SZ)"
