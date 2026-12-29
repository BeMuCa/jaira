---
id: 01MAZ9FD31GA2AXXG7MGZZAX2Y
title: "Schlange und Worker-Grenze schuetzen den Speicher nicht: am 2026-12-28 hat Linux Sessions beendet"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine volle Maschine macht langsamer, beendet aber keine Session."
context: |-
  Am 2026-12-28 um 21:26 UTC beendete der OOM-Killer von Linux mehrere Prozesse auf einem Rechner mit 16 GB und ohne Swap, darunter den Teamlead und den Worker von MRBFRQ. Gemessene Spitze der gemeinsamen Herdr-Unit: 15,1 GB.
  Was zusammenkam: mehrere Go-Testlaeufe, ein Seitenbau, 8 Worker zu je rund 250 MB, 3,3 GB in /tmp (tmpfs, also Arbeitsspeicher).
  Luecken: die Schlange zaehlt nur, was durch sie laeuft; der Teamlead startete Tests und Builds direkt daran vorbei. Geprueft wird der freie Speicher nur beim Start, nicht danach. Alle Tabs haengen in einer Unit, und Claude-Sessions sind fuer den Kernel nicht wertvoller als ein Test.
definition-of-done: "Was jaira queue startet, bekommt einen hoeheren oom_score_adj als die Sessions: im Notfall stirbt ein Test, nie ein Agent; Test unter Linux"
tags:
  - core
blocked-by: []
related:
  - 01MAY9FFTE3N2BF49QGX5KQQRJ
  - 01MAY96P52Z13MG9ZBH18TC0RA
commits: []
created-at: 2026-12-28T21:39:02Z
updated-at: 2026-12-29T02:32:35Z
updated-by: Sascha
claimed-by: NVV6MG-883559
claimed-at: 2026-12-28T23:57:02Z
outcome-what: "jaira queue run starts its command at oom_score_adj 900 and, where systemd can, with a memory limit (half of the machine, --memory for more) that ends the whole run with 137 and a line saying why. Below an eighth of free memory no run and no agent starts. jaira queue shows tmpfs, swap, the biggest container process and warnings. The cockpit tells the teamlead within two minutes of a worker that ended, and whether memory ran out. The roles send every test, build and npm run through the queue and ask for a limit on docker run."
outcome-why: "On 2026-12-28 Linux ended the teamlead and workers, because sessions had a higher oom score than the tests and containers that filled the memory, nothing held a run's memory, and nobody was told."
outcome-resolves: "DoD 1-3 by core/queue and spawn.sh with their tests, 4 and 8 by the role texts and 'jaira queue', 5 by its warning lines, 6 by wakeForDied in the cockpit, 7 by docs/COMMANDS.md and the release note."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "removed: the limit was worked out twice per run, systemd-run looked up twice; a comment moved back to its function; left: ReadMemory reads /proc/meminfo a second time for the swap, the line's own reading (Machine) is polled twice a second and needs none of it"
test-verdict: "pass: wintrap, shipped files, core/queue, internal/cli TestQueue* and the worker limit tests green (RC=0), the cockpit's own tests green; seen by hand: floor holds a run back, one of two parallel runs over its limit ends with 137 and the other goes on, kill -9 of jaira leaves nothing, without systemd or its bus it runs without a limit and jaira queue warns, --memory 0 exits 2; whole suite: not run yet"
hunt-verdict: "fail: a worker ended for lack of memory is told of with the wrong reason, or not at all, when one board read failed in that minute (register.tsx wakeForDied)"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Schlange und Worker-Grenze schuetzen den Speicher nicht: am 2026-12-28 hat Linux Sessions beendet

## Definition of Done

- [x] Was jaira queue startet, bekommt einen hoeheren oom_score_adj als die Sessions: im Notfall stirbt ein Test, nie ein Agent; Test unter Linux
  proof: TestQueueRunsDieBeforeSessions (internal/cli/queue_test.go), core/queue/limit_linux.go firstToDie: 900 against 200 of a session
- [x] Ein Lauf hat eine Speichergrenze (systemd-run --user --scope -p MemoryMax, wo es das gibt) und wird mit klarer Meldung beendet statt die Maschine; Test
  proof: TestQueueEndsARunOverItsLimit (internal/cli/queue_test.go), TestTheLimitOfARun, TestWhichMemoryRanOut (core/queue)
- [x] Unter einer Grenze an freiem Speicher startet nichts Neues, auch kein kleiner Lauf nach Wartezeit und kein Worker; Test
  proof: TestAdmit 'under the floor ...' (core/queue/queue_test.go), TestNoAgentStartsWithoutMemory (core/role/workerlimit_test.go)
- [x] Tests, Builds und npm-Laeufe, die Teamlead, Worker und ihre Unteragenten starten, gehen durch die Schlange; die Rollen sagen das ohne Ausnahme
  proof: SKILL.md of jaira-worker, jaira-teamlead, jaira-role-lane, -tester, -bughunt, -pr, -acceptance: every test, build and npm run through 'jaira queue run'
- [x] jaira queue zeigt freien Speicher, tmpfs-Belegung und ob Swap fehlt, und warnt
  proof: TestWarnings (core/queue/queue_test.go), core/queue/memory.go Warnings, 'memory' and 'warning' lines in internal/cli/queue.go
- [x] Wird ein Worker beendet, meldet jaira es dem Teamlead binnen 5 Minuten mit dem Grund (OOM); Test
  proof: board.test.ts 'a worker Linux ended for lack of memory is told of within two minutes, with the reason, once' and 'a teamlead ended along with its worker learns of it when it starts again'; wakeForDied in hooks/register.tsx, once a minute
- [x] docs/COMMANDS.md, core/release/notes/<ID>.md
  proof: docs/COMMANDS.md rows 'jaira queue' and 'jaira queue run', core/release/notes/ZZAX2Y.md
- [x] Auch was in Containern an der Schlange vorbei laeuft, ist erfasst: die Rollen verlangen fuer docker run eine Speichergrenze, und jaira queue nennt den groessten Container-Prozess
  proof: TestTheBiggestContainerProcess (core/queue/memory_linux_test.go); docker run --memory in the roles of DoD 4

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 21:41 · Sascha** — Aus dem Kernel-Log (teamlead 2026-12-28): 133 Prozesse mit 10,8 GB, davon drei node-Prozesse in einem Container zu je 2,5 GB und 12 claude mit zusammen 1,9 GB; dazu 3,3 GB tmpfs. Beendet wurden trotzdem vier claude-Prozesse zu je 160 bis 290 MB: sie haben oom_score_adj 200, die Container 0. Der Kernel nahm also die Sessions zuerst, nicht den Verursacher. Punkt 1 der DoD muss daher auch Container erfassen, die an der Schlange vorbei laufen (docker --memory, --oom-score-adj).
- **2026-12-28 23:41 · Sascha** — Seit 2026-12-28 abends hat der Rechner 8 GB Swap (vom Teamlead eines anderen Projekts mit Zustimmung von Alex eingerichtet). Frage nach dem Swap ist damit erledigt.
- **2026-12-28 23:57 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 00:00 · Sascha** — decisions (worker, no planning lane on this ticket): (1) oom_score_adj 900 for the run, set on jaira itself just before the start and put back, so no child is born without it. (2) limit per run = half of the machine's memory, --memory <MB> for a run that needs more; a kind measured above that keeps 1.25x its measure, at most 4/5; no swap for the run; the whole run ends (OOMPolicy=kill, without it on systemd before 253). Only where systemd-run --user --scope works; elsewhere no limit, and 'jaira queue' says so. (3) floor = 1/8 of the memory (2 GB of 16): nothing starts below it, not even out of patience, no setting for it; spawn.sh refuses with exit 3 like at max-workers, --force overrides. (6) the cockpit looks every minute, keeps who was alive in the store all sessions share, so a teamlead killed along with the worker still learns of it; reason from oom_kill in /proc/vmstat, because this user may not read the kernel log.
- **2026-12-29 00:00 · Sascha** — decision: 5KQQRJ told the roles to run a single quick test directly; this ticket says tests go through the queue without exception. So a quick test now goes through as a small run (no --as, starts at once); only formatters and linters of one file stay outside.
- **2026-12-29 00:10 · Sascha** — in-progress: code, roles, docs, note and tests are written, nothing committed yet; Go tests, the plugin test and the rebuild of core/web/ui/dist (built from the cockpit hooks) wait in 'heavy'. Found out: OOMPolicy=kill makes systemd end the whole run and Result=oom-kill stays readable after the end, so jaira can say why; without it only one process dies and the run may report success.
- **2026-12-29 00:10 · Sascha** — waiting: Go tests, plugin test, web build (heavy) since 00:10
- **2026-12-29 00:25 · Sascha** — waiting: cockpit tests in six parts, queue tests, web build (all in 'heavy' behind another project's 12 min run) since 00:25. Found out: board.test.ts as one file goes over the test runner's 600 s on this loaded machine, on master too, and single tests with 28+ minutes of clock time over their 5 s; so it is run here as six files.
- **2026-12-29 01:31 · Sascha** — in-progress done. Checked: Go tests of core/queue, core/shipped, internal/wintrap green, and of core/role and internal/cli those that touch this change; the cockpit's tests green, 49 of 926 only when run again apart, because they go over their 5 s on this loaded machine (load 10-18 on 4 cores; the standstill test does so on master too). Known limits: no reason for sessions without Herdr (claude --bg) and none on macOS; without lingering, systemd ends a limited run when the person logs out.
- **2026-12-29 01:31 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 01:31 · Sascha** — critique: nothing sent back. Let stand: each run asks systemd once with a trial scope (about 40 ms) whether a limit holds, because only the control group itself shows it; the docker paragraph stands in four roles, as the probes paragraph does, since each role is installed and read alone; 'jaira worker listen' already takes exit 3 of spawn.sh as 'waits for room'.
- **2026-12-29 01:31 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 01:41 · Sascha** — waiting: queue tests of internal/cli after the optimize edits (heavy) since 01:41
- **2026-12-29 01:44 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 01:45 · Sascha** — waiting: bug hunt (background agent) and the always-run checks since 01:45
- **2026-12-29 01:50 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:968 - class: wakeForDied reads the kill counter (/proc/vmstat) fresh but judges it against an older tab list, and stores the new counter, so the kill is used up before the dead agent is seen. This happens whenever refreshBoard returns early or throws (line 847: the default board could not be read) and lastLook stays the old one, and also when Linux ends the worker between the tab list and the vmstat read of one look (the jaira show loop of refreshBoard lies between them). A machine out of memory is where jaira reads time out. Example: worker killed, one failed "jaira list" in that minute, next minute fine: with the tab still open the teamlead is told "there is no sign that the memory ran out"; with the tab gone nothing is said at all. wakeForQuestions guards against an old look (judged), this one does not. ran: board.test.ts copy with listFails=true for one minute and oom_kill 5 to 6 (tab open: wrong reason; tab gone: 0 messages; control without the failed read: 1 message)
- **2026-12-29 01:50 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:976 - class: every rise of oom_kill in /proc/vmstat counts as "the machine ran out of memory", but the kernel counts kills by a control group limit there too, those of the new run limit (core/queue/limit_linux.go) and of docker --memory included. Example: a test goes over its own --memory on a machine with 12 GB free, and in the same minute a teamlead closes the tab of a worker in an agentic lane: it is told that the worker ended for lack of memory (diedOf reports a gone tab only because oom is true); a claude that exited by itself gets the OOM reason as well. ran: systemd-run --user --scope -p MemoryMax=30M -p OOMPolicy=kill on a 200 MB python with 12.6 GB free: oom_kill 74 to 76; the effect of the rise on the message: read, and the existing test with tabs=[] and oom_kill 9
- **2026-12-29 01:50 · Sascha** — bughunt: change: core/queue/limit_linux.go:111 - class: a command line with a secret in its arguments is now kept: systemd-run without --description makes the whole command line the description of the scope, and systemd writes it into the journal, which stays on disk and which members of adm and systemd-journal can read. queue.go:65 hashes the command for exactly this reason ("it may carry a password"), and its queue entry is 0600 and goes with the run. Example: jaira queue run -- echo TOKENPROBE-88 leaves "Started jaira-run-....scope - [systemd-run] /usr/bin/echo TOKENPROBE-88." A --description of its own would hold it back. Not marked as a blocker: while the command runs, ps shows the same to every user. ran: jaira queue run -- echo TOKENPROBE-88; journalctl --user
- **2026-12-29 01:50 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:987 - class: the list alive:<repo> is shared by all sessions of a repository, but each one overwrites it with only the tabs its own Herdr shows. Example: one session in Herdr (HERDR_ENV) and one in the Herdr App (hc) on the same repository: the second writes labels=[] every minute, so the next look of the first finds nobody in "before", and a worker that ended in its Herdr is never reported; if the kill counter rose, the second reports living workers of the first as ended, because their tabs are not in its list. read: aliveIn(tabs) and the mark of aliveKey, herdr() picks one of the two per session; not run with two Herdrs
- **2026-12-29 01:50 · Sascha** — hunt report: 4 findings, all change, 1 of them a blocker, as notes on ZZAX2Y | read whole: core/queue (without tests and Windows/macOS locks), internal/cli/queue.go; in part: spawn.sh, register.tsx, board.ts and texts.ts (the changed functions and what they call), roles and docs as a diff; the built core/web/ui/dist and shipped.sha256 were not read | not checked: macOS and Windows, systemd before 253/255, a real full machine, two Herdrs side by side. The hunter had opened the whole ticket with jaira show before the role was loaded, so this hunt was not blind to its story
- **2026-12-29 01:50 · Sascha** — bughunt: done at 4775ca505 - 4 findings (4 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/queue/limit_linux.go core/queue/limit_linux_test.go core/queue/limit_other.go core/queue/load.go core/queue/memory.go core/queue/memory_linux.go core/queue/memory_linux_test.go core/queue/memory_other.go core/queue/queue.go core/queue/queue_test.go core/queue/run_unix.go core/release/notes/ZZAX2Y.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/main_test.go core/role/workerlimit_test.go core/shipped/shipped.sha256 core/web/ui/dist/assets/index-BhLqRgw_.js core/web/ui/dist/index.html docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_test.go
- **2026-12-29 01:51 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 01:58 · Sascha** — fixed after the hunt, each by its class: the kill counter now belongs to the look that lists the tabs (read before and after), an old look judges nothing; it counts kills in the control groups sessions run in, not every one of the machine; the list of who is alive is one per Herdr; the scope has a description of its own instead of the command line.
- **2026-12-29 02:22 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 02:23 · Sascha** — critique, round 2: the four findings of the hunt are answered at their cause; nothing new. Let stand: a kill that falls between the first count and the tab list is counted for one more minute, so a tab closed in that minute may carry the memory reason.
- **2026-12-29 02:23 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 02:29 · Sascha** — waiting: wintrap and shipped-files tests after the optimize edit (heavy) since 02:29
- **2026-12-29 02:32 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
