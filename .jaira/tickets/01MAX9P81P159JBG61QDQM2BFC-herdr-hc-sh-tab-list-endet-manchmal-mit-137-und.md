---
id: 01MAX9P81P159JBG61QDQM2BFC
title: "herdr-hc.sh tab list endet manchmal mit 137 und ohne Meldung, wenn hc ls haengt"
status: testing
ready: true
creator: alex
assignee: alex
goal: "Haengt 'hc ls', sagt herdr-hc.sh tab list immer 'hc ls gave no answer', auch auf einem vollen Rechner."
context: |-
  Am 2026-12-28 in der CI von PR 376 rot (ubuntu, nur dieser Test): TestHerdrHcTabListSaysWhichTerminalDidNotAnswer/ls_hangs, 'a hung hc ls: exit 137, stderr ""' nach 2,1 s. Der PR beruehrt weder Skript noch Test.
  137 heisst: mit KILL beendet. Das Zeitlimit griff also, aber das Skript gab 137 weiter, statt seine Meldung zu schreiben. Ein Aufrufer sieht dann einen Fehler ohne Grund.
  Zu pruefen in core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh: wird nur 124 als Zeitlimit gelesen, nicht 137 (timeout -k), oder trifft das KILL das Skript selbst?
definition-of-done: "Die Ursache steht als Notiz am Ticket, nachgestellt oder am Code belegt"
tags:
  - ci
blocked-by: []
related:
  - 01M86H5VJ5DK1MDM8Y6NQNB5S4
commits: []
created-at: 2026-12-28T03:04:18Z
updated-at: 2026-12-28T03:48:48Z
updated-by: alex
claimed-by: NVV6MG-585399
claimed-at: 2026-12-28T03:42:49Z
outcome-what: Der Waechter in herdr-hc.sh bounded() ignoriert TERM ab dem Moment vor seinem KILL; Test stellt den vollen Rechner mit einer Pause nach dem KILL nach
outcome-why: Der Vordergrund beendete den Waechter zwischen KILL und Meldung; Exit 137 ohne Text
outcome-resolves: "Haengt hc ls, steht die Meldung immer auf stderr. Geprueft: Nebenlaeufigkeit (TERM vor/nach trap), Fehlerpfade (hc selbst beendet: kein KILL, keine Meldung), Eingaben und Rechte unberuehrt"
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "Eigenes Testfeld slowKill und zweiter ls-hangs-Fall entfernt: der bestehende Fall ls hangs stellt die Pause nach dem KILL selbst nach. Sonst nichts zu entfernen"
---

# herdr-hc.sh tab list endet manchmal mit 137 und ohne Meldung, wenn hc ls haengt

## Definition of Done

- [x] Die Ursache steht als Notiz am Ticket, nachgestellt oder am Code belegt
  proof: Notiz 'Ursache' am Ticket; nachgestellt in TestHerdrHcTabListSaysWhichTerminalDidNotAnswer/ls_hangs: ohne Aenderung exit 137, stderr leer
- [x] Endet hc ls durch TERM oder KILL des Zeitlimits, kommt die Meldung und ein Exit-Code ungleich 0; Test, der ohne die Aenderung rot ist
  proof: herdr-hc.sh:63 (trap '' TERM vor dem KILL); TestHerdrHcTabListSaysWhichTerminalDidNotAnswer/ls_hangs, ohne die Aenderung rot
- [x] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md, falls Benutzer es merken
  proof: TestEveryInstalledFileIsAShippedVersion gruen; core/release/notes/QM2BFC.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 03:04 · alex** — Am Code gelesen (Teamlead 2026-12-28), Vermutung: Zeile 61 beendet hc mit KILL und schreibt erst danach die Meldung. Der Vordergrund sieht das Ende von hc sofort und raeumt den Waechter weg, bevor dessen echo laeuft. Dann bleibt 137 ohne Text. Meldung vor dem KILL schreiben oder im Vordergrund aus dem Exit-Code ableiten.
- **2026-12-28 03:42 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 03:43 · alex** — Ursache (am Code, herdr-hc.sh bounded): der Waechter macht 'kill -KILL hc && echo Meldung'. Der Vordergrund wartet nur auf hc, sieht dessen Ende sofort und schickt dem Waechter TERM; dessen trap macht exit 0, bevor das echo lief. rc bleibt 137, stderr leer. Kein timeout(1) im Spiel, das KILL trifft hc, nicht das Skript. Loesung: der Waechter ignoriert TERM ab dem Moment vor dem KILL; der Vordergrund wartet ohnehin auf ihn (wait $w). Nicht aus rc 137 abgeleitet: ein hc, das sonst wer beendet (OOM), haette dann eine falsche Meldung. Geschwister gesucht: kein zweiter solcher Waechter in den Skripten.
- **2026-12-28 03:47 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 03:48 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 03:48 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
