#!/usr/bin/env sh
# Smoke-check API after deploy. Usage: BASE_URL=https://trends.example.com ./scripts/smoke.sh
set -eu
BASE_URL="${BASE_URL:-http://localhost}"
BASE_URL="${BASE_URL%/}"

check() {
	path="$1"
	code="$(curl -fsS -o /dev/null -w '%{http_code}' "${BASE_URL}${path}" || echo 000)"
	if [ "$code" != "200" ]; then
		echo "FAIL ${path} HTTP ${code}" >&2
		exit 1
	fi
	echo "OK   ${path}"
}

check /healthz
check /api/v1/languages
check /api/v1/market/overview
echo "smoke passed"
