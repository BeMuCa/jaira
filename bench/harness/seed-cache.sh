#!/bin/bash
# usage: seed-cache.sh [start project, default base2]   fills cache/go-build with everything the start project needs (build, vet, test, race), built at the paths a run uses.
set -e -o pipefail; B=$(dirname "$(dirname "$(realpath "$0")")"); R=$B/runs/_seed; rm -rf $R; mkdir -p $R/home/toolshed
tar -C $B/${1:-base2} --exclude=./.git -cf - . | tar -C $R/home/toolshed -xf -
$B/harness/sandbox.sh $R bash -c 'cd ~/toolshed; go build ./... && go vet ./... && go test ./... && go test -race ./... ' | tail -30
rm -rf $B/cache/go-build; mkdir -p $B/cache; mv $R/home/.cache/go-build $B/cache/; du -sh $B/cache/go-build; rm -rf $R
