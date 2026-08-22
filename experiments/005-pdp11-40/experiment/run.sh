#!/bin/sh
set -eu

HERE=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
RESULTS="$HERE/../results"
mkdir -p "$RESULTS"
cd "$HERE"

if ! command -v aiki >/dev/null 2>&1; then
    echo "experiment: aiki not found on PATH" >&2
    exit 1
fi

STAMP=$(date '+%Y-%m-%d-%H%M%S.%3N')
RESULT="$RESULTS/run-$STAMP.txt"
CONSOLE=$(mktemp)
trap 'rm -f "$CONSOLE"' EXIT

run_experiment() {
    echo "Experiment 005 — PDP-11/40 Reconstruction"
    echo "Cuts 1-2 — console control + semantic UNIBUS"
    echo
    printf 'Aiki executable: '
    command -v aiki
    printf 'Aiki version:    '
    aiki -v
    echo

    echo "---- KY11-D state machine ---------------------------------------"
    aiki test ky11_d/ky11_d_test.ai
    echo

    echo "---- KD11-A console-control state machine -----------------------"
    aiki test kd11_a/kd11_a_control_test.ai
    echo

    echo "---- Console/CPU integration ------------------------------------"
    aiki test console_integration_test.ai
    echo

    echo "---- Semantic UNIBUS state machine ------------------------------"
    aiki test unibus/unibus_test.ai
    echo

    echo "---- Visible KY11-D acceptance ----------------------------------"
    printf 'sw 1000\nload\nexam\nhalt\ncont\nquit\n' | aiki main.ai >"$CONSOLE"
    cat "$CONSOLE"

    grep -q "KY11-D PROGRAMMER'S CONSOLE" "$CONSOLE" || {
        echo "FAIL: visible KY11-D panel not rendered" >&2
        exit 1
    }
    grep -q "SWITCH   001000" "$CONSOLE" || {
        echo "FAIL: Switch register did not render expected octal value" >&2
        exit 1
    }
    grep -q "EXAM 001000.*KD11-A UNIBUS integration unavailable (Cut 4)" "$CONSOLE" || {
        echo "FAIL: EXAM did not stop at the KD11-A UNIBUS integration dependency" >&2
        exit 1
    }
    grep -q "KD11-A execution unavailable (Cut 4)" "$CONSOLE" || {
        echo "FAIL: HALT+CONT did not stop at the Cut 4 execution dependency" >&2
        exit 1
    }

    echo
    echo "CUT 1-2 FOCUSED ACCEPTANCE PASS"
}

run_experiment 2>&1 | tee "$RESULT"
printf '\nresult: %s\n' "$RESULT"
