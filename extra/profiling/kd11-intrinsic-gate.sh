#!/bin/sh
set -eu
out=$(aiki extra/profiling/kd11-intrinsic-gate.ai)
status=$?
printf '%s\n' "$out"
if [ "$status" -ne 0 ]; then
	exit "$status"
fi
if printf '%s\n' "$out" | grep -q 'FAIL'; then
	exit 1
fi
printf '%s\n' "$out" | grep -q '^PARITY PASS$' || exit 1
printf '%s\n' "$out" | grep -q '^REALTIME PASS >=1x$' || exit 1
