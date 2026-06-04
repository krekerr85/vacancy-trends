#!/bin/sh
set -eu
ts=$(date -u +%Y-%m-%dT%H:%M:%SZ)
msg="[cron] heartbeat $ts"
echo "$msg"
echo "$msg" >> /var/log/hhru/cron.log
