#!/bin/bash
# usage: hidden.sh <code-dir> <task> <out-dir>   builds the code and runs the old-function check (_base) and the task's hidden checks in testbox.sh.
# Writes hidden.json {build, base:{name:"pass"|reason}, task:{...}, own_tests:{...}} and hidden.log.
. "$(dirname "$(realpath "$0")")/env.sh"
B=$BENCH_ROOT; C=$(realpath "$1"); T=$2; O=$(realpath -m "$3"); mkdir -p $O $B/runs/_box
# A box is locked while its run lives. Boxes of runs that were killed are cleared away here.
exec 7> $B/runs/_box/.lock; flock 7
for d in $B/runs/_box/*/; do [ -d $d ] || continue; (flock -n 6 && { chmod -R u+w $d; rm -rf $d; }) 6> $d/.lock; done
W=$(mktemp -d $B/runs/_box/XXXXXX); exec 8> $W/.lock; flock 8; exec 7>&-
mkdir -p $W/code $W/hidden $W/.cache $W/out
tar -C $C --exclude=./.git --exclude=./.jaira -cf - . | tar -C $W/code -xf -
cp -r $B/hidden/_lib $B/hidden/_base $B/hidden/$T $W/hidden/ 2>/dev/null; for a in $(cat $B/hidden/$T/with 2>/dev/null); do cp -r $B/hidden/$a $W/hidden/; done; cp $B/harness/inner/hidden.py $W/
[ -d $B/cache/go-build ] && cp -a $B/cache/go-build $W/.cache/
# the steps inside have limits of their own; 3600 is more than their sum
timeout --foreground -k 10 3600 $B/harness/testbox.sh $W python3 hidden.py $T > $O/hidden.log 2>&1; echo "rc=$?" >> $O/hidden.log
[ -e $W/out/hidden.json ]; rc=$?; [ $rc = 0 ] && cp $W/out/hidden.json $O/hidden.json.new && mv $O/hidden.json.new $O/hidden.json     # an old result stays until there is a new one
chmod -R u+w $W; rm -rf $W; exit $rc
