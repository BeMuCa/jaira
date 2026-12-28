#!/bin/bash
# usage: run-claude.sh <cell-dir> <model> <effort> <prompt-file> [session-id]   one headless claude run in the sandbox.
# With a session id the run is continued. Writes stream.<k>.jsonl and stderr.<k>.log (one file per process) and one line per start/end into times.
B=$(dirname "$(realpath "$0")"); R=$(realpath "$1"); M=$2; E=$3; P=$(cat "$4"); X=()
trap "exit 130" INT TERM     # stopped by a person: no end line, so it does not count as a crash
[ -n "$5" ] && { P="Continue until everything in the task is finished."; X=(--resume "$5"); }
k=$(( $(ls $R/stream.*.jsonl 2>/dev/null | wc -l) + 1 ))
echo "$(date +%FT%T) start $k $M $E $5" >> $R/times
$B/sandbox.sh $R claude -p "$P" --model $M --effort $E "${X[@]}" --permission-mode dontAsk --strict-mcp-config --verbose --output-format stream-json \
  --allowedTools "Bash,Read,Edit,Write,NotebookEdit,Agent,Task,Skill,SendMessage,Monitor,TaskStop,ToolSearch,ScheduleWakeup,EnterWorktree,ExitWorktree,Glob,Grep,TodoWrite" \
  --disallowedTools "WebSearch,WebFetch,ListAgents,RemoteTrigger,CronCreate,PublishPlugin,SavePlugin,PushNotification,ShareOnboardingGuide,Workflow,Skill(anthropic-skills:*)" \
  < /dev/null > $R/stream.$k.jsonl 2> $R/stderr.$k.log
rc=$?; echo "$(date +%FT%T) end $k rc=$rc" >> $R/times; exit $rc
