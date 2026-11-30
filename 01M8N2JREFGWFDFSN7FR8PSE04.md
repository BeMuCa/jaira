---
id: 01M8N2JREFGWFDFSN7FR8PSE04
title: Worker schreiben Tickets nur auf den Ref; die Ticket-Datei im Worktree entsteht erst beim Commit
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Alle Sessions und Worker schreiben ein Ticket nur an einer Stelle - seinem Ref -, egal aus welchem Worktree; eine Ticket-Datei im Checkout ist nur noch eine Kopie, die jaira beim Commit oder Logbook frisch vom Ref zieht. Kein Checkout zeigt mehr einen veralteten Stand."
context: |-
  Was falsch ist: jede Ticket-Datei gibt es pro Worktree einmal plus auf dem Ref. Ein Worker schiebt das Ticket in seinem Worktree weiter, die Datei im Haupt-Checkout bleibt alt. Beispiel 26.11.2026: 3ADC5S stand im Haupt-Checkout auf backlog, war aber laut Ref schon in signoff ('[behind ref: pull it]').
  Berks Vorschlag (24.11. und 30.11.2026): alle arbeiten auf dem Original-Board (dem Ref) statt auf Kopien; eine Kopie zieht man sich erst ganz am Ende.
  Was es schon gibt, jeweils nur ein Teil: K6BGB0 (signoff) zeigt den Ref-Stand, wenn die Datei zurueckliegt; 1K3RA8 (human, wartet auf Berks A/B) holt den Ref vor einem Schreibbefehl selbst nach; DPSFGE (backlog) will Ticket-Kopien aus git status heraushalten. Prozessregel bisher: Board-Schreibbefehle nur aus dem Haupt-Checkout.
  Offen: was 'die Datei reitet mit dem Code' (CLAUDE.md) dann heisst - der Commit nimmt die Datei, die jaira unmittelbar davor vom Ref schreibt; ob 1K3RA8 und DPSFGE darin aufgehen.
definition-of-done: "Brainstorm: wie Schreiben nur auf den Ref und 'Ticket reitet mit dem Code' zusammengehen, und ob 1K3RA8/DPSFGE darin aufgehen; als Notiz"
tags:
  - concurrency
blocked-by: []
related:
  - 01M5MNWJF240306ZVDA41K3RA8
  - 01M4TRC37SNBER05X090DPSFGE
  - 01M4TRC0ZE0GNWDWA1XDK6BGB0
commits: []
created-at: 2026-11-30T01:54:44Z
updated-at: 2026-11-30T20:26:57Z
updated-by: Berk
claimed-by: 8pse04-worker
claimed-at: 2026-11-30T20:26:57Z
---

# Worker schreiben Tickets nur auf den Ref; die Ticket-Datei im Worktree entsteht erst beim Commit

## Definition of Done

- [ ] Brainstorm: wie Schreiben nur auf den Ref und 'Ticket reitet mit dem Code' zusammengehen, und ob 1K3RA8/DPSFGE darin aufgehen; als Notiz
- [ ] Ein Worker in einem Worktree bewegt ein Ticket; jaira list und das Board im Haupt-Checkout zeigen den neuen Stand ohne pull
- [ ] Release-Notiz in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 11:47 · Berk** — Berk 30.11. fragt: muss man den Ticket-Stand ueberhaupt committen, der Ref ist doch immer aktuell? Antwort im Chat: Zwischenstaende nein - der Ref ist die Wahrheit; gebraucht wird der Datei-Commit nur (1) als Logbook-Eintrag beim Ablegen (dauerhaftes Archiv in git), (2) damit der PR-Diff Code und Ticket zusammen zeigt, (3) auf einem Board ohne Remote/nicht geteilt. Beim Bauen pruefen, ob (2) die Lane-Commits rechtfertigt oder der Logbook-Commit allein reicht.
- **2026-11-30 20:26 · Berk** — Berk 30.11. (2): Das eigentliche Problem ist das Board im HAUPT-Checkout - dort sieht Berk veraltete (stale) und doppelte Tickets (z.B. PWAF22 einmal auf dem Board und einmal im Logbook), weil die Dateien dem Ref hinterherhinken. Ob die Dateien in den Agenten-Worktrees passen, ist egal. DoD 2 ist der Kern: das Haupt-Board zeigt den Ref-Stand ohne pull und ohne Duplikate. Idee dazu (Berk): Worker-Worktrees zuschneiden (git sparse-checkout), .jaira/ dort gar nicht auschecken - Worker schreiben ohnehin nur auf den Ref. Im Brainstorm pruefen: braucht jaira im Worktree .jaira/lanes (Lane-Dateien liest es heute aus dem Checkout) - Fallback auf den Haupt-Checkout ueber git-common-dir? Go-Build braucht den ganzen Quellbaum, also nur .jaira/ ausnehmen, nicht Code-Ordner.
