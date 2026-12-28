---
id: 01MAXCEZH08H6KA0JG7S1YAR2C
title: "herdr-hc.sh: pane get, tab get, tab close und send haengen ohne Zeitlimit, wenn hc nicht antwortet"
status: done
ready: true
creator: alex
goal: "Kein Aufruf von herdr-hc.sh haengt endlos, wenn ein Terminal in Herdr App nicht antwortet."
context: |-
  Antwortet ein Terminal nicht, haengt 'herdr-hc.sh pane get t1' ohne Ende, auch mit JAIRA_HC_TIMEOUT=1.
  Folge: reap.sh (hget) und close-tab.sh (ask) rufen es ohne eigenes Limit auf und haengen mit. core/worker/worker.go bricht erst nach 45 s ab.
  Ursache: nur 'tab list', 'pane read' und die Label-Abfrage in 'tab create' laufen durch bounded(). Direkt rufen hc auf: tab get, tab close, pane get, pane send-text/run, pane send-keys und 'hc run' in tab create.
  Datei: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh.
  Nachgestellt am 2026-12-28 bei der Fehlersuche zu QM2BFC: ein hc, das 25 s schlaeft, und 'timeout 6 bash herdr-hc.sh pane get t1' endet mit 124.
  Achtung: ein abgebrochenes 'hc run' oder 'hc send' kann schon gewirkt haben; ein zweiter Versuch waere dann ein doppelter Tab oder doppelter Text.
definition-of-done: "Alle hc-Aufrufe in herdr-hc.sh enden innerhalb von JAIRA_HC_TIMEOUT (+1 s) mit Meldung und Exit ungleich 0; ein Test je Befehl, der ohne die Aenderung rot ist"
tags:
  - roles
blocked-by: []
related: []
follows: 01MAX9P81P159JBG61QDQM2BFC
commits:
  - 5afdefde1ad88d47a0403b3e685a1447efe4db97
  - 1bd79ebd8161b78b3bfbcef6caff9f05c10de511
  - f7ee578b2328de841aadd5a52f137d9a9c58664d
created-at: 2026-12-28T03:52:45Z
updated-at: 2026-12-28T06:01:47Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-3497114
claimed-at: 2026-12-28T05:55:57Z
executed-by: opus-5-6 medium
outcome-what: "herdr-hc.sh calls hc only through bounded(): tab get, tab close, pane get, send, keys and hc run end within JAIRA_HC_TIMEOUT (+1 s) with a message and a non-zero exit. A cut-off run/send/keys is never repeated and stderr says it may have worked. tab close always shows hc's own last refusal, and an hc that fails without a word (full TMPDIR) is named."
outcome-why: "A terminal that did not answer hung these calls without end, and reap.sh and close-tab.sh with them."
outcome-resolves: "DoD 1: TestHerdrHcCutsOffAnHcThatDoesNotAnswer, one case per command. DoD 2: its once cases count the hc calls. Hunt findings 1 and 3: TestHerdrHcPassesOnWhatHcSaidLast; finding 2 (unfinished draft) is named in the message and left as an edge."
review-summary: "Every command of herdr-hc.sh now asks hc only through one function with a time limit. Before, pane get, tab get, tab close, tab create, send and keys called hc directly and waited for as long as a mute terminal stayed mute; reap.sh and close-tab.sh hung with them. Now hc is killed when JAIRA_HC_TIMEOUT (5 s) is used up, the script names the hc command that gave no answer and ends with a non-zero exit. An hc run, send or keys that was cut off is not tried again, and the message says that it may have worked all the same. tab close keeps the last real refusal of hc and stops at not_found, so its callers still recognise a closed tab. When the caller's own terminal is mute, tab create still opens the tab, only without its space. An hc that fails without a word is named too. New tests cover each command, the kept refusal, the total limit and Ctrl-C."
review-gaps: |-
  note: edge: herdr-hc.sh:49,117,197 - a limit of 1 s is accepted but does not work: the budget counts whole seconds, so the first hc call can use it up and the call that matters is never made. With JAIRA_HC_TIMEOUT=1 on a loaded machine (load about 22) tab create failed 4 of 4 with an hc that answers at once, and 4 of 4 beside a mute own terminal; with 2 s it failed 4 of 4 beside a mute one. It fails with a message (hc run not asked), the default 5 s and the 30 s of server.sh are fine. Fix: refuse a limit below 3 s, a new rule
  note: limit: herdr-hc.sh:83-87 - hc send waits longer than 5 s while a person's unfinished draft stands in the terminal; it is now cut off and the text may not arrive. This follows from the limit the ticket sets, and the message names the draft
  note: limit: herdr-hc.sh:197 - when hc kill itself does not answer it uses the whole limit, so hc rm is not asked and the tab stays; the call says so, and reap.sh keeps the ticket for its next round
  note: elsewhere: core/mod/builtin/jaira-cockpit/hooks/register.tsx:3368 (new ticket) - Give back reads any failed send-text as "the pane took no text", closes the idle worker's tab and starts a new one, although a cut-off hc send may have delivered it. There before this change: the cockpit cut the same call off after 15 s
test-verdict: "pass: herdr-hc, spawn-in-Herdr-App, wintrap, shipped and release tests green on f7ee578b2 (rc 0), server tests green on 5afdefde1; DoD 1-2 verified in the tree; real hc: create, run, close work, closing a gone tab says not_found in 0.1 s; mute hc: 8 parallel tab close ended in 4.8-5.9 s of 5+1; two senders at once both arrived; whole suite not run (tests: affected)"
hunt-verdict: "pass: bughunt done at f7ee578b2, 1 change (edge, note), 0 pre-existing"
round: 3
back-from: testing
back-by: lane
back-count: 2
review-verdict: "accept: every hc call ends within the limit with a message and a non-zero exit, a cut-off hc run or send is asked once only, and the tests pass; no blocker, one edge at a limit of 1 to 2 s"
review-round: 3
review-verdict-gaps: |-
  note: edge: herdr-hc.sh:49,117,197 - a limit of 1 s is accepted but does not work: the budget counts whole seconds, so the first hc call can use it up and the call that matters is never made. With JAIRA_HC_TIMEOUT=1 on a loaded machine (load about 22) tab create failed 4 of 4 with an hc that answers at once, and 4 of 4 beside a mute own terminal; with 2 s it failed 4 of 4 beside a mute one. It fails with a message (hc run not asked), the default 5 s and the 30 s of server.sh are fine. Fix: refuse a limit below 3 s, a new rule
  note: limit: herdr-hc.sh:83-87 - hc send waits longer than 5 s while a person's unfinished draft stands in the terminal; it is now cut off and the text may not arrive. This follows from the limit the ticket sets, and the message names the draft
  note: limit: herdr-hc.sh:197 - when hc kill itself does not answer it uses the whole limit, so hc rm is not asked and the tab stays; the call says so, and reap.sh keeps the ticket for its next round
  note: elsewhere: core/mod/builtin/jaira-cockpit/hooks/register.tsx:3368 (new ticket) - Give back reads any failed send-text as "the pane took no text", closes the idle worker's tab and starts a new one, although a cut-off hc send may have delivered it. There before this change: the cockpit cut the same call off after 15 s
review-check: "1. cd ~/projects/.worktrees/jaira-1yar2c && printf '#!/bin/sh\\nexec sleep 60\\n' > /tmp/hc-mute && chmod +x /tmp/hc-mute && export HC_BIN=/tmp/hc-mute H=core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh && time bash $H pane get t1 - after about 5 seconds it says 'hc get gave no answer before the 5s were up'; the old script waited the full 60  2. time bash $H tab close t1 - it ends after about 5 seconds and says 'hc rm not asked: the 5s were up'  3. time bash $H pane send-text t1 hallo - it ends after about 5 seconds, and a second line says 'hc send may have worked all the same'  4. unset HC_BIN H; rm /tmp/hc-mute - nothing is printed, and your shell uses the real hc again"
given-back: 0 before round 3
---

# herdr-hc.sh: pane get, tab get, tab close und send haengen ohne Zeitlimit, wenn hc nicht antwortet

## Definition of Done

- [x] Alle hc-Aufrufe in herdr-hc.sh enden innerhalb von JAIRA_HC_TIMEOUT (+1 s) mit Meldung und Exit ungleich 0; ein Test je Befehl, der ohne die Aenderung rot ist
  proof: core/role/role_test.go:1162 TestHerdrHcCutsOffAnHcThatDoesNotAnswer, one case per command, red on the old script; core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:57 is the only hc call
- [x] Ein abgebrochenes hc run oder hc send wird nicht von selbst wiederholt
  proof: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh once() and the 137 check in tab create; the 'once' cases of TestHerdrHcCutsOffAnHcThatDoesNotAnswer count the hc calls, 'name taken' included

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 04:59 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 05:17 · alex** — Decided: in 'tab create' a mute own terminal (hc get for herdr.space) gets at most half the budget and does not fail the call; the tab opens without its space and stderr says so, as before minus the silence. Failing there would mean no worker because of a label.
- **2026-12-28 05:17 · alex** — Found out: hc send waits for a person's unfinished draft. With the 5 s limit such a send is now cut off after 5 s instead of the cockpit's own 15 s. Give back (register.tsx typeInto -> 'gone') then takes an idle worker as unreachable, closes its tab and starts a new one - the same path a 15 s hang took before, only earlier. Not changed here. Callers repeat no send or run themselves: checked spawn.sh, server.sh, run-lane.sh, worker.go, register.tsx.
- **2026-12-28 05:17 · alex** — Found out: a plain 'hc ... &' in bash starts hc with SIGINT ignored, and a worker tab would inherit it; hence ( trap - INT QUIT; exec ) in bounded(). Real hc round trip (create, run, get, read, close) worked, SigIgn 0 in the new tab. tab close on a terminal already gone still takes 5 s, as before.
- **2026-12-28 05:18 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 05:18 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 05:18 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 05:20 · alex** — waiting: bug hunt (background agent) and the server_test.go run since 05:20
- **2026-12-28 05:30 · alex** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:187-195 - class: the last refusal of 'tab close' is lost although hc said not_found on every try. (a) bounded() runs in the main shell here, with the EXIT trap set; its watchdog subshell (line 62), hit by the TERM of line 69 before it has set its own trap, runs the inherited EXIT trap and deletes $err. (b) 'sleep 1' can skip a whole second, then the last try is 'not asked' and overwrites the real refusal. Example: an hc that always answers not_found; stderr is 'cat: /tmp/tmp.X: No such file or directory' or 'hc rm not asked', so worker.go Stop (reads not_found as closed) and 'jaira worker stop' report an error for a tab that is gone. Narrow: only when the tab went between the look and the close. tab create and tab list call bounded in $( ) and did not show it (0 of 300, 0 of 200). ran: 200 'tab close t1', 20 at a time, load 17 on 4 cores: 22 (a), 12 (b); 4 at a time: 9 of 60 (a); old script 0 of 200
- **2026-12-28 05:30 · alex** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:219,225 - class: a live terminal that only makes hc send wait is cut off as if mute; hc send waits up to draft_wait (60 s by default) for a person's unfinished draft. Example: text typed but not sent in the tab, then 'pane send-text': exit 137 after 5.1 s, and the text was not delivered in the 75 s after; a bare 'hc send' in the same state delivered after 59.7 s with exit 0. 'jaira worker' Type had 45 s for this before. Follows from the limit the ticket sets, so an edge; the message says 'gave no answer' and does not name the draft. ran: real hc, own 'cat' terminal attached in a pty
- **2026-12-28 05:30 · alex** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:56-71 - class: a full TMPDIR breaks calls that wrote no file before (pane get, tab get, tab close, send, keys, tab create's stdout), and says nothing: hc's stdout and stderr both go to files that cannot be written. Example: 4k tmpfs filled up: pane get, tab close and tab create all exit 1 with empty stderr, where the old script worked; in tab create hc run had been called, so its tab may stand open without a word (rc is 1, not 137, so once() is silent). ran: unshare -rm with a full tmpfs as TMPDIR and a fake hc, old and new script
- **2026-12-28 05:30 · alex** — hunt report: 3 findings, all change (1 blocker), as notes on 1YAR2C | read whole: herdr-hc.sh, release note; in part: its callers (spawn.sh, run-lane.sh, close-tab.sh, reap.sh, server.sh, worker.go, register.tsx); role_test.go and shipped.sha256 only as the ticket's diff, not the whole core/role package | not checked: macOS bash 3.2 and Git Bash, Go tests not run (testing lane); not a blind hunt: the hunter had read the full ticket (goal, context, outcome, notes) through 'jaira show' before starting
- **2026-12-28 05:30 · alex** — bughunt: done at 5afdefde1 - 3 findings (3 change, 0 pre-existing) in 4 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/1YAR2C.md core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh core/role/role_test.go core/shipped/shipped.sha256
- **2026-12-28 05:31 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 05:36 · alex** — Why no EXIT trap around bounded() in tab close: a watchdog ended right after its fork runs the inherited trap and deletes the file (4 of 45 parallel runs lost not_found, 0 of 45 now). That window cannot be stretched by a delay, so the test looks for the trap itself. The draft finding stays: the limit is what the DoD asks for; the message now names the draft.
- **2026-12-28 05:37 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 05:37 · alex** — critique round 2: read only the fix. The second 'full TMPDIR' message in tab create is needed: its $err lies in the same full folder. Nothing else.
- **2026-12-28 05:37 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 05:37 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 05:37 · alex** — waiting: second bug hunt over 5afdefde1..1bd79ebd8 (background agent) since 05:37
- **2026-12-28 05:42 · alex** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:200 - class: a last try cut off at the deadline (137) still overwrites a real refusal hc gave before; only 124 (not asked) is kept out. Example: hc rm says not_found on tries 1-4, the fifth starts with 1 s left and takes 1.3 s: stderr is 'hc rm gave no answer before the 5s were up', not_found is lost, so worker.go Stop reports an error for a tab that is gone. Narrow: hc has to need more than 1 s on the last try (loaded machine, mute terminal); 100 parallel 'tab close' with a fast hc at load 17 all kept not_found. ran: fake hc slow from try 4, 5 or 6: lost 3 of 3; script before the ticket 0 of 3
- **2026-12-28 05:42 · alex** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:201 (with 48-51) - class: a call that asks hc several times can end up to 2 s after JAIRA_HC_TIMEOUT, not 1: SECONDS counts whole seconds, so with less than 1 s really left bounded still hands out a full one. The fix dropped the 'stop at 1 s left' check of tab close, which had kept it lower. Example: hc rm refuses for 4.2 s, then goes mute: 'tab close' ends after 7.25-7.37 s with a limit of 5 (at most 6 allowed); 5afdefde1 took 6.24-6.36 s. Blocker only as a missed '+1 s' of the definition of done; the harm itself is one second. Same arithmetic, by reading only: the loops of 'tab list' (older than this ticket) and 'tab create'. ran: fake hc, start right after a full second, 5 of 5 each, load 17
- **2026-12-28 05:42 · alex** — hunt report: 2 findings, both change and blocker, as notes on 1YAR2C; both sit in the retry loop of 'tab close' | read as a diff since 5afdefde1: herdr-hc.sh, role_test.go, shipped.sha256 (its sum matches the script); release note unchanged; callers looked at: worker.go Call and Stop | not checked: Go tests not run (testing lane), macOS bash 3.2, Git Bash, the real hc; full TMPDIR probed with a fake hc for six commands, each now says so; not a blind hunt: the hunter had opened the whole ticket with 'jaira show' before reading the role
- **2026-12-28 05:42 · alex** — bughunt: done at 1bd79ebd8 - 2 findings (2 change, 0 pre-existing) in 4 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/1YAR2C.md core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh core/role/role_test.go core/shipped/shipped.sha256
- **2026-12-28 05:43 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 05:46 · alex** — decided round 3: 'tab close' stops at the first not_found instead of guarding which refusal wins - a terminal that is gone needs no second try (it also ends the old 5 s wait on a closed tab; exit stays 1). Budget: end = SECONDS + secs, the +1 is gone. Price: now and then the budget is up to 1 s shorter than secs. Sub-second clocks were ruled out: EPOCHREALTIME needs bash 5, macOS has 3.2.
- **2026-12-28 05:46 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 05:47 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 05:47 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 05:47 · alex** — waiting: third bug hunt over 1bd79ebd8..f7ee578b2 (background agent) since 05:47
- **2026-12-28 05:54 · alex** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:49 (with 117 and 197) - class: at JAIRA_HC_TIMEOUT=1 a first step that only prepares uses up the whole budget and the call that matters is never made, since the budget lost its +1 in f7ee578b2. Examples: 'tab create' beside a mute own terminal opens no tab ('hc run not asked: the 1s were up', exit 1), against the comment at 115 that a mute one costs only the space; 'tab close' on a program that ignores hangup (hc kill takes 1.2 s) ends with 'hc rm not asked', exit 1: program ended, terminal still listed. Edge, not a blocker: the default 5 s is not affected, nothing in the repository sets 1, and the failure is named. At 2 s 'tab create' failed 1 of 10. ran: fake hc with a mute get, T=1: 10 of 10 fail, 1bd79ebd8 0 of 10; real hc, own terminal, T=1: tab close 5 of 5 fail, 1bd79ebd8 0 of 5
- **2026-12-28 05:54 · alex** — hunt report: 1 finding, change, an edge, as a note on 1YAR2C; the two blockers of the last round no longer happen in the probes (hc refusing 3.2 s, then mute: ended after 5.3 s at most with a limit of 5) | read as a diff since 1bd79ebd8: herdr-hc.sh, role_test.go, shipped.sha256 (its sum matches); release note unchanged; callers looked at: worker.go Stop, reap.sh | not checked: macOS bash 3.2, Git Bash; of the Go tests only the two touched ones (8 runs, 3 times, load 20, all green); not a blind hunt: the hunter had opened the whole ticket with 'jaira show' before reading the role
- **2026-12-28 05:54 · alex** — bughunt: done at f7ee578b2 - 1 findings (1 change, 0 pre-existing) in 4 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/1YAR2C.md core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh core/role/role_test.go core/shipped/shipped.sha256
- **2026-12-28 05:55 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 05:55 · alex** — waiting: review (fresh agent in its own tab) since 05:55
- **2026-12-28 05:59 · alex** — review: done at f7ee578b2
- **2026-12-28 05:59 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 05:59 · alex** — report: every hc call in herdr-hc.sh now ends within JAIRA_HC_TIMEOUT (+1 s), named and with exit != 0; a cut-off run/send is asked once only; tab close stops at not_found | signoff, context 202k of 1000k, cache warm 60 min after the last answer | open: a person accepts it; branch feat/1yar2c is not pushed; whole suite: not run yet; 4 review notes (limit of 1-2 s does not work, draft cut off after 5 s, Give back may start a second worker after a cut-off send); jaira 0.8.2 is out, dry run: roles and lanes unchanged, update yes or no
- **2026-12-28 06:00 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
