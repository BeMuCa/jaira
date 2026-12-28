#!/bin/bash
# usage: cell.sh <cell-dir>   runs a prepared cell to its end. May be called again after any interruption.
# A run that stopped early is continued ("push", at most 4 per ticket, counted in pushes); a run cut off by a usage limit or a crash is
# continued as well and counted in restarts, not as a push. Stopping a run is not a crash, however often. Ends with the file `finished` (ok | gave-up).
# A second cell.sh on the same cell waits until the first one and its agent have ended.
B=$(dirname "$(realpath "$0")"); R=$(realpath "$1"); read M E < $R/model
exec 9> $R/lock; flock 9; trap "exit 130" INT TERM
[ -e $R/finished ] && exit 0
touch $R/pushes $R/restarts
P=$R/prompt.txt; [ -e $R/prompt.1.txt ] && { [ -e $R/step ] || echo "1 0" > $R/step; read i n < $R/step; P=$R/prompt.$i.txt; }
while :; do
  S=$(python3 $B/state.py $R)          # new | ok | early <session> | limit <session> <seconds> | cut <session> | broken
  echo "$(date +%FT%T) state $S" >> $R/times; set -- $S
  case $1 in
    new) $B/run-claude.sh $R $M $E $P ;;
    ok) if [ -e $R/step ]; then       # a set on a board: land this ticket, then the next one gets a worker of its own
          read i n < $R/step; id=$(python3 -c "import json;print(json.load(open('$R/start.json'))['ids'][$i-1])")
          $B/sandbox.sh $R python3 -c "$(cat $B/inner/land.py)" $id >> $R/land.log 2>&1 || { echo land-failed > $R/finished; exit 0; }
          i=$((i+1)); [ -e $R/prompt.$i.txt ] && { echo "$i $(ls $R/stream.*.jsonl | wc -l)" > $R/step; P=$R/prompt.$i.txt; echo "$(date +%FT%T) ticket $i" >> $R/times; continue; }
        fi; echo ok > $R/finished; exit 0 ;;
    early) [ $(grep -c " ticket ${i:-1}$" $R/pushes) -ge 4 ] && { echo gave-up > $R/finished; exit 0; }
           echo "$(date +%FT%T) ticket ${i:-1}" >> $R/pushes; $B/run-claude.sh $R $M $E $P $2 ;;
    limit) date +"%FT%T limit" >> $R/restarts; sleep $3; $B/run-claude.sh $R $M $E $P $2 ;;
    cut) if [ "$(grep -oE ' (start|end) ' $R/times | tail -1)" = " start " ]; then date +"%FT%T stopped" >> $R/restarts     # no end was written: somebody stopped it
         else [ $(grep -c ' cut$' $R/restarts) -ge 6 ] && { echo gave-up > $R/finished; exit 0; }; date +"%FT%T cut" >> $R/restarts; sleep 30; fi; $B/run-claude.sh $R $M $E $P $2 ;;
    *) echo "cannot tell the state of $R: $S" >&2; exit 1 ;;
  esac
done
