#!/usr/bin/env bash
# A ticket's worker on another machine, one Herdr reaches: started, listened
# to, answered and cleared away from here.
# Usage: server.sh start|watch|answer|reap ... (see --help)
set -euo pipefail

usage() {
  cat <<'USAGE'
server.sh start <machine> <slug> <ticket> [repo-root]
server.sh watch [--root <repo-root>] [ticket...]
server.sh answer [--root <repo-root>] <ticket> <text>
server.sh tell [--root <repo-root>] [--check | --start] <ticket> [text]
server.sh reap [--dry-run] [repo-root]

A person allows a machine in ~/.jaira/settings.json; without that entry nothing
starts anywhere but here:

  "server": {"machine": "build", "max-workers": 2,
             "projects": {"shop": "~/projects/shop"}}

  machine       its name in 'hc machine ls'
  max-workers   how many worker tabs may be open there at once, all projects
                together
  projects      the folder name of a project's main checkout here, and the
                path of its clone there, absolute or starting with ~/

What travels is git: code on the branch, the ticket on its ref. The machine
runs the scripts 'jaira roles install' put there, so its worktrees and tabs
follow the same rules as here. This file only reaches over with hc.

start   What 'spawn.sh --on <machine>' runs. Refused, with nothing made: a
        machine or project the entry does not name; a ticket that has a
        worktree here or commits here that no remote holds; and, looked up
        there, anything missing (git, hc, flock, jaira and its roles, Claude
        Code, the clone, reading and pushing to its remotes) - all of it in
        one message, nothing is installed; a worker already open for the
        ticket; the limit reached. Then the branch is taken from the remote,
        else made from the default branch, and spawn.sh there makes the
        worktree and the tab. The clone there gets this one's author, ticket
        merge driver and jaira.forge where it has none, nothing global. The
        tab carries this tab's herdr.space, which is what the Herdr App shows
        it by. A step that fails takes back what this start
        made, except work found in it, which is named instead. Prints
        <machine>/<terminal>; what a person has to do there goes to stderr.
watch   Waits, and ends with one line per ticket that needs somebody: a
        question on the ticket, a lane a person owns reached, a dialog in the
        worker's tab, the tab or the claude in it gone, the worker standing
        still as 'jaira worker watch' judges it there. A ticket whose newest
        note starts with 'halt:' was stopped on purpose and is told of only for
        a question, a person's lane or a dialog. Run it in the background: it costs nothing until it ends. It
        says each state once; start it again after acting on it. Without
        tickets it watches all that run on a machine. When a ticket reaches a
        person it fetches the pushed branch from origin into a worktree here,
        as spawn.sh makes one, so it can be accepted here; it says so if the
        branch is not pushed.
answer  Notes 'answer: <text>' on the ticket, sends it to the worker's tab and
        clears the question. A tab that is gone, that claude has left or that
        waits at a dialog gets nothing, and the question stays.
tell    What the cockpit runs: types text into the worker's tab and writes
        nothing on the ticket. With --start a tab that is gone, or that claude
        has left, is replaced by a new worker, which reads the ticket. With
        --check nothing is sent or started: it fails where --start would,
        when the machine does not answer, the tab waits at a dialog or a new
        worker needed there is refused. Prints old or new and
        <machine>/<terminal>, with --check the machine.
reap    What reap.sh runs: reap.sh on the machine, for every clone a worker
        was started in from here. A machine that does not answer keeps
        everything, said in one line.

Exit 0; 1 when it did not work; 2 on a usage error; 3 when start is refused,
or when tell without --start finds no worker.

Environment: HC_BIN; JAIRA_WATCH_EVERY (seconds between two looks at the
board, default 15, at least 1).
USAGE
}

here="$(cd "$(dirname "$0")" && pwd)"
# Git Bash would rewrite /home/... in the arguments of a Windows hc.
export MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*'
die() { echo "server.sh: $*" >&2; exit 1; }
refuse() { echo "server.sh: $*" >&2; exit 3; }
field() { sed -n "s/^$1=//p" "$2" 2>/dev/null | head -1; }
# A remote's URL without scheme, port, user and .git: https and ssh name one
# repository. An IPv6 host stands in brackets, its colons are no port.
url_id() {
  sed -E 's#^[a-z+]+://([^@/]*@)?(\[[^]/]*\]|[^/:]*)(:[0-9]+)?/#\2/#; s#^[^@/]*@##; s#^(\[[^]/]*\]|[^][/:]+):#\1/#; s#/*$##; s#\.git$##' <<<"$1" | tr '[:upper:]' '[:lower:]'
}
# A ticket's handle, also from its full id, whose last six characters it is.
handle() {
  local t; t="$(printf '%s' "$1" | tr '[:lower:]' '[:upper:]')"
  [ "${#t}" != 26 ] || t="${t:20}"
  printf '%s' "$t"
}

# hc under a deadline of its own: a machine that is off can hold the
# connection open. perl's alarm outlives exec, and macOS ships no timeout(1).
hc=""
hcx() {
  local secs="$1"; shift
  if command -v perl >/dev/null 2>&1; then perl -e 'alarm shift; exec @ARGV; exit 127' "$secs" "$hc" "$@"
  else "$hc" "$@"; fi
}
# Sets hc to the one that knows the machine. Under WSL the machines of the
# Herdr App are known to its hc.exe on Windows and not to the hc in here.
find_hc() {
  local c
  while IFS= read -r c; do
    hc="$(command -v "$c" 2>/dev/null)" || continue
    case "$(hcx 15 machine ls --json </dev/null 2>/dev/null | tr -d ' \r\n')" in
      *"\"name\":\"$1\""*) return 0 ;;
    esac
  done < <(
    printf '%s\n' "${HC_BIN:-hc}"
    if [ -n "${WSL_DISTRO_NAME:-}" ]; then
      echo hc.exe
      ls /mnt/c/Users/*/AppData/Local/Programs/herdr-core/hc.exe 2>/dev/null
    fi)
  why="no hc here knows a machine '$1' (hc machine ls)"
  return 1
}

# Runs one of the there_* functions on the machine: its text and its arguments
# go in through stdin, so no shell on the way reads them, and a login shell
# there finds what is in ~/.local/bin. What it says comes back in lines
# starting with @@ - a login shell may print a greeting of its own - and lands
# in said, without them.
remote() {
  local machine="$1" secs="$2" fn="$3" out rc=0; shift 3
  out="$({ declare -f say url_id there_tab there_env "$fn"; printf '%q ' "$fn" "$@"; echo '</dev/null; exit $?'; } \
    | hcx $((secs + 15)) exec --on "$machine" --timeout "$secs" -i -- bash -ls 2>&1)" || rc=$?
  out="$(tr -d '\r' <<<"$out")"
  said="$(sed -n 's/^@@//p' <<<"$out")"
  err="$(grep -v '^@@' <<<"$out" | sed '/^$/d' | tail -1 || true)"
  return "$rc"
}

# --- what runs on the machine: each is sent on its own, with say, there_env
# and there_tab, and knows nothing of this file ---
say() { printf '@@%s\n' "$*"; }
# Sets clone and scripts. HERDR_BIN_PATH names herdr-hc.sh outright: outside a
# tab nothing tells the scripts there that this is a Herdr App machine.
there_env() {
  clone="$1"; scripts=""
  case "$clone" in "~/"*) clone="$HOME/${clone#??}" ;; esac
  local d
  for d in "$clone/.claude/skills" "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/skills"; do
    [ -f "$d/jaira-dispatcher/scripts/spawn.sh" ] || continue
    scripts="$d/jaira-dispatcher/scripts"; break
  done
  export HERDR_BIN_PATH="$scripts/herdr-hc.sh" JAIRA_HC_TIMEOUT=30 GIT_TERMINAL_PROMPT=0
  export GIT_SSH_COMMAND="${GIT_SSH_COMMAND:-ssh} -oBatchMode=yes -oConnectTimeout=15"
}
# Sets tab to the live worker tab of a ticket, or to nothing, and tabst to
# its agent's state. Fails when hc there does not answer.
there_tab() {
  local j lane=worker
  j="$(hc ls --json --label "jaira.tab=$1/$lane")" || return 1
  tab="$(jaira json get terminals.0.address --default "" <<<"$j")" || return 1
  # A word in one hc, an object with a state in another.
  tabst="$(jaira json get terminals.0.status.state --default "" <<<"$j" 2>/dev/null || true)"
  [ -n "$tabst" ] || tabst="$(jaira json get terminals.0.status --default "" <<<"$j" 2>/dev/null || true)"
}

there_start() {
  local ticket="$2" slug="$3" branch="$4" max="$5" urls="$6" conf="$7" mode="$9"
  # herdr-hc.sh there puts the tab into this space of the Herdr App; without
  # the label the app hides it. The worker's own tabs copy it from there.
  export JAIRA_HERDR_SPACE="$8"
  local miss="" u r have="" wt base tip out e rc=0 list n made_branch="" made_wt="" tab tabst left=""
  local clone scripts lane=worker home="" used=""
  there_env "$1"
  lack() { miss="$miss${miss:+; }$1"; }
  no() { say "refused $*"; exit 3; }

  for u in git hc flock; do command -v "$u" >/dev/null 2>&1 || lack "$u"; done
  jaira json get ok --default ok <<<'{}' >/dev/null 2>&1 || lack "jaira (or it is too old)"
  command -v claude >/dev/null 2>&1 || bash -lic 'command -v claude' </dev/null >/dev/null 2>&1 \
    || lack "Claude Code (claude)"
  if [ -z "$scripts" ]; then lack "the roles: run 'jaira roles install --global' there"
  else case "$("$scripts/spawn.sh" --help 2>/dev/null)" in
    *"spawn.sh --on <machine>"*) ;;
    *) lack "roles as new as here: run 'jaira self upgrade' and 'jaira roles install --global' there" ;;
  esac; fi
  if command -v git >/dev/null 2>&1; then
    if [ ! -d "$clone/.git" ]; then lack "a clone at $clone"
    else
      # The tickets go to the board's remote, the branch to origin. Any other
      # may be read-only or gone, and is nobody's concern here.
      home="$(jaira -C "$clone" whoami --json 2>/dev/null | jaira json get remote --default origin 2>/dev/null)" || home=origin
      for r in $(git -C "$clone" remote); do
        u="$(url_id "$(git -C "$clone" remote get-url "$r")")"
        case "|$urls|" in *"|$u|"*) have=1 ;; esac
        [ "$r" = "$home" ] || [ "$r" = origin ] || continue
        used="$used $r"
        e="$(git -C "$clone" push --dry-run --no-verify "$r" HEAD:refs/heads/jaira-access-probe 2>&1)" \
          || lack "access to push to $r ($(tail -1 <<<"$e"))"
      done
      [ -n "$have" ] || lack "the right clone at $clone: none of its remotes is one of this repository's"
    fi
  fi
  [ -z "$miss" ] || no "missing there: $miss - nothing was installed or started"

  # Counting the tabs and opening one more is one step: two starts at once
  # would both find the last place free. 9>&- below: nothing started from here
  # may keep the lock.
  mkdir -p "$HOME/.jaira"
  exec 9>>"$HOME/.jaira/server-start.lock"
  flock -w 120 9 || no "another worker has been starting there for two minutes; try again"
  there_tab "$ticket" 9>&- || no "hc there does not answer, so its workers cannot be counted"
  # Under the lock no start is waiting for claude in it: it has left the tab.
  if [ -n "$tab" ] && { [ -n "$tabst" ] || [ -z "$mode" ]; }; then say "runs $tab"; exit 3; fi
  list="$("$HERDR_BIN_PATH" tab list 2>/dev/null 9>&-)" || no "hc there does not list its tabs, so its workers cannot be counted"
  list="$(grep -oE "\"label\":\"[^\"/]*/$lane\"" <<<"$list" | cut -d'"' -f4 | cut -d/ -f1 | grep -vx "$ticket" || true)"
  n="$(grep -c . <<<"$list" || true)"
  [ "$n" -lt "$max" ] || no "no room: $n of $max workers are open there ($(tr '\n' ' ' <<<"$list" | sed 's/ $//'))"

  for r in $used; do
    e="$(git -C "$clone" fetch -q "$r" 2>&1 9>&-)" || no "git fetch $r failed there: $(tail -1 <<<"$e")"
  done
  jaira -C "$clone" fetch --quiet >/dev/null 2>&1 9>&- || no "'jaira fetch' failed there"
  jaira -C "$clone" show "$ticket" --json >/dev/null 2>&1 9>&- \
    || no "the board there does not have $ticket: is it on its ref ('jaira whoami' here)?"

  wt="$(cd "$clone/.." && pwd)/.worktrees/$(basename "$clone")-$slug"
  # What was pushed of the ticket's branch, else the default branch of the
  # board's remote. The clone's own checkout may be weeks old.
  base=""
  for r in $(git -C "$clone" remote); do
    git -C "$clone" show-ref -q --verify "refs/remotes/$r/$branch" || continue
    if [ -z "$base" ] || git -C "$clone" merge-base --is-ancestor "$base" "refs/remotes/$r/$branch"; then
      base="refs/remotes/$r/$branch"
    fi
  done
  if git -C "$clone" show-ref -q --verify "refs/heads/$branch"; then
    if [ -n "$base" ] && ! git -C "$clone" merge-base --is-ancestor "$base" "refs/heads/$branch"; then
      no "$branch there lacks commits that were pushed ($base): bring it up to date there first"
    fi
  else
    if [ -z "$base" ]; then
      for u in HEAD main master; do
        if git -C "$clone" rev-parse -q --verify "refs/remotes/$home/$u" >/dev/null; then base="refs/remotes/$home/$u"; break; fi
      done
      [ -n "$base" ] || no "cannot tell the default branch of $home there: run 'git remote set-head $home --auto' in $clone"
    fi
    made_branch=1
  fi

  if [ "$mode" = dry ]; then say "ok -"; return 0; fi
  [ -z "$tab" ] || "$HERDR_BIN_PATH" tab close "$tab" >/dev/null 2>&1 9>&- || no "claude has left $tab there, and the tab could not be closed: hc kill, hc rm"

  # A fresh clone has none of this, and the first commit or ticket merge fails
  # without it. Only what is not set there, and only in this clone.
  while IFS='=' read -r u e; do
    [ -n "$u" ] && [ -z "$(git -C "$clone" config "$u" 2>/dev/null)" ] || continue
    # The driver names jaira by its path, which is another one there, and by
    # jaira.exe where it comes from Windows.
    [ "$u" != merge.jaira.driver ] || e="\"$(command -v jaira)\" merge-driver ${e##*merge-driver }"
    git -C "$clone" config --local "$u" "$e" || no "git config $u failed there"
  done <<<"$conf"

  if [ -n "$made_branch" ]; then tip="$(git -C "$clone" rev-parse "$base^{commit}")"
  else tip="$(git -C "$clone" rev-parse "refs/heads/$branch")"; fi
  [ -d "$wt" ] || made_wt=1

  # Takes back what this start made. Work in it - a file, a commit - is nowhere
  # else, so it stays and is named.
  undo() {
    trap '' TERM INT HUP
    local g o
    g="$(git -C "$clone" rev-parse --absolute-git-dir)"
    if ! there_tab "$ticket" 9>&-; then left=" perhaps a tab,"
    elif [ -n "$tab" ]; then
      if "$HERDR_BIN_PATH" tab close "$tab" >/dev/null 2>&1 9>&-; then
        rm -f "$g/jaira/panes/$(printf '%s' "$tab" | tr -c 'A-Za-z0-9_.-' '_')"
      else left=" tab $tab,"; fi
    fi
    if [ -n "$made_wt" ] && [ -d "$wt" ] && [ -z "$left" ]; then
      o="$(git -C "$wt" rev-parse --absolute-git-dir)/jaira-setup"
      if ! e="$("$scripts/uncommitted.sh" "$wt")" || [ -n "$e" ] || [ "$(git -C "$wt" rev-parse HEAD)" != "$tip" ]; then
        left=" worktree $wt, which holds work,"
      elif [ -f "$o" ] && [ -x "$clone/.jaira/worktree-teardown" ] \
        && ! timeout -k 10 120 "$clone/.jaira/worktree-teardown" "$wt" "$slug" "$(sed -n 's/^offset=//p' "$o")" "$clone" >/dev/null 2>&1 9>&-; then
        left=" worktree $wt, whose .jaira/worktree-teardown failed,"
      elif ! git -C "$clone" worktree remove --force "$wt" >/dev/null 2>&1; then left=" worktree $wt,"; fi
    fi
    if [ -n "$made_branch" ] && [ -z "$left" ] && [ "$(git -C "$clone" rev-parse -q --verify "refs/heads/$branch")" = "$tip" ]; then
      git -C "$clone" branch -D "$branch" >/dev/null 2>&1 || left=" branch $branch,"
    fi
    if [ -n "$left" ]; then say "left${left%,}"; else say clean; fi
  }
  trap 'undo; exit 4' TERM INT HUP
  if [ -n "$made_branch" ] && ! e="$(git -C "$clone" branch --no-track "$branch" "$base" 2>&1)"; then
    say "failed git branch $branch: $(tail -1 <<<"$e")"; undo; exit 4
  fi
  e="$(mktemp)"
  out="$("$scripts/spawn.sh" --parent ticket --branch "$branch" "$slug" "$ticket" worker "$clone" 2>"$e" 9>&-)" || rc=$?
  trap - TERM INT HUP
  if [ "$rc" != 0 ]; then
    say "failed $(sed '/^$/d' "$e" | tail -1)"; rm -f "$e"; undo; exit 4
  fi
  sed -n 's/^claude waits at a dialog/@@note &/p; s/^little room for probes/@@note &/p' "$e"; rm -f "$e"
  grep -qs '"defaultMode"' "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/settings.json" "$clone"/.claude/settings*.json \
    || say "note Claude Code there has no permissions.defaultMode: a person picks the mode in that tab, or it asks before every step"
  say "ok $(tail -1 <<<"$out")"
}

# The state of one ticket there: its tab, and whether its branch is on a remote.
there_state() {
  local clone scripts tab tabst tip since k b="refs/heads/$3"
  there_env "$1"
  there_tab "$2" || exit 1
  say "tab ${tab:-none} ${tabst:--}"
  # hc says since when: nothing has to be looked at in between.
  # Standing still is what 'jaira worker watch' calls it, asked here where the
  # files and the queue are; an older jaira there: idle for 30 minutes.
  case "$tabst" in idle|done)
    since="$(hc get "$tab" --json | jaira json get status_ms --default 0)" || since=0
    if [ "${since:-0}" != 0 ]; then
      if k="$(jaira -C "$clone" worker stands "$2" --since $((since / 1000)) 2>/dev/null)"; then
        [ "$k" != idle ] || say idle
      elif [ $(($(date +%s) - since / 1000)) -ge 1800 ]; then say idle
      fi
    fi ;;
  esac
  tip="$(git -C "$clone" rev-parse -q --verify "$b")" || exit 0
  [ -n "$(git -C "$clone" for-each-ref --contains "$tip" refs/remotes)" ] || say unpushed
}

there_reap() {
  local clone scripts r
  there_env "$1"
  [ -d "$clone/.git" ] && [ -x "$scripts/reap.sh" ] || { say "out kept: no clone at $clone, or no roles there"; exit 1; }
  # What was merged is read off the remotes, and nobody fetches in a clone
  # where no session runs.
  for r in $(git -C "$clone" remote); do git -C "$clone" fetch -q "$r" >/dev/null 2>&1 || true; done
  "$scripts/reap.sh" ${2:+--dry-run} "$clone" 2>&1 | sed 's/^/@@out /'
  sed -n 's/^ticket=/@@open /p' "$(git -C "$clone" rev-parse --absolute-git-dir)"/jaira/panes/* 2>/dev/null
  say done
}
# --- end of what runs there ---

# Sets root, main and records for the repository around $1.
here_repo() {
  root="$(cd "$(git -C "${1:-$PWD}" rev-parse --show-toplevel)" && pwd)" || exit 1
  main="$(git -C "$root" worktree list --porcelain | sed -n '1s/^worktree //p')"
  records="$(cd "$root" && cd "$(git rev-parse --git-common-dir)" && pwd)/jaira/server"
}
# Sets rec, machine, clone and branch from a ticket's record.
read_record() {
  ticket="$(handle "$1")"; rec="$records/$ticket"
  [ -f "$rec" ] || return 1
  machine="$(field machine "$rec")"; clone="$(field clone "$rec")"; branch="$(field branch "$rec")"
}

# mode is tell's: dry asks all that could refuse the start and makes nothing,
# replace closes a tab of the ticket that claude has left.
cmd_start() {
  [ $# -ge 3 ] || { usage >&2; exit 2; }
  local machine="$1" slug="$2" ticket branch cfg clone max w r urls="" conf="" space="" made="" rc=0 why addr left rec there want started=""
  ticket="$(handle "$3")"
  case "$slug$ticket" in *[!A-Za-z0-9._-]*|-*) echo "server.sh: slug and ticket take letters, digits and . _ -" >&2; exit 2 ;; esac
  here_repo "${4:-$PWD}"
  branch="${JAIRA_BRANCH_PREFIX:-feat}/$slug"

  cfg="$(jaira -C "$main" roles list --json 2>/dev/null)" || die "'jaira roles list' failed in $main"
  why="$(jaira json get server.refused --default "this jaira knows no \"server\" setting: run 'jaira self upgrade'" <<<"$cfg")"
  [ -z "$why" ] || refuse "not allowed: $why"
  w="$(jaira json get server.machine <<<"$cfg")"
  [ "$w" = "$machine" ] || refuse "not allowed: \"server\" in settings.json names the machine '$w', not '$machine'"
  clone="$(jaira json get server.clone <<<"$cfg")"; there="$clone"; want="$branch"; max="$(jaira json get server.max_workers <<<"$cfg")"

  # Its worker there may still run, and the record is the only way to it.
  if read_record "$ticket"; then
    [ "$machine|$clone|$branch" = "$1|$there|$want" ] \
      || refuse "$ticket was started on $machine already, in $clone on $branch: go on there, or clear that away and remove $rec"
    started=1
  fi
  machine="$1"; clone="$there"; branch="$want"
  # Work on the ticket that only this machine has. A worktree here of one that
  # was started there is the copy bring_here made for the person.
  w="$(git -C "$root" worktree list --porcelain | awk -v b="branch refs/heads/$branch" '/^worktree /{w=substr($0,10)} $0==b{print w}')"
  [ -z "$w" ] || [ -n "$started" ] || refuse "$ticket is worked on here: $w has $branch checked out"
  if r="$(git -C "$root" rev-parse -q --verify "refs/heads/$branch")" \
    && [ -z "$(git -C "$root" for-each-ref --contains "$r" refs/remotes)" ]; then
    refuse "$branch has commits here that no remote holds: push it first"
  fi
  # Under whatever branch or none: by the commits that name the ticket, as
  # jaira counts them (namesTicket in core/gitrepo) - anywhere in the message,
  # in any case, handle or full id, but not inside a longer word - and by the
  # tabs spawn.sh recorded here for it. A chat works nothing.
  r="$(git -C "$root" log -1 --format='%h %s' -i -E --grep="(^|[^0-9A-Za-z])([0-9A-Za-z]{20})?$ticket([^0-9A-Za-z]|\$)" --branches \
    $(git -C "$root" worktree list --porcelain | sed -n '/^HEAD 0*$/d; s/^HEAD //p') --not --remotes)"
  [ -z "$r" ] || refuse "$ticket has commits here that no remote holds ($r): push their branch first"
  for r in "${records%/server}"/panes/*; do
    [ -z "$started" ] && [ -f "$r" ] && [ "$(handle "$(field ticket "$r")")" = "$ticket" ] || continue
    case "$(field lane "$r")" in explain|discuss|pr) continue ;; esac
    w="$(field worktree "$r")"
    [ ! -d "$w" ] || refuse "$ticket is worked on here, in $w: finish it there, or close its tab and remove $r"
  done
  for r in $(git -C "$root" remote); do urls="$urls${urls:+|}$(url_id "$(git -C "$root" remote get-url "$r")")"; done
  for r in user.name user.email merge.jaira.name merge.jaira.driver jaira.forge; do
    ! w="$(git -C "$root" config "$r" 2>/dev/null)" || conf="$conf$r=$w"$'\n'
  done
  # The space of the Herdr App this runs in, off its own hc, not the machine's.
  if [ -n "${HC_TERMINAL_ID:-}" ] && hc="$(command -v "${HC_BIN:-hc}" 2>/dev/null)"; then
    space="$( (hcx 15 get "$HC_TERMINAL_ID" --json </dev/null 2>/dev/null || true) | grep -o '"herdr.space":"[^"]*"' | cut -d'"' -f4 || true)"
  fi
  [ -n "$space" ] || echo "$ticket on $machine: not started from a Herdr App tab, so the app will not show its tab: hc attach" >&2
  find_hc "$machine" || refuse "$why"

  # Written before the machine is asked: when its answer is lost, a worker may
  # run there, and only a record brings watch and reap.sh back to it.
  mkdir -p "$records"
  [ -f "$records/$ticket" ] || made=1
  record() { printf 'ticket=%s\nmachine=%s\nclone=%s\nbranch=%s\n' "$ticket" "$machine" "$clone" "$branch" >"$records/$ticket"; }
  record
  remote "$machine" 585 there_start "$clone" "$ticket" "$slug" "$branch" "$max" "$urls" "$conf" "$space" "$mode" || rc=$?
  sed -n 's/^note //p' <<<"$said" | sed "s/^/$ticket on $machine: /" >&2
  # Again: a reap.sh that ran meanwhile found no tab there yet and took the
  # record away. The two ends below that leave nothing there drop it.
  record
  addr="$(sed -n 's/^ok //p' <<<"$said")"
  if [ -n "$addr" ]; then echo "$machine/$addr"; return 0; fi
  addr="$(sed -n 's/^runs //p' <<<"$said")"
  [ -z "$addr" ] || refuse "$ticket has its worker on $machine already, in $machine/$addr: write to it with server.sh answer"
  why="$(sed -n 's/^refused //p' <<<"$said")"
  if [ -n "$why" ]; then
    # Only its own: a start of the same ticket beside this one has the tab.
    [ -z "$made" ] || rm -f "$records/$ticket"
    refuse "$machine: $why"
  fi
  why="$(sed -n 's/^failed //p' <<<"$said")"
  if grep -qx clean <<<"$said"; then
    [ -z "$made" ] || rm -f "$records/$ticket"
    die "$machine: ${why:-the start was cut off}; what it had made there is removed again"
  fi
  left="$(sed -n 's/^left //p' <<<"$said")"
  [ -z "$left" ] || die "$machine: ${why:-the start was cut off}; still there, look at it: $left"
  # Nothing reached the machine: its own hc said so before any line of ours.
  die "$machine gave no answer to the end (${err:-exit $rc}): whether a worker runs there is not known. The same command again is safe, it starts no second one"
}

# Puts the ticket's own file in the worktree $1 back to what is committed there.
# A give-back wrote it, the worker commits the same file, and git merges over
# no changed file. Only when that file is all that git's message $2 names as in
# the way, and nothing is lost: the worktree holds no other change, and the
# ticket's ref holds this very state of the file.
reset_ticket() {
  local id f rest
  id="$(jaira json get id <<<"$shown")" || return 1
  f="$(cd "$1" && ls ".jaira/tickets/$id"*.md 2>/dev/null)" && [ -f "$1/$f" ] || return 1
  [ "$(sed -n $'s/^\t//p' <<<"$2")" = "$f" ] || return 1
  rest="$("$here/uncommitted.sh" "$1")" && [ -z "$rest" ] || return 1
  grep -q "^$(git -C "$1" hash-object "$f") " <<<"$(git -C "$1" rev-list --objects "refs/jaira/tickets/$id" 2>/dev/null)" || return 1
  git -C "$1" reset -q -- "$f"
  git -C "$1" checkout -q -- "$f" 2>/dev/null || rm -f "$1/$f"
}

# The pushed branch of a ticket that waits for a person, in the worktree here
# spawn.sh would have made, or brought up to date there: accepting it, its pull
# request and reap.sh go by that worktree. The record names a tab that never
# was, which reap.sh reads as closed. No .jaira/worktree-setup: nobody works
# here. Fails with 2 when origin gave nothing, and what is here stays as it is.
bring_here() {
  local wt e
  wt="$(git -C "$main" worktree list --porcelain | awk -v b="branch refs/heads/$branch" '/^worktree /{w=substr($0,10)} $0==b{print w}')"
  if [ -n "$wt" ]; then
    e="$(git -C "$wt" fetch -q origin "$branch" 2>&1)" || { why="$wt: $(tr -s '\n\t' ' ' <<<"$e")"; return 2; }
    if ! e="$(LC_ALL=C git -C "$wt" merge -q --ff-only FETCH_HEAD 2>&1)"; then
      if reset_ticket "$wt" "$e"; then
        e="$(git -C "$wt" merge -q --ff-only FETCH_HEAD 2>&1)" && e="" || true
        jaira -C "$wt" pull "$ticket" >/dev/null 2>&1 || true
      fi
      [ -z "$e" ] || { why="$wt: $(tr -s '\n\t' ' ' <<<"$e")"; return 1; }
    fi
  else
    wt="$(cd "$main/.." && pwd)/.worktrees/$(basename "$main")-${branch##*/}"
    e="$(git -C "$main" fetch -q origin "$branch:$branch" 2>&1)" || { why="$(tr -s '\n\t' ' ' <<<"$e")"; return 2; }
    e="$(git -C "$main" worktree add "$wt" "$branch" 2>&1)" \
      || { why="$(tr -s '\n\t' ' ' <<<"$e")"; return 1; }
  fi
  mkdir -p "${records%/server}/panes"
  printf 'pane=server-%s\nticket=%s\nlane=worker\nworktree=%s\n' "$ticket" "$ticket" "$wt" >"${records%/server}/panes/server-$ticket"
}

# Prints what is new about a ticket and remembers it, or fails.
look() {
  local shown rc=0 lane="" kind="" q line="" seen said_before known tab tabst why late="" off="" b=0
  read_record "$1" || { echo "$(handle "$1"): no longer on a machine"; return 0; }
  shown="$(jaira -C "$main" show "$ticket" --json 2>/dev/null)" || rc=$?
  if [ "$rc" = 0 ] && [ "$(jaira json get behind-ref --default false <<<"$shown")" = true ]; then
    # A file of the ticket here hides its ref, which is what the worker writes.
    jaira -C "$main" pull "$ticket" >/dev/null 2>&1 || true
    shown="$(jaira -C "$main" show "$ticket" --json 2>/dev/null)" || rc=$?
  fi
  if [ "$rc" = 5 ]; then line="$ticket is off the board"
  elif [ "$rc" != 0 ]; then return 1
  else
    q="$(jaira json get question --default "" <<<"$shown")"
    lane="$(jaira json get status --default "" <<<"$shown")"
    kind="$("$here/person-lane.sh" "$main" "$(jaira json get board --default "" <<<"$shown")" "$lane")" || return 1
    if [ -n "$q" ]; then line="needs you: $ticket asks: $q (options: jaira show $ticket; then: server.sh answer $ticket \"<answer>\")"
    elif [ -n "$kind" ]; then line="$ticket is in $lane"
    fi
  fi
  seen="$records-seen/$ticket"; said_before="$(cat "$seen" 2>/dev/null || true)"
  # The machine is asked now and then, and when the ticket reaches a person.
  # One that does not answer says nothing about the worker: git carries the
  # ticket either way, and what was said before still stands.
  known=""; case "$said_before" in "$line"*) known=1 ;; esac
  if [ "$2" = 1 ] || { [ -n "$kind" ] && [ -z "$known" ]; }; then
    said=""
    if find_hc "$machine" && remote "$machine" 30 there_state "$clone" "$ticket" "$branch"; then
      read -r tab tabst <<<"$(sed -n 's/^tab //p' <<<"$said")"
      if [ -n "$kind" ]; then
        ! grep -qx unpushed <<<"$said" || late="; $branch is not pushed: its worker has to push it before anybody accepts"
      # Stopped on purpose ('halt:' on the ticket): only a dialog is news.
      elif [ -z "$line" ] && [ "$tabst" != blocked ] && [ "$(jaira -C "$main" worker stands "$ticket" --halted 2>/dev/null)" = halt ]; then :
      elif [ -z "$line" ] && [ "$tab" = none ]; then line="$ticket: its tab on $machine is gone while it is in $lane; start it again with spawn.sh --on $machine"
      elif [ -z "$line" ] && [ "$tabst" = - ]; then line="$ticket: claude has ended in its tab $machine/$tab while it is in $lane; close that tab (hc kill, hc rm) and start it again with spawn.sh --on $machine"
      elif [ -z "$line" ] && [ "$tabst" = blocked ]; then line="needs you: $ticket waits at a dialog in $machine/$tab, which only a person answers"
      elif [ -z "$line" ] && grep -qx idle <<<"$said"; then line="$ticket: its worker in $machine/$tab stands still while it is in $lane"
      fi
    elif [ "$kind$q" = person ]; then
      case "$said_before" in "$line"*" is not pushed: "*) bring_here || true; return 1 ;; esac
      off="; $machine does not answer, so it may hold commits that are not pushed"
    elif [ -n "$known" ]; then return 1
    fi
    # The branch comes from origin, whether the machine answers or not.
    if [ "$kind$q" = person ] && ! grep -qx unpushed <<<"$said"; then
      bring_here || b=$?
      [ "$b" != 2 ] || [ -z "$known" ] || return 1
      [ "$b" = 0 ] || late="; $branch could not be brought here, so it cannot be accepted yet: $why"
    fi
    line="$line$late"
  elif [ -n "$known" ]; then
    # Back at work: a next question or signoff is news, the same words or not.
    # What was said about the tab holds until the tab is looked at again.
    case "$line|$said_before" in "|$ticket is in "*|"|needs you: $ticket asks: "*) rm -f "$seen" ;; esac
    return 1
  fi
  if [ -z "$line" ]; then rm -f "$seen"; return 1; fi
  [ "$said_before" != "$line" ] || return 1
  mkdir -p "$records-seen"
  printf '%s\n' "$line" >"$seen"
  echo "$line$off"
}

cmd_watch() {
  local every="${JAIRA_WATCH_EVERY:-15}" n=0 t news deep list
  case "$every" in ''|*[!0-9]*) echo "server.sh: JAIRA_WATCH_EVERY must be seconds" >&2; exit 2 ;; esac
  case "$every" in *[1-9]*) ;; *) every=1 ;; esac # never a loop without a pause
  here_repo "$at"
  for t in "$@"; do read_record "$t" || die "$(handle "$t") was not started on a machine from here"; done
  while :; do
    jaira -C "$main" fetch --quiet >/dev/null 2>&1 || true
    if [ $# -gt 0 ]; then list="$*"; else list="$(ls "$records" 2>/dev/null || true)"; fi
    [ -n "$list" ] || { echo "no worker of this repository runs on a machine"; return 0; }
    deep=0; [ $((n % 20)) != 0 ] || deep=1
    news=""
    for t in $list; do if look "$t" "$deep"; then news=1; fi; done
    [ -z "$news" ] || return 0
    n=$((n + 1)); sleep "$every"
  done
}

# Sets tab and tabst for the ticket whose record was read, or stops: the
# machine does not answer, or only a person can go on in that tab.
ask_there() {
  local why
  find_hc "$machine" || die "$why"
  remote "$machine" 30 there_state "$clone" "$ticket" "$branch" || die "$machine does not answer (${err:-no message}): nothing noted, nothing sent"
  read -r tab tabst <<<"$(sed -n 's/^tab //p' <<<"$said")"
  [ "$tabst" != blocked ] || die "$machine/$tab waits at a dialog, which only a person answers: nothing noted, nothing sent"
}
send_there() { err="$(hcx 90 send --json "$machine/$tab" -- "$1" </dev/null 2>&1 >/dev/null)" || { err="$(tail -1 <<<"$err" | tr -d '\r')"; return 1; }; }

cmd_answer() {
  [ $# -eq 2 ] && [ -n "$2" ] || { usage >&2; exit 2; }
  local tab tabst text="$2"
  here_repo "$at"
  read_record "$1" || die "$(handle "$1") was not started on a machine from here"
  ask_there
  [ "$tab" != none ] || die "$ticket has no tab on $machine any more: jaira note the answer, clear the question and start it again with spawn.sh --on $machine"
  # Claude gone, the tab's shell would run the text as a command.
  [ "$tabst" != - ] || die "claude does not run in $machine/$tab any more: nothing noted, nothing sent. Close it (hc kill, hc rm) and start $ticket again with spawn.sh --on $machine"
  # On the ticket before it is sent: the worker checks it there. Run again
  # after a send that failed, it stands there twice, which misleads nobody.
  jaira -C "$main" note "$ticket" "answer: $text" >/dev/null || die "jaira note failed: nothing sent"
  send_there "answer $ticket: $text" || die "noted on $ticket, but not delivered to $machine/$tab ($err): run this again"
  jaira -C "$main" set "$ticket" question= >/dev/null || die "delivered, but the question could not be cleared: jaira set $ticket question="
  rm -f "$records-seen/$ticket"
  echo "answered $ticket in $machine/$tab"
}

cmd_tell() {
  local how="" tab tabst
  case "${1:-}" in --check|--start) how="$1"; shift ;; esac
  [ $# -eq 2 ] || { [ $# -eq 1 ] && [ "$how" = --check ]; } || { usage >&2; exit 2; }
  here_repo "$at"
  read_record "$1" || die "$(handle "$1") was not started on a machine from here"
  ask_there
  if [ "$tab" != none ] && [ "$tabst" != - ]; then
    if [ "$how" = --check ]; then echo "$machine"; return 0; fi
    send_there "$2" || die "not delivered to $machine/$tab ($err)"
    rm -f "$records-seen/$ticket"
    echo "old $machine/$tab"; return 0
  fi
  [ -n "$how" ] || refuse "no worker runs on $machine for $ticket any more: start it again with spawn.sh --on $machine"
  if [ "$how" = --check ]; then
    (mode=dry; JAIRA_BRANCH_PREFIX="${branch%/*}" cmd_start "$machine" "${branch##*/}" "$ticket" "$main" >/dev/null) || exit 1
    echo "$machine"; return 0
  fi
  rm -f "$records-seen/$ticket"
  # Refused or failed, a worker may run there all the same: never 3.
  tab="$(mode=replace; JAIRA_BRANCH_PREFIX="${branch%/*}" cmd_start "$machine" "${branch##*/}" "$ticket" "$main")" || exit 1
  echo "new $tab"
}

cmd_reap() {
  local dry="" f places why t mark open
  mark="$(mktemp)"
  if [ "${1:-}" = --dry-run ]; then dry=1; shift; fi
  here_repo "${1:-$PWD}"
  places="$(for f in "$records"/*; do [ ! -f "$f" ] || printf '%s\t%s\n' "$(field machine "$f")" "$(field clone "$f")"; done | sort -u)"
  while IFS=$'\t' read -r machine clone; do
    [ -n "$machine" ] || continue
    if ! find_hc "$machine"; then echo "kept on $machine: $why; its tabs, worktrees and branches stay"; continue; fi
    # A short call first: one that waits for a machine that is off would hold
    # up everything after it.
    if ! hcx 20 exec --on "$machine" --timeout 15 -- true </dev/null >/dev/null 2>&1; then
      echo "kept on $machine: it does not answer; its tabs, worktrees and branches stay"; continue
    fi
    touch "$mark"
    if ! remote "$machine" 585 there_reap "$clone" "$dry" || ! grep -qx "done" <<<"$said"; then
      echo "kept on $machine: clearing away there did not finish: $(sed -n 's/^out //p' <<<"$said" | tail -1)${err:+ $err}"; continue
    fi
    sed -n "s#^out #$machine: #p" <<<"$said"
    [ -z "$dry" ] || continue
    open="$(sed -n 's/^open //p' <<<"$said" | while read -r t; do handle "$t"; echo; done)"
    for f in "$records"/*; do
      [ "$(field machine "$f")" = "$machine" ] && [ "$(field clone "$f")" = "$clone" ] || continue
      t="${f##*/}"
      # A start that finished meanwhile wrote it anew.
      [ "$mark" -nt "$f" ] || continue
      # No tab of it is on record there any more: it is cleared away.
      grep -qx "$t" <<<"$open" || rm -f "$f" "$records-seen/$t"
    done
  done <<<"$places"
  rm -f "$mark"
}

said=""; err=""; at=""; mode=""
cmd="${1:-}"; [ $# -eq 0 ] || shift
case "$cmd" in
  watch|answer|tell) if [ "${1:-}" = --root ]; then at="${2:?--root needs a directory}"; shift 2; fi ;;
esac
case "$cmd" in
  start|watch|answer|tell|reap) "cmd_$cmd" "$@" ;;
  -h|--help) usage ;;
  *) usage >&2; exit 2 ;;
esac
