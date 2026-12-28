---
id: 01MAWHNHK5A1PVT9RSXG33YDMQ
title: "reap.sh haelt auf dem Mac seine Sperre manchmal noch, wenn der Lauf schon zu Ende ist"
status: critique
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
commits: []
created-at: 2026-12-27T20:04:29Z
updated-at: 2026-12-28T00:22:57Z
updated-by: alex
claimed-by: NVV6MG-3730099
claimed-at: 2026-12-27T23:35:52Z
outcome-what: "reap.sh fuehrt seinen Rumpf in einer Hintergrund-Subshell ohne fd 9 aus und wartet auf sie; HUP/INT/TERM gibt es an sie weiter, endet dann mit 128+Signal; nach einem KILL hoert der Rumpf vor dem naechsten Ticket, geparkten Tab oder Loeschen nach dem Teardown auf. Test ueber vier Arten zu enden, Release-Notiz, Pruefsummen."
outcome-why: "bash 3.2 auf macOS vererbt die Kopie von fd 9, die es bei '{ ... } 9>&-' anlegt, an jedes gestartete Programm; was den Lauf ueberlebte, hielt die Sperre."
outcome-resolves: "DoD 1: Ursache nachgestellt, Notiz. DoD 2: kein Kind bekommt die Sperre, Test vorher rot. DoD 3: Release-Notiz. DoD 4: normal, Fehler, TERM, KILL getestet. Bughunt-Funde (Rumpf arbeitet nach TERM weiter, haelt stdout offen) behoben. Bleibt: nach KILL laeuft der begonnene Schritt noch zu Ende."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "none: no duplicate found (spawn.sh keeps its locks with 9>&- on external programs, a different need), no dead code, no hoistable work"
test-verdict: "pass: go build/vet RC=0; TestReap(LetsGo|RunsOne|TearsDown|ClosesAMerged) mit -race RC=0 (bash 5.2), alle TestReap* RC=0 unter bash 3.2.57 ohne flock (perl) und unter 5.2; wintrap, shipped, release und TestEveryInstalledFile gruen; DoD 1-4 im Baum geprueft. reap.sh im Probe-Repo unter 3.2 und 5.2: zwei Laeufe nacheinander, waehrend ein gestartetes Programm weiterlebt: 0 skipped; zwei gleichzeitig: einer skipped; Fehler: exit 2, danach frei. Ganze Suite: nicht gelaufen (tests: affected); echtes macOS nur in der CI"
hunt-verdict: "fail: nach TERM laeuft der Rumpf ohne Sperre weiter und stoert den naechsten Lauf"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
