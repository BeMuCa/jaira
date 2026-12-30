---
id: 01MB271G1ZVNEK8SQC88MFVY5G
title: Der Diff neben einem Ticket findet auch Commits auf einem Sammel-Branch
status: backlog
ready: true
creator: Berk
goal: "Wer ein Ticket oeffnet, das auf Abnahme wartet, sieht rechts immer dessen Code-Aenderungen, oder liest dort den wahren Grund, warum es keine gibt."
context: |-
  Berk am 30.12.2026: der Diff im Ticket klappt nicht immer, rechts steht 'No diff yet'.
  Ursache 1 (gemessen am 30.12.): ticketDiff in internal/tui/diffpane.go sucht einen Branch, der nach dem Ticket heisst, sonst nur Commits auf dem ausgecheckten Branch. Liegen mehrere Tickets auf einem Branch, findet es nichts, obwohl die Commits das Ticket nennen. Betroffen: R68J0X, 3ADC5S, BKHK32, JAS3WT.
  Ursache 2: bei 21 weiteren Tickets in human und signoff gibt es auf diesem Rechner gar keinen Commit. Entweder wurde der Code nie gepusht, oder das Ticket hat keinen Code (1BMR37 ist eine reine Pruefaufgabe). Die Meldung raet trotzdem, einen Branch zu pushen.
definition-of-done: "Nennt ein Commit auf irgendeinem lokalen oder Remote-Branch das Ticket, zeigt der Diff diese Commits, auch wenn der Branch anders heisst und nicht ausgecheckt ist; die Zeile darueber nennt den Branch; Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T00:54:13Z
updated-at: 2026-12-30T00:56:46Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: MFVY5G-worker
claimed-at: 2026-12-30T00:56:46Z
---

# Der Diff neben einem Ticket findet auch Commits auf einem Sammel-Branch

## Definition of Done

- [ ] Nennt ein Commit auf irgendeinem lokalen oder Remote-Branch das Ticket, zeigt der Diff diese Commits, auch wenn der Branch anders heisst und nicht ausgecheckt ist; die Zeile darueber nennt den Branch; Test
- [ ] Auf einem Sammel-Branch zeigt der Diff nur die Commits dieses Tickets, nicht die der anderen; Test
- [ ] Gibt es keinen Commit, sagt die Meldung verstaendlich beides: der Code liegt noch auf einem anderen Rechner, oder das Ticket hat keinen Code; Test
- [ ] Ein Ticket mit eigenem Branch verhaelt sich wie bisher; Test
- [ ] Das Oeffnen eines Tickets wird im jaira-Repo nicht spuerbar langsamer; Messung als Notiz
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

