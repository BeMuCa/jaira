---
id: 01MAVJYVV2K84W0D10DQCN3SY9
title: Die Abschnitte der Notifications sind zugeklappt und zeigen dann nur das Neue
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Oeffnet man die Notifications, sieht man nur das noch nicht Gesehene; das Alte klappt man bei Bedarf je Abschnitt auf."
context: |-
  Seit 0.7.3 (571PM3) stehen die Notifications in Abschnitten mit Ueberschrift, aber immer mit allen Eintraegen (renderNotifications in internal/tui/inbox.go, Abschnitte in core/inbox/inbox.go).
  Alte, schon gesehene Eintraege verdecken so die neuen.
  Wunsch von Berk am 27.12.2026.
definition-of-done: "Jeder Abschnitt ist beim Oeffnen zugeklappt: die Ueberschrift mit Anzahl gesamt und neu, darunter nur die ungesehenen Eintraege; Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-27T11:07:48Z
updated-at: 2026-12-27T23:08:07Z
updated-by: Berk
claimed-by: CN3SY9-worker
claimed-at: 2026-12-27T22:58:13Z
outcome-what: "Notifications are folded up by section (heading with total and new, only unseen entries), sections ranked by their newest entry; messages are only in the Chat tab, where x acknowledges the selected one"
outcome-why: "Old, seen entries hid the new ones, and messages stood in two places"
outcome-resolves: each item has its test; the look on a real board is left for the person
review-summary: "Critique by the worker: shape stands. One list of rows is laid out once per reload and per fold; the chat draws one left and one right column. No simpler shape found that keeps the selection on its entry when sections move."
executed-by: opus-5-6
review-gaps: "Optimize by the worker: enter-on-a-message path, its helper openChatWith and the message row went with the section; Derive's Now went with its last use. Nothing else to remove."
---

# Die Abschnitte der Notifications sind zugeklappt und zeigen dann nur das Neue

## Definition of Done

- [x] Jeder Abschnitt ist beim Oeffnen zugeklappt: die Ueberschrift mit Anzahl gesamt und neu, darunter nur die ungesehenen Eintraege; Test
  proof: layNotes in internal/tui/inbox.go; TestSectionsOpenFoldedUpWithOnlyTheNew, TestTheNotificationListIsInSectionsByKind (counts)
- [x] Die Auswahl kann auf der Ueberschrift stehen; Enter klappt alle Eintraege auf und wieder zu, und man sieht, welcher Zustand gilt; Test
  proof: foldNotes, renderNotifications (marks); TestEnterFoldsASection
- [x] Ein neuer Eintrag laesst sich direkt auswaehlen und oeffnen, ohne aufzuklappen; Test
  proof: openComms selects the first unseen entry; TestSectionsOpenFoldedUpWithOnlyTheNew, TestEnterOpensTheTicketAndRemovesNothing
- [x] Ein Eintrag, der gerade durch die Auswahl gesehen wurde, verschwindet nicht unter der Auswahl, sondern erst beim naechsten Oeffnen oder Zuklappen; Test
  proof: noteShown in layNotes; TestSectionsOpenFoldedUpWithOnlyTheNew (read and left, opened again), TestEnterFoldsASection
- [x] Eine Ueberschrift auszuwaehlen markiert keinen Eintrag als gesehen; x auf einer Ueberschrift loescht nichts; Test
  proof: selectedEntry gives none on a heading; TestEnterFoldsASection
- [x] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
  proof: core/release/notes/CN3SY9.md; the i line of the help in internal/tui/view.go; README key list
- [ ] seen by a person: Abschnitte zu und auf im Board
- [x] Die Abschnitte stehen nach Zeit: der Abschnitt mit der neuesten Meldung oben, auch innerhalb eines Abschnitts das Neueste zuerst; bei gleicher Zeit gilt die Reihenfolge Questions, Acceptance, Handed to you, PR, PR closed, Taken over, Rejected, Milestones and epics; Test
  proof: layNotes; TestSectionsAreRankedByTheirNewestEntry, TestXStaysInItsSection, TestAMilestoneOfFiledTicketsHasAStableTime
- [x] Der Abschnitt Chat messages faellt weg: Nachrichten stehen nur noch im Chat-Tab, dort laesst sich alles, was bisher ueber die Notifications ging; keine Nachricht bleibt ungelesen haengen; Test
  proof: core/inbox sections without Message, addWaiting, ackMessage, messageFacts; TestEveryWaitingMessageIsInTheChat, TestEveryKindHasOneSection
- [x] Die Ueberschriften heissen kurz PR und PR CLOSED
  proof: sections in core/inbox/inbox.go; TestSectionsAreRankedByTheirNewestEntry

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] read inbox.go, box.go (acknowledge, sweep) and ADR 0080
- [x] rows of the Notification tab: headings and entries, sections ranked by their newest entry, folded by default
- [x] selection by row id, also when a section moves or its entry leaves
- [x] messages only in the chat: every waiting message has a place, x acknowledges the selected one
- [x] stable time for derived entries
- [x] tests, help, README, release note

## Progress
- **2026-12-27 22:51 · Berk** — Berk 2026-12-27: Abschnitte dynamisch nach der neuesten Meldung sortieren, wenn es nicht zu viel Umbau ist; sonst feste Reihenfolge wie im DoD-Punkt. Rejected bleibt ein eigener Abschnitt.
- **2026-12-27 23:00 · Berk** — Decisions: (1) ranking by newest entry is small, so it is built; the fixed order only breaks ties. (2) Kept the three 0.8.0 sections (workers, keys and unproven messages, messages not opened) as notifications, placed after PR CLOSED in the tie order. (3) Opening Comms selects the first unseen entry, which reads that one, as before; with nothing new it stands on the first heading and reads nothing. (4) Messages: x in the conversation acknowledges the selected received message only; reading never does. That is SA3BER's rule (ADR 0080: leaves the remote 7 days after x, 28 days at the latest, own copy stays) moved to the Chat tab. x on a person does nothing. (5) A waiting message this computer's copy does not hold, or from another name of the reader, is shown in the chat from its inbox entry, so nothing is counted without a place. (6) After x the selection stays in its section, although the section may move down: x x x must not hit another section.
- **2026-12-27 23:00 · Berk** — A finished milestone whose tickets are all filed away had the time of the read (Now): it would have jumped to the top on every reload. It has its creation time now. The other derived entries use the ticket's updated-at, which only changes with the ticket.
- **2026-12-27 23:08 · Berk** — worked: critique on opus-5-6 (by jaira move)
- **2026-12-27 23:08 · Berk** — worked: optimize on opus-5-6 (by jaira move)
- **2026-12-27 23:08 · Berk** — waiting: one bug hunt over feat/cn3sy9 for CN3SY9, BKHK32 and JAS3WT together (background agent) since 00:08
