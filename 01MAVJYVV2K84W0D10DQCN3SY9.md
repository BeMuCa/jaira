---
id: 01MAVJYVV2K84W0D10DQCN3SY9
title: Die Abschnitte der Notifications sind zugeklappt und zeigen dann nur das Neue
status: done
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
commits:
  - f064a39229ba77cad06e8e4357c8ce29db13ddc1
  - 413c724e3a3b2a3f4e82b5f1863d173fdf6b6203
  - f5212aab59a86888adc6bb3100029a5349d49691
  - c2964600c9a96bb4fbae3127c1e93ec1db9fc073
created-at: 2026-12-27T11:07:48Z
updated-at: 2026-12-30T01:14:17Z
updated-by: Berk
claimed-by: CN3SY9-worker
claimed-at: 2026-12-27T22:58:13Z
outcome-what: "Notifications are folded up by section (heading with total and new, only unseen entries), sections ranked by their newest entry; messages are only in the Chat tab, where x acknowledges the selected one"
outcome-why: "Old, seen entries hid the new ones, and messages stood in two places"
outcome-resolves: each item has its test; the look on a real board is left for the person
review-summary: "The notifications open folded up. Each section shows its heading with two counts and only the entries not seen yet. Enter on a heading opens the section and folds it up again; a heading marks nothing as read and x on it deletes nothing. The section with the newest entry is on top. Messages are gone from this list: they are only in the Chat tab, where x acknowledges the selected message. A message that arrives below the window stays unread, and is counted beside the name, until you move down to it. The row of an unsigned message names its sender, also when it is about a ticket. This was a delta review from 413c724e3 to f5212aab5: both edges of the last review are closed."
executed-by: opus-5-6
review-gaps: |-
  note: edge: each key in the Chat tab lays out the whole conversation twice more, also while typing and with nothing unread: 84 ms per key at 1000 messages with one person, 256 ms at 3000, besides the drawing itself (readShown, internal/tui/inbox.go:283; ran). New in the last commit. Fix: look at the window only when this person has an unread message; tried in a copy, the cost is gone and the tests stay green
  note: limit: jaira inbox on the command line still calls such an old unsigned message a normal message; only the board lists it as unproven
  note: limit: the three sections for workers, keys and unopened messages are not in the order the ticket names; they stand after PR CLOSED when times are equal
blocked-reason: "review: small edges to fix now"
round: 3
back-from: review
back-by: lane
back-count: 1
test-verdict: "pass: go test ./internal/tui whole package after the last fix. whole suite: not run"
hunt-verdict: "pass: stop-after-fix, no hunt in this round"
review-verdict: "accept: both edges of the last review are closed, each with a test that fails without the fix; no blocker, one edge: slow keys in very long conversations. The whole suite and the look by a person are open"
review-round: 3
review-check: "1. run: cd ~/code/X_General/jaira-CN3SY9 && PATH=$HOME/.local/go/bin:$PATH go build -o ~/jaira-demo/jaira-cn3 ./cmd/jaira && ~/jaira-demo/demo-cn3.sh - wait for the line 'enter opens the board', press enter  2. press i: every section has a closed mark and its count, and below it only what was not seen yet; the entry under the cursor counts as seen at once; PR says 3 and 1 new  3. press arrow down to the heading PR, then enter: all 3 entries show and the mark points down; enter again: only the new one is left  4. look for messages in this list: there are none, the head counts them under Chat  5. press C, arrow down to grace, press enter, then x: under the chat it says 'acknowledged: it leaves the remote after 7 days', and the message stays  6. press esc until the board shows, q to close it, then delete the temp folder the script named"
review-verdict-gaps: |-
  note: edge: each key in the Chat tab lays out the whole conversation twice more, also while typing and with nothing unread: 84 ms per key at 1000 messages with one person, 256 ms at 3000, besides the drawing itself (readShown, internal/tui/inbox.go:283; ran). New in the last commit. Fix: look at the window only when this person has an unread message; tried in a copy, the cost is gone and the tests stay green
  note: limit: jaira inbox on the command line still calls such an old unsigned message a normal message; only the board lists it as unproven
  note: limit: the three sections for workers, keys and unopened messages are not in the order the ticket names; they stand after PR CLOSED when times are equal
stop-after-fix: "true"
given-back: 0 before round 3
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
- **2026-12-27 23:17 · Berk** — bughunt: done at cf419e9fb - 9 findings (9 change, 2 of them blockers, 0 pre-existing) over feat/cn3sy9 (CN3SY9, BKHK32, JAS3WT), first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/derive.go core/inbox/derive_test.go core/inbox/inbox.go core/inbox/inbox_test.go core/release/notes/BKHK32.md core/release/notes/CN3SY9.md internal/cli/inbox.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
1. bughunt: change: blocker: internal/tui/inbox.go:1323 - class: a message taller than the chat pane shows only its last lines, and nothing scrolls inside it; the row in the notifications that showed its start is gone, so the start is readable nowhere in the board, while the message counts as read. Example: 300 words at 80x24, 790 words at 150x40. ran: on 8dd4dda13 the notification detail shows the start, on this branch no view does.
2. bughunt: change: blocker: core/inbox/derive.go:128 with ReadGone (line 210) - class: a milestone whose tickets are all filed away has its creation time, and that becomes its read mark; any later change of a ticket then counts as "changed after it was read". Example: read in worktree A, then a worktree B with an older copy where the ticket is still in progress reloads: the mark is dropped and the milestone is new again in A. ran: ReadGone gives the mark as gone with Created, not with the time of the read as before. Also: a milestone finished today shows its creation date as its time.
3. bughunt: change: internal/tui/inbox.go:880 (addWaiting) - class: a waiting message entry this computer's copy does not prove is shown in the sender's conversation like a signed one; Box.Chats leaves unproven ones out on purpose. Example: a plain, unsigned message recorded by jaira 0.7.3 and still waiting after the upgrade stands under bob, unmarked. Same class: 0.7.3's "unreadable inbox ref" entry carries a slug as sender and opens a person of its own, "anna-lee-5f8627d6". ran: display with such entries; read: Received.over never removes kind message.
4. bughunt: change: internal/tui/inbox.go:772 (refreshChat) with 738 (ackMessage) - class: with the newest message selected, a reload moves the selection to a message that just arrived, and x now acknowledges it. Example: x meant for "first" acknowledges "second", which came a moment before; it leaves the remote after 7 days, the local copy stays. The moving is older, that x acts on it is new. ran.
5. bughunt: change: internal/tui/inbox.go:895 and 744 - class: the copy and the entry are matched by the sender's written name, which differs after a rename. Example: archived from "bob", entry from "New Bob" (a second clone of the repo fetching after the rename): the message is there twice, and x on one says "acknowledged already" while it still waits; x on the other works. ran: display and x; read: how the two names come about.
6. bughunt: change: internal/tui/inbox.go:872 - class: a person who is only listed because of a waiting message (the reader's own other name) leaves the list on x, and the cursor lands on somebody else, whose messages are then read unasked. Example: x on a message to yourself reads the next person's. ran.
7. bughunt: change: internal/tui/inbox.go:805 - class: when the copy of the messages cannot be read, the Chat tab says "Nobody else is active in this repository yet" while the head counts a message; before, the notifications still showed it. Example: messages.jsonl without read permission. ran on the branch; base: read.
8. bughunt: change: internal/tui/inbox.go:1144 - class: the line one types in is shortened rune by rune and measured each time, quadratic. Example: 4000 characters (the allowed maximum) take about 250 ms per drawing, before 0.2 ms; 1000 take 15 to 22 ms. ran.
9. bughunt: change: internal/tui/inbox.go:1136 (chatComposer) - class: the word about the last key stays while the selection moves on, and hides what the selected message is about. Example: x on one message, then up: "acknowledged: it leaves the remote after 7 days" stands under a message that was not. ran.
hunt report: 9 findings, all change, all in this one note as asked | read whole: internal/tui/inbox.go, core/inbox inbox.go derive.go box.go archive.go chat.go rows.go slug.go; as a diff: model.go, view.go, internal/cli/inbox.go, README, notes; tests in part | not checked: a real terminal, Windows, two real clones for 5. No fault found in the folding, ranking and selection: 12 random walks of 150 steps. Widths 20 to 170 overflow only below 36 columns, base up to 118.
- **2026-12-27 23:24 · Berk** — All 9 findings of the hunt are fixed. A long message is read page by page with up and down in the conversation. A finished milestone has the time its last ticket changed, read from the logbook. A waiting message without a kind comes from a jaira before 0.8.0 (a signed one always has a kind), so it is listed as unproven. Message and entry are matched by key, no longer by names. x acts on the message that was selected, also when another arrives. Tests: TestATallMessageCanBeReadWhole, TestAMilestoneOfFiledTicketsHasAStableTime, TestAnUnprovenMessageIsANotification, TestXAcknowledgesTheMessageThatWasSelected, TestAWaitingMessageIsShownWithoutTheCopy. No second hunt: the fresh review reads the whole branch, the fixes included.
- **2026-12-27 23:24 · Berk** — worked: testing on opus-5-6 (by jaira move)
- **2026-12-27 23:25 · Berk** — waiting: fresh review of feat/cn3sy9 for CN3SY9, BKHK32 and JAS3WT (background agent) since 00:25
- **2026-12-27 23:33 · Berk** — review: fix-now: commsRowText shows an unproven message about a ticket with the ticket id alone
- **2026-12-27 23:33 · Berk** — review: done at 413c724e3
- **2026-12-27 23:37 · Berk** — The review's three edges are closed, the one left to decide as well: a message that arrives below a tall selected one stays unread until it is on screen, so its count stands beside the name (TestAMessageBelowTheWindowStaysUnread). The row of an unproven message names its sender also when it is about a ticket (TestAnUnprovenMessageIsANotification). stop-after-fix set: small delta, only the change since 413c724e3 is reviewed.
- **2026-12-27 23:43 · Berk** — review: done at f5212aab5
- **2026-12-27 23:44 · Berk** — After the second review one line changed: readShown lays the conversation out only while something from this person is unread (it cost 84 ms per key at 1000 messages). It is the fix that review proposed and tried; the Comms tests pass after it, no agent reviewed the commit itself.
- **2026-12-28 00:37 · Berk** — Whole test suite at c2964600c: go vet clean, every package green. core/refsync hung in the normal run (master hangs the same: this machine never refuses 127.0.0.1:1); all its tests pass in an own network namespace, and those that need a normal user pass outside it. The look by a person is still open.
- **2026-12-30 00:53 · Berk** — Berk am 30.12.2026: 'CN3SY9: annehmen'. Im selben Text fragt Berk noch, wie man die Demo startet: angenommen auf Wort, ohne die Demo gesehen zu haben.
- **2026-12-30 01:14 · Berk** — Berk am 30.12.2026: Demo gesehen. Drei Wuensche zum Aussehen (Einrueckung, Abstand, Pfeil) stehen im Folge-Ticket; CN3SY9 bleibt angenommen.
