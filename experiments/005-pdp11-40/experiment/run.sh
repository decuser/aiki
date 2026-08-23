#!/bin/sh
set -eu

HERE=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
RESULTS="$HERE/../results"
ROOT=$(CDPATH= cd -- "$HERE/../../.." && pwd)
mkdir -p "$RESULTS"
cd "$ROOT"

if ! command -v aiki >/dev/null 2>&1; then
    echo "experiment: aiki not found on PATH" >&2
    exit 1
fi

STAMP=$(date '+%Y-%m-%d-%H%M%S.%3N')
RESULT="$RESULTS/run-$STAMP.txt"

run_experiment() {
    echo "Experiment 005 — PDP-11/40 Reconstruction"
    echo "Cuts 1-6 — console + UNIBUS + core + KD11-A + power + device-instrument UI"
    echo
    printf 'Aiki executable: '
    command -v aiki
    printf 'Aiki version:    '
    aiki -v
    echo

    find experiments/005-pdp11-40/experiment -name '*test.ai' -type f | sort | while IFS= read -r test_file; do
        echo "---- $test_file"
        aiki test "$test_file"
        echo
    done

    echo "CUT 1-6 FOCUSED ACCEPTANCE PASS"
}

run_experiment 2>&1 | tee "$RESULT"
printf '\nresult: %s\n' "$RESULT"
