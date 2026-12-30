#!/usr/bin/env bash
# Worktree + Herdr pane (or a background session) + claude + role prompt for one jaira lane.
# Usage: spawn.sh [--also <ticket-id>]... [--on <machine>] [--starter auto|herdr|claude-bg] [--no-worktree] [--branch <name>] [--parent <session> | --no-parent] [--copy <path>] [--back <lane>] [--force] <slug> <ticket-id> <lane> [repo-root]
# Prints the pane id on stdout; everything else goes to stderr.
set -euo pipefail

usage() {
  cat <<'USAGE'
spawn.sh [--also <ticket-id>]... [--no-worktree] [--branch <name>] [--parent <session> | --no-parent] [--copy <path>] [--force] <slug> <ticket-id> <lane> [repo-root]
spawn.sh --on <machine> <slug> <ticket-id> worker [repo-root]

  --also <id>     Only with the lane <worker>: the same worker carries this
                  ticket as well, in the same worktree and branch, named after
                  <ticket-id>. Once per further ticket. They are put into one
                  shipment ('jaira ship').
  --on <machine>  Start the ticket's worker on another machine, one the person
                  allowed in "server" of ~/.jaira/settings.json: worktree,
                  branch and tab are made there, by the spawn.sh installed
                  there, and the ticket is what the two sides talk over. Only
                  with the lane <worker> and without the other flags. Prints
                  <machine>/<terminal>. See server.sh --help beside this file.
  --starter <s>   Who runs the agent. herdr: a tab. claude-bg: a background
                  session of Claude Code ('claude --bg'), for a machine
                  without Herdr; its id is printed as bg-<id>, and 'claude
                  attach <id>' opens it. auto, the default: herdr inside a
                  Herdr, else claude-bg. JAIRA_STARTER does the same. Only the
                  start differs; worktree, limit, model, parent and record are
                  the same. <explain>, <discuss> and <pr> need a tab. claude
                  refuses to start in a folder nobody has trusted: a person
                  runs claude there once and answers.
  --no-worktree   Start the worker in the repository directory itself: no
                  worktree, no branch of its own. For a one-lane job that
                  belongs on the branch already checked out. Two workers then
                  share one directory, so run only one writing worker at a
                  time; a read-only one — the critique that runs beside the
                  work in conversational mode — is the exception, because
                  nothing it does can collide. The slug is still required but
                  unused: it names a worktree, and there is none.
                  JAIRA_NO_WORKTREE=1 in the environment does the same.
  --branch <b>    The new worktree checks out the branch <b>, which must
                  exist, instead of <prefix>/<slug>: the ticket's work rides
                  on a branch of another name (the cockpit's Give back finds
                  it by the commits that name the ticket). Without it, a
                  <prefix>/<slug> that already exists — its worktree removed,
                  the branch left — is checked out again rather than refused
                  by git. A worktree already standing at the slug's place on
                  another branch stops the spawn before a tab is made.
  --parent <s>    Only with the lane <dispatch>, <worker>, <pr> or <discuss>:
                  the session of whoever starts it (a name, as ListAgents
                  shows it, or a uds: address). A dispatcher, worker or pr
                  role hands its questions and its report there instead of
                  asking the person in its own tab; a discuss chat sends it
                  the decision. Without it, <dispatch> and <worker> get the
                  session this script runs in. A name is passed on as its
                  uds: address, and one that names no running session stops
                  the spawn before a tab is made. The word 'ticket', only
                  with <worker>, stands for a parent no socket reaches, on
                  another machine: the worker puts its questions and its
                  report on the ticket. Its request then goes onto claude's
                  command line, so it is still there after a person has
                  answered 'Trust this folder?' in the tab, and such a dialog
                  is said on stderr instead of failing the spawn.
  --no-parent     No parent at all, not even this session: the dispatcher or
                  worker asks in its own tab. The cockpit passes it when its
                  own session has no messaging socket to hand on, and Give
                  back only where neither the ticket's parent session nor its
                  own listens. With a parent, the line typed into the tab
                  says that every question goes there by SendMessage.
  --copy <path>   Only with the lane <explain> or <discuss>: the ticket file
                  the cockpit pulled into the main checkout for this chat,
                  because the ticket was only on its ref there. The chat
                  removes it itself as its very last step, after its last
                  jaira write: only the chat knows when that is, and a copy
                  left there hides the ticket's ref.
  --back <lane>   Only with the lane <discuss>: the lane a decision that the
                  work goes on moves the ticket back to - the lane the work is
                  done in on the ticket's board, which the cockpit works out as
                  for Give back. Without it, in-progress.
  --force         Start although this machine has no room (below).
  --check         Start nothing and make nothing: exit 0 where a start would
                  go ahead, else refuse as the start would. For whoever ends an
                  agent before starting the next.
  -h, --help      This text.

"max-workers" in ~/.jaira/settings.json is how many tickets may have an agent
open on this machine at once, over all repositories; without it there is no
limit. At the limit nothing is made: exit 3, and stderr says who holds the
places. A place belongs to a ticket: the lane agents of one whose worker is
open need none of their own, and <explain>, <discuss> and <pr> never need one.
It is free again once the ticket is done, or its tabs are closed or claude in
them has ended.
Tabs opened before the limit was set count too, in every repository a worker was
started in since this jaira came.

While less than an eighth of this machine's memory is free ('jaira queue' says
how much) no agent starts either, with or without that limit and even for a
ticket that holds a place: exit 3 as well, nothing made. <explain>, <discuss>
and <pr>, which a person opens, start all the same.

Less than 1 GB free where Claude Code keeps its session folders (/tmp, or
CLAUDE_CODE_TMPDIR) is said in one line on stderr when a <worker> or
<dispatch> starts; the start goes on.

Exit codes: 0 started, 1 failed, 2 usage or a setting that cannot be read,
3 no room, nothing was made.

Five lane names are special. <dispatch> starts the dispatcher itself in the tab
(/jaira-dispatcher <ticket-id>) instead of one lane's worker; <worker> starts
the worker that carries the whole ticket itself (/jaira-worker <ticket-id>),
which is what a teamlead passes unless settings.json says "dispatch": "lanes".
<explain> and <discuss> open a chat for a person about the ticket — the review
finding explained, or the ticket's open question talked through — and are what
the jaira-cockpit mod's buttons start, with --no-worktree. They start claude on
the board's .jaira/chat-model, else "chat-model" in ~/.jaira/settings.json, else
the account's default — and get the part of the ticket they need in their
prompt. <pr> starts /jaira-role-pr <ticket-id> --by-person: the cockpit's Accept
starts it when a person accepted a ticket whose branch has no pull request yet,
and nothing else may.
Every other lane name starts /jaira-role-lane <ticket-id> <lane>. Each agent
starts on the model and effort the project's .jaira/models gives it, else
"models" in ~/.jaira/settings.json, else the account's default: the dispatcher
and worker on the worker model, a lane on its tier's.

A new worktree is set up by the repository's own .jaira/worktree-setup when it
is there and executable, called as
  .jaira/worktree-setup <worktree> <slug> <port-offset 1-40> <repo-root>
and spawn.sh then writes nothing into the worktree itself. The port offset is
one no other worktree of the repository holds (0 is the main directory's); a
worktree keeps it as long as it stands, and with all 40 taken the spawn stops
before anything is made. Without a setup, spawn.sh makes the worktree and
nothing else: no .env, no ports. worktree-setup.example beside this script is
what spawn.sh itself wrote up to jaira 0.6.1 — the .env copied, four port lines
appended — ready to copy into .jaira/worktree-setup. A setup that fails, or is
there but not executable, stops the spawn before a tab opens.
Its counterpart is .jaira/worktree-teardown, which reap.sh calls with the same
four arguments — spawn.sh writes them down in the worktree's git directory,
as jaira-setup — before it removes the worktree, once the ticket's pull request
is merged — whatever the setup started (a container stack, its ports and
volumes) is taken down there. See reap.sh --help.

Environment: JAIRA_BRANCH_PREFIX (default feat), JAIRA_NO_WORKTREE, HC_TERMINAL_ID and
HC_BIN (Herdr App, through herdr-hc.sh),
HERDR_BIN_PATH, HERDR_WORKSPACE_ID.
JAIRA_SPAWN_PAUSE: seconds for both waits while claude starts in the tab — between
two looks at the tab (up to 20 of them) and before the Enter that sends the
prompt. Unset or empty, they are 2 and 1, which a real terminal needs; the
tests set 0, because their Herdr stub answers at once.
USAGE
}

# Flags before the positionals, and -- ends them: a slug is free text and could
# one day start with a dash.
no_worktree="${JAIRA_NO_WORKTREE:-}"
parent=""
no_parent=""
want_branch=""
machine=""
others=""
copy=""
back="in-progress"
force=""
check=""
also=()
starter="${JAIRA_STARTER:-auto}"
while [ $# -gt 0 ]; do
  case "$1" in --on|--|-h|--help) ;; -*) others="$others $1" ;; esac
  case "$1" in
    --on)          machine="${2:?--on needs a machine name}"; shift 2 ;;
    --starter)     starter="${2:?--starter needs auto, herdr or claude-bg}"; shift 2 ;;
    --also)        also+=("${2:?--also needs a ticket id}"); shift 2 ;;
    --no-worktree) no_worktree=1; shift ;;
    --branch)      want_branch="${2:?--branch needs a branch name}"; shift 2 ;;
    --parent)      parent="${2:?--parent needs a session name}"; no_parent=""; shift 2 ;;
    --no-parent)   parent=""; no_parent=1; shift ;;
    --copy)        copy="${2:?--copy needs a path}"; shift 2 ;;
    --back)        back="${2:?--back needs a lane}"; shift 2 ;;
    --force)       force=1; shift ;;
    --check)       check=1; shift ;;
    -h|--help)     usage; exit 0 ;;
    --)            shift; break ;;
    -*)            echo "unknown flag: $1" >&2; usage >&2; exit 2 ;;
    *)             break ;;
  esac
done

case "$starter" in auto|herdr|claude-bg) ;; *) echo "--starter $starter: auto, herdr or claude-bg" >&2; exit 2 ;; esac

slug="${1:?slug}"; ticket="${2:?ticket id}"; lane="${3:?lane}"
root="${4:-$PWD}"
# In the shell's own spelling, as the worktree beside it is: under Git Bash a
# root handed in as C:\... would otherwise reach .jaira/worktree-setup next to
# a /c/... worktree. Where root already is an absolute path, nothing changes.
root="$(cd "$root" && pwd)" || { echo "no such directory: ${4:-$PWD}" >&2; exit 1; }
if [ -n "$machine" ]; then
  [ "$lane" = worker ] && [ -z "$others" ] || {
    echo "--on starts whole tickets only: spawn.sh --on $machine $slug $ticket worker, with no other flag" >&2
    exit 2
  }
  exec "$(cd "$(dirname "$0")" && pwd)/server.sh" start "$machine" "$slug" "$ticket" "$root"
fi
if [ ${#also[@]} -gt 0 ] && [ "$lane" != worker ]; then
  echo "--also goes with the lane worker only" >&2; exit 2
fi
if [ "$parent" = ticket ] && [ "$lane" != worker ]; then
  echo "--parent ticket goes with the lane worker only" >&2; exit 2
fi
# Several tickets need a claim and a check each, and one shipment: that is
# 'jaira worker start', which comes back here with JAIRA_SPAWN_FROM_BINARY.
if [ ${#also[@]} -gt 0 ] && [ -z "${JAIRA_SPAWN_FROM_BINARY:-}" ]; then
  [ -z "$copy" ] && [ -z "$check" ] || { echo "--also does not go with --copy or --check" >&2; exit 2; }
  flags=(--starter "$starter")
  [ -z "$want_branch" ] || flags+=(--branch "$want_branch")
  [ -z "$parent" ] || flags+=(--parent "$parent")
  [ -z "$no_parent" ] || flags+=(--no-parent)
  [ -z "$no_worktree" ] || flags+=(--no-worktree)
  [ -z "$force" ] || flags+=(--force)
  errors="$(mktemp)"; rc=0
  said="$(jaira -C "$root" worker start --json "${flags[@]}" -- "$ticket" "${also[@]}" </dev/null 2>"$errors")" || rc=$?
  cat "$errors" >&2
  # 3 is this script's "no room"; jaira says 3 to every refusal.
  [ "$rc" != 3 ] || grep -q 'no room:' "$errors" || rc=1
  rm -f "$errors"
  [ "$rc" = 0 ] || exit "$rc"
  jaira json get worker <<<"$said"
  exit 0
fi

# 3 is the one code that says "no room, nothing was made", and run-lane.sh
# acts on it: any other command that ends this script with a 3 leaves as 1.
# The place is given back here when no tab came of it; one with a tab is
# judged by that tab from now on, not by this process.
no_room=""
place=""
lifting=""
on_exit() {
  local rc=$?
  if [ -n "$place" ] && [ -f "$place" ]; then
    if grep -q '^pane=.' "$place"; then
      sed 's/^pid=.*/pid=/' "$place" >"$place.new" && mv -f "$place.new" "$place" || true
    else
      rm -f "$place"
    fi
  fi
  [ "$rc" != 3 ] || [ -n "$no_room" ] || rc=1
  # The stop was the old agent's: the new one's dialog or standstill is told.
  if [ "$rc" = 0 ]; then
    for t in $lifting; do
      [ "$(jaira -C "$wt" worker stands "$t" --halted 2>/dev/null)" != halt ] \
        || jaira -C "$wt" note "$t" "resume: a new $lane was started" >/dev/null 2>&1 || true
    done
  fi
  exit "$rc"
}
trap on_exit EXIT

herdr="${HERDR_BIN_PATH:-herdr}"
# Herdr App (herdr-core) sets no HERDR_ENV and has no herdr binary: its hc runs
# the same calls through herdr-hc.sh beside this file. HC_TERMINAL_ID is what
# the app exports into every terminal it starts.
if [ "${HERDR_ENV:-}" != 1 ] && [ -n "${HC_TERMINAL_ID:-}" ] \
  && command -v "${HC_BIN:-hc}" >/dev/null 2>&1; then
  herdr="$(cd "$(dirname "$0")" && pwd)/herdr-hc.sh"
fi
# HERDR_ENV is never set here for Herdr App: WSLENV exports it, empty, into
# every WSL shell, so an assignment would reach the scripts this one starts and
# send them to a herdr binary that is not there.
if [ "$starter" = auto ]; then
  if [ "${HERDR_ENV:-}" = 1 ] || [ "${herdr##*/}" = herdr-hc.sh ]; then starter=herdr; else starter=claude-bg; fi
  # Called by a background worker, for its review: the terminal variables it
  # has are those of the terminal Claude Code's service was started from, not
  # its own. What it starts runs as it does.
  if common="$(git -C "$root" rev-parse --git-common-dir 2>/dev/null)" && [ -n "${CLAUDE_CODE_SESSION_ID:-}" ] \
    && [ -f "$(cd "$root" && cd "$common" && pwd)/jaira/panes/bg-$(printf '%.8s' "$CLAUDE_CODE_SESSION_ID")" ]; then
    starter=claude-bg
  fi
  # A chat for a person, and what the cockpit's Accept opens, are tabs.
  case "$lane" in explain|discuss|pr) starter=herdr ;; esac
fi
if [ "$starter" = claude-bg ]; then
  case "$lane" in explain|discuss|pr) echo "<$lane> needs a Herdr tab, a background session has none" >&2; exit 2 ;; esac
  command -v claude >/dev/null 2>&1 || { echo "not inside a Herdr pane, and no claude on PATH to start in the background" >&2; exit 1; }
  herdr="$(cd "$(dirname "$0")" && pwd)/claude-bg.sh"
else
  [ "${HERDR_ENV:-}" = 1 ] || [ "${herdr##*/}" = herdr-hc.sh ] \
    || { echo "not inside a Herdr pane" >&2; exit 1; }
fi
# How the files that name a tab say which Herdr has it.
herdr_name="$herdr"
case "${herdr##*/}" in herdr-hc.sh) herdr_name=hc ;; claude-bg.sh) herdr_name=claude-bg ;; esac
# Who has a tab whose record, from an older spawn.sh, does not say.
old_herdr="$herdr_name"; [ "$old_herdr" != claude-bg ] || old_herdr=herdr

# Every JSON below is read with 'jaira json get', so a jaira from before it —
# the roles reinstalled, the binary not — would fail right after 'tab create'
# and leave an empty tab standing (#79). Ask first, before a worktree or a tab
# is made.
if ! jaira json get ok --default ok <<<'{}' >/dev/null 2>&1; then
  echo "the jaira on PATH ($(command -v jaira || echo none)) has no 'jaira json get':" \
       "install the new jaira first, then run 'jaira roles install' again" >&2
  exit 1
fi

# The parent is an address, never a name. A session's name changes when it is
# restarted or compacted, and a worker started with the old one reports into
# the void — or, worse, to whichever peer it picks instead. The messaging
# socket belongs to the process and outlives a rename; Claude Code exports it
# into every command its session runs, so the caller is found without asking.
# A name given by hand is looked up in the registry Claude Code keeps of its
# running sessions, one <pid>.json each, and passed on as that session's
# socket. Checked here, before a tab exists: a parent found unreachable only
# later is a worker that has already done its work for nobody. -e and not -S:
# what a native Windows claude listens on need not look like a socket to Git
# Bash, and a check that fails there would stop every spawn the cockpit makes.
if [ -z "$parent" ] && [ -z "$no_parent" ] && { [ "$lane" = dispatch ] || [ "$lane" = worker ]; } \
  && [ -e "${CLAUDE_CODE_MESSAGING_SOCKET:-}" ]; then
  parent="uds:$CLAUDE_CODE_MESSAGING_SOCKET"
fi
case "$parent" in
  ""|ticket) ;;
  uds:*)
    [ -e "${parent#uds:}" ] || {
      echo "--parent $parent: no session listens there. Leave --parent out to" \
           "report to this session, or pass a name ListAgents shows" >&2
      exit 2
    } ;;
  *)
    sock=""
    for f in "${CLAUDE_CONFIG_DIR:-$HOME/.claude}"/sessions/*.json; do
      [ -f "$f" ] || continue
      [ "$(jaira json get name --default '' <"$f" 2>/dev/null)" = "$parent" ] || continue
      addr="$(jaira json get messagingSocketPath --default '' <"$f" 2>/dev/null)"
      if [ -e "$addr" ]; then sock="$addr"; break; fi
    done
    [ -n "$sock" ] || {
      echo "--parent $parent: no running session has that name. A name changes" \
           "when its session restarts or is compacted: leave --parent out to" \
           "report to this session, or pass the name ListAgents shows now" >&2
      exit 2
    }
    parent="uds:$sock" ;;
esac

# Beside the repository, never inside it: a worktree under the repo is a second
# copy of the sources on a different branch, and grep -r / find / ls -R walk
# straight into it. Derived, so no path is baked in for one machine.
# The --no-worktree branch is what usage() above describes. Why anybody wants
# it: for a one-lane job on the branch already checked out — a doc line, a
# note, a lane that only reads — a worktree costs a clone, a branch and a merge
# for nothing.
# A dispatcher runs in its ticket's worktree, and the root it passes is that
# worktree. Deriving from it again would nest a second one beside it, with a
# second copy of the ticket the dispatcher never reads.
if [ "$no_worktree" = 1 ] \
  || { [ "$(basename "$(dirname "$root")")" = .worktrees ] && [ "${root%-"$slug"}" != "$root" ]; }; then
  wt="$root"
else
  wt="$(cd "$root/.." && pwd)/.worktrees/$(basename "$root")-$slug"
fi

# A ticket whose worker runs on another machine has its worktree and its commits
# there: a second worker here would do the same work beside it.
if { [ "$lane" = worker ] || [ "$lane" = dispatch ]; } \
  && common="$(git -C "$root" rev-parse --git-common-dir 2>/dev/null)"; then
  # The record is named by the handle, the last six characters of a full id.
  rec="$(printf '%s' "$ticket" | tr '[:lower:]' '[:upper:]')"
  [ "${#rec}" != 26 ] || rec="${rec:20}"
  rec="$(cd "$root" && cd "$common" && pwd)/jaira/server/$rec"
  if [ -f "$rec" ]; then
    m="$(sed -n 's/^machine=//p' "$rec")"
    echo "$ticket is worked on $m, its worktree is there: start it there again with" \
         "spawn.sh --on $m, or write to its worker with server.sh answer. To go on here," \
         "push its branch there, close it there, and remove $rec" >&2
    exit 1
  fi
fi

# One spawn.sh per ticket and lane at a time. A second one started while the
# first still runs — a teamlead and the cockpit at once, a press repeated —
# would find the first one's worktree folder standing, take it for a finished
# worktree, and open a second tab beside the first (QTQW15, seen with CRASZS).
# The claim is flock -n on a file per ticket and lane, held through fd 8 for
# as long as this spawn.sh runs, as the offset lock below is held through fd
# 9: the kernel lets go of it when this shell exits or dies, so nothing is
# ever left to clean up, and no pid has to be trusted. Every command that
# could outlive this script gets 8>&-, or it would hold the claim on. Once
# the first is done a later spawn for the same ticket is a respawn, as
# before. Kept in the git common directory beside the pane records; a
# directory outside any repository has nowhere to keep it and takes none,
# and neither flock nor perl means no claim, said once.
if common="$(git -C "$root" rev-parse --git-common-dir 2>/dev/null)" \
  && common="$(cd "$root" && cd "$common" && pwd)"; then
  mkdir -p "$common/jaira/spawning"
  # Named by the handle, however the ticket was spelled, and one for <worker>
  # and <dispatch>: either carries the whole ticket. 'jaira worker start' takes
  # the same file, holds it over its look at what runs already and over this
  # script, and says so - claimName in the Go code of that command.
  claim="$(printf '%s' "$ticket" | tr '[:lower:]' '[:upper:]')"
  [ "${#claim}" != 26 ] || claim="${claim:20}"
  case "$lane" in dispatch) claim="$claim-WORKER" ;; *) claim="$claim-$(printf '%s' "$lane" | tr '[:lower:]' '[:upper:]')" ;; esac
  claim="$common/jaira/spawning/$(printf '%s' "$claim" | tr -c 'A-Za-z0-9_.-' '_')"
fi
# For this run only: an agent that inherited it would start its own unclaimed.
export -n JAIRA_SPAWN_FROM_BINARY
if [ -n "${claim:-}" ] && [ -z "${JAIRA_SPAWN_FROM_BINARY:-}" ]; then
  if ! { exec 8>>"$claim"; } 2>/dev/null; then
    echo "cannot open the claim $claim: is $common writable?" >&2
    exit 1
  fi
  rc=0
  if command -v flock >/dev/null 2>&1; then
    flock -n 8 || rc=$?
  elif command -v perl >/dev/null 2>&1; then
    perl -MFcntl=:flock -e 'open(my $f, ">>&=", 8) or exit 2; flock($f, LOCK_EX | LOCK_NB) or exit 1' || rc=$?
  else
    echo "neither flock nor perl here: a second spawn.sh for $ticket/$lane" \
         "started at the same moment is not stopped" >&2
  fi
  if [ "$rc" != 0 ]; then
    echo "another spawn.sh is starting $ticket/$lane right now: no second one" >&2
    exit 1
  fi
fi

# --branch names the branch the ticket's work rides on. A worktree standing at
# the slug's place on another branch would put the worker beside that work, on
# a branch without it: refused before anything is made. Asked of git, not of a
# path: a worktree in the middle of a rebase has no branch and is refused too.
if [ -n "$want_branch" ] && [ "$wt" != "$root" ] && [ -d "$wt" ]; then
  on_branch="$(git -C "$wt" symbolic-ref --short -q HEAD 2>/dev/null)" || on_branch=""
  if [ "$on_branch" != "$want_branch" ]; then
    echo "--branch $want_branch: $wt already stands on ${on_branch:-no branch}." \
         "Remove that worktree, or pass the slug of the one on $want_branch" >&2
    exit 1
  fi
fi

# The claim above keeps one clone from two workers of a ticket. This one does it
# for all clones on this computer, until this script ends and the record of its
# tab can be read: held in the same way, through fd 6. It waits, because what
# holds it may be a ticket of another repository with the same handle; whether
# one of this ticket runs by then 'jaira worker claim' says below.
one_per_computer() {
  local rc=0 f
  [ -n "${claim:-}" ] || return 0
  f="$dir/spawning/${claim##*/}"
  if ! { mkdir -p "$dir/spawning" && exec 6>>"$f"; } 2>/dev/null; then
    echo "cannot open the claim $f: is $dir writable?" >&2; exit 1
  fi
  if command -v flock >/dev/null 2>&1; then
    flock -w 120 6 || rc=$?
  elif command -v perl >/dev/null 2>&1; then
    perl -MFcntl=:flock -e 'alarm 120; open(my $f, ">>&=", 6) or exit 2; flock($f, LOCK_EX) or exit 1' || rc=$?
  fi
  [ "$rc" = 0 ] || { echo "$ticket is still being started in another clone on this computer: no second one" >&2; exit 1; }
}

# A place among the workers of this machine, where the person set a limit
# (usage above). Before anything is made. A jaira from before the setting
# answers nothing, which is no limit.
take_place() {
  local cfg max why dir repo f rc=0 self others n names="" p k h="" bin mute="" list said label agent unsure=""
  cfg="$(jaira -C "$root" roles list --json 2>/dev/null)" || {
    echo "'jaira roles list' failed in $root, so no worker limit is applied" >&2; cfg="{}"
  }
  why="$(jaira json get workers.refused --default "" <<<"$cfg")"
  [ -z "$why" ] || { echo "$why" >&2; exit 2; }
  max="$(jaira json get workers.max --default 0 <<<"$cfg")"
  dir="$(jaira json get workers.dir --default "" <<<"$cfg")"
  [ -n "$dir" ] || return 0
  repo="$(git -C "$root" worktree list --porcelain 2>/dev/null | sed -n '1s/^worktree //p')" || true
  repo="${repo:-$root}"
  # Written with or without a limit: where to look for the tabs that are open
  # already on the day one is set.
  { mkdir -p "$dir" && { grep -qxF "$repo" "$dir/repos" || printf '%s\n' "$repo" >>"$dir/repos"; }; } 2>/dev/null || true
  case "$lane" in worker|dispatch) [ -n "${JAIRA_SPAWN_FROM_BINARY:-}" ] || one_per_computer ;; esac
  [ "$max" -gt 0 ] || return 0
  # The handle, the last six characters of a full id.
  handle() {
    local id
    id="$(printf '%s' "$1" | tr '[:lower:]' '[:upper:]')"
    [ "${#id}" != 26 ] || id="${id:20}"
    printf '%s' "$id"
  }
  self="$(handle "$ticket")"

  # Counting and taking are one step, or two starts at once both find the last
  # place free. Held as the claim above, through fd 7, for this step only.
  mkdir -p "$dir"
  if ! { exec 7>>"$dir/lock"; } 2>/dev/null; then
    echo "cannot open the lock $dir/lock: is $dir writable?" >&2; exit 1
  fi
  if command -v flock >/dev/null 2>&1; then
    flock -w 120 7 || rc=$?
  elif command -v perl >/dev/null 2>&1; then
    perl -MFcntl=:flock -e 'alarm 120; open(my $f, ">>&=", 7) or exit 2; flock($f, LOCK_EX) or exit 1' || rc=$?
  else
    echo "neither flock nor perl here: two workers started at the same moment" \
         "may both take the last place" >&2
  fi
  [ "$rc" = 0 ] || { echo "could not take $dir/lock in two minutes: another spawn.sh hangs there" >&2; exit 1; }

  # Nothing for a file that is gone: reap.sh and other spawn.sh remove theirs
  # at any moment.
  field() { sed -n "s/^$1=//p" "$2" 2>/dev/null || true; }
  # A place for every tab spawn.sh wrote down for reap.sh, those from before the
  # limit among them. One that is closed by now goes again below.
  adopt() {
    local r g f t l c h
    got() { sed -n "s/^$1=//p" <<<"$c"; }
    while IFS= read -r r; do
      g="$(cd "$r" 2>/dev/null && cd "$(git rev-parse --git-common-dir 2>/dev/null)" && pwd)" || continue
      for f in "$g"/jaira/panes/*; do
        c="$(cat "$f" 2>/dev/null)" || continue
        t="$(got ticket)"; l="$(got lane)"; h="$(got herdr)"
        case "$l" in ""|explain|discuss|pr) continue ;; esac
        printf 'ticket=%s\nalso=%s\nrepo=%s\nworktree=%s\nsince=%s\nlabel=%s\nherdr=%s\npid=\npane=%s\n' \
          "$(handle "$t")" "$(got also)" "$r" "$(got worktree)" \
          "$(date -r "$f" +%Y-%m-%dT%H:%M 2>/dev/null || date +%Y-%m-%dT%H:%M)" \
          "$t/$l" "${h:-$old_herdr}" "$(got pane)" >"$dir/tab-$(handle "$t")-${f##*/}.place"
      done
    done <"$dir/repos"
  }
  # The tickets that hold a place, one line each, without this one.
  holders() {
    for f in "$dir"/*.place; do
      p="$(field ticket "$f")"
      [ -n "$p" ] || continue
      printf '%s in %s since %s\n' "$p" "$(field repo "$f")" "$(field since "$f")"
    done | sort | awk -v me="$self in $repo since " 'index($0, me) != 1 { k = $0; sub(/ since [^ ]*$/, "", k); if (!(k in seen)) { seen[k] = 1; print } }'
  }
  holds() {
    for f in "$dir"/*.place; do
      [ -f "$f" ] && [ "$(field ticket "$f")" = "$self" ] && [ "$(field repo "$f")" = "$repo" ] && return 0
    done
    return 1
  }
  ticket_done() {
    local w shown rc=0
    w="$(field worktree "$1")"; [ -d "$w" ] || w="$(field repo "$1")"
    shown="$(jaira -C "$w" show "${2:-$(field ticket "$1")}" --json 2>/dev/null 7>&- 6>&- 8>&-)" || rc=$?
    [ "$rc" != 5 ] || return 0
    [ "$rc" = 0 ] || return 1
    # A carried ticket that was rejected keeps its lane and is finished all the same.
    [ -z "${2:-}" ] || [ -z "$(jaira json get rejected.kind --default "" <<<"$shown")" ] || return 0
    [ "$("$(cd "$(dirname "$0")" && pwd)/person-lane.sh" "$w" "$(jaira json get board --default "" <<<"$shown")" \
      "$(jaira json get status --default "" <<<"$shown")" 7>&- 6>&- 8>&-)" = terminal ]
  }
  # A worker of several tickets holds its place until the last one is done.
  all_done() {
    local t
    ticket_done "$1" || return 1
    for t in $(field also "$1" | tr ',' ' '); do ticket_done "$1" "$t" || return 1; done
  }
  # What Herdr says about a pane or a tab, {} when it says there is none; fails
  # when it says nothing. Its not_found is read as in reap.sh.
  ask() {
    said="$("$bin" "$1" get "$2" 2>/dev/null 7>&- 6>&- 8>&-)" && return 0
    said="$("$bin" "$1" get "$2" 2>&1 7>&- 6>&- 8>&-)" && return 0
    case "$said" in *'"not_found"'*|*'"'"$1"'_not_found"'*) said="{}" ;; *) return 1 ;; esac
  }
  # An agent for a lane, started out of the ticket's own worktree, belongs to
  # the worker there, which may be older than the limit.
  own_lane() {
    [ "$lane" != worker ] && [ "$lane" != dispatch ] && [ "$(basename "$(dirname "$root")")" = .worktrees ] && [ "$wt" = "$root" ]
  }
  if [ -z "$force" ] && ! own_lane; then
    adopt
    others="$(holders)"
    if [ "$(grep -c . <<<"$others" || true)" -ge "$max" ]; then
      # Only now is Herdr asked, which takes seconds: a place is given up when
      # its tab is gone or no claude runs in it. A Herdr that does not answer
      # gives up none: too few workers do less harm than too many. A ticket that is
      # done or filed away needs no place, whoever still has its tab open.
      for f in "$dir"/*.place; do
        [ -f "$f" ] || continue
        p="$(field pid "$f")"
        [ -z "$p" ] || ! kill -0 "$p" 2>/dev/null || continue
        p="$(field pane "$f")"
        [ -n "$p" ] || { rm -f "$f"; continue; }
        k="$(field herdr "$f")"
        # One list for all of a Herdr's tabs: hc asks every terminal for it.
        if [ "$k" != "$h" ]; then
          h="$k"; mute=""
          case "$k" in
            hc)        k="$(cd "$(dirname "$0")" && pwd)/herdr-hc.sh" ;;
            claude-bg) k="$(cd "$(dirname "$0")" && pwd)/claude-bg.sh" ;;
          esac
          bin="$k"
          list="$("$bin" tab list 2>/dev/null 7>&- 6>&- 8>&-)" || mute=1
        fi
        [ -z "$mute" ] || { unsure=1; continue; }
        # By its label, because an id is handed out again after a restart, and
        # by its pane, because a ticket's tab may have been closed and opened again.
        # A background session goes by its id: that one is never handed out
        # again, and a person may have renamed the session.
        label="$(field label "$f")"
        case "$p" in bg-*) k="$p" ;; *) k="$label" ;; esac
        if grep -qF "\"$k\"" <<<"$list"; then
          ask pane "$p" || { unsure=1; continue; }
          agent="$(jaira json get result.pane.agent --default "" <<<"$said" 2>/dev/null || true)"
          case "$agent" in
            ""|-|null) ;;
            *)
              ask tab "$(jaira json get result.pane.tab_id --default "" <<<"$said" 2>/dev/null || true)" || { unsure=1; continue; }
              if [ "$k" = "$p" ] || [ "$(jaira json get result.tab.label --default "" <<<"$said" 2>/dev/null || true)" = "$label" ]; then
                all_done "$f" || continue
              fi ;;
          esac
        fi
        rm -f "$f"
      done
      others="$(holders)"
    fi
    n="$(grep -c . <<<"$others" || true)"
    if [ "$n" -ge "$max" ] && ! holds; then
      while IFS= read -r p; do
        k="${p#* in }"; k="${k% since *}"
        names="$names${names:+, }${p%% in *} in ${k##*/} since ${p##* since }"
      done <<<"$others"
      [ -z "$unsure" ] || echo "Herdr did not answer for every one of them, so some may be closed already: $dir" >&2
      echo "no room: $n of $max workers are open on this machine ($names): not starting $lane for $ticket." \
           "Start it again once one is finished; --force starts it anyway" >&2
      no_room=1
      exit 3
    fi
  fi
  place="$dir/$$-$RANDOM.place"
  printf 'ticket=%s\nalso=%s\nrepo=%s\nworktree=%s\nsince=%s\nlabel=%s\nherdr=%s\npid=%s\n' \
    "$self" "$(IFS=,; printf '%s' "${also[*]-}")" "$repo" "$wt" "$(date +%Y-%m-%dT%H:%M)" "$ticket/$lane" "$herdr_name" "$$" >"$place"
  exec 7>&-
}
# Below its floor of free memory a machine takes nobody more, with or without
# max-workers: the next step is Linux ending sessions. A jaira from before the
# floor names none, which is no limit; nor does a system that tells no memory.
has_memory() {
  local said free least
  [ -z "$force" ] || return 0
  said="$(jaira -C "$root" queue --json 2>/dev/null)" || return 0
  free="$(jaira json get machine.free_mb --default 0 <<<"$said" 2>/dev/null || true)"
  least="$(jaira json get machine.min_free_mb --default 0 <<<"$said" 2>/dev/null || true)"
  case "$free$least" in ""|*[!0-9]*) return 0 ;; esac
  [ "$free" -lt "$least" ] || return 0
  echo "no room: only $free MB of memory are free on this machine, and below $least MB no agent starts:" \
       "not starting $lane for $ticket. 'jaira queue' shows what takes it; start it again later, --force starts it anyway" >&2
  no_room=1
  exit 3
}
case "$lane" in explain|discuss|pr) ;; *) has_memory; take_place ;; esac

# A ticket another computer of the person works gets no second worker here, and
# this one is written down for theirs. After the place, so that none is written
# down that found no room. 'jaira worker' did it already; a jaira that does not
# know the question (exit 2) asks nothing.
case "$lane" in worker|dispatch)
  if [ -z "$force" ] && [ -z "${JAIRA_SPAWN_FROM_BINARY:-}" ]; then
    rc=0
    said="$(jaira -C "$root" worker claim "$ticket" 2>&1 >/dev/null </dev/null 6>&- 8>&-)" || rc=$?
    if [ "$rc" = 3 ]; then echo "$said" >&2; exit 1; fi
  fi ;;
esac

# Agents put probe repositories and test builds where Claude Code keeps its
# session folders, /tmp unless CLAUDE_CODE_TMPDIR names another place; on many
# machines that is a RAM disk. Once it is full, tests of every project fail
# with "no space left on device", which looks like a fault of the code.
case "$lane" in worker|dispatch)
  tmp="${CLAUDE_CODE_TMPDIR:-/tmp}"
  # Counted from the percent sign: the filesystem's name can hold spaces.
  left="$(df -Pk "$tmp" 2>/dev/null | awk 'NR == 2 && match($0, /[0-9]+ +[0-9]+ +-?[0-9]+ +[0-9]+%/) {
    split(substr($0, RSTART, RLENGTH), n, / +/); print int(n[3] / 1024) }')" || left=""
  if [ -n "$left" ] && [ "$left" -lt 1024 ]; then
    echo "little room for probes: $tmp has $left MB free; delete what finished sessions left there, or tests fail with 'no space left on device'" >&2
  fi ;;
esac

[ -z "$check" ] || [ ! -d "$wt" ] || exit 0
if [ ! -d "$wt" ]; then
  # A repository that knows what its worktrees need says so in an executable
  # .jaira/worktree-setup, and then spawn.sh writes nothing into the worktree
  # itself. One that is there but not executable is a forgotten chmod, not a
  # repository without setup: going on without it would hand the worker a
  # worktree with no .env and no ports without a word. Refused before anything
  # is made.
  setup="$root/.jaira/worktree-setup"
  if [ -e "$setup" ] && [ ! -x "$setup" ]; then
    echo "$setup is not executable: chmod +x it, or remove it" \
         "to have spawn.sh make the worktree and set up nothing in it" >&2
    exit 1
  fi

  # feat/, the prefix this board's own branches use. A repository that names
  # them differently sets JAIRA_BRANCH_PREFIX rather than editing this script.
  branch="${want_branch:-${JAIRA_BRANCH_PREFIX:-feat}/$slug}"
  # A branch that is there already is checked out again: its worktree was
  # removed and the branch left, or --branch names where the work rides.
  # Only a branch made here is deleted again when the setup fails below — one
  # that was there before holds commits nobody else has.
  made_branch=1
  if git -C "$root" show-ref --verify -q "refs/heads/$branch"; then
    made_branch=""
  elif [ -n "$want_branch" ]; then
    echo "--branch $want_branch: no such branch in $root" >&2
    exit 1
  fi

  if [ -n "$check" ]; then
    # As 'git worktree add' refuses it: a branch stands in one worktree only.
    git -C "$root" worktree list --porcelain | grep -qxF "branch refs/heads/$branch" || exit 0
    echo "$branch is checked out in another worktree already: $wt cannot be made for it" >&2
    exit 1
  fi

  # The port offset, 1-40, so two workers never share a stack. 0 stays free:
  # it belongs to the main directory's own stack. Handed out once, here, when
  # the worktree is made: a worktree that stands keeps the one it got. The
  # slug's hash only says where to start looking — on its own it gives 8r8vts,
  # 32ttss and twb0r6 all the same one — and an offset another worktree of this
  # repository holds is skipped. It stays here even when the repository sets
  # up its own worktree: that two workers never share a stack is the one thing
  # a single repository's script cannot promise. A repository without a setup
  # has nobody to hand the offset to, and gets none.
  off=""
  if [ -x "$setup" ]; then
    common="$(cd "$root" && cd "$(git rev-parse --git-common-dir)" && pwd)"
    # Looking, making the worktree and writing its offset down are one step,
    # or two spawns at once both take the same free offset. It is flock on jaira-offset.lock, held through fd 9 as reap.sh holds its
    # reap.lock: the kernel lets go of it when this shell dies, so a killed
    # spawn.sh leaves nothing behind for the next one to take over. A second
    # spawn waits for the first, up to 600 seconds, which covers a checkout
    # with slow hooks. flock(1) where there is one, perl's flock on macOS;
    # with neither it runs unlocked, and says so.
    lock="$common/jaira-offset.lock"
    if ! { exec 9>>"$lock"; } 2>/dev/null; then
      echo "cannot open the lock $lock: is $common writable, and is" \
           "nothing but a file in that place?" >&2
      exit 1
    fi
    rc=0
    if command -v flock >/dev/null 2>&1; then
      flock -w 600 9 || rc=$?
    elif command -v perl >/dev/null 2>&1; then
      perl -MFcntl=:flock -e 'alarm 600; open(my $f, ">>&=", 9) or exit 2; flock($f, LOCK_EX) or exit 1' || rc=$?
    else
      echo "neither flock nor perl here: $wt gets its offset unlocked," \
           "and a spawn.sh started at the same moment may get the same one" >&2
    fi
    if [ "$rc" != 0 ]; then
      echo "could not take $lock in 600 seconds: a spawn.sh for $root" \
           "still makes its worktree, or hangs" >&2
      exit 1
    fi

    # What every other worktree holds: its jaira-offset, else the offset its
    # jaira-setup or .env names — a worktree made before offsets were written
    # down has only those. One whose directory is gone (deleted by hand, not
    # yet pruned) runs no stack and holds nothing.
    taken=" "
    for gd in "$common"/worktrees/*/; do
      [ -f "$gd/gitdir" ] || continue
      w="$(dirname "$(cat "$gd/gitdir")")"
      # worktree.useRelativePaths (git 2.48+) writes it relative to $gd.
      case "$w" in /*|[A-Za-z]:*) ;; *) w="$gd$w" ;; esac
      [ -d "$w" ] || continue
      o=""
      if [ -f "$gd/jaira-offset" ]; then
        o="$(cat "$gd/jaira-offset")"
      elif [ -f "$gd/jaira-setup" ]; then
        o="$(sed -n 's/^offset=//p' "$gd/jaira-setup")"
      elif [ -f "$w/.env" ]; then
        o="$(sed -n 's/^# worker stack: .* offset=\([0-9][0-9]*\)$/\1/p' "$w/.env" | tail -n 1)"
      fi
      taken="$taken$o "
    done
    start=$(( $(printf '%s' "$slug" | cksum | cut -d' ' -f1) % 40 ))
    for (( i = 0; i < 40; i++ )); do
      o=$(( (start + i) % 40 + 1 ))
      case "$taken" in *" $o "*) ;; *) off=$o; break ;; esac
    done
    if [ -z "$off" ]; then
      echo "every port offset 1-40 is held by a worktree of $root:" \
           "remove a finished one (reap.sh) before starting another" >&2
      exit 1
    fi
  fi

  # The directory is claimed first, by a plain mkdir, which only one of two
  # spawns started at once can win: both passed the -d test above, and 'git
  # worktree add' on a branch that already exists has no -b to fail the second
  # one — it would register the same worktree twice and open a second tab.
  # git takes an empty directory. One that fails is removed again, or the next
  # spawn would take the empty directory for a worktree.
  mkdir -p "$(dirname "$wt")"
  if ! mkdir "$wt" 2>/dev/null; then
    echo "$wt is being made by another spawn.sh right now: no second" \
         "worker started for it" >&2
    exit 1
  fi
  # 9>&-: a checkout hook that leaves something running must not keep the
  # offset lock held through an inherited fd 9.
  rc=0
  if [ -n "$made_branch" ]; then
    git -C "$root" worktree add "$wt" -b "$branch" >&2 6>&- 8>&- 9>&- || rc=$?
  else
    git -C "$root" worktree add "$wt" "$branch" >&2 6>&- 8>&- 9>&- || rc=$?
  fi
  if [ "$rc" != 0 ]; then
    rm -rf "$wt"
    echo "git worktree add $wt failed (exit $rc): no worker started" >&2
    exit 1
  fi
  if [ -n "$off" ]; then
    printf '%s\n' "$off" > "$(git -C "$wt" rev-parse --absolute-git-dir)/jaira-offset" \
      || echo "could not write the offset $off down for $wt: the next worktree may get it too" >&2
    exec 9>&-
  fi

  if [ -x "$setup" ]; then
    # Its output goes to stderr: stdout carries the pane id and nothing else.
    # A setup that fails takes its worktree and branch with it, before any tab
    # opens — a worktree left standing would skip the setup on the next try,
    # since only a missing directory is set up.
    rc=0
    "$setup" "$wt" "$slug" "$off" "$root" >&2 6>&- 8>&- || rc=$?
    if [ "$rc" != 0 ]; then
      git -C "$root" worktree remove --force "$wt" >&2 || true
      [ -z "$made_branch" ] || git -C "$root" branch -D "$branch" >&2 || true
      gone="worktree and branch $branch removed again"
      [ -n "$made_branch" ] || gone="worktree removed again, branch $branch kept"
      echo "$setup $wt $slug $off $root failed (exit $rc):" \
           "no worker started, $gone" >&2
      exit 1
    fi
    # What the setup was given, for reap.sh to hand .jaira/worktree-teardown
    # once the ticket is merged. Written down, never worked out again later:
    # from a name or a path the slug cannot be told for a worktree made from
    # another worktree, and a wrong slug tears down another ticket's stack.
    # In the worktree's own git directory, which 'git worktree remove' takes
    # away with it.
    rec="$(git -C "$wt" rev-parse --absolute-git-dir)/jaira-setup"
    printf 'worktree=%s\nslug=%s\noffset=%s\nroot=%s\n' "$wt" "$slug" "$off" "$root" > "$rec" \
      || echo "could not write $rec: reap.sh will not call .jaira/worktree-teardown for $wt" >&2
  # Up to jaira 0.6.1 spawn.sh copied the .env and appended ports named after
  # one project. A repository that relied on that would now get a worker
  # without them in silence: say so, once per worktree, and how to get it back.
  # A setup runs only for a worktree spawn.sh makes, so this one stays as it is.
  elif [ -f "$root/.env" ]; then
    example="\"$(cd "$(dirname "$0")" && pwd)/worktree-setup.example\""
    # Run by 'jaira worker start' this folder is gone once the line is read.
    [ -z "${JAIRA_SPAWN_FROM_BINARY:-}" ] || example="<skills>/jaira-dispatcher/scripts/worktree-setup.example (from 'jaira roles install')"
    echo "spawn.sh no longer copies .env into a worktree: $wt has none." \
         "To get it back as before, install -m 755" "$example \"$setup\" and adapt it;" \
         "it applies to worktrees made from then on" >&2
  fi
fi

# Where the tab's command has to start claude: inside WSL when this script runs
# in WSL and Herdr is the Windows one, natively on Windows when it runs in Git
# Bash, MSYS or Cygwin — they are Windows, whatever /proc/version there says —
# and in a Unix shell everywhere else.
start_on() {
  case "$(uname -s 2>/dev/null)" in
    MINGW*|MSYS*|CYGWIN*) echo windows; return ;;
  esac
  case "$herdr" in /mnt/*|*.exe) ;; *) echo unix; return ;; esac
  if [ -n "${WSL_DISTRO_NAME:-}" ] || grep -qi microsoft /proc/version 2>/dev/null; then
    echo wsl
  else
    echo unix
  fi
}

# The directory as Herdr takes it. A Windows Herdr reads C:\..., not the
# /c/... Git Bash shows; cygpath, which Git Bash and MSYS ship, translates it.
on="$(start_on)"
cwd="$wt"
if [ "$on" = windows ] && command -v cygpath >/dev/null 2>&1; then
  cwd="$(cygpath -w "$wt")"
fi

# Named, because without --workspace Herdr decides for itself where the tab
# lands: the worker can open in a window nobody is looking at, and a worker
# nobody sees is one nobody notices dying. Herdr exports its own workspace into
# every pane it starts, so this is the workspace the caller is sitting in.
ws=()
if [ -n "${HERDR_WORKSPACE_ID:-}" ]; then ws=(--workspace "$HERDR_WORKSPACE_ID"); fi

# Which tab belongs to which ticket, for reap.sh: it closes them once the
# ticket's pull request is merged, and the pane id printed below is gone from
# every record by then; and for 'jaira worker', which lists and stops nothing
# else. One file per pane, so two spawns at once never write
# the same file. Under the repository's git directory, not in the worktree:
# shared by every worktree of the repository, machine-local like the pane id
# itself, and never in git status. Written now, before claude is up, so a tab
# left standing by a failed start is reaped as well. A directory outside any
# repository has no git directory and no pull request to wait for: no file.
record=""
write_record() {
  local common gitdir shared=""
  [ -z "$place" ] || printf 'pane=%s\n' "$pane" >>"$place"
  if common="$(git -C "$wt" rev-parse --git-common-dir 2>/dev/null)" \
    && gitdir="$(cd "$wt" && cd "$common" && pwd)"; then
    mkdir -p "$gitdir/jaira/panes" || return 1
    record="$gitdir/jaira/panes/$(printf '%s' "$pane" | tr -c 'A-Za-z0-9_.-' '_')"
    # In the main checkout others work too. A linked worktree has a git directory of its own.
    if [ "$(cd "$wt" && cd "$(git rev-parse --git-dir)" && pwd)" = "$gitdir" ]; then shared=$'shared=1\n'; fi
    local also_line=""
    if [ ${#also[@]} -gt 0 ]; then also_line="also=$(IFS=,; printf '%s' "${also[*]}")"$'\n'; fi
    printf 'pane=%s\nticket=%s\nlane=%s\nworktree=%s\nherdr=%s\nsince=%s\n%s%s' \
      "$pane" "$ticket" "$lane" "$wt" "$herdr_name" "$(date +%s)" "$also_line" "$shared" > "$record"
  fi
}

if [ "$starter" = herdr ]; then
# A tab per worker, never a split. A split divides the height of one screen: at
# four workers each strip is a few lines, and nobody can read what any of them is
# doing — which is the whole reason a worker gets a surface of its own.
# JSON is read with 'jaira json get', never python3: on Windows python3 is
# missing or the Store's stub, which prints "Python" and exits 49 (issue #79),
# and jq is not everywhere either. jaira is on every machine that has the roles.
created="$("$herdr" tab create ${ws[@]+"${ws[@]}"} --cwd "$cwd" --label "$ticket/$lane" --no-focus 6>&- 8>&-)"
pane="$(jaira json get result.root_pane.pane_id <<<"$created")"
tab="$(jaira json get result.tab.tab_id --default "" <<<"$created" 2>/dev/null || true)"

# The pane id 'tab create' handed back is not believed later on: when a second
# dispatcher opened its tab at the same moment, a run typed its role into the
# other one's pane (3YRPXJ). Before anything is typed, the pane must still sit
# in the tab this script made; otherwise stop, name both, and type nothing.
# A Herdr that names no tab on create leaves nothing to compare against.
pane_is_ours() {
  [ -n "$tab" ] || return 0
  local pt
  pt="$("$herdr" pane get "$pane" 2>/dev/null | jaira json get result.pane.tab_id --default "" 2>/dev/null || true)"
  [ "$pt" = "$tab" ] && return 0
  if [ -z "$pt" ]; then
    # Herdr did not answer: that says nothing about a race. Before 'pane run'
    # nothing of ours runs in the tab and reap.sh has no record of it, so it
    # is closed rather than left empty for nobody to reap; after it, claude
    # may already run there - leave it standing.
    if [ "${1:-}" = early ]; then
      echo "spawn.sh: could not check pane $pane of tab $tab ($ticket/$lane): 'herdr pane get' gave no tab - nothing was typed, the empty tab is closed; start this lane again" >&2
      "$herdr" tab close "$tab" >/dev/null 2>&1 || true
    else
      echo "spawn.sh: could not check pane $pane of tab $tab ($ticket/$lane): 'herdr pane get' gave no tab - nothing was typed, look at that tab" >&2
    fi
    return 1
  fi
  echo "spawn.sh: pane $pane is not in tab $tab ($ticket/$lane) any more but in '$pt'" \
       "- another tab was opened at the same moment; nothing was typed, start this lane again" >&2
  # The tab is ours and nothing of ours runs in it any more: close it, so
  # no empty tab is left standing for somebody to wonder about. The pane is
  # somebody else's: a record of it under this ticket would have reap.sh
  # close their tab.
  "$herdr" tab close "$tab" >/dev/null 2>&1 || true
  [ -z "$record" ] || rm -f "$record"
  [ -z "$place" ] || rm -f "$place"
  return 1
}
# Before the record below: a refused pane is somebody else's, and a record of
# it under this ticket would have reap.sh look after the wrong tab.
pane_is_ours early || exit 1

write_record
fi

# <explain> and <discuss> write a few lines for a person, so they start on the
# chat model 'jaira roles list' names for this board (its .jaira/chat-model,
# else this machine's settings.json) rather than the account's default model,
# and they get the part of the ticket they need typed into their prompt rather
# than reading the whole of it: 'jaira show --json' carries every note and every DoD proof, most
# of a chat's context for nothing. When jaira cannot answer, both stay as they
# were — the account's model, and a prompt that reads the ticket itself.
chat_model=""
brief=""
if [ "$lane" = explain ] || [ "$lane" = discuss ]; then
  chat_model="$(jaira -C "$wt" roles list --json 2>/dev/null \
    | jaira json get chat_model 2>/dev/null)" || chat_model=""
  # --json keeps this silent call from using up the one-time stale-board hint.
  brief="$(jaira -C "$wt" show "$ticket" --brief --json 2>/dev/null)" || brief=""
fi
# Their request, brief included, runs to thousands of characters, and typed
# into the tab it lost its middle on the way herdr.exe -> wsl.exe -> claude
# (42C3RZ: 1395 characters arrived, the 'jaira note' instruction gone). It goes
# into a file instead, and the tab is typed one short line that points at it.
# The file sits in a folder of its own outside the repository — inside it,
# git status would show it — and claude starts with a rule that lets its Read
# open that folder, or Read would ask before opening the file. A rule, not
# --add-dir: since Claude Code 2.1 an added directory stops the tab at a trust
# dialog nothing answers. The rule's path is absolute, so it starts with //,
# and is written with = — --allowedTools takes every word after it. Native
# Windows claude reads the Windows spelling of the path, which cygpath gives,
# and matches rules in the POSIX form of that spelling: C:\x becomes /c/x.
# A Read is allowed only where the rule matches the real path as well, so
# the folder is named with its links resolved: macOS keeps TMPDIR under
# /var, a link to /private/var.
chat_dir=""
if [ "$lane" = explain ] || [ "$lane" = discuss ]; then
  chat_dir="$(mktemp -d "${TMPDIR:-/tmp}/jaira-chat.XXXXXX")"
  chat_dir="$(cd "$chat_dir" && pwd -P)"
  chat_file="$chat_dir/$ticket-$lane.md"
  chat_file_win="$chat_file"; chat_rule="Read(/$chat_dir/**)"
  if [ "$on" = windows ] && command -v cygpath >/dev/null 2>&1; then
    chat_dir_win="$(cygpath -w "$chat_dir")"; chat_file_win="$(cygpath -w "$chat_file")"
    if [[ "$chat_dir_win" =~ ^([A-Za-z]):(.*)$ ]]; then
      # tr, not ${x,,}: macOS ships bash 3.2, which has no case conversion.
      drive="$(printf %s "${BASH_REMATCH[1]}" | tr "[:upper:]" "[:lower:]")"; rest="${BASH_REMATCH[2]//\\//}"
      chat_rule="Read(//$drive$rest/**)"
    fi
  fi
fi
# The model and effort the agent starts on. The dispatcher and a worker start on
# the worker model 'jaira roles list' names; any other lane starts on the model
# its tier has, which 'jaira show --for-lane' names (.jaira/models, else
# settings.json "models"); where neither names one, no flag and the account
# default. explain and discuss keep the chat model above, with no effort;
# pr starts on none. Anything that is no model name or effort level is dropped
# rather than carried into the command line.
model=""
effort=""
case "$lane" in
  explain|discuss) model="$chat_model" ;;
  pr) ;;
  dispatch|worker)
    roles="$(jaira -C "$wt" roles list --json 2>/dev/null)" || roles=""
    model="$(jaira json get worker_model --default "" <<<"$roles" 2>/dev/null)" || model=""
    effort="$(jaira json get worker_effort --default "" <<<"$roles" 2>/dev/null)" || effort=""
    ;;
  *)
    lane_json="$(jaira -C "$wt" show "$ticket" --for-lane "$lane" --json 2>/dev/null)" || lane_json=""
    model="$(jaira json get model --default "" <<<"$lane_json" 2>/dev/null)" || model=""
    effort="$(jaira json get effort --default "" <<<"$lane_json" 2>/dev/null)" || effort=""
    ;;
esac
[[ "$model" =~ ^([][A-Za-z0-9._][][A-Za-z0-9._-]*)?$ ]] || model=""
[[ "$effort" =~ ^(low|medium|high|xhigh|max)?$ ]] || effort=""
claude="claude${model:+ --model '$model'}${effort:+ --effort $effort}${chat_dir:+ '--allowedTools=$chat_rule'}"

# The tab's shell runs on the machine Herdr itself runs on. When that is Windows
# and this script runs in WSL, that shell has no /home/... at all: --cwd is
# resolved against Windows and dropped, `cd "$wt"` fails, and claude comes up in
# the Windows home in front of its trust dialog — which the send-keys below would
# then answer on the human's behalf. Cross back into WSL instead: wsl.exe --cd
# sets the directory before any shell starts, so no cd function and no wrong home
# can intervene, and `bash -lic` is what puts claude on PATH.
# Only when this script really runs in WSL: a herdr.exe is just as much the
# Herdr of a native Windows machine, where this runs in Git Bash, the tab is
# already on the right machine, and wsl.exe would start in a distro that cannot
# reach C:\ under that path and leave claude at its trust dialog in / (#79).
# On Windows the tab's shell may be cmd or PowerShell 5.1, which know neither
# && nor single quotes: --cwd above has put the tab in the worktree already, so
# it gets the bare command, which every one of them runs alike. The model name
# needs no quotes — only letters, digits and . _ - [ ] pass.
case "$on" in
  wsl)     start="wsl.exe --cd '$wt' -- bash -lic \"$claude\"" ;;
  windows) start="claude${model:+ --model $model}${effort:+ --effort $effort}${chat_dir:+ \"--allowedTools=$chat_rule\"}" ;;
  *)       start="cd '$cwd' && $claude" ;;
esac

# What an agent of the board is asked, whoever starts it. The comments on the
# roles and on --parent stand where the tab is typed into, below.
role_request() {
  local asks="${parent:+ --parent $parent - every question goes to $parent by SendMessage, never by AskUserQuestion}"
  case "$lane" in
    dispatch) printf '%s' "/jaira-dispatcher $ticket$asks" ;;
    worker)   printf '%s' "/jaira-worker $ticket${also[*]+ ${also[*]}}$asks" ;;
    *)        printf '%s' "/jaira-role-lane $ticket $lane" ;;
  esac
}

# A parent on another machine: nobody is there to type the request again once a
# person has answered the trust dialog, so claude gets it on its command line.
by_ticket=""
if [ "$parent" = ticket ]; then
  by_ticket="/jaira-worker $ticket${also[*]+ ${also[*]}} --parent ticket - every question goes onto the ticket, never to AskUserQuestion; push the branch after every commit, never with force, a push that fails is a note and the work goes on"
  case "$on" in
    windows) start="$start \"$by_ticket\"" ;;
    wsl)     start="wsl.exe --cd '$wt' -- bash -lic \"$claude '$by_ticket'\"" ;;
    *)       start="$start '$by_ticket'" ;;
  esac
fi

# From here a new agent for the whole ticket is started; on_exit lifts a 'halt:'
# on its tickets once that went well.
case "$lane" in worker|dispatch) lifting="$ticket ${also[*]-}" ;; esac

# Without Herdr: a background session of Claude Code, which takes the request
# on its command line and goes on by itself. No permission mode is passed, as
# none is typed into a tab: the person's own settings decide. A folder nobody
# trusted is refused by claude itself, before anything runs, and a dialog that
# comes up later waits in the session - nothing here answers either.
# Into a file, not $(...): the first start on a machine brings up claude's
# background service, and one that kept the pipe open would hang this script.
if [ "$starter" = claude-bg ]; then
  request="$by_ticket"; [ -n "$request" ] || request="$(role_request)"
  said="$(mktemp)"; rc=0
  ( cd "$wt" && exec claude --bg --name "$ticket/$lane" ${model:+--model "$model"} ${effort:+--effort "$effort"} "$request" ) \
    </dev/null >"$said" 2>&1 7>&- 6>&- 8>&- 9>&- || rc=$?
  id="$(sed -n 's/.*claude stop \([A-Za-z0-9]\{1,\}\).*/\1/p' "$said" | head -1)"
  if [ "$rc" != 0 ] || [ -z "$id" ]; then
    cat "$said" >&2
    if grep -qi 'not trusted' "$said"; then
      echo "a person has to run claude once in $wt and answer 'Trust this folder?'; then start $ticket/$lane again" >&2
    elif [ "$rc" = 0 ]; then
      echo "claude --bg named no session for $ticket/$lane: look at 'claude agents' before starting it again" >&2
    else
      echo "claude --bg failed (exit $rc): no worker started for $ticket/$lane" >&2
    fi
    rm -f "$said"
    exit 1
  fi
  rm -f "$said"
  pane="bg-$id"
  write_record || {
    echo "$ticket/$lane runs as $pane, but that could not be written down, so 'jaira worker' does not know it:" \
      "'claude stop $id' ends it" >&2
    exit 1
  }
  echo "$pane"
  exit 0
fi

"$herdr" pane run "$pane" "$start" >/dev/null 6>&- 8>&-

# The state hook reports idle a few seconds after startup.
for _ in $(seq 20); do
  sleep "${JAIRA_SPAWN_PAUSE:-2}"
  # set -e would end the script on a failed get, without a word: an
  # unanswered get falls through to the come-up line below instead.
  pj="$("$herdr" pane get "$pane" 2>/dev/null)" || { st=""; continue; }
  st="$(jaira json get result.pane.agent --default - <<<"$pj") $(jaira json get result.pane.agent_status --default - <<<"$pj")"
  case "$st" in claude\ idle|claude\ done) break ;; esac
  [ -z "$by_ticket" ] || case "$st" in claude\ working|claude\ blocked) break ;; esac
done
if [ -n "$by_ticket" ]; then
  case "${st:-}" in
    claude\ blocked) echo "claude waits at a dialog in $pane, 'Trust this folder?' or a permission:" \
                          "a person answers it in that tab, then the worker goes on by itself" >&2 ;;
    claude\ idle|claude\ done|claude\ working) ;;
    *) echo "claude did not come up in pane $pane ($ticket/$lane): state '${st:-none}'" >&2; exit 1 ;;
  esac
  echo "$pane"
  exit 0
fi
# Only the two states the loop breaks on may pass. Anything else — above all
# Herdr's `blocked`, its state for a detected approval dialog — must stop here:
# the send-keys below would answer that dialog on the human's behalf, and this
# role is forbidden from ever doing that.
case "${st:-}" in
  claude\ idle|claude\ done) ;;
  claude\ blocked)
    echo "claude is up in $pane but an approval dialog is waiting:" \
         "report it to the human, let them answer it in that pane," \
         "then close this tab, whose claude was given no request ('jaira worker stop $pane')," \
         "and start this worker again" >&2
    exit 1 ;;
  *) echo "claude did not come up in pane $pane (tab ${tab:-unknown}, $ticket/$lane) after the wait: state '${st:-none}'" \
          "- look at that tab; 'claude -' means no claude started there, 'none' that Herdr did not answer" >&2
     exit 1 ;;
esac

# The lane name "dispatch" starts the dispatcher itself rather than one lane's
# worker — same worktree, same tab, same waiting for claude to come up, so it
# lives here rather than in a second script that drifts from this one.
# "worker" is the same for the role that carries a ticket through every lane
# itself (jaira-worker), the alternative a teamlead starts when the dispatch
# setting asks for it.
# <explain> and <discuss> are no agent's lane at all: the cockpit mod opens
# them for a person, a chat of its own instead of the teamlead's. They type a
# plain request, so the tab answers the person and never works the ticket.
# Without Herdr the cockpit asks its own session the same two requests
# (explainBySubagent and discussInThisChat in jaira-cockpit's hooks/texts.ts):
# a change to one belongs in the other.
# With a parent the line says once more where questions go: a worker started
# from the cockpit's Give back that asked the person in its own tab is what
# QTQW15 was filed for. Words after the arguments: the cockpit's startOf reads
# the role and the ticket at the head of the line and nothing behind them.
if [ "$lane" = dispatch ] || [ "$lane" = worker ]; then
  prompt="$(role_request)"
elif [ "$lane" = pr ]; then
  # A person pressed Accept in the cockpit: --by-person tells jaira-role-pr
  # the invocation is theirs, so it opens the pull request instead of handing
  # the create line back. Only that press passes this lane. --parent is the
  # cockpit's session: the role's stops and report go there, not only to
  # its own tab.
  prompt="/jaira-role-pr $ticket --by-person${parent:+ --parent $parent}"
elif [ "$lane" = explain ]; then
  src=" (jaira show $ticket --json: review.verdict, review.summary, review.gaps, review.verdict_gaps, review.check, dazu die Notes)"
  [ -z "$brief" ] || src=""
  prompt="Erklaere mir in einfachen Worten das Review zu Ticket $ticket$src: wo es steht, was jede Note in review-gaps bedeutet (ein Alltagssatz je Note), welche Optionen es gibt und welche du empfiehlst. Ist review.verdict_gaps nicht leer und weicht von review.gaps ab, stammt das Urteil aus einer frueheren Runde und eine spaetere Lane hat review-gaps ueberschrieben: die Notes des Reviews stehen in review.verdict_gaps - lies sie ueberall, wo hier review-gaps steht, und sag, dass das Ticket sich seitdem geaendert hat. Schreibe danach dieselbe Erklaerung an das Ticket, als eine Note mit genau diesen Zeilen: jaira note $ticket \"explain: Status: DoD <erledigt>/<alle> ok|fail | tests ok|fail | blockers ok|fail | bughunt on HEAD ok|fail|unknown|skipped\n[<Klasse>] <eine Note, ein Alltagssatz>\n1) <Option, eine Zeile> [accept]\n2) <Option, eine Zeile> [give back]\nRecommendation: <Nummer> - <warum, ein Satz, mit der Note, die sie betrifft>\" - mit echten Zeilenumbruechen im Text. Die Statuszeile: DoD, tests und blockers enden je auf ok oder fail, bughunt on HEAD auf ok, fail, unknown oder skipped; blockers ist ok, wenn review-gaps keine blocker:-Zeile hat; bughunt on HEAD endet auf dem Wort aus bughunt.state im JSON, wie es dasteht - ok, fail, unknown (eine gejagte Datei ist geaendert und nicht committet, das kann niemand sagen; schreibe dafuer nie fail) oder skipped (das Ticket laesst nach einem Fix den Hunt mit Absicht weg) - und auf fail, wenn bughunt null ist (kein Hunt fertig); nur wenn der Schluessel bughunt fehlt (aelteres jaira oder kein Brief), gilt: ok, wenn die neueste Note 'bughunt: done at <commit>' den Commit nennt, den git rev-parse --short HEAD ausgibt. Eine [<Klasse>]-Zeile je Note in review-gaps, die Klasse genau eine von: [blocker] - falsches Ergebnis, Datenverlust, Absturz, Sicherheitsluecke; [small edge] - formal ok, eine Runde von etwa zehn Minuten schliesst ihn; [known limit] - hier nicht loesbar und dokumentiert; [not this ticket] - gehoert woandershin, sag wohin. Eine Note, die ihre Klasse selbst nennt, behaelt sie - blocker: ist [blocker], note: edge: [small edge], note: limit: [known limit], note: elsewhere: [not this ticket]; das Cockpit zeigt diese Klasse neben deiner. Zuerst einordnen; sonst nichts je Note, keine Zeile, warum es zaehlt. Zwei bis vier Optionen mit 1) 2) 3) 4) am Zeilenanfang - dieselben Nummern, mit denen die Person im Cockpit waehlt - in der Reihenfolge deiner Empfehlung, keine feste Reihenfolge. Ans Ende jeder Option gehoert [give back], wenn sie heisst, die Arbeit zurueckzugeben und etwas zu aendern, [accept], wenn sie heisst, das Ticket so anzunehmen, und keine Marke, wenn sie keins von beidem ist. Ist keine Note ein Blocker, sagt die Empfehlung ausdruecklich, dass das Ticket so angenommen werden kann. Die Woerter Status:, Recommendation:, ok, fail und die Klassen-Marken bleiben englisch, das Cockpit liest sie. Das Cockpit zeigt die Note unter [Read explanation], und die Wahl dort fuehrt genau diesen Schritt aus. Sonst aendere nichts, committe nichts, bewege das Ticket nicht. Antworte in der Sprache, in der ich mit dir spreche."
elif [ "$lane" = discuss ]; then
  src=" (jaira show $ticket --json: das Feld question und die letzten Notes)"
  [ -z "$brief" ] || src=""
  prompt="Ticket $ticket wartet auf eine Entscheidung von mir$src. Erklaere mir die Frage und die Optionen in einfachen Worten und frag mich. Wenn ich entschieden habe: schreibe die Entscheidung in einem Satz mit jaira note $ticket \"decision: <Entscheidung>\" an das Ticket und leere die Frage mit jaira set $ticket question=. Heisst die Entscheidung, dass weitergearbeitet wird, bewege das Ticket selbst zurueck, genau so: jaira move $ticket --to $back (ohne --what/--why/--resolves: das Ticket hat sein Ergebnis schon, und die Entscheidung steht in der Note). In die naechste Lane annehmen nur, wenn ich ausdruecklich ja dazu sage.${parent:+ Schicke danach eine Zeile mit der Entscheidung per SendMessage an $parent.} Aendere keinen Code. Der Tab schliesst sich danach von selbst. Antworte in der Sprache, in der ich mit dir spreche."
else
  prompt="$(role_request)"
fi
# The copy the cockpit pulled for this chat goes last, by the chat itself:
# the cockpit cannot see when the chat wrote its last line (DF46B9).
if [ -n "$copy" ] && { [ "$lane" = explain ] || [ "$lane" = discuss ]; }; then
  copy_q="$(printf %q "$copy")"
  prompt="$prompt Als allerletzten Schritt, wenn du nichts mehr an das Ticket schreibst, auch wenn nichts entschieden wurde: git clean -fqx -- $copy_q - die Kopie des Tickets, die das Cockpit fuer diesen Chat geholt hat; liegen gelassen verdeckt sie den Ref."
fi
if [ -n "$brief" ]; then
  prompt="$prompt Was du vom Ticket brauchst, steht hier - title, goal, question, review, der neueste Bughunt und die letzten Notes als JSON; lies das Ticket nicht noch einmal ganz: $brief"
fi
if [ -n "$chat_dir" ]; then
  printf '%s\n' "$prompt" > "$chat_file"
  if [ "$on" = windows ]; then chat_file="$chat_file_win"; fi
  prompt="Lies die Datei \"$chat_file\" ganz und tu, was darin steht."
fi
pane_is_ours || exit 1
# A send that was cut off (137, herdr-hc.sh's deadline) may have arrived all
# the same: then claude is at work and this start succeeded. A failed send must
# not end the script without naming the tab, or somebody starts a second agent.
sent=0
"$herdr" pane send-text "$pane" "$prompt" >/dev/null || sent=$?
if [ "$sent" != 0 ]; then
  if [ "$sent" = 137 ]; then
    for _ in 1 2 3; do
      pj="$("$herdr" pane get "$pane" 2>/dev/null)" \
        && [ "$(jaira json get result.pane.agent_status --default - <<<"$pj")" = working ] \
        && { echo "$pane"; exit 0; }
      sleep "${JAIRA_SPAWN_PAUSE:-2}"
    done
  fi
  echo "the request may not have reached claude in $pane (tab ${tab:-unknown}, $ticket/$lane):" \
    "that tab is open and claude in it is not seen at work - look at it before you start another" >&2
  exit 1
fi
sleep "${JAIRA_SPAWN_PAUSE:-1}"
"$herdr" pane send-keys "$pane" enter >/dev/null

echo "$pane"
