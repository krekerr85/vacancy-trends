#!/bin/sh
set -eu
mkdir -p /var/lock /var/log/hhru
touch /var/log/hhru/cron.log
echo "[scheduler] supercronic starting at $(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "[scheduler] crontab:"; cat /etc/crontab
if [ "${SCHEDULER_RUN_ON_START:-1}" = "1" ]; then
	(
		sleep 20
		echo "[scheduler] startup ingest"
		/usr/local/bin/run-ingest-today.sh
	) &
fi
exec /usr/local/bin/supercronic /etc/crontab
