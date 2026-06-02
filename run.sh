#!/usr/bin/env bash
set -euo pipefail

CONFIG_PATH="/data/options.json"
GO2RTC_CONFIG="/data/go2rtc.yaml"

option() {
  local key="$1"
  local fallback="$2"
  if [ -f "$CONFIG_PATH" ]; then
    jq -r --arg key "$key" --arg fallback "$fallback" '.[$key] // $fallback' "$CONFIG_PATH"
  else
    printf '%s\n' "$fallback"
  fi
}

export PORT=1994
export SCRYVEX_DB_PATH=/data/scryvex.db
export SCRYVEX_UI_DIST=/app/ui/dist
export GO2RTC_HTTP_PORT="$(option go2rtc_http_port 1984)"
export GO2RTC_RTSP_PORT="$(option go2rtc_rtsp_port 8554)"
export GO2RTC_API="http://localhost:${GO2RTC_HTTP_PORT}/api/streams"
export GO2RTC_PUBLIC_URL="http://localhost:${GO2RTC_HTTP_PORT}"

mkdir -p /data
if [ ! -f "$GO2RTC_CONFIG" ]; then
  cp /app/go2rtc.yaml.example "$GO2RTC_CONFIG"
fi

shutdown() {
  jobs -p | xargs -r kill
  wait || true
}
trap shutdown INT TERM

/app/go2rtc -config "$GO2RTC_CONFIG" &
/app/scryvex &

wait -n
shutdown
