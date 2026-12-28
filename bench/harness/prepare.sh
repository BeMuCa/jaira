#!/bin/bash
# usage: prepare.sh <arm> <task> <n>      builds the cell runs/<arm>__<task>__<n>; does nothing when it is already prepared.
# BASE and CACHE may be overridden (dummy project for testing the harness).
# The cell has a fresh repository /home/dev/toolshed with one neutral commit, a warm Go build cache and - for a jaira arm -
# the board as a real user would have it: init, shipped roles, lanes added, the arm's own lane files and models, all committed,
# and one ticket made from task.md.
set -e; . "$(dirname "$(realpath "$0")")/env.sh"
B=$(dirname "$(dirname "$(realpath "$0")")"); A=$1; T=$2; N=$3; R=$B/runs/${A}__${T}__$N; BASE=${BASE:-$B/$(cat $B/tasks/$T/base)}; CACHE=${CACHE:-$B/cache/go-build}
[ -e $R/prepared ] && exit 0
[ -e $R/stream.1.jsonl ] && { echo "$R has a run but no 'prepared' mark" >&2; exit 1; }
[ -f $B/arms/$A/arm.env ] || { echo "no arm $A" >&2; exit 1; }
[ -f $B/tasks/$T/task.md ] || { echo "no task $T" >&2; exit 1; }
rm -rf $R; mkdir -p $R/home/toolshed $R/home/.cache $R/home/.bench
. $B/arms/$A/arm.env
tar -C $BASE --exclude=./.git -cf - . | tar -C $R/home/toolshed -xf -
[ -d $CACHE ] && cp -a $CACHE $R/home/.cache/go-build
printf '[user]\n\tname = Dev\n\temail = dev@example.com\n[init]\n\tdefaultBranch = main\n[advice]\n\tdetachedHead = false\n' > $R/home/.gitconfig
cp $B/tasks/$T/task.md $B/harness/inner/setup.py $R/home/.bench/
cp -r $B/arms/$A $R/home/.bench/arm
[ "$JAIRA" = 1 ] && touch $R/with-jaira
$B/harness/sandbox.sh $R python3 /home/dev/.bench/setup.py > $R/setup.log 2>&1 || { tail -5 $R/setup.log >&2; exit 1; }
mv $R/home/.bench/prompt*.txt $R/home/.bench/start.json $R/; [ -d $R/home/.bench/board ] && mv $R/home/.bench/board $R/board-at-start
rm -rf $R/home/.bench
echo "$MODEL $EFFORT" > $R/model
{ echo "arm $A task $T run $N"; echo "bench-commit $(git -C $B rev-parse HEAD)"; echo "claude $(basename $(readlink -f $BENCH_CLAUDE))"; [ "$JAIRA" = 1 ] && $BENCH_JAIRA --version; $BENCH_GOROOT/bin/go version; } > $R/versions
touch $R/prepared
