#!/usr/bin/env bash
# Whether a lane is a person's, off the ticket's own board: the rule
# close-tab.sh and server.sh ask before they call a ticket's work handed over.
# Usage: person-lane.sh <root> <board> <lane>
set -euo pipefail

case "${1:-}" in
  ""|-h|--help)
    cat <<'USAGE'
person-lane.sh <root> <board> <lane>

Prints 'terminal' for a terminal lane, 'person' for one that takes a question
or that only a person moves work out of, and nothing for any other lane.
<board> is the ticket's board, empty for the default one.

Exit 0; 1 when 'jaira lanes' fails; 2 without a root.
USAGE
    [ -n "${1:-}" ] && exit 0 || exit 2 ;;
esac

lanes="$(jaira -C "$1" lanes ${2:+--board "$2"} --json 2>/dev/null)" || exit 1
for i in $(seq 0 99); do
  id="$(jaira json get "lanes.$i.id" --default "" <<<"$lanes")"
  [ -n "$id" ] || break
  [ "$id" = "$3" ] || continue
  is() { [ "$(jaira json get "lanes.$i.$1" --default false <<<"$lanes")" = true ]; }
  if is terminal; then echo terminal
  elif is human_exit || is requires_question; then echo person; fi
  break
done
