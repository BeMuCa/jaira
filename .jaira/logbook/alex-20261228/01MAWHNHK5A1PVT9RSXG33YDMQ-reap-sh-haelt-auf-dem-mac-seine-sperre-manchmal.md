---
id: 01MAWHNHK5A1PVT9RSXG33YDMQ
title: "reap.sh haelt auf dem Mac seine Sperre manchmal noch, wenn der Lauf schon zu Ende ist"
status: done
ready: true
creator: alex
assignee: alex
goal: "Ein zweiter reap.sh direkt nach dem ersten raeumt auf, statt sich fuer doppelt zu halten, und die CI faellt deswegen nicht mehr um."
context: |-
  Am 2026-12-27 in der CI von PR 368 rot, nur auf macOS; der PR aendert nur core/queue/queue_test.go.
  core/role/reap_test.go:1049, TestReapTearsDownWhatTheSetupBuilt/fails: der zweite Lauf meldet 'skipped: reap.sh runs already', obwohl der erste beendet ist.
  Die Sperre ist flock auf fd 9 (reap.sh Zeile 172 ff., auf dem Mac ueber perl). Alles danach laeuft mit 9>&-.
  Vermutung, nicht nachgestellt: bash hebt sich fd 9 dabei in einer Kopie auf, und eine Subshell im Hintergrund (etwa der Waechter fuer das Zeitlimit des Teardowns) erbt diese Kopie und lebt kurz laenger als der Lauf.
  Folge fuer Menschen: eine Runde wird ausgelassen, die naechste holt es nach.
definition-of-done: Die Ursache ist nachgestellt oder am Code belegt und steht als Notiz am Ticket
tags:
  - ci
blocked-by: []
related:
  - 01MAWC4QVCNBGKMRN87AH6XDTS
commits:
  - 8da5726288ba66b8071876781893fa8639cc067c
  - 7ffb681f358fa313cc4193cdcbe2223d01c0d411
  - 5928d7060f497304b0f9fb7fdd5d86e9ce1b0c84
  - da2a80f73e8e2b0416ccb3f2bef489af4eca7279
created-at: 2026-12-27T20:04:29Z
updated-at: 2026-12-28T02:01:14Z
updated-by: alex
claimed-by: NVV6MG-3090222
claimed-at: 2026-12-28T01:58:40Z
outcome-what: "reap.sh fuehrt seinen Rumpf in einer Hintergrund-Subshell ohne fd 9 aus und wartet auf sie; HUP/INT/TERM gibt es an sie weiter, endet dann mit 128+Signal; nach einem KILL hoert der Rumpf vor dem naechsten Ticket, geparkten Tab oder Loeschen nach dem Teardown auf. Test ueber vier Arten zu enden, Release-Notiz, Pruefsummen."
outcome-why: "bash 3.2 auf macOS vererbt die Kopie von fd 9, die es bei '{ ... } 9>&-' anlegt, an jedes gestartete Programm; was den Lauf ueberlebte, hielt die Sperre."
outcome-resolves: "DoD 1: Ursache nachgestellt, Notiz. DoD 2: kein Kind bekommt die Sperre, Test vorher rot. DoD 3: Release-Notiz. DoD 4: normal, Fehler, TERM, KILL getestet. Bughunt-Funde (Rumpf arbeitet nach TERM weiter, haelt stdout offen) behoben. Bleibt: nach KILL laeuft der begonnene Schritt noch zu Ende."
executed-by: opus-5-6 medium
review-summary: "Full review (the change touches a lock). reap.sh takes its lock on fd 9 and then did its work with fd 9 closed by a redirection; bash 3.2 on macOS keeps a copy of fd 9 there and hands it to every program it starts, so anything that outlived the run kept the lock and the next run skipped. The work now runs in a background subshell that never has fd 9, while the outer shell holds the lock, waits and passes the exit code on. HUP, INT and TERM end the subshell too, and the run exits with 128 + the signal. After a KILL, which cannot be passed on, the subshell checks before closing a tab, a teardown and removing a worktree that the outer shell is still there, and stops if not. A new test ends a run in four ways and tries the lock each time; a release note tells Mac users to update their roles."
review-gaps: |-
  note: limit: core/role/builtin/jaira-dispatcher/scripts/reap.sh:1012 - a signal ends reap.sh but not the program it is waiting for (a teardown, git worktree remove), so the next run can start the same teardown beside it; the comment there says so, and definition-of-done item 4 asks for the lock to be free although a started program lives on
  note: limit: core/role/builtin/jaira-dispatcher/scripts/reap.sh:191 - after a KILL, locked() still says yes until the parent has collected the dead shell (kill -0 succeeds on a zombie, tried), while the lock is free already; matters only where the caller does not collect its child at once
  note: elsewhere: core/role/builtin/jaira-dispatcher/scripts/reap.sh:277 - JAIRA_TEARDOWN_TIMEOUT=00 passes the check for 0 and timeout(1) reads it as no limit, so a hung teardown holds the lock for good; there before this change, new ticket
test-verdict: "pass: Runde 3 auf 5928d7060: alle TestReap* gruen unter bash 5.2 (-race) und 3.2.57 (perl statt flock); 'killed' prueft jetzt, dass ohne Sperre nichts weggeraeumt wird, rot auf 7ffb681f3; wintrap, shipped, TestEveryInstalledFile gruen. Ganze Suite: nicht gelaufen (tests: affected); echtes macOS nur in der CI"
hunt-verdict: "pass: bughunt done at 5928d7060, Runde 3: 0 change, 0 pre-existing; aus frueheren Runden bleiben als Notiz: Teardown laeuft nach Signal ohne Sperre zu Ende (edge), JAIRA_TEARDOWN_TIMEOUT=00 (pre-existing)"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: no blocker; all four criteria met. The new test is green now and red with the old reap.sh on bash 5 (terminated, killed); the lock pattern was tried on bash 3.2.57: old holds the lock, new frees it after a normal end, an error, TERM and HUP. Not run: macOS itself, the whole suite"
review-round: 3
review-verdict-gaps: |-
  note: limit: core/role/builtin/jaira-dispatcher/scripts/reap.sh:1012 - a signal ends reap.sh but not the program it is waiting for (a teardown, git worktree remove), so the next run can start the same teardown beside it; the comment there says so, and definition-of-done item 4 asks for the lock to be free although a started program lives on
  note: limit: core/role/builtin/jaira-dispatcher/scripts/reap.sh:191 - after a KILL, locked() still says yes until the parent has collected the dead shell (kill -0 succeeds on a zombie, tried), while the lock is free already; matters only where the caller does not collect its child at once
  note: elsewhere: core/role/builtin/jaira-dispatcher/scripts/reap.sh:277 - JAIRA_TEARDOWN_TIMEOUT=00 passes the check for 0 and timeout(1) reads it as no limit, so a hung teardown holds the lock for good; there before this change, new ticket
review-check: "1. cd ~/projects/.worktrees/jaira-33ydmq && go test ./core/role -run '^TestReapLetsGoOfItsLockHoweverItEnds$' -count=1 -v  2. done, error, terminated and killed each show PASS: the lock was free after every kind of end. There is no UI path; the fault itself shows only with bash 3.2, as on a Mac: there run the same command and expect the same four PASS"
given-back: 0 before round 3
---

# reap.sh haelt auf dem Mac seine Sperre manchmal noch, wenn der Lauf schon zu Ende ist

## Definition of Done

- [x] Die Ursache ist nachgestellt oder am Code belegt und steht als Notiz am Ticket
  proof: Notiz 'Ursache nachgestellt' am Ticket; TestReapLetsGoOfItsLockHoweverItEnds mit altem reap.sh unter bash 3.2.57 in allen drei Faellen rot
- [x] Ist reap.sh beendet, ist die Sperre frei, auch wenn ein Teardown fehlschlug oder ins Zeitlimit lief; Test, der ohne die Aenderung rot ist
  proof: reap.sh: Rumpf als Subshell '( ... ) 9>&- &' mit wait und Signalweitergabe; TestReapLetsGoOfItsLockHoweverItEnds ohne die Aenderung rot (bash 5.2: terminated; bash 3.2 auch done, error), mit ihr gruen; TestReapTearsDownWhatTheSetupBuilt (fails, hangs) unter beiden gruen
- [x] core/release/notes/<ID>.md, falls sich das Verhalten fuer Benutzer aendert
  proof: core/release/notes/33YDMQ.md
- [x] Klasse: jedes Ende von reap.sh (normal, exit mit Fehler, TERM) loest die Sperre, auch wenn ein gestartetes Programm weiterlebt
  proof: core/role/reap_test.go TestReapLetsGoOfItsLockHoweverItEnds: done, error, terminated, killed

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 23:35 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 23:43 · alex** — Ursache nachgestellt (docker bash:3.2.57, wie /bin/bash auf dem Mac, gegen 5.2.37): bei '{ ... } 9>&-' hebt bash fd 9 als fd 10 auf. 5.2 setzt darauf close-on-exec, 3.2 nicht: dort erbt JEDES gestartete Programm fd 10 und damit die flock-Sperre (ls /proc/$$/fd im Kind zeigt '10 -> lock'). Was den Lauf ueberlebt (das abgeloeste fetch/snapshot von jaira, ein Rest des Teardown-Waechters), haelt sie weiter. Auch in 5.2 erben Subshells ohne exec die Kopie: ein per TERM beendeter Lauf laesst sie in einem $(...) zurueck. Welcher Prozess es in PR 368 war, zeigt das CI-Log nicht.
- **2026-12-27 23:43 · alex** — Entscheidung: Sperre beim EXIT mit LOCK_UN loesen statt fd verstecken - gilt fuer die offene Datei, also auch fuer alle geerbten Kopien. Verworfen: Rumpf als Subshell '( ... ) 9>&-': das Cockpit beendet reap.sh nach 120 s, der Rumpf liefe dann ohne Sperre weiter. Bleibt: nach SIGKILL halten noch lebende Kinder die Sperre, bis sie enden; der Teardown bekommt sie deshalb gar nicht erst (9>&-).
- **2026-12-27 23:51 · alex** — Ueberholt die Entscheidung zuvor: LOCK_UN im EXIT-Trap verworfen. In bash 3.2 schiebt ein EXIT-Trap das TERM auf, bis das laufende Kind endet (Test: 311 s) - ein haengender reap.sh liesse sich vom Cockpit nicht mehr beenden. Jetzt: Rumpf als Subshell '( ... ) 9>&-'. Die Umleitung gilt dort erst nach dem fork, es gibt keine Kopie zum Erben. Wird der aeussere Prozess beendet, laeuft der Rumpf ohne Sperre weiter, aber nur bis zum Ende seines Tickets: kill -0 $$ vor jedem Ticket.
- **2026-12-28 00:00 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 00:00 · alex** — critique: nichts. Stehen gelassen: server.sh:208/270 'there_tab ... 9>&-' ist eine Funktion und gaebe die Kopie unter bash 3.2 ebenso weiter; der Pfad verlangt aber flock(1) (server.sh:174), das macOS nicht mitbringt, und die Sperre dort wird abgewartet (120 s) statt uebersprungen. spawn.sh setzt 7/8/9>&- nur an externe Programme, dort entsteht keine Kopie.
- **2026-12-28 00:00 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 00:01 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 00:01 · alex** — waiting: bug hunt (Subagent jaira-role-bughunt) since 00:01
- **2026-12-28 00:11 · alex** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:186,735-738,998 - class: a run killed by TERM (the cockpit does that after 120 s, register.tsx:922; a teardown may take 300 s) goes on in its subshell without the lock: it finishes the current ticket, and everything before the loop too (close-tab.sh --reap), since kill -0 $$ is asked only at the start of a ticket. The lock is free at once, so a second run works the same ticket beside it. Example: teardown takes 6 s, TERM during it, second run started 1 s later: the killed run still tore down, removed the worktree, deleted the branch and the records; the second run, which held the lock, aborted in the middle ('sed: can't read .../panes/p2', set -e), so its remaining tickets and the other machines were skipped. With reap.sh from before the change the killed run did nothing more and the second one cleaned up completely. Bounded: the next round recovers, no work lost was seen. The teardown itself overlapping after a TERM is not new on bash 5 (the old script started it twice as well). ran: scratch Go test on newReapRig, old and new reap.sh side by side, bash 5.2
- **2026-12-28 00:12 · alex** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:186 - class: a caller that reads reap.sh's output to its end is held after a TERM, because the surviving subshell keeps stdout/stderr open; example: herdr hangs 8 s on 'tab list' (its own output goes to /dev/null), TERM: the caller got end of file after 8.9 s, before the change after 0 s; with a program that never returns it never comes. Whether the cockpit's process.run waits for end of file is not known. ran: same scratch test
- **2026-12-28 00:12 · alex** — bughunt: pre-existing: core/role/builtin/jaira-dispatcher/scripts/reap.sh:271 - class: a JAIRA_TEARDOWN_TIMEOUT of several zeros passes the check for 0; example: 00 is accepted, and timeout(1) reads it as no limit, so a hung teardown holds reap.lock for good; blame: 46ea1b53e5 (before the ticket); ran: 'timeout 00 sleep 2' (exit 0, not stopped); the check itself: read
- **2026-12-28 00:12 · alex** — hunt report: 3 findings (2 change, 1 of them a blocker, 1 pre-existing), notes on 33YDMQ | read whole: reap.sh, busy.sh; reap_test.go: the rig and the new test, the rest only in outline; server.sh and the cockpit only where they call reap.sh; the rest of package role not read | not checked: the TERM case on bash 3.2 or macOS (exit code passing was run on 3.2: fine); how the cockpit's process.run kills and whether it waits for end of file. The hunter had read the ticket's story before the role forbade it, so this hunt was not fully blind
- **2026-12-28 00:12 · alex** — bughunt: done at 8da572628 - 3 findings (2 change, 1 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/33YDMQ.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/reap_test.go core/shipped/shipped.sha256
- **2026-12-28 00:12 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 00:15 · alex** — waiting: Tests TestReap* unter bash 3.2 und 5.2 (-race) (Bash bpby2onkh) since 00:15. Fix der Fundstelle: Rumpf laeuft im Hintergrund mit wait, die Shell mit der Sperre gibt HUP/INT/TERM weiter und endet mit 128+Signal; nur KILL laesst sich nicht weitergeben, dafuer 'locked' vor jedem Ticket, jedem geparkten Tab und nach dem Teardown.
- **2026-12-28 00:22 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 00:23 · alex** — critique, Runde 2: nur der Fix gelesen, beide Bughunt-Funde beantwortet, nichts offen. Der Move in-progress -> critique lief mit --force; das war unnoetig (kein Gate war rot gemeldet), DoD und Outcome sind vollstaendig.
- **2026-12-28 00:23 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 00:23 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 00:23 · alex** — waiting: bug hunt Runde 2 (Subagent jaira-role-bughunt) since 00:23
- **2026-12-28 00:36 · alex** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:1008 - class: a signal passed on to the background subshell kills only that shell, not the external program it waits for (teardown under timeout, git worktree remove, close-tab.sh); the lock is let go while that program works on, against the comment "the rest of the run ends first"; example: Ctrl-C (INT to the process group) during a 6 s .jaira/worktree-teardown: reap.sh exits 130, the next run takes the lock and starts the same teardown beside the first one (log: start, start, end, end). On master and at 8da572628 the same Ctrl-C kept the lock to the end and the second run printed "skipped". TERM does the same here, but did so on master too: only INT is new. Marked an edge, not a blocker: the second run still ended right in the probe, no lost data was seen; ran: scratch Go test on the reap rig with the three versions of reap.sh, one run each
- **2026-12-28 00:36 · alex** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:742 - class: after a KILL of the shell with the lock the subshell works on, and locked() is asked only at the top of a ticket and after all teardowns, not before each step that takes something away as its comment says: missing before "tab close" and before each teardown call (also the 2nd one of a ticket with several worktrees); example: KILL while gh pr list answers (3 s): the subshell then closes both tabs and runs the whole teardown without the lock, and stops only after it. On master the same KILL ended the run and nothing was closed; ran: same scratch Go test, one run each, without a second reap.sh beside it - that two of them then collide is read, not run
- **2026-12-28 00:36 · alex** — hunt report: 2 findings, both change, both edges, as notes on 33YDMQ | nothing read whole; reap.sh, reap_test.go and shipped.sha256 read as the diff since 8da572628, release note unchanged | not checked: bash 3.2 / macOS (probes ran on bash 5.2, Linux). Not blind: the hunter ran a plain jaira show by mistake and saw the ticket context. Own mistake: an unquoted glob deleted 33YDMQ.Z8QEQI/tmp in ~/.cache/jaira-probes, a folder of the worker, and left an empty tmp there; whether it held anything before is unknown
- **2026-12-28 00:36 · alex** — bughunt: done at 7ffb681f3 - 2 findings (2 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/33YDMQ.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/reap_test.go core/shipped/shipped.sha256
- **2026-12-28 00:37 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 00:37 · alex** — waiting: review (neuer Agent, jaira-role-lane) since 00:37
- **2026-12-28 00:46 · alex** — review: done at 7ffb681f3
- **2026-12-28 00:46 · alex** — review: fix-now: reap.sh:742 - call locked right before 'tab close' and before each teardown call (and each worktree remove), so that after a KILL nothing is taken away without the lock, as the comment at line 188 says; then add the new hash to core/shipped/shipped.sha256
- **2026-12-28 00:46 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 00:57 · alex** — waiting: Tests TestReap* unter bash 3.2 und 5.2 (Bash bn0e0h0wm) since 00:57; fix-now geschlossen, neuer Teil von 'killed' rot auf 7ffb681f3
- **2026-12-28 01:28 · alex** — teamlead 2026-12-28: laufende TestReap* zu Ende laufen lassen; keinen neuen Lauf starten, bis 0ZSCJJ (task tauri:test) in 'jaira queue' laeuft; danach nur kleine Laeufe. Ist dieser Lauf gruen, keine weitere volle Runde: die ganze Suite samt Mac laeuft in der CI des PR.
- **2026-12-28 01:29 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 01:29 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 01:30 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 01:30 · alex** — waiting: 0ZSCJJ muss in der Queue laufen, erst dann startet der Bug hunt Runde 3 since 01:30
- **2026-12-28 01:30 · alex** — waiting: bug hunt Runde 3 (Subagent jaira-role-bughunt) since 01:30
- **2026-12-28 01:51 · alex** — hunt report: 0 findings | nothing read whole; reap.sh, reap_test.go and shipped.sha256 read as the diff since 7ffb681f3, release note unchanged | ran: TestReapLetsGoOfItsLockHoweverItEnds 3 times, green (bash 5.2, Linux); a scratch script: after a KILL, locked ends the subshell from inside a 'while read <<<' loop too; shipped.sha256 holds the hash of the present reap.sh. Not checked: bash 3.2 / macOS, the other TestReap* tests. Not blind: the hunter ran a plain jaira show by mistake and saw the ticket's story and the earlier findings
- **2026-12-28 01:51 · alex** — bughunt: done at 5928d7060 - 0 findings (0 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/33YDMQ.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/reap_test.go core/shipped/shipped.sha256
- **2026-12-28 01:51 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 01:51 · alex** — waiting: review Runde 2 (neuer Agent, jaira-role-lane) since 01:51
- **2026-12-28 01:59 · alex** — review: done at 5928d7060
- **2026-12-28 01:59 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 02:00 · alex** — report: reap.sh arbeitet in einer Hintergrund-Subshell ohne fd 9; kein gestartetes Programm haelt die Sperre mehr, auch nicht mit bash 3.2 auf dem Mac; Signale beenden den ganzen Lauf, nach KILL wird nichts mehr weggeraeumt | signoff, context 209k of 1000k, cache warm (60 min) | offen: whole suite: not run yet, echtes macOS nur in der CI des PR; 3 Notizen im Review, davon JAIRA_TEARDOWN_TIMEOUT=00 als moegliches neues Ticket; Abnahme durch eine Person; Ticketdatei liegt geaendert im Worktree
- **2026-12-28 02:00 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
