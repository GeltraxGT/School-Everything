#!/usr/bin/env bash
# One-command local demo: docker stack + seed + Flutter app on the iOS simulator.
# Flags: --no-mobile (skip simulator). Env: RESET=1, DETACH=1, SIM_DEVICE=<name>,
# BACKEND_PORT/WEB_PORT/PG_PORT (host ports).
set -euo pipefail
cd "$(dirname "$0")/.."

MOBILE=1
[[ "${1:-}" == "--no-mobile" ]] && MOBILE=0
BACKEND_PORT="${BACKEND_PORT:-8080}"
WEB_PORT="${WEB_PORT:-5173}"
export BACKEND_PORT WEB_PORT

die() { echo "error: $*" >&2; exit 1; }
need() { command -v "$1" >/dev/null 2>&1 || die "'$1' not found in PATH"; }
wait_for() { # url, timeout-seconds, label
  local i
  for ((i = 0; i < $2; i++)); do
    curl -fsS -o /dev/null "$1" 2>/dev/null && return 0
    sleep 1
  done
  die "$3 not ready after ${2}s ($1)"
}

need docker; need curl
if [[ $MOBILE == 1 ]]; then need flutter; need xcrun; fi

echo "==> docker compose up"
docker compose up -d --build postgres backend web
echo "==> waiting for backend"
wait_for "http://localhost:${BACKEND_PORT}/health/ready" 120 backend

echo "==> seeding"
if [[ "${RESET:-0}" == "1" ]]; then
  docker compose run --rm seed --reset
else
  docker compose run --rm seed
fi

echo "==> waiting for web"
wait_for "http://localhost:${WEB_PORT}" 60 web

cat <<TABLE

Dashboard: http://localhost:${WEB_PORT}    API: http://localhost:${BACKEND_PORT}
Demo accounts (local only, password for all: smoke-test-only)
  admin@smoke.test         admin / principal   Web dashboard
  accountant@smoke.test    accountant          Web, Finance
  teacher@smoke.test       teacher             Mobile Teacher app
  warden@smoke.test        warden              Web/mobile, hostel
  parent@smoke.test        parent (2 children) Mobile Parent app
  preset-admin@smoke.test  preset admin role   Role-preset checks
Tip: keep the simulator keyboard on English (Hindi turns "." into "।").

TABLE

[[ $MOBILE == 0 ]] && exit 0

echo "==> simulator"
if [[ -n "${SIM_DEVICE:-}" ]]; then
  UDID=$(xcrun simctl list devices available | grep -F "$SIM_DEVICE (" | head -1 | grep -oE '[0-9A-F-]{36}' || true)
else
  UDID=$(xcrun simctl list devices booted | grep -oE '[0-9A-F-]{36}' | head -1 || true)
  [[ -n "$UDID" ]] || UDID=$(xcrun simctl list devices available | grep -F "iPhone" | head -1 | grep -oE '[0-9A-F-]{36}' || true)
fi
[[ -n "$UDID" ]] || die "no matching iOS simulator found"
xcrun simctl boot "$UDID" 2>/dev/null || true # already booted is fine
open -a Simulator 2>/dev/null || echo "(Simulator window not opened; device is booted headless)"

cd apps/mobile
DEFINE="--dart-define=API_BASE_URL=http://localhost:${BACKEND_PORT}"
if [[ "${DETACH:-0}" == "1" ]]; then
  flutter build ios --simulator $DEFINE
  xcrun simctl install "$UDID" build/ios/iphonesimulator/Runner.app
  xcrun simctl launch "$UDID" com.schoolplatform.schoolPlatform
else
  exec flutter run -d "$UDID" $DEFINE
fi
