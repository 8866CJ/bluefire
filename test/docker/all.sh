#!/bin/sh
# Runs the container harness on every Linux target: the module selftest, then
# an end-to-end build/score/fix/break run of that target's ready-made scenario.
# Usage: test/docker/all.sh [out-dir]
ROOT=$(cd "$(dirname "$0")/../.." && pwd); OUT=${1:-$ROOT/test/out}; mkdir -p "$OUT"; rc=0
run() { # base scenario critical-service
  log="$OUT/$(echo "$1" | tr -c 'a-zA-Z0-9.\n' '-').log"
  if CRIT=$3 "$ROOT/test/docker/run.sh" "$1" "$ROOT/scenarios/$2.yaml" "$ROOT/test/fix/$2.sh" > "$log" 2>&1
  then echo "PASS $1 ($2): $(grep 'selftest on' "$log")"; else echo "FAIL $1 ($2): see $log"; rc=1; fi
}
run ubuntu:22.04              ubuntu2204-easy   ssh
run ubuntu:24.04              ubuntu2404-medium apache2
run debian:12                 debian12-hard     smbd
run linuxmintd/mint21.3-amd64 mint21-ssh-medium ssh
run linuxmintd/mint22-amd64   mint22-ftp-hard   vsftpd
# Debian 13 has no scenario of its own; it runs debian12-hard.
run debian:13                 debian12-hard     smbd
exit $rc
