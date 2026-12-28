#!/bin/bash
# usage: testbox.sh <dir> <command...>   no network (loopback only), no login, no jaira, no home: only the system, Go and <dir> as /home/dev.
R=$(realpath "$1"); shift; export R; . "$(dirname "$(realpath "$0")")/env.sh"
exec unshare -Urmpun --fork --kill-child --mount-proc bash -c '
set -e
N=/home/dev; hostname testbox; ip link set lo up
S=$(mktemp -d /dev/shm/jbtest.XXXX); mount -t tmpfs tmpfs $S; mkdir $S/{r,go}; mount --bind $R $S/r; mount --bind $BENCH_GOROOT $S/go
mount -t tmpfs tmpfs /home; mkdir -p $N; mount --bind $S/r $N; mkdir -p $N/sdk/go; mount --bind $S/go $N/sdk/go; mount -o remount,bind,ro $N/sdk/go
mount -t tmpfs tmpfs /mnt; mount -t tmpfs tmpfs /run; mount -t tmpfs tmpfs /tmp; chmod 1777 /tmp; umount -l $S; rmdir $S || true; mount -t tmpfs tmpfs /dev/shm; cd $N
exec env -i HOME=$N USER=dev LANG=C.UTF-8 PATH=$N/sdk/go/bin:/usr/local/bin:/usr/bin:/bin TZ=UTC GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-p=2 GOTELEMETRY=off GOMAXPROCS=4 PYTHONDONTWRITEBYTECODE=1 \
  unshare -U --map-user=1000 --map-group=1000 "$@"
' testbox "$@"
