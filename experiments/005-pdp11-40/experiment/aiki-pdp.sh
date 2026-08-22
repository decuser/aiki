#!/usr/bin/env bash
set -eu
here=$(cd "$(dirname "$0")" && pwd)
export AIKI_PDP_EXPERIMENT_DIR="$here"
export AIKI=${AIKI:-aiki}
exec "$AIKI" "$here/aiki-pdp.ai" "$@"
