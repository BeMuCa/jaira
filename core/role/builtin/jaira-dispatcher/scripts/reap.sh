#!/usr/bin/env bash
# Close what spawn.sh opened for a ticket once its pull request is merged: every
# tab it started, the ticket's worktree and its local branch.
# Usage: reap.sh [--dry-run] [repo-root]
set -euo pipefail

usage() {
  cat <<'USAGE'
reap.sh [--dry-run] [repo-root]

Reads the tabs spawn.sh recorded under the repository's git directory
(jaira/panes/) and, for every ticket whose pull request is merged, closes its
tabs, removes its worktree with 'git worktree remove' and deletes its local
branch. Nothing else is ever touched: a tab spawn.sh did not start has no
record, and neither the main worktree nor the one this runs in is removed.

A ticket whose branch has no merged pull request yet (gh on GitHub, glab on
GitLab; 'git config jaira.forge' settles a host that names neither) is left
alone as 'waiting'. On a board whose .jaira/pr says none there are no pull
requests: there the branch counts as merged once the default branch of the
remote work lands on contains its tip — origin, or its parent where origin is
a GitHub fork — and no forge is asked about a pull request. A merged one is kept, with the reason printed, when
  - its local branch is not at the merged head: commits past it, or the head
    never fetched,
  - one of its worktrees has changes that are not committed, as
    uncommitted.sh beside this file counts them (ticket and milestone files,
    which the board's refs hold, do not count),
  - one of its worktrees has a detached HEAD, or git cannot read it,
  - one of its recorded folders is there but has no .git of its own that
    belongs to this repository: look what is in it, it may exist nowhere else,
  - something still runs in one of its worktrees, as busy.sh beside this
    file tells it: a lock a worker set for a long job (jaira-busy in the
    worktree's git directory), a process whose working directory is in it
    (not claude, a shell or claude's own MCP and language servers), or a
    one-off or projectless container with a bind mount of it — printed as
    'kept <ticket>: busy: <reason>',
  - the ticket is back on the board in a lane other than done,
  - herdr does not answer, so an open tab cannot be told from a closed one.

Where a ticket's code lives in other repositories than the board's — clones
inside the main checkout, say — a committed .jaira/repos names them, one path
a line, relative to the main checkout; blank lines and lines starting with #
are skipped. It is read from the main checkout. A ticket then counts as merged
once at least one of these repositories, the board's own included, merged a
pull request of its branch, none has an open one, and none holds commits of
that branch past the merged head or never merged at all; each branch is
measured in its own repository. The worktrees there that have the branch out,
lie inside the ticket's worktree, or have a detached HEAD and the ticket's id
in their path follow the rules above and go with the ticket, and so does the
branch; a main checkout is looked at, never removed. Any other repository
inside one of these worktrees — a clone, a submodule — keeps the ticket until
a person has looked into it and removed it. Which forge a repository is on:
its own 'git config jaira.forge', else the host of its origin - an ssh alias
is looked up - else jaira.forge of the board's repository. On GitLab glab
picks the project from the repository's remotes, unless origin is an ssh
alias: with several, one named upstream goes before origin, and only hosts it
has a login for count. The forge is asked once per
repository and run about all branches. A repository that is not there, or
whose forge does not answer, keeps every ticket: 'kept <ticket>: <repo>:
<reason>'. Under .jaira/pr none, landing on the default branch is what counts
there too.

With a worktree go the scratch folders of the Claude Code sessions that were
started in it: probe repositories, copies and test builds under
/tmp/claude-<uid>, often a RAM disk. Which ones these are, the sessions'
transcripts say (projects/ under ~/.claude, or CLAUDE_CONFIG_DIR): a folder no
transcript of that worktree names is never touched, nor is a link or another
user's folder. One that a live process or container still uses stays, and the
ticket's branch and records with it, so the next round comes back to it: 'kept
<ticket>: <folder> is still in use'.

Workers started with 'spawn.sh --on <machine>' have their tabs, worktrees and
branches there: this then runs the reap.sh installed there, by the same rules,
and prints its lines as '<machine>: ...'. A machine that does not answer keeps
everything: 'kept on <machine>: ...'.

  --dry-run   Print what would be closed and removed, change nothing. With
              .jaira/repos also 'merged <ticket>: <repo>, ...', the
              repositories whose merge counted.
  -h, --help  This text.

One run at a time per repository: a second one while the first still runs
prints 'skipped: reap.sh runs already' and exits 0. The lock is flock on
reap.lock beside jaira/panes/; a run that dies lets go of it.

A repository whose .jaira/worktree-setup builds something for a worktree — a
container stack, ports, volumes — takes it down in an executable
.jaira/worktree-teardown beside it. reap.sh calls it after the ticket's tabs
are closed and before the worktree is removed, with the setup's arguments:
  .jaira/worktree-teardown <worktree> <slug> <port-offset 1-40> <repo-root>
exactly as spawn.sh gave them to the setup and wrote them down in the
worktree's git directory (jaira-setup). A worktree without that record — no
setup ran, or spawn.sh predates it — gets no teardown call. Its output
goes to stderr. A teardown that
fails keeps the worktree, the branch and the records ('kept <ticket>:
teardown failed: ...'), and the next round calls it again, so it must bear
being called twice. One that runs longer than JAIRA_TEARDOWN_TIMEOUT
seconds (default 300) is stopped with its child processes and counts as
failed ('... (timed out after 300s)'): the cockpit calls reap.sh every ten
minutes, and a hung teardown would otherwise hold reap.lock for good. Where a
teardown is due, one that is there but not executable keeps the ticket before
any tab closes, and so does a machine without a timeout(1) or gtimeout that
takes -k (coreutils; Windows' own timeout.exe does not).

The teardown is always the main checkout's, also for a worktree spawned from
another one. $1 and $4 are paths as they were when the setup ran and may be
gone by now: $4 is another ticket's worktree where spawn.sh ran in one, and $1
moved after a 'git worktree move'. Use absolute paths inside the teardown, or
cd into $1 where it is there; never rely on $4.

A worker's tab that close-tab.sh parked in a person's lane — its record says
parked= — is handed back to close-tab.sh --reap first, whatever the forge
says: it closes once the ticket is done or filed away, or the park is older
than JAIRA_CACHE_WINDOW seconds (default 3600). So is the tab of a worker or
dispatcher whose ticket has an open question: it closes when no answer came
within that time. Its lines
('closing <ticket> <tab>', 'kept <ticket>: ...') are printed as they come.

Output: one line per thing done — 'closed <ticket>/<lane> <pane>', 'tore down
<worktree>', 'removed <worktree>', 'deleted branch <branch>' — or 'waiting
<ticket>: <reason>' and 'kept <ticket>: <reason>'; with --dry-run the first
four start with 'would' ('would tear down <worktree>'). Exit 0 also when something was
kept: keeping is the answer, not a failure.

Environment: HERDR_BIN_PATH, HERDR_PANE_ID (this pane is never closed),
JAIRA_BRANCH_PREFIX (default feat), JAIRA_TEARDOWN_TIMEOUT (seconds, default
300), JAIRA_CACHE_WINDOW (seconds a parked tab stays, default 3600).
USAGE
}

dry=""
while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run) dry=1; shift ;;
    -h|--help) usage; exit 0 ;;
    --)        shift; break ;;
    -*)        echo "unknown flag: $1" >&2; usage >&2; exit 2 ;;
    *)         break ;;
  esac
done

# The worktree's top, not the directory: started in a subdirectory, it would
# otherwise not know the worktree it stands in.
root="$(cd "$(git -C "${1:-$PWD}" rev-parse --show-toplevel)" && pwd -P)"
here="$(cd "$(dirname "$0")" && pwd)"
herdr="${HERDR_BIN_PATH:-herdr}"
# Herdr App (herdr-core) sets no HERDR_ENV and has no herdr binary: its hc runs
# the same calls through herdr-hc.sh beside this file. HC_TERMINAL_ID is what
# the app exports into every terminal it starts.
if [ "${HERDR_ENV:-}" != 1 ] && [ -n "${HC_TERMINAL_ID:-}" ] \
  && command -v "${HC_BIN:-hc}" >/dev/null 2>&1; then
  herdr="$here/herdr-hc.sh"
fi
common="$(git -C "$root" rev-parse --git-common-dir)"
panes="$(cd "$root" && cd "$common" && pwd -P)/jaira/panes"
# Workers started on another machine (spawn.sh --on) are cleared away there, by
# the reap.sh there. Last, and with the lock let go: a slow machine holds up
# nothing here.
elsewhere() {
  if ls "${panes%/panes}/server"/* >/dev/null 2>&1; then "$here/server.sh" reap ${dry:+--dry-run} "$root" || true; fi
}
# No record, nothing to ask the forge about: the round costs nothing.
ls "$panes"/* >/dev/null 2>&1 || { elsewhere; exit 0; }
# One run at a time per repository: every person's cockpit and every teamlead
# start this, and two runs ask the forge twice and race each other over
# 'git worktree remove'. The lock is flock on reap.lock, held through fd 9 for
# as long as this shell lives: the kernel lets go of it when the run dies, so
# no lock is ever left over to take over. flock(1) where there is one, perl's
# flock on macOS, which ships no flock(1); with neither the run goes unlocked,
# as before. A second run while the first lives skips the round, the next one
# comes. --dry-run changes nothing and takes no lock.
if [ -z "$dry" ]; then
  exec 9>>"$(dirname "$panes")/reap.lock"
  if command -v flock >/dev/null 2>&1; then
    flock -n 9 || { echo "skipped: reap.sh runs already"; exit 0; }
  elif command -v perl >/dev/null 2>&1; then
    rc=0; perl -MFcntl=:flock -e 'open(my $f, ">>&=", 9) or exit 2; flock($f, LOCK_EX | LOCK_NB) or exit 1' || rc=$?
    [ "$rc" != 1 ] || { echo "skipped: reap.sh runs already"; exit 0; }
  fi
fi
# Everything below runs in a subshell without fd 9. An inherited one would keep
# the lock held by whatever outlives this run — 'jaira' starts a detached fetch
# and snapshot when they are due — and the next run would skip with nobody
# reaping. A subshell and not '{ ...; } 9>&-': there bash saves fd 9 in a copy,
# which bash 3.2, the one macOS ships, hands to every program it starts.
# In the background, so that a signal ends it together with this shell, see
# 'wait' at its end.
(
# $$ is the shell with the lock. A KILL ends that one alone, and the next run
# may be at work already: asked before every step that takes something away.
locked() { kill -0 $$ 2>/dev/null || exit 1; }
# A herdr that does not answer cannot tell a closed tab from an open one; read
# as closed, it would cost the worktree and the record of a tab still open.
herdr_up=""; "$herdr" tab list >/dev/null 2>&1 && herdr_up=1
# A record whose pane is bg-<id> is a background session of Claude Code, which
# claude-bg.sh answers for. 'ask_for <pane>' points $herdr at whoever has that
# pane, and fails when that one does not answer.
own_herdr="$herdr"; bg_up=""
ask_for() {
  case "$1" in
    bg-*) herdr="$here/claude-bg.sh"
          if [ -z "$bg_up" ]; then bg_up=no; "$herdr" tab list >/dev/null 2>&1 && bg_up=yes; fi
          [ "$bg_up" = yes ] ;;
    *)    herdr="$own_herdr"; [ -n "$herdr_up" ] ;;
  esac
}

field() { sed -n "s/^$1=//p" "$2" | head -1; }

# Sets top to the worktree a recorded folder is in: itself, or the one around
# it where spawn.sh --no-worktree ran in a subdirectory, which git tracks files
# in. Fails, with the reason in why, when it is no worktree of this repository:
# in a folder that lost its .git, git goes up and answers for whatever
# repository lies around it, which may be this one. Paths are compared as the
# shell spells them: git prints C:/... in Git Bash.
worktree_of() {
  local e
  why="$1 has no .git of its own that belongs to this repository"
  if ! e="$(LC_ALL=C git -C "$1" rev-parse --show-toplevel 2>&1)"; then
    # "(or any of the parent directories)": git refused nothing, it found none.
    case "$e" in *"(or any "*) ;; *) why="git cannot read $1: $(head -1 <<<"$e")" ;; esac
    return 1
  fi
  top="$(cd "$1" && cd "$(git rev-parse --show-toplevel)" && pwd -P)" || return 1
  [ "$(cd "$1" && cd "$(git rev-parse --git-common-dir)" && pwd -P)/jaira/panes" = "$panes" ] || return 1
  [ "$top" = "$(cd "$1" && pwd -P)" ] || [ -n "$(git -C "$1" ls-files | head -1)" ]
}

# Asks herdr about one pane or tab: 'hget pane get <id>'. Its answer lands in
# $hout, empty when herdr says the id does not exist - "not_found" is hc's
# kind, "pane_not_found" old herdr's code; not command_not_found and the like,
# which old herdr also has. Fails on any other failure, with its last line
# in $herr: a timeout or a restart says nothing about the tab, and read as
# closed it would cost the worktree of a worker still in it.
hget() {
  local e rc=0
  e="$(mktemp)"
  hout="$("$herdr" "$@" 2>"$e")" || rc=$?
  herr="$(tr -d '\r' <"$e")"; rm -f "$e"
  [ "$rc" != 0 ] || return 0
  case "$hout $herr" in *'"not_found"'*|*'"pane_not_found"'*) hout=""; return 0 ;; esac
  herr="$(printf '%s\n%s' "$hout" "$herr" | sed '/^$/d' | tail -1)"
  [ -n "$herr" ] || herr="exit $rc, no message"
  return 1
}

# A worker's tab parked in a person's lane (close-tab.sh wrote parked= into
# its record) stays while its prompt cache is warm, so a give-back reaches it.
# close-tab.sh --reap holds the rule when it closes: once the ticket is done or
# filed away, or the park is older than the cache window. Asked before any
# forge: a parked tab is closed whether or not a pull request exists.
for f in "$panes"/*; do
  [ -f "$f" ] || continue
  locked
  ask_for "$(field pane "$f")" || continue
  if ! grep -q '^parked=' "$f"; then
    # One that waits for an answer; asked=gone is a tab already closed.
    case "$(field lane "$f")" in worker|dispatch) ;; *) continue ;; esac
    [ "$(field asked "$f")" != gone ] || continue
    w="$(field worktree "$f")"
    [ -d "$w" ] || continue
    [ -n "$(jaira -C "$w" show "$(field ticket "$f")" --json 2>/dev/null | jaira json get question --default "" 2>/dev/null || true)" ] || continue
  fi
  pane="$(field pane "$f")"
  [ "$pane" != "${HERDR_PANE_ID:-${HC_TERMINAL_ID:-}}" ] || continue
  w="$(field worktree "$f")"
  [ -d "$w" ] || w="$root"
  # close-tab.sh would read the ticket off the board of the repository around
  # the folder, and cannot tell what the worker left there.
  if ! worktree_of "$w"; then echo "kept $(field ticket "$f"): $why"; continue; fi
  "$here/close-tab.sh" ${dry:+--dry-run} --reap --pane "$pane" "$(field ticket "$f")" "$w" || true
done
# Physical paths throughout: on macOS the temp directory is a symlink, and git
# reports the resolved path where cd keeps the one it was given.
# Seconds a .jaira/worktree-teardown may run before it counts as failed.
tsecs="${JAIRA_TEARDOWN_TIMEOUT:-300}"
case "$tsecs" in ''|*[!0-9]*|0) echo "JAIRA_TEARDOWN_TIMEOUT must be seconds above 0, not '$tsecs'" >&2; exit 2 ;; esac
main="$(cd "$(git -C "$root" worktree list --porcelain | sed -n '1s/^worktree //p')" && pwd -P)"

# Sets forge, repo, fork, ghhost, glhost, glrepo and ghwhy for the repository
# $root stands in. A further repository of .jaira/repos calls it with a root of
# its own.
# $1 is the forge where neither jaira.forge nor origin names one.
#
# The forge decides which tool asks about the pull request. 'jaira roles forge'
# settles it, for jaira-role-pr and the cockpit as well. glhost and glrepo are
# set where origin is an ssh alias: glab does not look one up, so it is told.
#
# Where the pull requests are, as jaira-role-pr settles it: origin's own
# repository, or its parent when origin is a fork. Named, never left to gh: in
# a fork clone without an upstream remote gh asks the fork, which has none.
read_forge() {
  local on origin gherr view=""
  repo=""; fork=""; ghwhy=""; ghhost=github.com; glhost=""; glrepo=""
  on="$(jaira -C "$root" roles forge ${1:+--default "$1"} --json 2>/dev/null)" || on='{}'
  forge="$(jaira json get forge --default "" <<<"$on")"
  origin="$(jaira json get repo --default "" <<<"$on")"
  if [ "$forge" = gitlab ]; then
    glhost="$(jaira json get host --default "" <<<"$on")"
    if [ -n "$glhost" ]; then
      # In a fork the merge requests are the parent's. Without an answer origin
      # is asked, and that fails the same way.
      view="$(glab repo view "$origin" -F json 2>/dev/null)" || view='{}'
      glrepo="$(jaira json get forked_from_project.path_with_namespace --default "" <<<"$view")"
      glrepo="${glrepo:+https://$glhost/$glrepo}"; glrepo="${glrepo:-$origin}"
      view=""
    fi
  fi
  if [ "$forge" = github ] && [ -n "$origin" ]; then
    gherr="$(mktemp)"
    if ! view="$(gh repo view "$origin" --json isFork,parent,nameWithOwner,url 2>"$gherr")"; then
      # Without an answer whether origin is a fork cannot be told: work is then
      # measured at origin, and a ticket that waits says why.
      ghwhy="gh repo view did not answer ($( (tail -1 "$gherr" || true) | tr -d '\r')), so whether origin is a fork cannot be told — if it is, work lands on its parent and this waits until gh works"
      view=""
    fi
    rm -f "$gherr"
  fi
  if [ -n "$view" ]; then
    ghhost="$(jaira json get url --default https://github.com/ <<<"$view" | sed -E 's#^[a-z]+://##; s#/.*##')"
    if [ "$(jaira json get isFork --default false <<<"$view")" = true ]; then
      repo="$(jaira json get parent.owner.login <<<"$view")/$(jaira json get parent.name <<<"$view")"
      fork=1
    else
      repo="$(jaira json get nameWithOwner <<<"$view")"
    fi
  fi
}
read_forge

# The head commit of the branch's merged pull request, or nothing. 'gh pr view
# <branch>' finds nothing in a fork clone, where the pull request lives on the
# upstream; 'gh pr list --head' finds it there as well.
merged_head() {
  case "$forge" in
    github) (cd "$root" && gh pr list --head "$1" --state merged --limit 1 --json headRefOid ${repo:+--repo "$repo"}) \
              | jaira json get 0.headRefOid --default "" ;;
    gitlab) (cd "$root" && glab mr list --source-branch "$1" --merged ${glrepo:+-R "$glrepo"} -F json) \
              | jaira json get 0.sha --default "" ;;
  esac
}


# The remote work lands on under none, as jaira-role-pr settles it: origin,
# or — where origin is a fork — the remote that points at its parent, so a
# fork clone measures the upstream it lands on and not its own fork, which
# never receives the landing. The parent is matched by URL first, then by
# asking gh what each remote's URL resolves to: a repository renamed or moved
# since the remote was added keeps its old URL, which GitHub redirects.
# Nothing when origin is a fork and no remote here points at its parent.
land_remote() {
  local r url pat
  if [ -z "$fork" ]; then echo origin; return; fi
  pat="[:/]$(printf '%s' "$repo" | sed 's/[.]/[.]/g')(\.git)?/?\$"
  for r in $(git -C "$root" remote); do
    url="$(git -C "$root" remote get-url "$r" 2>/dev/null || true)"
    if grep -qiE "$pat" <<<"$url"; then echo "$r"; return; fi
  done
  for r in $(git -C "$root" remote); do
    [ "$r" = origin ] && continue
    url="$(git -C "$root" remote get-url "$r" 2>/dev/null || true)"
    [ -n "$url" ] || continue
    if [ "$( (gh repo view "$url" --json nameWithOwner 2>/dev/null || true) | jaira json get nameWithOwner --default "" 2>/dev/null)" \
      = "$repo" ]; then echo "$r"; return; fi
  done
}

# That remote's default branch: <remote>/HEAD, which a clone sets, or
# <remote>/main or <remote>/master where it is missing (git init + remote add)
# or points at a branch that is gone; nothing when none of them is there.
default_base() {
  local r="$1" b
  [ -n "$r" ] || return 0
  # Full ref names throughout: --short would spell origin/X as remotes/origin/X
  # where a local branch is called origin/X.
  b="$(git -C "$root" symbolic-ref -q "refs/remotes/$r/HEAD" 2>/dev/null || true)"
  # <remote>/HEAD can dangle: the remote renamed its default branch and a
  # 'fetch --prune' took the old one away. Then fall back as if it were unset.
  if [ -n "$b" ] && ! git -C "$root" rev-parse --verify -q "$b" >/dev/null 2>&1; then b=""; fi
  if [ -z "$b" ]; then
    for b in "refs/remotes/$r/main" "refs/remotes/$r/master" ""; do
      [ -n "$b" ] && git -C "$root" rev-parse --verify -q "$b" >/dev/null 2>&1 && break
    done
  fi
  printf '%s' "$b"
}

# Under none: the branch's tip once the default branch ($3) contains it and a
# commit there names the ticket ($2), or nothing — not landed yet, or a branch
# with no work of its own yet, whose tip the default branch contains from the
# start. git does the search (--grep, in C) and hands over only the commits
# with a line naming the ticket; the subject check then reads those few,
# instead of every subject of the whole history passing through the shell on
# every run. --grep also matches a body line, so the subject is checked again.
# $4 stands in for the tip where the branch is gone: a further repository's may
# be deleted long before the ticket's worktree goes.
landed_head() {
  local base="$3" tip pat
  tip="$(git -C "$root" rev-parse --verify -q "refs/heads/$1" 2>/dev/null || true)"
  [ -n "$tip" ] || tip="${4:-}"
  pat="^[a-z]+\\(([^)]*[, ])?$2([, ][^)]*)?\\)!?:"
  if [ -n "$base" ] && [ -n "$tip" ] && git -C "$root" merge-base --is-ancestor "$tip" "$base" 2>/dev/null \
    && grep -qE "$pat" <<<"$(git -C "$root" log -E --grep="$pat" --format=%s "$tip" --)"; then
    echo "$tip"
  fi
}

# How work arrives on this board ('jaira roles list'): under none there is no
# pull request to ask about, and the default branch containing the branch's
# tip is what merged means.
# When it cannot be told, nothing is reaped and every ticket says why: read as
# person instead, a none board would wait for a pull request that never comes
# and say 'no merged pull request', which names the wrong cause.
# Read from the base work lands on — the parent's default branch where
# origin is a fork — as the gate reads it, never off this checkout's disk;
# the remote and its default branch once per run, not once per ticket.
landing="$(land_remote)"
landing_base="$(default_base "$landing")"
prmode=""; prwhy=""
prerr="$(mktemp)"
if roles="$( (cd "$root" && jaira roles list --json ${landing_base:+--base "$landing_base"}) 2>"$prerr")"; then
  prmode="$(jaira json get pr --default person <<<"$roles" 2>/dev/null)" \
    || prwhy="'jaira json get pr' cannot read what 'jaira roles list --json' printed — an older jaira? run 'jaira self upgrade'"
else
  prwhy="'jaira roles list' failed: $( (grep -v 'older version' "$prerr" || true) | tail -1)"
  [ "${prwhy%: }" != "$prwhy" ] && prwhy="${prwhy}no message (exit status only)"
fi
rm -f "$prerr"


# A worker passes its slug, in lower case, where a teamlead passes the handle:
# both name the same ticket. No associative array: macOS still ships bash 3.2.
# So does the full id, by its last six characters.
ticket_of() { field ticket "$1" | tr '[:lower:]' '[:upper:]' | sed 's/^.\{20\}\(.\{6\}\)$/\1/'; }

# Sets recs, wts, branch and lost for ticket $1: its records, its worktrees
# apart from the main one, the branch they have out, and why a recorded folder
# is no worktree.
scan_ticket() {
  local f w
  recs=(); wts=(); branch=""; lost=""
  for f in "$panes"/*; do
    [ -f "$f" ] && [ "$(ticket_of "$f")" = "$1" ] && recs+=("$f")
  done
  for f in "${recs[@]+"${recs[@]}"}"; do
    w="$(field worktree "$f")"
    [ -d "$w" ] || continue
    if ! worktree_of "$w"; then lost="$why"; continue; fi
    w="$top"
    # Neither the main worktree nor the one this runs in is ever removed.
    { [ "$w" = "$main" ] || [ "$w" = "$root" ]; } && continue
    case " ${wts[*]-} " in *" $w "*) continue ;; esac
    wts+=("$w")
    [ -n "$branch" ] || branch="$(git -C "$w" symbolic-ref --short HEAD 2>/dev/null || true)"
  done
  # The worktree went in an earlier round that could not finish: it left the
  # branch in the records.
  for f in "${recs[@]+"${recs[@]}"}"; do [ -n "$branch" ] || branch="$(field branch "$f")"; done
  [ -n "$branch" ] || branch="${JAIRA_BRANCH_PREFIX:-feat}/$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]')"
}
# A record can go while this reads (--dry-run takes no lock): no reason to stop.
tickets="$(for f in "$panes"/*; do [ ! -f "$f" ] || ticket_of "$f" || true; done | sort -u)"

# The repositories a ticket's work can be in: the board's own first, then what
# .jaira/repos names. Parallel arrays (bash 3.2): the directory, the name
# printed, why nothing can be told about it, its default branch where work
# lands (as a ref), and what its forge said — '<state> <sha> <branch>' a line.
rdir=("$root"); rname=("$(basename "$main")"); rwhy=(""); rbase=("$landing_base"); rsaid=("")
reposfile="$main/.jaira/repos"

# What the forge says about every ticket's branch in the repository $root, in
# one call: open and merged pull requests, newest first, into said. An answer
# not understood to the last entry fails with the reason in why: read as
# nothing there, it would cost the worktree of work still open.
ask_forge() {
  local q="" list="" b s i=0 out err rc=0 path="${glrepo#https://*/}"
  said=""; why=""
  case "$forge" in
    github)
      [ -n "$repo" ] || { why="${ghwhy:-it has no origin to ask github about}"; return 1; }
      while IFS= read -r b; do
        for s in OPEN MERGED; do
          q="$q a$i:pullRequests(headRefName:$b,states:$s,first:1,orderBy:{field:CREATED_AT,direction:DESC}){nodes{state sha:headRefOid branch:headRefName}}"
          i=$((i + 1))
        done
      done <<<"$quoted"
      q="{r:repository(owner:\"${repo%%/*}\",name:\"${repo#*/}\"){$q}}" ;;
    gitlab)
      # Host and project are glab's to work out from the remotes (:fullpath), as
      # for 'glab mr list': it fails where no remote is on a host it has a login
      # for, where a bare 'glab api' would ask gitlab.com.
      # One list per state, not one per branch: gitlab caps a query's complexity.
      list="$(tr '\n' ',' <<<"$quoted")"; list="${list%,}"
      for s in opened merged; do
        q="$q $s:mergeRequests(state:$s,sourceBranches:[$list],sort:CREATED_DESC,first:100){pageInfo{hasNextPage} nodes{state sha:diffHeadSha branch:sourceBranch}}"
      done
      q="query(\$p:ID!){r:project(fullPath:\$p){$q}}" ;;
    *) why="cannot tell the forge from origin; set it there with 'git config jaira.forge github' (or gitlab)"; return 1 ;;
  esac
  err="$(mktemp)"
  case "$forge" in
    github) out="$(cd "$root" && gh api graphql --hostname "$ghhost" -f query="$q" 2>"$err")" || rc=$? ;;
    gitlab) out="$(cd "$root" && glab api graphql ${glhost:+--hostname "$glhost"} -F p="${path:-:fullpath}" -f query="$q" 2>"$err")" || rc=$? ;;
  esac
  if [ "$rc" != 0 ]; then
    why="asking $forge failed: $(tr -s '[:space:]' ' ' <"$err" | head -c 300 | sed 's/^ //; s/ $//')"
    rm -f "$err"; return 1
  fi
  rm -f "$err"
  case "$out" in
    *'"errors":'*) why="$forge answered with an error: $(head -c 200 <<<"$out" | tr '\n' ' ')"; return 1 ;;
    *'"r":{'*) ;;
    *) why="$forge does not know the project, or this login may not see it"; return 1 ;;
  esac
  case "$out" in *'"hasNextPage":true'*) why="$forge has more than 100 merge requests of these branches"; return 1 ;; esac
  said="$(grep -oE '[{]"state":"[A-Za-z]+","sha":"[0-9a-f]+","branch":"[^"]*"[}]' <<<"$out" \
    | sed -E 's/^[{]"state":"([A-Za-z]+)","sha":"([0-9a-f]+)","branch":"(.*)"[}]$/\1 \2 \3/' || true)"
  if [ "$(grep -o '"state"' <<<"$out" | grep -c . || true)" != "$(grep -c . <<<"$said" || true)" ]; then
    why="cannot read what $forge answered: $(head -c 200 <<<"$out" | tr '\n' ' ')"; return 1
  fi
}

# Adds what .jaira/repos names on line $1 to the arrays above.
add_repo() {
  local name="$1" root d g forge repo fork ghwhy ghhost glhost glrepo base="" said="" why=""
  case "$name" in /*) d="$name" ;; *) d="$main/$name" ;; esac
  root="$d"
  if [ ! -d "$d" ]; then why="$d is not there"
  elif ! g="$(cd "$d" 2>/dev/null && pwd -P)"; then why="$d cannot be read"
  else
    d="$g"; root="$d"
    # In a folder without a .git of its own git answers for the repository
    # around it: the board's, whose merges say nothing about this one.
    g="$(git -C "$d" rev-parse --show-toplevel 2>/dev/null || true)"
    if [ -z "$g" ] || [ "$(cd "$g" && pwd -P)" != "$d" ]; then why="$d is no git repository of its own"
    else
      g="$(cd "$d" && cd "$(git rev-parse --git-common-dir)" && pwd -P)"
      # The board's own repository is asked already, and so is one named twice.
      case "$seen" in *"|$g|"*) return 0 ;; esac
      seen="$seen$g|"
    fi
  fi
  if [ -z "$why" ]; then
    read_forge "$boardforge"
    base="$(default_base "$(land_remote)")"
    if [ "$prmode" != none ]; then ask_forge || true
    else why="$ghwhy"; [ -n "$why" ] || [ -n "$base" ] || why="$nobase"; fi
  fi
  rdir+=("$root"); rname+=("$name"); rwhy+=("$why"); rbase+=("$base"); rsaid+=("$said")
}

reposwhy=""
nobase="cannot tell the default branch work lands on; run 'git remote set-head <remote> --auto' there, in a fork clone after 'git remote add upstream <the parent's URL>'"
if { [ -e "$reposfile" ] || [ -L "$reposfile" ]; } && [ -z "$prwhy" ]; then
  if ! repolines="$(cat "$reposfile" 2>/dev/null)"; then
    reposwhy="$reposfile cannot be read"
  else
    # Every ticket's branch, as GraphQL strings, before the forge is asked.
    quoted="$(for t in $tickets; do scan_ticket "$t"; printf '%s\n' "$branch"; done \
      | sort -u | sed 's/["\\]/\\&/g; s/.*/"&"/')"
    boardforge="$(git -C "$root" config jaira.forge 2>/dev/null || true)"
    seen="|$(cd "$panes/../.." && pwd -P)|"
    while IFS= read -r l; do
      l="$(sed -E 's/^[[:space:]]+//; s/[[:space:]]+$//' <<<"$l")"
      case "$l" in ''|'#'*) continue ;; esac
      add_repo "$l"
    done <<<"$repolines"
    # Alone, the board's repository is asked as if there were no file.
    if [ "${#rdir[@]}" -gt 1 ]; then
      if [ "$prmode" = none ]; then
        rwhy[0]="$ghwhy"; [ -n "$ghwhy" ] || [ -n "$landing_base" ] || rwhy[0]="$nobase"
      elif ask_forge; then rsaid[0]="$said"
      else rwhy[0]="$why"; fi
    fi
  fi
fi

# With further repositories: sets heads, the merged head of ticket $1's branch
# per repository (empty: nothing merged there), or prints why the ticket stays
# and fails. Unmerged commits where nothing was merged are the caller's check.
heads_in_repos() {
  local k h any="" open="" said
  heads=()
  for k in "${!rdir[@]}"; do
    if [ -n "${rwhy[$k]}" ]; then echo "kept $1: ${rname[$k]}: ${rwhy[$k]}"; return 1; fi
    if [ "$prmode" = none ]; then
      h="$(root="${rdir[$k]}"; landed_head "$branch" "$1" "${rbase[$k]}" "${rbase[$k]}")"
    else
      # The branch is the rest of the line, compared as a string.
      said="$(b="$branch" awk '{ s = tolower($1); h = $2; sub(/^[^ ]+ [^ ]+ /, ""); if ($0 == ENVIRON["b"]) print s, h }' <<<"${rsaid[$k]}")"
      if grep -qv '^merged ' <<<"$said" && [ -n "$said" ]; then open="${open:-${rname[$k]}}"; fi
      h="$(sed -n 's/^merged //p' <<<"$said" | head -1)"
    fi
    heads+=("$h")
    [ -z "$h" ] || any="${any:+$any, }${rname[$k]}"
  done
  if [ -n "$open" ]; then echo "waiting $1: $open: $branch has an open pull request"; return 1; fi
  if [ -z "$any" ]; then
    if [ "$prmode" = none ]; then echo "waiting $1: $branch has not landed in any repository of .jaira/repos"
    else echo "waiting $1: $branch has no merged pull request in any repository of .jaira/repos"; fi
    return 1
  fi
  [ -z "$dry" ] || echo "merged $1: $any"
}

# Sets for ticket $1: xwts, its worktrees in the further repositories; xrep,
# the repository of each; xmain, the main checkouts there that have the branch
# out — looked at like the others, never removed; rstay, per repository, whether
# its main checkout is one of them. A worktree there that is registered but
# missing goes into lost.
scan_repos() {
  local k l w b f g first id
  id="$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]')"
  xwts=(); xrep=(); xmain=(); rstay=("")
  for k in "${!rdir[@]}"; do
    [ "$k" != 0 ] || continue
    rstay+=(""); first=1; w=""
    # Entries end with a blank line; $(...) takes the last one away.
    while IFS= read -r l; do
      case "$l" in
        "worktree "*) w="${l#worktree }"; b="" ;;
        "branch "*)   b="${l#branch refs/heads/}" ;;
        detached)     b="|detached" ;;
        "")
          # Registered, but not there: deleted, moved or on a disk not mounted.
          # Nothing can be checked, and git would not let go of the branch.
          if [ -n "$w" ] && [ ! -d "$w" ]; then
            [ "$b" != "$branch" ] || lost="${rname[$k]}: its worktree $w is not there; if it was deleted, run 'git worktree prune' there"
          elif [ -n "$w" ]; then
            # Detached in the middle of a rebase or a bisect of the branch, it
            # is still the branch's checkout.
            if [ "$b" = "|detached" ]; then
              g="$(git -C "$w" rev-parse --absolute-git-dir 2>/dev/null || true)"
              for f in rebase-merge/head-name rebase-apply/head-name BISECT_START; do
                [ "$(sed 's#^refs/heads/##' "$g/$f" 2>/dev/null)" != "$branch" ] || b="$branch"
              done
            fi
            w="$(cd "$w" && pwd -P)"
            if [ -n "$first" ]; then
              if [ "$b" = "$branch" ]; then rstay[$k]=1; xmain+=("$w"); fi
            elif [ "$b" = "$branch" ] || in_wts "$w" \
              || { [ "$b" = "|detached" ] && printf '%s' "$w" | tr '[:upper:]' '[:lower:]' | grep -qE "(^|[/-])$id(/|\$)"; }; then
              xwts+=("$w"); xrep+=("${rdir[$k]}")
            fi
          fi
          first=""; w="" ;;
      esac
    done <<<"$(git -C "${rdir[$k]}" worktree list --porcelain)"$'\n'
  done
}

# Whether $1 lies inside one of the ticket's own worktrees, which take it along
# when they go.
in_wts() {
  local w
  for w in "${wts[@]+"${wts[@]}"}"; do case "$1" in "$w"/*) return 0 ;; esac; done
  return 1
}

# Prints why worktree $1 cannot go: a repository inside it — a clone, a bare
# one, a submodule's, a worktree of something else — would be deleted with it,
# and git status does not show it where its path is ignored. Never judged by
# what it holds: whoever knows it looks. The ticket's worktrees of the further
# repositories do not count, they are checked and removed on their own.
nested() {
  local g d w all
  if [ -d "$(git -C "$1" rev-parse --absolute-git-dir)/modules" ]; then
    echo "$1 has submodules, whose repositories would go with it: look what is in them, then remove it"; return
  fi
  if ! all="$(find "$1" -mindepth 2 \( -name .git -prune -o -type d -name objects \) -print 2>/dev/null)"; then
    echo "cannot read all of $1"; return
  fi
  while IFS= read -r g; do
    [ -n "$g" ] || continue
    d="${g%/*}"
    # A bare repository has refs and HEAD beside objects; source may have the
    # first two. HEAD can be a symlink to a ref that is packed: -e alone misses it.
    case "$g" in */objects) [ -d "$d/refs" ] && { [ -e "$d/HEAD" ] || [ -L "$d/HEAD" ]; } || continue ;; esac
    for w in "${xwts[@]+"${xwts[@]}"}"; do [ "$w" != "$d" ] || continue 2; done
    echo "$d is a repository of its own and would go with $1: look what is in it, then remove it"; return
  done <<<"$all"
}

# The scratch folders of the Claude Code sessions started in worktree $1, each
# as '<session id> <folder>'. Claude Code keeps a transcript per session, in a
# folder named after the directory the session started in with a dash for every
# character but letters and digits, a name over 200 characters cut there and
# given a hash; two directories can share that name, so the transcript's first
# cwd has to be the worktree. The transcript names the scratch folder in a key
# of its own; where a command's output quotes that key, its quotes are escaped
# and do not match. The session's second folder, its background output, has its
# id.
scratch_of() {
  local enc f id d uid
  uid="$(id -u)"
  # In bytes, or the locale decides: a letter's further UTF-8 bytes go first,
  # which leaves one dash per letter. One of four bytes, an emoji, counts as two.
  enc="$(LC_ALL=C tr -d '\200-\277' <<<"$1" | LC_ALL=C sed $'s/[\360-\367]/--/g; s/[^A-Za-z0-9]/-/g')"
  # From here on a pattern: it holds nothing the shell would read otherwise.
  [ "${#enc}" -le 200 ] || enc="${enc:0:200}-*"
  for f in "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/projects/"$enc/*.jsonl; do
    [ -f "$f" ] || continue
    enc="$(basename "$(dirname "$f")")"
    [ "$(grep -m1 -oE '"cwd":"[^"]*"' "$f" | head -1)" = "\"cwd\":\"$1\"" ] || continue
    id="$(basename "$f" .jsonl)"
    while IFS= read -r d; do
      d="${d#*:\"}"; d="${d%/scratchpad\"}"
      # Only the two shapes Claude Code makes, whatever a transcript says.
      [[ "$d" =~ ^(/.*/claude-$uid)/(s/[0-9]+|"$enc/$id")$ ]] || continue
      printf '%s\n' "$id $d" "$id ${BASH_REMATCH[1]}/$enc/$id"
    done < <(grep -oE '"scratchpadDirectory":"[^"\\]*/scratchpad"' "$f" || true)
  done | sort -u | while read -r id d; do
    if [ -d "$d" ] && [ ! -L "$d" ] && [ -O "$d" ]; then printf '%s %s\n' "$id" "$d"; fi
  done
}

# Whether something alive still uses scratch folder $2 of session $1: the
# session itself, which names the folder nowhere a process list shows it but
# has a file with its pid under sessions/; a process that has the folder as its
# directory, has a file in it open, or names it in its command line or
# environment, or a container that has it mounted. What Claude Code's session
# started names it in its environment. The patterns name no single folder, so
# the scan never finds itself. Where neither /proc nor lsof can say, it is.
scratch_used() {
  local uid key f out=""
  uid="$(id -u)"; key="${2##*/claude-$uid/}"
  for f in "${CLAUDE_CONFIG_DIR:-$HOME/.claude}"/sessions/*.json; do
    [ -f "$f" ] && grep -qF "\"sessionId\":\"$1\"" "$f" || continue
    kill -0 "$(jaira json get pid --default "" <"$f" 2>/dev/null)" 2>/dev/null && return 0
  done
  named() { grep -aoE "/claude-$uid/(s/[0-9]+|[^/]+/[0-9a-f-]+)" | sort -u || true; }
  if [ -e /proc/self/cwd ]; then
    out="$({ ls -l /proc/[0-9]*/cwd /proc/[0-9]*/exe /proc/[0-9]*/fd
             cat /proc/[0-9]*/cmdline /proc/[0-9]*/environ | tr '\0' '\n'; } 2>/dev/null | named)"
  elif command -v lsof >/dev/null 2>&1; then
    out="$({ lsof -w -Fn; ps -axo command; } 2>/dev/null | named)"
  else return 0; fi
  grep -qxF -- "/claude-$uid/$key" <<<"$out" || [ -n "$("$here/busy.sh" "$2" </dev/null)" ]
}

for t in $tickets; do
  locked
  scan_ticket "$t"

  if [ -n "$prwhy" ]; then
    echo "kept $t: cannot tell how work arrives on this board — $prwhy"; continue
  fi
  if [ -n "$reposwhy" ]; then echo "kept $t: $reposwhy"; continue; fi
  if [ "${#rdir[@]}" -gt 1 ]; then
    heads_in_repos "$t" || continue
  elif [ "$prmode" = none ]; then
    lr="$landing"
    if [ -z "$lr" ]; then
      echo "waiting $t: no remote here points at $repo, where work lands; add one ('git remote add upstream <its URL>')"; continue
    fi
    base="$landing_base"
    if [ -z "$base" ]; then
      echo "waiting $t: cannot tell $lr's default branch; run 'git remote set-head $lr --auto'"; continue
    fi
    head="$(landed_head "$branch" "$t" "$base")"
    if [ -z "$head" ]; then echo "waiting $t: $branch has not landed on $lr's default branch${ghwhy:+; $ghwhy}"; continue; fi
  else
    if [ -z "$forge" ]; then
      echo "kept $t: cannot tell the forge from origin; set it with 'git config jaira.forge github' (or gitlab)"; continue
    fi
    if ! head="$(merged_head "$branch" 2>/dev/null)"; then
      echo "kept $t: asking $forge about $branch failed"; continue
    fi
    # Work still under way, the usual case: named, but not as something kept.
    if [ -z "$head" ]; then echo "waiting $t: $branch has no merged pull request"; continue; fi
  fi
  [ "${#rdir[@]}" -gt 1 ] || heads=("$head")

  # A merged pull request is not the end when the ticket came back: a person
  # gave it back and its worker answers there. Filed away reads as done; a
  # ticket the board does not know is not waiting for anything.
  rc=0; shown="$(jaira -C "$root" show "$t" --json 2>/dev/null)" || rc=$?
  if [ "$rc" = 0 ]; then
    lane="$(jaira json get status --default "" <<<"$shown")"
    if [ "$lane" != done ]; then echo "kept $t: the ticket is in $lane, not done"; continue; fi
  elif [ "$rc" != 5 ]; then
    echo "kept $t: jaira show $t failed (exit $rc)"; continue
  fi
  # A worker of several tickets stays until the last one is done.
  open=""
  for more in $(for f in "${recs[@]+"${recs[@]}"}"; do field also "$f" | tr ',' ' '; done); do
    rc=0; shown="$(jaira -C "$root" show "$more" --json 2>/dev/null)" || rc=$?
    [ "$rc" = 5 ] || { [ "$rc" = 0 ] && { [ "$(jaira json get status --default "" <<<"$shown")" = done ] \
      || [ -n "$(jaira json get rejected.kind --default "" <<<"$shown")" ]; }; } \
      || { open="$more"; break; }
  done
  if [ -n "$open" ]; then echo "kept $t: its worker carries $open too, which is not done"; continue; fi

  # A squash or rebase merge leaves the branch unmerged in git's eyes, so the
  # pull request's head is the measure: anything past it was never merged. A
  # head that was never fetched cannot be compared either, and is kept alike.
  # Each repository measures its own branch; one that merged nothing keeps the
  # ticket once its branch holds commits the default branch does not have.
  ahead=""
  for k in "${!rdir[@]}"; do
    tip="$(git -C "${rdir[$k]}" rev-parse --verify -q "refs/heads/$branch")" || continue
    head="${heads[$k]}"; in=""; [ "${#rdir[@]}" -eq 1 ] || in="${rname[$k]}: "
    if [ -z "$head" ] && [ -z "${rbase[$k]}" ]; then ahead="$in$nobase"
    elif [ -z "$head" ]; then
      git -C "${rdir[$k]}" merge-base --is-ancestor "$tip" "${rbase[$k]}" 2>/dev/null \
        || ahead="$in$branch has commits that were never merged"
    elif [ "$tip" != "$head" ] && ! git -C "${rdir[$k]}" merge-base --is-ancestor "$tip" "$head" 2>/dev/null; then
      ahead="$in$branch is not at the merged head ${head:0:12}"
    fi
    [ -z "$ahead" ] || break
  done
  if [ -n "$ahead" ]; then echo "kept $t: $ahead"; continue; fi

  scan_repos "$t"
  dirty="$lost"
  for w in "${wts[@]+"${wts[@]}"}" "${xwts[@]+"${xwts[@]}"}" "${xmain[@]+"${xmain[@]}"}"; do
    [ -z "$dirty" ] || break
    # A detached HEAD — a rebase paused, a commit checked out — may carry
    # commits no branch holds, and removing the worktree would lose them.
    if ! git -C "$w" symbolic-ref -q HEAD >/dev/null; then dirty="$w has a detached HEAD"; break; fi
    # What no commit and no ref holds: the rule close-tab.sh asks as well.
    # --force below would delete it.
    if ! d="$("$here/uncommitted.sh" "$w")"; then dirty="git status failed in $w"; break; fi
    if [ -n "$d" ]; then dirty="$w has uncommitted changes: $d"; break; fi
    # Something still running there — a job, a container, a lock a worker
    # set — would die with the tab or lose its worktree: busy.sh's rule, the
    # one close-tab.sh asks as well.
    b="$("$here/busy.sh" "$w")"
    if [ -n "$b" ]; then dirty="$b"; break; fi
  done
  if [ "${#rdir[@]}" -gt 1 ] && [ -z "$dirty" ]; then
    # Not the main checkouts: they stay, and so does what is in them.
    for w in "${wts[@]+"${wts[@]}"}" "${xwts[@]+"${xwts[@]}"}"; do
      dirty="$(nested "$w")"
      [ -z "$dirty" ] || break
    done
  fi
  if [ -n "$dirty" ]; then echo "kept $t: ${dirty% }"; continue; fi
  mute=""
  for f in "${recs[@]}"; do ask_for "$(field pane "$f")" || { mute="$herdr"; break; }; done
  if [ -n "$mute" ]; then echo "kept $t: herdr not reachable ($mute)"; continue; fi

  # What .jaira/worktree-setup built for a worktree — a container stack, its
  # ports and volumes — .jaira/worktree-teardown takes down again, called with
  # the arguments spawn.sh gave the setup and wrote down in the worktree's
  # git directory (jaira-setup). Never worked out from the worktree's name: a
  # worktree made from another one is named after both, and a wrong slug tears
  # down another ticket's stack. A worktree with no record had no setup run by
  # spawn.sh, and its teardown is not called. Checked before a tab closes.
  teardown="$main/.jaira/worktree-teardown"; targs=()
  if [ -e "$teardown" ]; then
    for w in "${wts[@]+"${wts[@]}"}"; do
      rec="$(git -C "$w" rev-parse --absolute-git-dir 2>/dev/null)/jaira-setup"
      [ -f "$rec" ] || continue
      targs+=("$(field worktree "$rec")" "$(field slug "$rec")" "$(field offset "$rec")" "$(field root "$rec")")
    done
  fi
  # What follows is asked only where a teardown is due: a worktree without a
  # record needs no teardown, and nothing about it keeps the ticket.
  # Bounded: the cockpit runs this every ten minutes under reap.lock, and a
  # teardown that hangs would hold the lock and stop every later round.
  # timeout(1) is coreutils; macOS ships it as gtimeout, if at all, and Git
  # Bash may find Windows' own timeout.exe first, which takes no -k: a
  # candidate is used only once it ran a bounded 'true'. Ten seconds, not
  # one: a working timeout returns as soon as 'true' does, and on a loaded
  # machine a second is too little to start it, which read as no timeout(1).
  if [ "${#targs[@]}" -gt 0 ]; then
    if [ ! -x "$teardown" ]; then
      echo "kept $t: $teardown is not executable: chmod +x it, or remove it"; continue
    fi
    # Every one on PATH, not the first: timeout.exe may stand before
    # coreutils' own.
    tbin=""
    while IFS= read -r c; do
      if "$c" -k 1 10 true </dev/null >/dev/null 2>&1; then tbin="$c"; break; fi
    done < <(type -ap timeout gtimeout)
    if [ -z "$tbin" ]; then
      echo "kept $t: no timeout(1) that takes -k to bound $teardown: install coreutils"; continue
    fi
  fi

  failed=""; gone=()
  for f in "${recs[@]}"; do
    pane="$(field pane "$f")"; lane="$(field lane "$f")"
    if [ "$pane" = "${HERDR_PANE_ID:-${HC_TERMINAL_ID:-}}" ]; then continue; fi
    gone+=("$f")
    ask_for "$pane" || true # answered a moment ago, above
    # The person may have closed the tab already; that is the job done. A
    # record outlives its tab by days, and herdr hands its ids out again after
    # a restart: a tab not labelled as spawn.sh labelled ours is somebody
    # else's, and ours is gone. Only herdr's own not_found says so: a herdr
    # that gave no answer keeps everything for the next round.
    if ! hget pane get "$pane"; then echo "kept $t: herdr gave no answer for pane $pane ($herr)"; failed=1; break; fi
    tab="$(jaira json get result.pane.tab_id --default "" <<<"$hout" 2>/dev/null || true)"
    label=""
    if [ -n "$tab" ]; then
      if ! hget tab get "$tab"; then echo "kept $t: herdr gave no answer for tab $tab ($herr)"; failed=1; break; fi
      label="$(jaira json get result.tab.label --default "" <<<"$hout" 2>/dev/null || true)"
    fi
    # A background session goes by its id, which is never handed out again; a
    # person may have renamed it.
    case "$pane" in bg-*) label="$(field ticket "$f")/$lane" ;; esac
    if [ -n "$tab" ] && [ "$label" = "$(field ticket "$f")/$lane" ]; then
      if [ -n "$dry" ]; then echo "would close $t/$lane $pane"; continue; fi
      locked
      if ! "$herdr" tab close "$tab" >/dev/null 2>&1; then
        echo "kept $t: closing $pane failed"; failed=1; break
      fi
      echo "closed $t/$lane $pane"
    fi
  done
  # A tab still open has claude sitting in the worktree: leave it standing.
  [ -z "$failed" ] || continue

  # Torn down once no tab has claude in the worktree any more, and before git
  # takes the worktree away: a teardown may need what is in it (a compose
  # file, its .env). Its output goes to stderr — stdout is the line protocol
  # above. One that fails keeps the worktree, the branch and the records, so
  # the next round calls it again: a teardown has to bear being called twice.
  i=0
  while [ "$i" -lt "${#targs[@]}" ]; do
    w="${targs[$i]}"; s="${targs[$((i + 1))]}"; o="${targs[$((i + 2))]}"; r="${targs[$((i + 3))]}"; i=$((i + 4))
    if [ -n "$dry" ]; then echo "would tear down $w"; continue; fi
    locked
    # timeout signals the teardown's whole process group, so what it started
    # (docker compose) goes with it; -k kills what ignores the TERM.
    rc=0; "$tbin" -k 10 "$tsecs" "$teardown" "$w" "$s" "$o" "$r" </dev/null >&2 || rc=$?
    if [ "$rc" = 0 ]; then echo "tore down $w"
    elif [ "$rc" = 124 ] || [ "$rc" = 137 ]; then
      echo "kept $t: teardown failed: $teardown $w $s $o $r (timed out after ${tsecs}s)"; failed=1; break
    else echo "kept $t: teardown failed: $teardown $w $s $o $r (exit $rc)"; failed=1; break; fi
  done
  [ -z "$failed" ] || continue

  # Only the worktree knows its branch, and a round can stop between removing
  # the one and deleting the other: written down for the round that goes on.
  if [ -z "$dry" ]; then
    for f in "${recs[@]}"; do
      if [ -f "$f" ] && [ -z "$(field branch "$f")" ]; then printf 'branch=%s\n' "$branch" >>"$f"; fi
    done
  fi

  # The further repositories' worktrees first: one may lie inside the ticket's
  # own, and only its repository can take it away properly.
  i=0
  for w in "${xwts[@]+"${xwts[@]}"}"; do
    r="${xrep[$i]}"; i=$((i + 1))
    locked
    if [ -n "$dry" ]; then echo "would remove $w"
    # The teardown may have removed it already.
    elif [ ! -e "$w" ] && ! grep -qxF -- "worktree $w" <<<"$(git -C "$r" worktree list --porcelain)"; then continue
    elif git -C "$r" worktree remove --force "$w" >/dev/null; then echo "removed $w"
    else echo "kept $t: removing $w failed"; failed=1; fi
  done
  [ -z "$failed" ] || continue

  for w in "${wts[@]+"${wts[@]}"}"; do
    if [ -n "$dry" ]; then echo "would remove $w"; continue; fi
    locked
    # --force for the .jaira/ files the check above lets through.
    if git -C "$root" worktree remove --force "$w" >/dev/null; then echo "removed $w"
    else echo "kept $t: removing $w failed"; failed=1; fi
  done
  # The scratch folders of the sessions that worked there, once the worktree is
  # gone: one that stays may get another session. Read off the records and not
  # off wts, so a round that finds the worktree gone already still comes here.
  seen=" "
  for f in "${recs[@]}"; do
    [ -z "$failed" ] || break
    w="$(field worktree "$f")"
    # The path as Claude Code spelled it, links resolved; its folder is gone.
    w="$(cd "$(dirname "$w")" 2>/dev/null && pwd -P)/$(basename "$w")"
    case "$seen" in *" $w "*) continue ;; esac
    seen="$seen$w "
    if [ -e "$w" ]; then
      [ -n "$dry" ] || continue
      case " ${wts[*]-} " in *" $w "*) ;; *) continue ;; esac
    fi
    while read -r id d; do
      [ -n "$d" ] || continue
      if scratch_used "$id" "$d"; then echo "kept $t: $d is still in use"; [ -n "$dry" ] || failed=1; continue; fi
      if [ -n "$dry" ]; then echo "would remove $d"; continue; fi
      locked
      # Go's module cache makes its directories read-only.
      find "$d" -type d ! -perm -u+rwx -exec chmod u+rwx {} + 2>/dev/null || true
      if rm -rf "$d" 2>/dev/null; then echo "removed $d"
      else echo "kept $t: removing $d failed"; failed=1; fi
    done <<<"$(scratch_of "$w")"
  done
  locked
  # A branch checked out in a worktree that stays — the main one, or the one
  # this runs in — stays with it.
  if [ -z "$failed" ] && git -C "$root" show-ref -q --verify "refs/heads/$branch" \
    && [ "$(git -C "$root" symbolic-ref -q --short HEAD)" != "$branch" ] \
    && [ "$(git -C "$main" symbolic-ref -q --short HEAD)" != "$branch" ]; then
    if [ -n "$dry" ]; then echo "would delete branch $branch"
    # -D, because a squash merge is no merge to git; the head check above
    # stands in for the one -d would make.
    elif git -C "$root" branch -D "$branch" >/dev/null; then echo "deleted branch $branch"
    else echo "kept $t: deleting branch $branch failed"; failed=1; fi
  fi
  # After everything of the board's: under none a branch in a further
  # repository is part of how the next round knows that the work landed.
  if [ -z "$failed" ]; then
    for k in "${!rdir[@]}"; do
      [ "$k" != 0 ] && [ -z "${rstay[$k]}" ] || continue
      git -C "${rdir[$k]}" show-ref -q --verify "refs/heads/$branch" || continue
      if [ -n "$dry" ]; then echo "would delete branch $branch in ${rname[$k]}"
      elif git -C "${rdir[$k]}" branch -D "$branch" >/dev/null; then echo "deleted branch $branch in ${rname[$k]}"
      else echo "kept $t: deleting branch $branch in ${rname[$k]} failed"; failed=1; fi
    done
  fi
  # The records go last: one left behind brings the next round back to what
  # failed, where a record gone first left the worktree standing for good.
  [ -n "$dry$failed" ] || rm -f "${gone[@]+"${gone[@]}"}"
done
) 9>&- &
body=$!
# 'wait' returns for a signal at once, where a foreground child would hold it
# up. The subshell ends first, then the lock goes with this shell, which exits
# with 128 + the signal, as 'wait' says it. A program the subshell was waiting
# for, a teardown say, comes to its own end without the lock.
trap 'kill "$body" 2>/dev/null || true; wait "$body" 2>/dev/null || true' HUP INT TERM
rc=0; wait "$body" || rc=$?
trap - HUP INT TERM
[ "$rc" = 0 ] || exit "$rc"
[ -n "$dry" ] || exec 9>&-
elsewhere
exit 0
