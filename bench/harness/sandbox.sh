#!/bin/bash
# usage: sandbox.sh <cell-dir> <command...>
# Runs a command that sees only: the system, the cell's own home (as /home/dev), the Go toolchain, the claude binary, the Claude
# login and - when <cell-dir>/with-jaira exists - the jaira binary. Hidden: the real home (other repos, personal CLAUDE.md, memory,
# transcripts, skills, plugins, hooks, settings), this benchmark, /tmp, /mnt, host processes, GitHub.
# Stops when the benchmark is still visible inside, which happens when the clone lies outside the folders that are hidden.
R=$(realpath "$1"); shift
export R; . "$(dirname "$(realpath "$0")")/env.sh"
[ -x "$BENCH_CLAUDE" ] || { echo "no claude: put it on PATH or set BENCH_CLAUDE" >&2; exit 1; }
[ ! -e $R/with-jaira ] || [ -x "$BENCH_JAIRA" ] || { echo "no jaira: put it on PATH or set BENCH_JAIRA" >&2; exit 1; }
exec unshare -Urmpu --fork --mount-proc bash -c '
set -e
C=$BENCH_CLAUDE_HOME; N=/home/dev; hostname sandbox
S=$(mktemp -d /dev/shm/jbench.XXXX); mount -t tmpfs tmpfs $S; mkdir $S/{home,claude,cver,none,go}; : > $S/empty; echo "{}" > $S/json
[ -e $R/with-jaira ] && cp $(readlink -f $BENCH_JAIRA) $S/jaira
mkdir -p $R/home $R/claude-projects $R/claude-skills
mount --bind $R/home $S/home; mount --bind $C $S/claude; mount --bind $(dirname $(readlink -f $BENCH_CLAUDE)) $S/cver
mount --bind $BENCH_GOROOT $S/go
V=$(basename $(readlink -f $BENCH_CLAUDE))
for p in $C/* $C/.[!.]*; do n=$(basename $p)
  case $n in .credentials.json*|policy-limits*|remote-settings*) continue;; projects|skills) mount --bind $R/claude-$n $S/claude/$n; continue;; settings.json) mount --bind $S/json $S/claude/$n; continue;; esac
  if [ -d $p ]; then mkdir -p $S/mask/$n; mount --bind $S/mask/$n $S/claude/$n; elif [ -f $p ]; then cp $S/empty $S/none/$n; mount --bind $S/none/$n $S/claude/$n; fi
done
N0="github.com www.github.com api.github.com raw.githubusercontent.com codeload.github.com gist.github.com objects.githubusercontent.com proxy.golang.org"
{ cat /etc/hosts; echo "127.0.0.1 $N0"; echo "::1 $N0"; } > $S/hosts
sed -i "s/$(cat /etc/hostname)/sandbox/g" $S/hosts; mount --bind $S/hosts /etc/hosts; echo sandbox > $S/hn; mount --bind $S/hn /etc/hostname
mount -t tmpfs tmpfs /home; mkdir -p $N; mount --bind $S/home $N; mkdir -p $N/.claude $N/.local/bin $N/.local/share/claude/versions $N/sdk/go
mount --rbind $S/claude $N/.claude; mount --bind $S/cver $N/.local/share/claude/versions; mount --bind $S/go $N/sdk/go; mount -o remount,bind,ro $N/sdk/go
ln -sfn $N/.local/share/claude/versions/$V $N/.local/bin/claude
rm -f $N/.local/bin/jaira; [ -e $S/jaira ] && cp $S/jaira $N/.local/bin/jaira
cp /etc/resolv.conf $S/resolv; mount -t tmpfs tmpfs /mnt; mkdir -p /mnt/wsl; cp $S/resolv /mnt/wsl/resolv.conf; mount -t tmpfs tmpfs /tmp; chmod 1777 /tmp
for d in /srv /media /opt /root; do [ -d $d ] && mount -t tmpfs tmpfs $d; done
umount -l $S; rmdir $S || true; mount -t tmpfs tmpfs /dev/shm
[ ! -e $BENCH_ROOT/hidden ] || { echo "the hidden checks would be visible in the sandbox: put the clone below /home, /root, /opt, /srv, /mnt, /media or /tmp" >&2; exit 1; }
cd $N/toolshed 2>/dev/null || cd $N
exec env -i HOME=$N USER=dev LOGNAME=dev LANG=C.UTF-8 TERM=dumb SHELL=/bin/bash PATH=$N/.local/bin:$N/sdk/go/bin:/usr/local/bin:/usr/bin:/bin TZ=Europe/Berlin \
  GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-p=2 GOTELEMETRY=off GOMAXPROCS=4 \
  CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 DISABLE_AUTOUPDATER=1 BASH_DEFAULT_TIMEOUT_MS=600000 BASH_MAX_TIMEOUT_MS=1200000 CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=36000000 CLAUDE_CODE_DISABLE_POLICY_SKILLS=1 \
  unshare -U --map-user=1000 --map-group=1000 "$@"
' sandbox "$@"
