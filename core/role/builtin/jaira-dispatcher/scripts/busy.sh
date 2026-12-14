#!/usr/bin/env bash
# Whether something still runs in a worktree: the one rule close-tab.sh and
# reap.sh both ask before they close a tab or remove a worktree.
# Usage: busy.sh <dir>
set -uo pipefail

case "${1:-}" in
  ""|-h|--help)
    cat <<'USAGE'
busy.sh <dir>

Prints 'busy: <reason>' when something still works in the worktree <dir>
stands in, nothing when it is idle. Asked in this order, the first answer wins:

  - a lock: the file jaira-busy in the worktree's git directory
    ($(git rev-parse --git-dir)/jaira-busy). A worker writes it before a long
    job whose result git does not hold — a render, an export into a
    gitignored folder — and removes it when the job is done; its first line
    is the reason printed. Nothing else removes it.
  - a process whose working directory is the worktree or below it, except
    claude itself (named claude, or run from its versioned binary under
    .../claude/versions/), a shell (bash, sh, dash, zsh, fish, ksh), a direct child of
    claude (its MCP and language servers, which end with it) and this script's
    own ancestors (close-tab.sh, run by the worker from its own worktree). A
    job the Bash tool started is claude's grandchild and counts. Read from
    /proc; on macOS from lsof where it is installed; with neither, not asked.
  - a running container with a bind mount of the worktree or below it that is
    a one-off ('docker compose run', label com.docker.compose.oneoff=True) or
    belongs to no compose project. Docker Desktop on WSL names a bind source
    /run/desktop/mnt/host/wsl/docker-desktop-bind-mounts/<distro>/<hash>;
    the path it stands for is read back from this distro's mount table
    (/mnt/wsl/docker-desktop-bind-mounts/<distro>/<hash>). The services of a stack
    .jaira/worktree-setup started are .jaira/worktree-teardown's to stop and
    do not count. Without docker, or with a daemon that does not answer
    within 20 seconds, not asked.

What cannot be read — a process gone during the scan, another user's
working directory — is skipped: keeping a worktree one round too long is
better than removing it under a running job, and a scan that fails half way
must not stop the caller.

Exit 0, also when busy; 2 without <dir>.
USAGE
    [ -n "${1:-}" ] && exit 0 || exit 2 ;;
esac

# Physical paths: /proc and lsof report the resolved directory. A directory
# that is gone holds nothing to run in.
w="$(cd "$1" 2>/dev/null && pwd -P)" || exit 0
top="$(git -C "$w" rev-parse --show-toplevel 2>/dev/null)" && w="$(cd "$top" && pwd -P)"
gd="$(git -C "$w" rev-parse --absolute-git-dir 2>/dev/null || true)"
# Out of the worktree: what this script starts must not stand in it.
cd /

# Under the worktree: the directory itself or a path below it, never a sibling
# whose name only begins the same (jaira-ab12cd2 beside jaira-ab12cd).
under() { [ "$1" = "$w" ] || [ "${1#"$w"/}" != "$1" ]; }

if [ -n "$gd" ] && [ -f "$gd/jaira-busy" ]; then
  why="$(head -1 "$gd/jaira-busy" 2>/dev/null | tr -d '\r')"
  echo "busy: ${why:-locked} (lock $gd/jaira-busy; remove it once the job is done)"
  exit 0
fi

comm_of() {
  if [ -r "/proc/$1/comm" ]; then cat "/proc/$1/comm" 2>/dev/null
  else ps -o comm= -p "$1" 2>/dev/null | sed 's#.*/##'; fi
}
ppid_of() {
  if [ -r "/proc/$1/stat" ]; then sed 's/.*) [A-Za-z] \([0-9]*\).*/\1/' "/proc/$1/stat" 2>/dev/null
  else ps -o ppid= -p "$1" 2>/dev/null | tr -d ' '; fi
}

# claude by its name, or by its binary where it was started through the
# versioned path (~/.local/share/claude/versions/<ver>): comm is then <ver>.
is_claude() {
  local e
  [ "$(comm_of "$1")" = claude ] && return 0
  e="$(readlink "/proc/$1/exe" 2>/dev/null || ps -o comm= -p "$1" 2>/dev/null)"
  case "$e" in */claude/versions/*) return 0 ;; esac
  return 1
}

# This script and every process above it: the caller asks from inside the
# worktree as often as not.
mine=" "
p=$$
while [ -n "$p" ] && [ "$p" -gt 1 ] 2>/dev/null; do
  mine="$mine$p "
  p="$(ppid_of "$p" || true)"
done

# A process in the worktree that counts, or nothing.
counts() {
  local pid="$1" c pp
  case "$mine" in *" $pid "*) return 1 ;; esac
  c="$(comm_of "$pid")" || return 1
  case "${c#-}" in ""|bash|sh|dash|zsh|fish|ksh) return 1 ;; esac
  is_claude "$pid" && return 1
  pp="$(ppid_of "$pid")" || return 1
  [ -n "$pp" ] && is_claude "$pp" && return 1
  echo "busy: process $pid ($c) runs in $2"
}

if [ -d /proc/self ] && [ -e /proc/self/cwd ]; then
  for d in /proc/[0-9]*; do
    cwd="$(readlink "$d/cwd" 2>/dev/null)" || continue
    under "$cwd" || continue
    counts "${d#/proc/}" "$cwd" && exit 0
  done
elif command -v lsof >/dev/null 2>&1; then
  pid=""
  while IFS= read -r l; do
    case "$l" in
      p*) pid="${l#p}" ;;
      n*) under "${l#n}" && counts "$pid" "${l#n}" && exit 0 ;;
    esac
  done < <(lsof -w -a -d cwd -Fpn 2>/dev/null)
fi

# docker under a bound: the caller holds reap.lock, and a daemon that hangs
# (Docker Desktop starting) would stall every later round. A timeout reads as
# a docker that does not answer. timeout(1) only where it takes -k (coreutils,
# gtimeout on macOS); Windows' timeout.exe does not.
command -v docker >/dev/null 2>&1 || exit 0
dk=(docker)
while IFS= read -r c; do
  if "$c" -k 1 10 true </dev/null >/dev/null 2>&1; then dk=("$c" -k 5 20 docker); break; fi
done < <(type -ap timeout gtimeout 2>/dev/null)
if ids="$("${dk[@]}" ps -q 2>/dev/null)" && [ -n "$ids" ]; then
  # One line per container: name, compose project, one-off, then every mount
  # source, split by the unit separator. Not a tab: read folds runs of a
  # whitespace separator into one, and an empty project would vanish.
  us=$'\x1f'
  # Docker Desktop's alias of a bind source -> the path it stands for, from
  # the mount table: field 4 is the path in the distro, field 5 the alias.
  mi="${JAIRA_MOUNTINFO:-/proc/self/mountinfo}"
  real_of() {
    local r
    case "$1" in
      /run/desktop/mnt/host/wsl/docker-desktop-bind-mounts/*/*) ;;
      *) printf '%s\n' "$1"; return ;;
    esac
    r="$(awk -v m="/mnt/wsl/${1#/run/desktop/mnt/host/wsl/}" '$5 == m { print $4; exit }' "$mi" 2>/dev/null)"
    printf '%b\n' "${r:-$1}"
  }
  # shellcheck disable=SC2086
  "${dk[@]}" inspect --format "{{.Name}}$us{{index .Config.Labels \"com.docker.compose.project\"}}$us{{index .Config.Labels \"com.docker.compose.oneoff\"}}{{range .Mounts}}$us{{.Source}}{{end}}" $ids 2>/dev/null \
    | while IFS="$us" read -r -a f; do
        [ "${#f[@]}" -ge 3 ] || continue
        [ -z "${f[1]}" ] || [ "${f[2]}" = True ] || continue
        for s in "${f[@]:3}"; do
          s="$(real_of "$s")"
          if under "$s"; then echo "busy: container ${f[0]#/} has $s mounted"; exit 0; fi
        done
      done | head -1
fi
exit 0
