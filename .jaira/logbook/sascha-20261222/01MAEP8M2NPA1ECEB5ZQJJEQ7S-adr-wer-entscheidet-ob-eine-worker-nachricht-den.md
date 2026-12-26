---
id: 01MAEP8M2NPA1ECEB5ZQJJEQ7S
title: "ADR: wer entscheidet, ob eine Worker-Nachricht den Teamlead weckt"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Die Entscheidung zu Filter, Haiku, Vorarbeiter und laya ist im Repo nachlesbar, auch wenn die Tickets laengst abgelegt sind."
context: |-
  Die Entscheidung vom 22.12.2026 steht heute nur verteilt in Tickets: W4KK5T (Filter), DWWQMQ (Haiku), XT42NY (Vorarbeiter, abgelehnt), HN9YXE und MB7WNH (Messung).
  Wer in einem halben Jahr einen Vorarbeiter oder laya vorschlaegt, findet nicht, dass beides gemessen und verworfen wurde.
  Alex will dafuer ein ADR im Format unseres Standards fuer ADRs (22.12.2026): YAML-Kopf mit id, title, status, date, deciders, affects; Abschnitte Kontext, Entscheidung, Begruendung, gepruefte Alternativen, Folgen; eine Bildschirmseite. Text englisch, weil Dokumente in diesem Repo englisch sind.
  Die Nummer ist 0078: 0001 bis 0077 vergibt der offene Pull Request #255 (7YQ1JC).
definition-of-done: "docs/adr/0078-cockpit-who-wakes-the-teamlead.md liegt im Format unseres Standards fuer ADRs vor, hoechstens eine Bildschirmseite"
tags:
  - docs
blocked-by: []
related: []
follows: 01MAEJNKPRN9M5BYYF65MB7WNH
commits:
  - bc3e659d819bf50e29e8d001fd99200b660b1726
created-at: 2026-12-22T10:55:26Z
updated-at: 2026-12-22T12:15:12Z
updated-by: Sascha
claimed-by: NX2CFP-2962840
claimed-at: 2026-12-22T11:52:07Z
outcome-what: "docs/adr/0078-cockpit-who-wakes-the-teamlead.md: Entscheidung zu Filter, Haiku, Vorarbeiter und laya als ADR; Zahlen mit Quelle, Offenes als offen"
outcome-why: Die Entscheidung stand nur verteilt in fuenf Tickets; ein Vorschlag fuer Vorarbeiter oder laya kaeme sonst wieder
outcome-resolves: "Alle fuenf Punkte der Definition of Done, siehe proof je Punkt; beide fix-now-Punkte der Review geschlossen"
review-summary: "Delta review from bbbcbfcae (one file, 13 changed lines). The decision record 0078 now lists everything that is still open under W4KK5T: the first three steps, the display of held messages, the timer and the rule for presses. Before, only the three steps were named, so the rest read as finished. It also names the measurement MB7WNH beside the eval file, so a reader finds the source of the numbers even before that branch is merged. Both points of the previous review are answered; the numbers in the changed lines match the eval on feat/mb7wnh. No code changed."
review-gaps: |-
  note: limit: docs/WORKER-MESSAGE-EVAL.md on this branch does not hold the cited numbers until feat/mb7wnh is merged; the ADR names MB7WNH as the source, so merge that branch first or together
  note: limit: the rules-alone numbers (0 of 320, 120 of 886) were measured at 919d6e1b1 of feat/w4kk5t; that branch has moved on since, and the ADR says the final order is not measured yet
  note: elsewhere: .jaira/lanes/in-progress.md is modified and uncommitted in this worktree, a regenerated lane text and not part of this ticket; leave it out of the logbook commit
test-verdict: "pass: Runde 2 prueft nur 68cfd3ad1 (ein Dokument, kein Test deckt es ab): Zahlen unveraendert, beide fix-now-Punkte stehen drin, DoD 1-5 halten; check-ticket-commits und shipped-history RC=0. Runde 1: go vet RC=0, go test gruen bis auf core/role TestReapTearsDownWhatTheSetupBuilt/hangs (Zeitgrenze unter Last, Code gleich der Basis, dort CI gruen)"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2; Runde 1: bughunt done at bbbcbfcae, 1 Kante, jetzt geschlossen"
review-verdict: "accept: both fix-now points are closed, all five definition-of-done items hold, no blocker"
review-round: 2
review-verdict-gaps: |-
  note: limit: docs/WORKER-MESSAGE-EVAL.md on this branch does not hold the cited numbers until feat/mb7wnh is merged; the ADR names MB7WNH as the source, so merge that branch first or together
  note: limit: the rules-alone numbers (0 of 320, 120 of 886) were measured at 919d6e1b1 of feat/w4kk5t; that branch has moved on since, and the ADR says the final order is not measured yet
  note: elsewhere: .jaira/lanes/in-progress.md is modified and uncommitted in this worktree, a regenerated lane text and not part of this ticket; leave it out of the logbook commit
review-check: |-
  1. cd /home/alex/projects/.worktrees/jaira-jjeq7s
  2. cat docs/adr/0078-cockpit-who-wakes-the-teamlead.md - you see a header (id, title, status, date, deciders, affects) and five sections, 64 lines
  3. git show feat/mb7wnh:docs/WORKER-MESSAGE-EVAL.md | grep "rules and" - the first three rows show missed questions 6, 4, 3 and needless wakes 195, 190, 325; 886 minus 195 and 190 is the 691 to 696 in the ADR
  4. jaira show W4KK5T | grep "Messung am Endstand" - you see questions 0 of 320 and interim reports 120 of 886
  5. In the ADR read "Alternatives considered" - foreman, laya, session per message and longer word lists each have a reason
  6. In the ADR read "Open on 22.12.2026" - W4KK5T with display, timer and press rule is named as not accepted, DWWQMQ as not built
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: "true"
---

# ADR: wer entscheidet, ob eine Worker-Nachricht den Teamlead weckt

## Definition of Done

- [x] docs/adr/0078-cockpit-who-wakes-the-teamlead.md liegt im Format unseres Standards fuer ADRs vor, hoechstens eine Bildschirmseite
  proof: docs/adr/0078-cockpit-who-wakes-the-teamlead.md: Kopf mit id, title, status, date, deciders, affects, fuenf Abschnitte wie _template.md, 64 Zeilen
- [x] Jede Zahl stimmt mit docs/WORKER-MESSAGE-EVAL.md auf feat/mb7wnh oder der Messnotiz in W4KK5T ueberein
  proof: docs/adr/0078-cockpit-who-wakes-the-teamlead.md Why und Alternatives: 0/320 und 120/886 aus der Messnotiz in W4KK5T; 691-696 (886 minus 195/190), 4-6/320, 5 von 6, 11/1634, 10 gegen 14-18, 325 gegen 190-195, 7.5 GB aus WORKER-MESSAGE-EVAL.md auf feat/mb7wnh
- [x] Verworfen sind mit Grund genannt: Vorarbeiter, laya, eine Claude-Session je Nachricht, laengere Wortlisten
  proof: docs/adr/0078-cockpit-who-wakes-the-teamlead.md 'Alternatives considered, all rejected': foreman, laya, Claude Code session per message, longer word lists, je mit Grund
- [x] Was noch nicht gebaut ist, steht als offen da, nicht als fertig
  proof: docs/adr/0078-cockpit-who-wakes-the-teamlead.md Consequences, 'Open on 22.12.2026': W4KK5T samt Anzeige, Timer und Knopfdruck-Regel nicht angenommen, DWWQMQ nicht gebaut, Reihenfolge nicht gemessen
- [x] Kein Projektname, Pfad oder Nachrichtentext anderer Projekte
  proof: docs/adr/0078-cockpit-who-wakes-the-teamlead.md ganz gelesen: nur 'six projects', keine Namen, fremden Pfade oder Nachrichtentexte

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 10:55 · Sascha** — Teamlead 22.12.2026: Entwurf von docs/adr/0078-cockpit-who-wakes-the-teamlead.md liegt committet auf feat/jjeq7s. Aufgabe des Workers: gegen die Dokumente pruefen, nur Falsches aendern, durch die Lanes bis signoff bringen. Kein Code, keine Release-Note. docs/WORKER-MESSAGE-EVAL.md mit den neuen Zahlen liegt noch auf feat/mb7wnh. Der offene PR #255 beschreibt fuer jaira ein eigenes, kuerzeres ADR-Format; Alex hat hier ausdruecklich unseren Standard fuer ADRs gewaehlt.
- **2026-12-22 10:58 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 11:01 · Sascha** — Keine offene Entscheidung: Format, Sprache, Nummer und Inhalt stehen im Kontext. Pruefung des Entwurfs gegen die Quellen, vier Fehler: (1) '0 von 320, 120 von 886' steht nicht in WORKER-MESSAGE-EVAL.md, sondern in der Messnotiz in W4KK5T; die fixed rules im Dokument sind ein frueherer, lockererer Regelsatz. (2) 'zehntausende Token je Claude-Code-Session' hat keine Quelle, ersetzt. (3) W4KK5T und DWWQMQ klangen fertig, stehen jetzt als offen da. (4) Titel im Kopf und in der Ueberschrift waren verschieden.
- **2026-12-22 11:03 · Sascha** — optimize: nichts doppelt (docs/adr ist neu, docs/WORKER-MESSAGE-EVAL.md traegt die Tabellen, das ADR nur die Zahlen der Entscheidung). note: limit: das ADR nennt Zahlen der zweiten Messung, die erst mit feat/mb7wnh auf master kommen; MB7WNH zuerst oder gleichzeitig mergen.
- **2026-12-22 11:04 · Sascha** — waiting: bug hunt (Subagent) und go test ./... since 12:04
- **2026-12-22 11:05 · Sascha** — bughunt: change: docs/adr/0078-cockpit-who-wakes-the-teamlead.md:39-41 (also 46-50) - class: a number whose named source does not hold it on this branch; example: the ADR cites docs/WORKER-MESSAGE-EVAL.md for 691 to 696 of 886 and 4 to 6 of 320, and takes 11 of 1634 and laya 10/325 from the same measurement, but at HEAD that file is still the HN9YXE version (this repository only, 487 messages) and has none of them; they are only in the version on feat/mb7wnh, which is not an ancestor of HEAD. If this branch merges first, a reader who checks the ADR finds other numbers. Edge, not a blocker: the numbers themselves match feat/mb7wnh; it goes away once feat/mb7wnh is merged first or the ADR names that ticket as the source; ran: git show HEAD:docs/WORKER-MESSAGE-EVAL.md | grep -cE "1634|886|691|696" (0), git merge-base --is-ancestor feat/mb7wnh HEAD (exit 1)
- **2026-12-22 11:05 · Sascha** — hunt report: 1 finding, 1 of them change (edge, no blocker), as a note on JJEQ7S | read whole: docs/adr/0078-cockpit-who-wakes-the-teamlead.md, .jaira/lanes/in-progress.md (uncommitted, only the regenerated conversational paragraph); numbers compared with the eval on feat/mb7wnh and the measurement note on W4KK5T, all match | not checked: whether the header follows the format of our ADR standard (no template read); concurrency and permissions have nothing to apply to in two text files. The hunter saw the ticket text before reading the role, so this hunt was not blind to its story
- **2026-12-22 11:05 · Sascha** — bughunt: done at bbbcbfcae - 1 finding (1 change, 0 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md docs/adr/0078-cockpit-who-wakes-the-teamlead.md
- **2026-12-22 11:21 · Sascha** — testing: erster go test ./... rc=1 bei load 40-60 (drei andere Worker testen gleichzeitig): 10-Minuten-Timeout in core/role, internal/cli, internal/tui; dazu drei Zeit-Tests in core/role (TestSpawnOffsetLock, TestBusyDoesNotCountItsOwnAncestors, TestReapTearsDownWhatTheSetupBuilt/hangs). Der Branch aendert kein Go und kein Skript; CI ist auf der Basis ec60a15af gruen. Die drei Pakete laufen mit laengerem Limit noch einmal.
- **2026-12-22 11:21 · Sascha** — waiting: go test internal/tui, internal/cli, core/role since 12:21
- **2026-12-22 11:47 · Sascha** — testing: note: elsewhere: core/role TestReapTearsDownWhatTheSetupBuilt/hangs faellt lokal auch im zweiten Lauf und allein (22 s bei Grenze 20 s, load 18-27): core/role/reap_test.go:1011 misst die ganze Laufzeit von reap.sh, nicht nur das Aufraeumen, und haengt so an der Last der Maschine. Go und Skripte sind gleich der Basis ec60a15af, dort ist CI gruen; nicht von diesem Ticket.
- **2026-12-22 11:48 · Sascha** — waiting: review (frischer Agent, eigener Tab) since 12:48
- **2026-12-22 11:50 · Sascha** — spawn.sh kam zweimal nicht hoch (t319, t31b, beide leer und geschlossen): unter Last schluckt die Shell die Startzeile, bevor ihr Prompt steht. Review laeuft deshalb als Subagent mit frischem Kontext; er stirbt mit dieser Session. waiting: review (Subagent) since 12:50
- **2026-12-22 11:52 · Sascha** — review: done at bbbcbfcae
- **2026-12-22 11:52 · Sascha** — review: fix-now: (1) docs/adr/0078-cockpit-who-wakes-the-teamlead.md:58 - auch Timer, Anzeige der zurueckgehaltenen Nachrichten und Knopfdruck-Regel (Zeilen 29-31) als W4KK5T und offen nennen, nicht nur steps 1 to 3. (2) Zeilen 39-40 - neben docs/WORKER-MESSAGE-EVAL.md die Messung MB7WNH nennen, weil die Datei auf diesem Branch die Zahlen noch nicht hat. Kein Blocker, verdict accept.
- **2026-12-22 11:53 · Sascha** — stop-after-fix gesetzt: die zwei fix-now-Punkte aendern unter 10 Zeilen in einem Dokument. Beide geschlossen.
- **2026-12-22 11:54 · Sascha** — waiting: review 2 (neuer Subagent) since 12:54
- **2026-12-22 11:56 · Sascha** — review: done at 68cfd3ad1
- **2026-12-22 11:56 · Sascha** — report: docs/adr/0078-cockpit-who-wakes-the-teamlead.md gegen die Quellen geprueft und berichtigt (Herkunft der Zahlen, eine Aussage ohne Quelle, Offenes als offen); Branch gepusht, kein PR | signoff, context 180k of 1000k, cache warm 60 min after last answer | offen: Alex nimmt an; feat/mb7wnh zuerst oder zusammen mergen, sonst fehlen die Zahlen in docs/WORKER-MESSAGE-EVAL.md; core/role TestReapTearsDownWhatTheSetupBuilt/hangs lokal rot unter Last, nicht von diesem Ticket
- **2026-12-22 11:59 · Sascha** — Accepted from signoff: angenommen:
- note: limit: docs/WORKER-MESSAGE-EVAL.md on this branch does not hold the cited numbers until feat/mb7wnh is merged; the ADR names MB7WNH as the source, so merge that branch first or together
- note: limit: the rules-alone numbers (0 of 320, 120 of 886) were measured at 919d6e1b1 of feat/w4kk5t; that branch has moved on since, and the ADR says the final order is not measured yet
- note: elsewhere: .jaira/lanes/in-progress.md is modified and uncommitted in this worktree, a regenerated lane text and not part of this ticket; leave it out of the logbook commit
- **2026-12-22 12:00 · Sascha** — cockpit: accepted by the person, signoff -> done
- **2026-12-22 12:14 · Sascha** — needs you: pr: Push gestoppt, nichts gepusht, kein PR. Volle Suite (scripts/test-shard.sh 0 2 und 1 2, -race -count=1) auf 68cfd3ad1 rot, erster Fehler: core/role TestReapTearsDownWhatTheSetupBuilt/hangs (75 s, Grenze 20 s), auch allein rot (42 s, Load 18-21). Dazu core/settings TestUpdateTwoWritersAtOnce (Lock-Timeout), allein 3 von 3 gruen. Alles andere gruen, auch vet, build, Windows-Check, shipped-Manifest und Scan. Der Branch aendert nur docs/adr und das Ticket; CI ueberspringt dafuer die Test-Jobs (code=false). Last als Ursache ist wahrscheinlich, nicht bewiesen. Optionen: 1) (Empfehlung) trotz der zwei roten Tests pushen und PR oeffnen, beide Tests stehen im PR-Text; 2) warten, bis die anderen Worker fertig sind, und core/role noch einmal laufen lassen; 3) erst den Test hangs in einem eigenen Ticket reparieren.
