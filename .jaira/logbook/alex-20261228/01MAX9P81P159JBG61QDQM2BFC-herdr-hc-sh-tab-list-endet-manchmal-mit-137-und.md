---
id: 01MAX9P81P159JBG61QDQM2BFC
title: "herdr-hc.sh tab list endet manchmal mit 137 und ohne Meldung, wenn hc ls haengt"
status: done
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
commits:
  - 0bffc25ee828f12f88abeff21a538e3478e32d60
  - 4a13b551cb2a1fd9e9cf5f8f95a4f47217e9a45d
  - 582ec2e59ddfac8cc3c8cbc72d7ea6e738db0cb1
created-at: 2026-12-28T03:04:18Z
updated-at: 2026-12-28T03:57:47Z
updated-by: alex
claimed-by: NVV6MG-585399
claimed-at: 2026-12-28T03:42:49Z
outcome-what: Der Waechter in herdr-hc.sh bounded() ignoriert TERM ab dem Moment vor seinem KILL; Test stellt den vollen Rechner mit einer Pause nach dem KILL nach
outcome-why: Der Vordergrund beendete den Waechter zwischen KILL und Meldung; Exit 137 ohne Text
outcome-resolves: "Haengt hc ls, steht die Meldung immer auf stderr. Geprueft: Nebenlaeufigkeit (TERM vor/nach trap), Fehlerpfade (hc selbst beendet: kein KILL, keine Meldung), Eingaben und Rechte unberuehrt"
executed-by: opus-5-6 medium
review-summary: "Antwortet hc nicht, beendet ein Waechter in herdr-hc.sh (bounded) es mit KILL und schreibt danach die Meldung. Das Skript sah das Ende von hc sofort und beendete den Waechter per TERM, manchmal bevor die Meldung geschrieben war: Exit 137 ohne Text. Jetzt ignoriert der Waechter TERM ab dem Moment vor seinem KILL, und das Skript wartet wie bisher auf ihn; die Meldung steht also immer da. Der Testfall 'ls hangs' macht die Luecke mit einer Pause nach dem KILL sicher sichtbar. Dazu Pruefsumme und Release-Notiz."
review-gaps: |-
  note: elsewhere: herdr-hc.sh:145 - beendet jemand anders hc ls mit KILL (z. B. OOM), endet tab list mit 137 ohne Text; war vorher so, nicht das Zeitlimit
  note: elsewhere: herdr-hc.sh:64 - endet hc genau am Zeitlimit von selbst, kommt die Meldung trotz Exit 0 und voller Liste; war vorher so
  note: elsewhere: herdr-hc.sh:165 - tab get, tab close, pane get und send haben kein Zeitlimit; war vorher so, Ticket 1YAR2C
test-verdict: "pass: core/role TestHerdrHc.* und TestEveryInstalledFile, wintrap, vet, build, shipped --check gruen (RC=0); DoD 1-3 im Baum geprueft, ls_hangs ohne die Aenderung rot; 24 haengende hc ls gleichzeitig: 24/24 mit Meldung, Exit 137; hc verweigert: Exit 4 und dessen stderr, kein falsches Zeitlimit; die Aenderung schreibt nichts Gemeinsames; whole suite: not run yet"
hunt-verdict: "pass: bughunt done at 4a13b551c, 0 change, 2 pre-existing (1 note for the person, 1 filed as 1YAR2C)"
review-verdict: "accept: alle drei Kriterien erfuellt; mit Pause nach dem KILL altes Skript 137 ohne Text, neues 137 mit Meldung; Tests zu herdr-hc.sh, Pruefsummen-Test und wintrap gruen; ganze Suite nicht gelaufen (tests: affected)"
review-round: 1
review-verdict-gaps: |-
  note: elsewhere: herdr-hc.sh:145 - beendet jemand anders hc ls mit KILL (z. B. OOM), endet tab list mit 137 ohne Text; war vorher so, nicht das Zeitlimit
  note: elsewhere: herdr-hc.sh:64 - endet hc genau am Zeitlimit von selbst, kommt die Meldung trotz Exit 0 und voller Liste; war vorher so
  note: elsewhere: herdr-hc.sh:165 - tab get, tab close, pane get und send haben kein Zeitlimit; war vorher so, Ticket 1YAR2C
review-check: "1. cd ~/projects/.worktrees/jaira-qm2bfc && d=$(mktemp -d) && printf '#!/usr/bin/env bash\\nsleep 8\\n' > $d/hc && chmod +x $d/hc && HC_BIN=$d/hc JAIRA_HC_TIMEOUT=1 bash core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh tab list; echo exit $?  2. nach etwa 1 s steht da 'hc ls gave no answer before the 1s were up' und 'exit 137'  3. go test ./core/role -count=1 -run 'TestHerdrHcTabListSaysWhichTerminalDidNotAnswer/ls_hangs' endet mit ok; der Test stellt den vollen Rechner nach"
given-back: 0 before round 1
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
- **2026-12-28 03:49 · alex** — testing: note: edge: beendet jemand anders hc mit KILL (z. B. OOM), endet tab list weiter mit 137 ohne Text; war vorher so, ausserhalb des Ziels (Zeitlimit)
- **2026-12-28 03:49 · alex** — waiting: Bughunt zu 4a13b551c (Hintergrund-Agent) since 03:49
- **2026-12-28 03:52 · alex** — bughunt: pre-existing: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:165 - class: hc calls outside bounded() have no deadline, JAIRA_HC_TIMEOUT does not apply: 'tab get' (165), 'tab close' (170, 172, 175), 'pane get' (178), 'pane send-text/run' (198), 'pane send-keys' (204), 'tab create' (hc run, 123); example: a terminal whose 'hc get' never returns hangs 'pane get t1' with JAIRA_HC_TIMEOUT=1. reap.sh hget (230, called at 884/888) and close-tab.sh ask (187) call it without a bound of their own, so they hang too; core/worker/worker.go cuts it off after 45 s. blame: 655874a6b, adc25d526 (before the ticket); ran: an hc stub that sleeps 25 s, 'timeout 6 bash herdr-hc.sh pane get t1' (exit 124 after 6 s; same for tab get, tab close, pane send-text); the callers: read
- **2026-12-28 03:52 · alex** — bughunt: pre-existing: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:64 - class: hc ends by itself in the moment the deadline strikes, the watchdog's KILL still finds the ended process and the message is written although hc answered; example: hc ls answers after 0.99 s with JAIRA_HC_TIMEOUT=1: exit 0, full list on stdout, and 'hc ls gave no answer' on stderr. Harmless today for core/worker/worker.go, which reads stderr only on a failure. blame: the kill && echo line is older than the ticket; ran: 600 runs each, 100 at once: old script 29 times, new script 32 times
- **2026-12-28 03:52 · alex** — hunt report: 2 findings, 0 change, 2 pre-existing, both notes on QM2BFC; the fix itself holds: at the deadline the old script left 76 of 600 runs with exit 137 and no message, the new one 0 of 600 | read whole: herdr-hc.sh, core/role/role_test.go, the release note; shipped.sha256 only its new line, which matches the script | not checked: macOS bash 3.2 and Git Bash, no such machine here; the other files of package core/role were not read; the hunter had seen the ticket's story (jaira show) before reading the rule against it, so these eyes were not fully fresh
- **2026-12-28 03:52 · alex** — bughunt: done at 4a13b551c - 2 findings (0 change, 2 pre-existing) in 4 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/QM2BFC.md core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh core/role/role_test.go core/shipped/shipped.sha256
- **2026-12-28 03:52 · alex** — testing: Fund 'hc ohne Zeitlimit ausserhalb bounded()' ist Ticket 1YAR2C (noch ohne assignee). Fund 'Meldung trotz Antwort genau am Zeitlimit' bleibt Notiz: aelter als dieses Ticket, Exit 0 und Liste vollstaendig
- **2026-12-28 03:53 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 03:53 · alex** — waiting: review (neuer Agent) since 03:53
- **2026-12-28 03:55 · alex** — review: done at 4a13b551c
- **2026-12-28 03:55 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 03:56 · alex** — report: herdr-hc.sh meldet einen haengenden hc ls jetzt immer (Waechter ignoriert TERM vor seinem KILL), Test ls_hangs stellt die Luecke nach | signoff, context 119k of 1000k, cache warm 60 min | offen: Abnahme durch eine Person; whole suite: not run yet; Folge-Ticket 1YAR2C ohne assignee
- **2026-12-28 03:57 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
