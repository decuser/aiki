#!/usr/bin/env bash
set -eu
mode=${1:-workspace}
port=${2:?port required}
views=${3:-all}
here=${AIKI_PDP_EXPERIMENT_DIR:-$(cd "$(dirname "$0")/.." && pwd)}
aiki_bin=${AIKI:-aiki}
if [ "$mode" = detached ]; then
  script="$here/workspace/detached.ai"
  title="PDP-11/40 $views"
else
  script="$here/workspace/workspace.ai"
  title="PDP-11/40 devices"
fi
command_line="AIKI_PDP_EXPERIMENT_DIR='$here' '$aiki_bin' '$script' '$port' '$views'"
for terminal in "${AIKI_PDP_TERMINAL:-}" x-terminal-emulator gnome-terminal mate-terminal xfce4-terminal konsole xterm; do
  [ -n "$terminal" ] || continue
  command -v "$terminal" >/dev/null 2>&1 || continue
  case "$(basename "$terminal")" in
    gnome-terminal|mate-terminal|xfce4-terminal) "$terminal" --title="$title" -- bash -lc "$command_line; exec bash" >/dev/null 2>&1 & ;;
    konsole) "$terminal" --new-tab -p tabtitle="$title" -e bash -lc "$command_line; exec bash" >/dev/null 2>&1 & ;;
    *) "$terminal" -T "$title" -e bash -lc "$command_line; exec bash" >/dev/null 2>&1 & ;;
  esac
  exit 0
done
echo "no terminal emulator found; run:" >&2
echo "$command_line" >&2
exit 1
