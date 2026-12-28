# Sourced by the other scripts: where the programs of this computer are. Each may be set from outside.
export BENCH_CLAUDE=${BENCH_CLAUDE:-$(command -v claude)}                                 # the claude binary (native installer)
export BENCH_JAIRA=${BENCH_JAIRA:-$(command -v jaira)}                                    # the jaira under test
export BENCH_GOROOT=${BENCH_GOROOT:-$(GOTOOLCHAIN=local go env GOROOT 2>/dev/null)}       # the Go toolchain
export BENCH_CLAUDE_HOME=${BENCH_CLAUDE_HOME:-${CLAUDE_CONFIG_DIR:-$HOME/.claude}}        # holds the Claude login
export BENCH_ROOT=$(dirname "$(dirname "$(realpath "${BASH_SOURCE[0]}")")")
[ -x "$BENCH_GOROOT/bin/go" ] || { echo "no Go toolchain: put go on PATH or set BENCH_GOROOT" >&2; exit 1; }
case "$BENCH_ROOT$BENCH_GOROOT$BENCH_CLAUDE$BENCH_JAIRA$BENCH_CLAUDE_HOME" in *[[:space:]]*) echo "a path with a space in it does not work here" >&2; exit 1;; esac
