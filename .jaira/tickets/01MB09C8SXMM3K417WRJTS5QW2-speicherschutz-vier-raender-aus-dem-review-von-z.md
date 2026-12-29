---
id: 01MB09C8SXMM3K417WRJTS5QW2
title: "Speicherschutz: vier Raender aus dem Review von ZZAX2Y"
status: in-progress
ready: true
creator: Sascha
goal: jaira queue und der Hinweis auf beendete Worker sagen nie etwas Falsches und verschweigen kein fehlendes Limit.
context: |-
  Der Speicherschutz (ZZAX2Y) ist abgenommen, das Review liess vier kleine Fehler offen.
  1. 'jaira queue run --memory 50' ohne systemd-run laeuft ohne Limit und sagt nichts.
  2. internal/cli/queue.go druckt den Prozessnamen aus /proc/<pid>/comm roh: Steuerzeichen aus einem Container erreichen das Terminal.
  3. causeOf in core/queue/limit_linux.go urteilt nach dem Hoechststand der Kontrollgruppe. Darin steckt auch Datei-Cache, darum heisst es 'eigenes Limit ueberschritten', obwohl die Maschine voll war.
  4. wakeForDied in core/mod/builtin/jaira-cockpit/hooks/register.tsx: zwei Sitzungen in derselben Minute koennen den Teamlead zweimal wecken.
  Dazu: scheitert systemd-run nach geglueckter Probe, endet der Lauf mit 1 statt 125.
definition-of-done: Ohne moegliches Limit steht bei --memory eine Zeile auf stderr; Test
tags:
  - concurrency
  - cockpit
blocked-by: []
related: []
follows: 01MAZ9FD31GA2AXXG7MGZZAX2Y
commits: []
created-at: 2026-12-29T06:56:34Z
updated-at: 2026-12-29T19:30:29Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-2703321
claimed-at: 2026-12-29T18:34:13Z
outcome-what: "The queue says when --memory sets no limit, cleans foreign names before printing, reads the cause of a kill from the kernel's count of limit kills, gives 125 when systemd-run fails, goes past a run suspended with Ctrl-Z, and keeps most of the start plan after a first run of five seconds. The cockpit writes its 'told' marks by version, so one session tells."
outcome-why: "The queue and the line about ended workers said wrong things or kept silent: no limit without a word, 'own limit' on a full machine, two wake-ups, a line blocked by Ctrl-Z."
outcome-resolves: "All seven items, each with its test as proof; what stays is in the notes: small runs may lose their order after ten minutes, a short peak on a full machine is learned a little too light."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "removed while writing: MemoryPeak/memory.peak judgement, the /proc cgroup parsing in spent, the ten-minute exception for small runs behind a suspended one; markOnce has the versioned write of commit() in register.tsx, left apart because commit retries and works on the list"
test-verdict: "pass: core/queue, core/shipped, core/role, core/release, core/mod, wintrap and all TestQueue* green, vet for darwin and windows; cockpit: 937 of 942 of board.test.ts green in four parts, the 5 others hit the 5 s limit while the machine was full and pass alone, as fast as on the old code; DoD 1-7 verified; tried by hand: Ctrl-Z in a terminal, two runs over the limit at once, files at the limit, no systemd. whole suite: not run yet"
hunt-verdict: "fail: a suspended run whose command has ended still holds the heavy runs"
round: 3
back-from: testing
back-by: lane
back-count: 2
---

# Speicherschutz: vier Raender aus dem Review von ZZAX2Y

## Definition of Done

- [x] Ohne moegliches Limit steht bei --memory eine Zeile auf stderr; Test
  proof: internal/cli/queue_unix_test.go TestQueueTellsWhenThereIsNoLimit (no limit, --memory; inside another)
- [x] Der Prozessname wird vor dem Drucken gesaeubert, wie in inbox.Clean; Test
  proof: internal/cli/queue_unix_test.go TestQueuePrintsNoControlCharacters
- [x] Die Ursache kommt aus den Limit-Kills der Gruppe, nicht aus dem Hoechststand; Test
  proof: core/queue/limit_linux.go scope.cause; core/queue/limit_linux_test.go TestWhichMemoryRanOut; real kill: TestQueueEndsARunOverItsLimit
- [x] Ein beendeter Worker weckt den Teamlead genau einmal; Test mit zwei Sitzungen
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx markOnce; tests/board.test.ts 'two sessions in the same minute tell of an ended worker once' (red on the old register.tsx)
- [x] Ein Fehler von systemd-run ergibt 125; Test
  proof: core/queue/run_unix.go ErrLimit; internal/cli/queue_unix_test.go TestQueueTellsWhenThereIsNoLimit (systemd-run fails)
- [x] core/release/notes/<ID>.md und core/shipped/shipped.sha256 stimmen
  proof: core/release/notes/TS5QW2.md; scripts/shipped-history.sh --check
- [x] Ein angehaltener Lauf (Ctrl-Z) in der Schlange haelt niemanden ohne Ende auf; Test
  proof: core/queue/queue.go live and admit (away); internal/cli/queue_unix_test.go TestQueueGoesPastASuspendedRun (waiting, and running with its command stopped); TestAdmit

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 14:50 · Sascha** — Aus dem Review von YAK569 dazu: --again erreicht nur den aeussersten Befehl; ein 'jaira queue run' darin antwortet weiter mit 'already green' (internal/cli/queue.go runQueued). Weiterreichen oder in der Hilfe sagen.
- **2026-12-29 18:25 · Sascha** — Aus dem Review von YA7DJ0 dazu: 1. queue.go:256 kleine Laeufe, die alle zehn Minuten gewartet haben, verlieren ihre Reihenfolge. 2. learn.go:146 ein sehr kurzer erster Lauf (Test-Cache, sleep 3) plant den naechsten echten mit fast 0 Kernen. 3. queue.go:511 ein Lauf mit kurzer Spitze und dann voller Maschine wird zu leicht gelernt. 4. queue.go:207 ein angehaltener schwerer Lauf (Ctrl-Z) in der Schlange haelt alle schweren dahinter ohne Ende auf; gab es schon vorher.
- **2026-12-29 18:33 · Sascha** — Teamlead 2026-12-29: branched from feat/ya7dj0 (accepted, pull request 415). Core part first; item 4 (register.tsx) last and small, after merging upstream/master, because 3YBZEQ and XX4FK3 change that file. The notes on this ticket from YAK569 (--again in nested runs) and YA7DJ0 (four edges of the queue) belong to it only where a few lines close them: say in the help what stays. No new rule in the queue. Order of worth: the suspended heavy run that blocks all behind it, then the very short first run that plans with 0 cores.
- **2026-12-29 18:34 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 18:36 · Sascha** — decisions before the work (no open question): 1. A suspended run is recognised by the state of its process (Linux /proc, macOS sysctl), not by a heartbeat: a machine that stalls would make living runs look suspended. Everybody passes it by, waiting or running; it keeps its place. 2. The limit kills: the scope is gone right after the kill, so its own memory.events cannot be read then; the kernel adds its 'oom' to the group above it, which stays, and that is compared with the last look. 3. systemd-run failed = 'jaira queue exec' never reported over an inherited pipe; not ExtraFiles, that would overwrite a descriptor 3 the caller gave the command. 4. Edges from YA7DJ0: order of small runs and the short first run get fixed, the short peak and nested --again are said in the help.
- **2026-12-29 18:42 · Sascha** — code for all items written, tests running. Found: cgroup probe on this machine confirmed it: a kill at the scope's limit raises 'oom' in app.slice by 1, a kill at a limit further up (like a full machine) leaves it at 0 and only raises oom_kill. The mark 'told' in the cockpit is now written over the version it was read at (markOnce); the same race was in wakeForStalled and wakeForQuestions, one line each.
- **2026-12-29 18:48 · Sascha** — waiting: go tests of internal/cli TestQueue* and claude plugin test (own background runs in the queue) since 18:48
- **2026-12-29 18:55 · Sascha** — claude plugin test . cannot run board.test.ts in one go on this machine while it is full: the file goes over the tool's 600 s and is reported as 'did not load'. Run in four parts instead, each test in one of them.
- **2026-12-29 18:55 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 18:55 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 18:56 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 18:56 · Sascha** — waiting: bug hunt agent, gates and four parts of board.test.ts since 18:56
- **2026-12-29 18:57 · Sascha** — testing so far: gates green (core/queue, shipped, wintrap, role, release, mod, all of TestQueue*, vet for darwin and windows). Tried the binary: Ctrl-Z in a real terminal on a waiting heavy run, the third one started, fg went on and ended with 0; two runs over their limit at once each got the right line and a third was untouched; a run that read 150 MB of files at a 60 MB limit reached the limit 1536 times without a kill and ended with 0. waiting: bug hunt agent, four parts of board.test.ts since 18:57
- **2026-12-29 19:06 · Sascha** — waiting: bug hunt agent since 19:06
- **2026-12-29 19:06 · Sascha** — bughunt: change: blocker: core/queue/learn.go:149-158 - class: the 'brief' rule for a first run of 5 seconds or less covers the cores only, the memory plan falls at once to whatever that run took; example: first 'jaira queue run --as suite true' on a machine of 8 cores and 16000 MB: the plan goes from 6.0 cores, 4000 MB to 4.5 cores, 16 MB, so the next real suite is admitted as if it needed no memory. The help ('takes only a quarter off that') and core/release/notes/TS5QW2.md ('lower the plan of its kind by a quarter only') say otherwise. Line 155-156 is older, the brief rule and both sentences are of this change, so marked change; ran: JAIRA_TEST_MACHINE='8 0 16000 15000' jaira queue run --as suite true; jaira queue (kind suite took 4.5 cores (assumed), 16 MB, 1s)
- **2026-12-29 19:06 · Sascha** — bughunt: change: core/queue/queue.go:213,284,308,619 - class: only the 'jaira queue run' process is looked at, not its command: where stdin is no terminal the command has a process group of its own (run_unix.go:76), so Ctrl-Z or SIGSTOP stops jaira alone and the command works on, while everybody goes past it as if it took nothing more; two heavy runs, or the same check twice (twinRuns), then run side by side; example: a suite started with </dev/null, kill -STOP on its jaira after 3 s, a second --as suite on the same machine starts within the second and both write their lines interleaved; before the change the second one waited. What it uses at that moment still counts as busy cores, its planned memory does not; ran: that sequence with JAIRA_TEST_MACHINE='8 0 16000 15000'
- **2026-12-29 19:06 · Sascha** — bughunt: change: core/queue/run_unix.go:110-113 - class: every failure of cmd.Start is called a failure of the memory limit when a limit is set, also when the cause is the command's own surroundings; example: 'jaira -C /missing queue run true' says 'its memory limit could not be set: fork/exec /usr/bin/systemd-run: no such file or directory' and exits 125, though systemd-run is there and the folder is what is missing; the same call without a limit exits 127; ran: both, with the real systemd-run and with a failing one first in PATH
- **2026-12-29 19:06 · Sascha** — bughunt: change: core/queue/queue.go:266 - class: a small run that is alive but does not look any more, and is not in state T, now holds all small ones behind it without end, because the bound 'waited < patience' is gone; that is one in a frozen control group (systemctl freeze, docker pause), one under a debugger (state t), and any on Windows, where suspended() is always false; example: a small waiter in a scope frozen with 'systemctl --user freeze' shows state S, and the small one behind it says 'its turn comes after a run'; before the change it went after ten minutes; ran: that freeze, state and message seen; read: no time bound on the return in line 266
- **2026-12-29 19:07 · Sascha** — bughunt: pre-existing: core/queue/run_unix.go:517 - class: time a run spends suspended counts as time it worked or waited, also in core/queue/queue.go:424 (a waiter woken after ten minutes counts as out of patience at once and starts on a full machine); example: a suite of 7 s stopped for 14 s and woken is learned as if it took 21 s: the plan went from 7 s to 13 s and the cores down from 0.79 to 0.72; blame: c17cf60f3 (before the ticket); ran: kill -STOP and -CONT on jaira and its command, loads.json before and after; read: queue.go:424
- **2026-12-29 19:07 · Sascha** — hunt report: 5 findings, 4 of them change (1 blocker), all as notes on TS5QW2 | read whole: core/queue without tests except limit_linux_test.go and memory_linux_test.go, internal/cli/queue.go, internal/cli/queue_unix_test.go; read in part: register.tsx (mark/markOnce, wakeForStalled, wakeForDied, wakeForQuestions, commit) and its new tests, queue_test.go of both packages, shipped.sha256 not read | not checked: macOS and Windows code only read, not run; what the real Claude Code store answers for a missing key with isVersioned (markOnce falls back to an unguarded write if that is undefined); the plugin and Go test suites were not run. Seen before the hunt, from the session's git status: the commit subject of 82a05bcd2, and in a diff --stat the ticket's file name
- **2026-12-29 19:07 · Sascha** — bughunt: done at d8aa012c3 - first hunt, 5 findings (4 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/queue/learn.go core/queue/limit_linux.go core/queue/limit_linux_test.go core/queue/limit_other.go core/queue/load_darwin.go core/queue/load_linux.go core/queue/load_other.go core/queue/load_windows.go core/queue/memory_linux.go core/queue/queue.go core/queue/queue_test.go core/queue/run_unix.go core/release/notes/TS5QW2.md core/shipped/shipped.sha256 internal/cli/queue.go internal/cli/queue_unix_test.go
- **2026-12-29 19:10 · Sascha** — answers to the hunt: memory plan after a brief first run fixed; a running suspended run is passed only when its command is stopped too (new command_pid in the entry); a failed start keeps its own code; the ten-minute bound for small runs is back, because a frozen process does not show as suspended - so the YA7DJ0 edge 'small runs that all waited ten minutes lose their order' stays as it was. What the store answers for a missing key could not be read out of Claude Code; the write that decides (told: false -> true) is always on a key that exists, so it is guarded either way. waiting: go tests since 19:10
- **2026-12-29 19:19 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 19:19 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 19:19 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 19:20 · Sascha** — waiting: bug hunt of the correction, tests of it since 19:20
- **2026-12-29 19:29 · Sascha** — bughunt: change: blocker: core/queue/queue.go:629 - class: 'queue run' is suspended while its command is not there to be suspended, because it has ended (a zombie, state Z, that the stopped parent cannot reap) or was not started yet (Started set, command_pid 0, while the memory limit is set up); suspended(CommandPID) is false for both, so the entry counts with its whole plan although nothing works, and no heavy run starts until somebody wakes it (patience does not help while heavies > 0); its twin check waits as well. Example: at a terminal 'jaira queue run --as suite timeout 60 sleep 5', Ctrl-Z after 2 s: timeout has its own group and ends by itself, then the next --as suite waits on a free machine ('needs 6.0 cores, 2.0 of 8 are free', 0.0 busy). Same with stdin not a terminal. Before 17097cca3 the line asked only suspended(PID) and went past it. ran: that command under script(1), and 'queue run --as suite sleep 4 </dev/null' + kill -STOP: the second run ends in timeout 20 with exit 124, ps shows ZN <defunct>; after kill -CONT the next one starts. The command_pid 0 half: read
- **2026-12-29 19:29 · Sascha** — bughunt: change: core/queue/learn.go:150-152 - class: one flag, Assumed, stands for two numbers, but cores and memory are measured at different times, so one of them is treated wrongly. (a) memory was measured, cores not: a first run on a full machine that took 9000 MB, then a clear one of 900 MB, and the plan falls to 900 MB at once instead of by a quarter (the new l.MemMB = took.MemMB in line 152); loadText also calls that measured memory (assumed). (b) cores came from a brief run, memory not: a first run of 3 s with 7 of 8 cores and 40 MB gives 7 cores, 3010 MB, Assumed false, so it is shown without (assumed), and the first real run (2 cores, 900 MB) lowers it only to 5.8 cores, 2482 MB, against the release note. ran: scratch test through go test -overlay calling learn with these loads
- **2026-12-29 19:29 · Sascha** — bughunt: pre-existing: core/queue/queue.go:639 (registry), lock_unix.go:20 - class: registry.lock is taken with a blocking flock without a time limit, so a process suspended in the moment it holds the lock stops everybody: every waiting run, every running one at its next report, and 'jaira queue' itself. Example: a waiting run looks every 500 ms and is stopped with SIGSTOP inside try(). Rare: hit at try 729 of stopping one waiting run at random moments. blame: 805f91567 (before the ticket). ran: loop of kill -STOP, flock -w 1 registry.lock, kill -CONT; at the hit 'timeout 5 jaira queue' exits 124
- **2026-12-29 19:29 · Sascha** — hunt report: 3 findings, 2 of them change (1 blocker), 1 pre-existing, all as notes on TS5QW2 | whole: core/queue (queue.go, learn.go, load.go, load_linux.go, limit_linux.go, run_unix.go, run_windows.go), internal/cli/queue.go, queue_test.go; the rest of the listed files as the diff since d8aa012c3 or not at all where unchanged | not checked: macOS and Windows were not run, only read; the state command_pid 0 was not made to happen; the full test suite was not run
- **2026-12-29 19:29 · Sascha** — bughunt: done at 17097cca3 - fix check, 3 findings (2 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/queue/learn.go core/queue/limit_linux.go core/queue/limit_linux_test.go core/queue/limit_other.go core/queue/load.go core/queue/load_darwin.go core/queue/load_linux.go core/queue/load_other.go core/queue/load_windows.go core/queue/memory_linux.go core/queue/queue.go core/queue/queue_test.go core/queue/run_unix.go core/release/notes/TS5QW2.md core/shipped/shipped.sha256 internal/cli/queue.go internal/cli/queue_test.go internal/cli/queue_unix_test.go
