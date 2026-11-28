#!/bin/sh
# Integration test for the LAN scoreboard and coverage mode on a real image.
#   test/docker/m5.sh [base-image]
set -eu
BASE=${1:-ubuntu:22.04}
ROOT=$(cd "$(dirname "$0")/../.." && pwd); DOCKER=${DOCKER:-docker}; BIN=${BIN:-$ROOT/bin}
TAG=bluefire-test:$(echo "$BASE" | tr -c 'a-zA-Z0-9.\n' '-'); NAME=bf-m5-$$
$DOCKER build -q --build-arg BASE="$BASE" -t "$TAG" "$ROOT/test/docker" >/dev/null
$DOCKER run -d --name "$NAME" --cgroupns=private --tmpfs /run --tmpfs /run/lock --tmpfs /tmp \
  --cap-add SYS_ADMIN --cap-add NET_ADMIN --security-opt apparmor=unconfined "$TAG" >/dev/null
trap '$DOCKER rm -f "$NAME" >/dev/null 2>&1' EXIT
X="$DOCKER exec $NAME"
until $X systemctl is-system-running 2>/dev/null | grep -qE 'running|degraded'; do sleep 1; done
$X mkdir -p /root/build /root/keep /root/fix
for f in bluefire bluefire-engine; do $DOCKER cp "$BIN/$f" "$NAME:/root/build/$f"; done
$DOCKER cp "$BIN/bluefire" "$NAME:/root/keep/bluefire"
$DOCKER cp "$ROOT/test/fix/lib.sh" "$NAME:/root/fix/lib.sh"; $DOCKER cp "$ROOT/test/fix/ubuntu2204-easy.sh" "$NAME:/root/fix/fix.sh"
sed 's|^engine: .*|engine: {interval: 60, scoreboard: {url: "http://127.0.0.1:8650", round_key: "lab-round-key-1"}}|' "$ROOT/scenarios/ubuntu2204-easy.yaml" > /tmp/bf-m5-$$.yaml
$DOCKER cp /tmp/bf-m5-$$.yaml "$NAME:/root/build/scenario.yaml"; rm -f /tmp/bf-m5-$$.yaml

echo "=== scoreboard"
$DOCKER exec -d "$NAME" /root/keep/bluefire scoreboard --key lab-round-key-1 --minutes 120 --data /root/round.json
$X /root/build/bluefire build /root/build/scenario.yaml --apply --start --debug-pass coach >/dev/null 2>&1
sleep 2
post() { $X sh -c "exec 3<>/dev/tcp/127.0.0.1/8640 2>/dev/null" 2>/dev/null || true; }
# set the team ID through the engine's local page, as a competitor would
$X bash -c 'exec 3<>/dev/tcp/127.0.0.1/8640; printf "POST /team HTTP/1.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 12\r\n\r\nteam=Falcons" >&3; cat <&3 >/dev/null'
$X /opt/bluefire/bluefire-engine once >/dev/null; sleep 2
board() { $X bash -c 'exec 3<>/dev/tcp/127.0.0.1/8650; printf "GET /api/board HTTP/1.0\r\n\r\n" >&3; cat <&3' | tail -1; }
B=$(board); echo "$B" | grep -q '"team":"Falcons"' || { echo "FAIL: team not on the board: $B"; exit 1; }
echo "$B" | grep -q '"score":0' || { echo "FAIL: clean score not 0 on the board"; exit 1; }
echo "ok: image reports to the scoreboard as team Falcons with score 0"

echo "=== coverage"
$X /root/keep/bluefire coverage --script /root/fix/fix.sh --debug-pass wrong >/dev/null 2>&1 && { echo "FAIL: coverage ran without the passphrase"; exit 1; }
OUT=$($X /root/keep/bluefire coverage --script /root/fix/fix.sh --debug-pass coach --html /root/coverage.html)
echo "$OUT" | sed -n '1,4p'
echo "$OUT" | grep -q "fixed 14 of 14 scored checks (100%), missed 0, broke 0" || { echo "FAIL: unexpected coverage"; echo "$OUT"; exit 1; }
$X test -s /root/coverage.html
$X /opt/bluefire/bluefire-engine once >/dev/null; sleep 2
board | grep -q '"score":66' || { echo "FAIL: fixed score not on the board: $(board)"; exit 1; }
echo "ok: scoreboard shows 66 after the fix script"
# stop the scoreboard: the image must keep scoring
$X pkill -f "bluefire scoreboard" || true
$X systemctl stop ssh ssh.socket 2>/dev/null || $X systemctl stop ssh
$X /opt/bluefire/bluefire-engine once | grep -q "^61 points" || { echo "FAIL: image did not score without the scoreboard"; exit 1; }
echo "ok: with the scoreboard gone the image still scores (61 after stopping ssh)"
