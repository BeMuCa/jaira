#!/usr/bin/env bash
# The part of the herdr CLI that close-tab.sh, reap.sh, run-lane.sh, spawn.sh
# and 'jaira worker' ask about a tab, carried out for a worker that runs as a
# background session of Claude Code ('claude --bg'), where there is no Herdr.
# One session stands for one tab and its one pane: bg-<id> is both, <id> being
# what 'claude --bg' printed. spawn.sh names the session <ticket>/<lane>, as it
# labels a tab. Starting one is spawn.sh's: 'claude --bg' takes the request on
# its command line and nothing can be typed into the session afterwards.
set -euo pipefail

not_found() { printf '{"error":{"kind":"not_found","message":"no background session %s"}}\n' "$1" >&2; exit 1; }
id_of() { case "$1" in bg-?*) printf '%s' "${1#bg-}" ;; *) not_found "$1" ;; esac; }
js() { printf '%s' "$1" | sed 's/\\/\\\\/g; s/"/\\"/g'; }

# Bounded where there is a timeout(1) that takes -k (macOS ships none, and Git
# Bash may find Windows' own): reap.sh asks under its lock.
bound=()
if timeout -k 1 10 true </dev/null >/dev/null 2>&1; then bound=(timeout -k 5 30); fi
cl() { ${bound[@]+"${bound[@]}"} claude "$@" </dev/null; }

sessions=""
load() { sessions="$(cl agents --json --all)" || { echo "claude-bg.sh: 'claude agents' gave no answer" >&2; exit 1; }; }
get() { jaira json get "$1" --default "" <<<"$sessions"; }
# Where in the list session $1 is. Every entry has a sessionId, whose first
# eight characters are the id; only background ones carry the id itself.
index_of() {
  local n
  n="$( (grep -oE '"sessionId": *"[^"]*"' <<<"$sessions" || true) | (grep -nE "\"$1[^\"]*\"\$" || true) | head -1 | cut -d: -f1)"
  [ -n "$n" ] && echo $((n - 1))
}
# Herdr's word for the state of entry $1; empty when nothing runs there any
# more. 'state' goes on saying working before the first turn, when the process
# is not up yet; a session at a permission prompt or a question is blocked.
state_of() {
  local st pid; st="$(get "$1.state")"; pid="$(get "$1.pid")"
  case "$(get "$1.status")/$st" in
    */stopped|*/failed) ;;
    waiting/*|*/blocked) echo blocked ;;
    busy/*|*/working)    echo working ;;
    *) [ -z "$pid" ] || echo idle ;;
  esac
}

cmd="${1:-} ${2:-}"
[ $# -ge 2 ] && shift 2 || shift $#
case "$cmd" in
  "tab list")
    load
    sep=""; printf '{"result":{"tabs":['
    n="$(grep -cE '"sessionId": *"' <<<"$sessions" || true)"
    for (( i = 0; i < n; i++ )); do
      id="$(get "$i.id")"; [ -n "$id" ] || continue
      st="$(state_of "$i")"; [ -n "$st" ] || continue
      printf '%s{"tab_id":"bg-%s","label":"%s","agent_status":"%s"}' "$sep" "$(js "$id")" "$(js "$(get "$i.name")")" "$st"
      sep=","
    done
    printf ']}}\n' ;;
  "tab get"|"pane get")
    id="$(id_of "${1:-}")"; load
    i="$(index_of "$id")" || not_found "$1"
    st="$(state_of "$i")"; [ -n "$st" ] || not_found "$1"
    if [ "$cmd" = "tab get" ]; then
      printf '{"result":{"tab":{"tab_id":"%s","label":"%s"}}}\n' "$(js "$1")" "$(js "$(get "$i.name")")"
    else
      printf '{"result":{"pane":{"pane_id":"%s","tab_id":"%s","agent":"claude","agent_status":"%s","status_ms":0}}}\n' \
        "$(js "$1")" "$(js "$1")" "$st"
    fi ;;
  "tab close")
    # stop, never rm: rm may take the worktree with it, which is reap.sh's to
    # judge. The conversation stays: 'claude attach <id>' opens it again.
    cl stop "$(id_of "${1:-}")" >/dev/null ;;
  "pane read")
    # What the terminal was sent, escape sequences included.
    cl logs "$(id_of "${1:-}")" ;;
  *)
    echo "claude-bg.sh: '$cmd' is not one of the herdr calls it carries out" >&2
    exit 2 ;;
esac
