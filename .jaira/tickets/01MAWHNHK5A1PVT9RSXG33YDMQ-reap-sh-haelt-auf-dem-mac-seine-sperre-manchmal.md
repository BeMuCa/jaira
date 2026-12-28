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
updated-at: 2026-12-28T00:00:40Z
updated-by: alex
claimed-by: NVV6MG-3730099
claimed-at: 2026-12-27T23:35:52Z
outcome-what: "reap.sh fuehrt seinen Rumpf in einer Subshell ohne fd 9 aus statt in '{ ... } 9>&-', gibt deren Exit-Code weiter und hoert vor dem naechsten Ticket auf, wenn die Shell mit der Sperre beendet wurde. Neuer Test ueber drei Arten zu enden, Release-Notiz, Pruefsumme."
outcome-why: "bash 3.2 auf macOS vererbt die Kopie von fd 9, die es bei '{ ... } 9>&-' anlegt, an jedes gestartete Programm; was den Lauf ueberlebte, hielt die Sperre."
outcome-resolves: "DoD 1: Ursache nachgestellt, Notiz. DoD 2: kein Kind bekommt die Sperre mehr, Test vorher rot. DoD 3: Notiz. DoD 4: normal, Fehler, TERM getestet. Geprueft: Nebenlaeufigkeit (beendeter Lauf arbeitet hoechstens sein Ticket fertig), Fehlerwege (Exit-Code unter 3.2), Eingaben und Rechte unveraendert."
executed-by: opus-5-6 medium
---

# reap.sh haelt auf dem Mac seine Sperre manchmal noch, wenn der Lauf schon zu Ende ist

## Definition of Done

- [x] Die Ursache ist nachgestellt oder am Code belegt und steht als Notiz am Ticket
  proof: Notiz 'Ursache nachgestellt' am Ticket; TestReapLetsGoOfItsLockHoweverItEnds mit altem reap.sh unter bash 3.2.57 in allen drei Faellen rot
- [x] Ist reap.sh beendet, ist die Sperre frei, auch wenn ein Teardown fehlschlug oder ins Zeitlimit lief; Test, der ohne die Aenderung rot ist
  proof: reap.sh: Rumpf als Subshell '( ... ) 9>&-'; TestReapLetsGoOfItsLockHoweverItEnds: ohne die Aenderung rot (bash 5.2: terminated; bash 3.2: done, error, terminated), mit ihr gruen; TestReapTearsDownWhatTheSetupBuilt (fails, hangs) unter beiden gruen
- [x] core/release/notes/<ID>.md, falls sich das Verhalten fuer Benutzer aendert
  proof: core/release/notes/33YDMQ.md
- [x] Klasse: jedes Ende von reap.sh (normal, exit mit Fehler, TERM) loest die Sperre, auch wenn ein gestartetes Programm weiterlebt
  proof: core/role/reap_test.go TestReapLetsGoOfItsLockHoweverItEnds: done, error, terminated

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
