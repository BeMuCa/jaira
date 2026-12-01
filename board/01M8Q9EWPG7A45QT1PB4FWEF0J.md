---
id: 01M8Q9EWPG7A45QT1PB4FWEF0J
title: "Das Board im Haupt-Checkout zeigt, welche Sessions gerade in den Worktrees arbeiten"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Im Board des Haupt-Checkouts ist ein Ticket als live markiert, solange eine Session in irgendeinem Worktree desselben Klons daran arbeitet."
context: |-
  Was heute falsch ist: Das Board im Haupt-Checkout zeigt nicht, dass ein Agent in einem Worktree gerade an einem Ticket sitzt. Das Ticket selbst ist sichtbar, die Live-Markierung fehlt.
  Warum: Session-Zettel (kleine Datei pro laufender Session: welche Session, welches Ticket, welche Lane, zuletzt gesehen) liegen pro Arbeitsordner unter ~/.jaira/state/<stateKey(root)>/sessions (core/ticket/store.go SessionsDir/stateDir). Jeder Worktree hat einen eigenen Ordner, das Board liest nur seinen.
  Ausloeser: Berk am 30.11.2026 - er arbeitet im Haupt-Checkout und will sehen, woran die Worker gerade live arbeiten. Problem bekannt als L93.
  Bekannt: Es gibt schon RepoStateDir (store.go), einen Ordner fuer alle Worktrees eines Klons. 8PSE04 loest das nicht, es betrifft nur doppelte Ticket-Dateien.
  Berks Richtung: wie die Tickets ueber einen Ref buendeln (siehe AMJB8G, Brainstorm laeuft), damit es auch ueber Rechner hinweg geht. Offen: Ref oder RepoStateDir - wird im AMJB8G-Brainstorm mit entschieden.
definition-of-done: Eine Session in einem Worktree erscheint im Board des Haupt-Checkouts als live am richtigen Ticket
tags:
  - tui
  - concurrency
blocked-by: []
related: []
commits: []
created-at: 2026-11-30T22:33:26Z
updated-at: 2026-11-30T22:33:26Z
---

# Das Board im Haupt-Checkout zeigt, welche Sessions gerade in den Worktrees arbeiten

## Definition of Done

- [ ] Eine Session in einem Worktree erscheint im Board des Haupt-Checkouts als live am richtigen Ticket
- [ ] Endet die Session, verschwindet die Markierung im Haupt-Checkout wie heute im eigenen Worktree
- [ ] Entscheidung Ref oder RepoStateDir steht als Notiz am Ticket, mit Grund

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

