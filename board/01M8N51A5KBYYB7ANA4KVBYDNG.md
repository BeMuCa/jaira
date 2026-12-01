---
id: 01M8N51A5KBYYB7ANA4KVBYDNG
title: "Lane-Art Join: eine Lane mit join-from wartet auf Uebergaben eines anderen Boards, zur Laufzeit je Ticket einstellbar"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Eine Lane-Datei sagt mit join-from und join-wait, von welchen Boards wie viele Uebergaben ankommen muessen, bevor das Ticket weiterlaeuft; ein Ticket kann beides fuer sich ueberschreiben."
context: |-
  Was heute fehlt: Ein Ticket kann nur per blocked-by auf ein anderes warten, und das heisst: bis das andere ganz fertig ist. Es kann nicht mitten im Ablauf auf ein Zwischenergebnis warten.
  Berk am 30.11.: 'einzelne Join Lanes, die man zur Runtime so einstellen kann, dass sie von einem bestimmten Board den Output reingejoined bekommen. Board A, ueber Join Lane kommt ein Artefakt von Board B rein und dann geht Board A weiter.' Am 24.11.: die Join-Lane legt fest, auf wie viele Agenten sie wartet, optional aus welchen Lanes, mit einer Join-ID.
  Entwurf: join-from: <board>[, <board>], join-wait: <n> (Standard alle). Je Ticket: 'jaira set <id> join-from=<board oder ticket-ids> join-wait=<n>'. Join-ID = Handle des wartenden Tickets, die Quellen nennen ihn mit 'jaira handover --to'.
  Ein Join-Board (A + B -> C) ist ein Board, dessen erste Lane join-from: a, b traegt - nichts Eigenes.
  Baustein: YA7KW7. Schluessel in core/lane/lane.go, Gate in core/gate/gate.go.
  Wartet auf Berks Freigabe des Schnitts: YTE87T steht dafuer mit Frage in human. Nicht vorher bauen. Der ganze Entwurf steht in der Notiz 'Brainstorm 2 (Teamlead, 2026-11-30)' auf YTE87T.
definition-of-done: Eine Lane mit join-from/join-wait laedt; unbekanntes Board und join-wait < 1 werden gemeldet; Test
tags:
  - gates
blocked-by:
  - 01M4X5KN18G4VMHQAT10YA7KW7
related: []
follows: 01M4X5KRHB3FMQDH04Z1YTE87T
commits: []
created-at: 2026-11-30T02:37:38Z
updated-at: 2026-11-30T04:00:11Z
updated-by: Berk
---

# Lane-Art Join: eine Lane mit join-from wartet auf Uebergaben eines anderen Boards, zur Laufzeit je Ticket einstellbar

## Definition of Done

- [ ] Eine Lane mit join-from/join-wait laedt; unbekanntes Board und join-wait < 1 werden gemeldet; Test
- [ ] Ein Ticket verlaesst die Join-Lane erst, wenn join-wait Uebergaben von Tickets der genannten Boards da sind; die Ablehnung sagt 'wartet 1/2' und von wem; Test
- [ ] join-from und join-wait auf dem Ticket ueberschreiben die Lane-Datei; Test
- [ ] 'jaira next' und 'jaira list' zeigen ein wartendes Ticket als wartend, nicht als startbar; Release-Note

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 04:00 · Berk** — Teamlead 2026-11-30, aus Hunt und Review von YA7KW7 (feat/ya7kw7, signoff): Eine Uebergabe ist eine Notiz 'handover from <HANDLE>: <text>' auf dem Empfaenger-Ticket; core/ticket/handover.go liefert sie ueber Handovers() und Store.Senders() (Feld known). Ein Gate, das zaehlt 'X hat an Y uebergeben', muss: nach der aufgeloesten Ticket-Id gruppieren; entscheiden, ob known=false mitzaehlt (Vorschlag: nein); wissen, dass auch von Hand getippte Notizen dieser Form zaehlen - wer hier Faelschung ausschliessen will, braucht die Autorschaft aus der Git-Historie des Refs, nicht aus dem Notiztext. Board-Moves in der TUI stempeln handovers-seen nicht.
