---
id: 01MAYB1SDNTZBVFW6K92N3KZX0
title: "In den Ticket-Details verschiebt 'm' das falsche Ticket, wenn sie aus Comms geoeffnet wurden"
status: critique
ready: true
creator: alex
assignee: alex
goal: "'m' in den Details verschiebt immer das Ticket, das offen auf dem Bildschirm steht."
context: |-
  Wer ein Ticket aus Comms oeffnet und 'm' drueckt, verschiebt ein anderes: das unter dem Cursor auf dem Board.
  Ist das andere Ticket niemandem zugewiesen, wird es dabei auch noch auf die Person geschrieben. Der Auswahldialog nennt kein Ticket, also merkt man es nicht vorher.
  Nachgestellt am 2026-12-28 mit einem Scratch-Test im Paket internal/tui: Cursor auf Ticket A, B per showDetailWithoutAck geoeffnet (so oeffnet Comms), 'm', in-progress, Enter. Ergebnis: A steht in in-progress, B unveraendert in todo, keine Meldung.
  Ursache: internal/tui/model.go, openMove (Zeile 2400) und applyMove (Zeile 2483) nehmen m.selected(), das Ticket unter dem Board-Cursor, statt m.detail.
  Betroffen sind die Wege, die Details oeffnen, ohne den Cursor zu setzen: internal/tui/inbox.go Zeile 499 und 574. Die Taste 'b' in den Details wurde als weiterer Weg gemeldet, aber nicht nachgestellt.
  Gefunden von einem Bughunt-Agenten bei der Probe zu ESGK5H.
definition-of-done: "Aus den Details verschiebt 'm' das offene Ticket, vom Board aus das unter dem Cursor; ein Test geht jeden Weg durch, der Details oeffnet (Board, Comms, Chat-Verweis, Links)"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T12:47:19Z
updated-at: 2026-12-28T13:12:11Z
claimed-by: NVV6MG-2550901
claimed-at: 2026-12-28T12:52:23Z
updated-by: alex
outcome-what: "m pins the ticket it was pressed on (Model.subject/moving): the open one in the details, the card under the cursor elsewhere; the picker reads 'move <ID> to:'. isLogged goes by file path. leaveDetail resets the way back out of Comms."
outcome-why: "openMove and applyMove read the board cursor, which Comms, a chat reference, b and a follow-up do not set, so another ticket was moved and possibly assigned."
outcome-resolves: "DoD 1: one parametrised test over seven ways into the details; DoD 2: picker text; DoD 3: note; DoD 4: read-only logbook ticket after a reload. Checked: concurrency (reload while the picker is open: the pinned ticket stays, a change elsewhere is refused by unseen), error paths (ticket gone: refusal, neighbour untouched), unusual input (no ticket open: m does nothing), permissions (gate unchanged). DoD 5 is a person's."
executed-by: opus-5-6 medium
---

# In den Ticket-Details verschiebt 'm' das falsche Ticket, wenn sie aus Comms geoeffnet wurden

## Definition of Done

- [x] Aus den Details verschiebt 'm' das offene Ticket, vom Board aus das unter dem Cursor; ein Test geht jeden Weg durch, der Details oeffnet (Board, Comms, Chat-Verweis, Links)
  proof: internal/tui/movedetail_test.go TestMMovesTheOpenTicketWhateverOpenedIt (board, lane focus, milestone, comms, chat reference, link window, blocker); internal/tui/model.go subject/openMove/applyMove
- [x] Der Auswahldialog nennt das Ticket, das verschoben wird
  proof: internal/tui/view.go statusBar; asserted in TestMMovesTheOpenTicketWhateverOpenedIt
- [x] Release Note in core/release/notes/<ID>.md
  proof: core/release/notes/N3KZX0.md
- [x] Ein offenes Logbook-Ticket bleibt auch nach dem Neuladen der Tafel schreibgeschuetzt (m, e, E, X, R): sonst wuerde 'm' aus den Details es nach 2 Sekunden verschieben wollen
  proof: internal/tui/logbook.go isLogged; TestAnOpenLogbookTicketStaysReadOnlyOverAReload
- [ ] seen by a person: ein Ticket aus Comms oeffnen und 'm' druecken; unten steht 'move <ID> to:' mit der ID dieses Tickets

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 12:52 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 12:53 · alex** — decision (worker): the picker pins the ticket when m is pressed (Model.moving), like rejecting and sendingBack do; from the details it is m.detail, from the board the card under the cursor. A board reload while the picker is open can no longer swap it. isLogged goes by file path instead of pointer: a reload builds new pointers, so an open logbook ticket would have stopped being read-only once m reads m.detail.
- **2026-12-28 13:11 · alex** — found while probing: m in a ticket from Comms pointed returnTo at the ticket, so esc, esc ended in modeDetail without a ticket (board drawn, keys dead). Fixed in leaveDetail, because with subject() m would do nothing there. Tests that call applyMove must go through openMove now.
- **2026-12-28 13:12 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
