---
id: 01MASM9XCPWSAKN226WY571PM3
title: "Comms im Board: Notifications und Chat getrennt zaehlen, Zahl sinkt nach dem Oeffnen, Notifications nach Art gruppiert"
status: critique
ready: true
creator: Berk
assignee: Berk
goal: "Im Kopf des Boards sieht man auf einen Blick, ob eine Notification oder ein Chat gekommen ist, die Zahl sinkt nach dem Ansehen, und die Liste sagt sofort, welche Art von Meldung wo steht."
context: |-
  Heute steht oben rechts nur '@ N' (commsBlock in internal/tui/inbox.go). Man sieht nicht, ob es Notifications oder Chat ist.
  Die Zahl bleibt gleich, auch nachdem man mit 'i' alles angesehen hat: sie zaehlt alle Eintraege, und nur 'x' nimmt einen weg.
  Die Liste hat nur zwei Bloecke, YOUR MOVE und FYI; alle Arten stehen darin gemischt.
  Ausloeser: Wunsch der Person am 26.12.2026, soll in den naechsten Sammel-PR.
  Bekannt: SA3BER (Kollege, in testing, Branch noch nicht gepusht) aendert dieselbe Datei und core/inbox. Aenderungen klein halten, damit das Zusammenfuehren leicht bleibt.
definition-of-done: "Der Kopf des Boards zeigt statt '@ N' zwei getrennte Zaehler mit Namen, Notifications und Chat, jeder mit seiner Zahl; bei wenig Platz eine Kurzform, die beide noch unterscheidet; Test"
tags:
  - tui
blocked-by: []
related: []
follows: 01M8MATJVWTNTWS8075FVX6N7V
commits: []
created-at: 2026-12-26T16:52:50Z
updated-at: 2026-12-26T17:38:45Z
updated-by: Berk
claimed-by: GFSJHW-1614456
claimed-at: 2026-12-26T17:29:10Z
executed-by: opus-5-6 low
outcome-what: "The board's head shows Notifications n and Chat n (Nn Cn when narrow) instead of @ n. Showing the Notifications tab marks the shown ones as read, opening a conversation marks that person's messages; the entries stay until x. Read keys are kept in inbox.json of the clone. The notification list is in sections by kind with counts, 'new' on unseen rows, and unread numbers beside the people in Chat."
outcome-why: "The single @ n did not say whether a notification or a chat had come, never went down after looking, and the list mixed all kinds in two blocks."
outcome-resolves: "Counters apart and by name: TestTheHeadCountsNotificationsAndChatApart. Drops on opening, survives a restart, rises again: TestOpeningTheNotificationsLowersTheirCounterOnly, TestOpeningAConversationLowersTheChatCounterByItsMessages. Sections: TestTheNotificationListIsInSectionsByKind. Checked: two writers, a failed write (warning, stays unread), unknown kind, several names of one person. Open for a person: item 8."
review-summary: "The board's head now shows two named counters, Notifications n and Chat n (Nn Cn when narrow), instead of one @ n. Each counts only what this clone has not looked at: showing the Notification tab marks everything there except chat messages as read, and opening a conversation (not its preview) marks that person's messages. Read marks are kept with a time in inbox.json, written under the same lock as fetches, so they survive a restart and are shared by the clone's worktrees; entries stay listed until x. The list is grouped by kind under headings with counts, what needs the reader first, 'new' on unseen rows, and unread numbers stand beside the people in Chat. Tried with two throwaway clones: 1/2, after i 0/2, after opening the chat 0/0, after a new message 0/1."
review-gaps: |-
  note: edge: fix-now: internal/tui/inbox.go markRead - when the write fails, keyComms tries it again on every key, on the UI thread: with a leftover inbox.lock each key (typing a chat message included) freezes the board 5 s until the lock is 30 s old, and each failure adds the same warning again. Fix: after a failed MarkRead do not try again until the next loadInbox (one flag on Model, reset there), with a test
  note: limit: a question or acceptance still open 30 days after it was looked at counts as new once more; decided on the ticket, it keeps the read marks bounded
  note: elsewhere: internal/tui/inbox.go commsIdx - the notification cursor is a list index, so an entry that arrives above it while Comms is open moves the selection, and x or enter then act on another row; there before this ticket, new ticket
test-verdict: "pass: round 2: core/inbox and internal/tui green (RC=0), vet clean; new tests for a message without a conversation, a notification shown on the way back, a message shown before it is recorded, read keys pruned after 30 days; items 1-7 and 9 checked. Round 1: internal/cli and core/release green, vet for windows, throwaway board: Notifications 3 Chat 3, after i 0 and 3, after opening one person Chat 1, a new message raises it, read-only state directory leaves both counters as they were. Left for the person: item 8. Whole suite not run (tests: affected)"
hunt-verdict: "pass: bughunt done at e86d0c345, 2 change (edges, no blocker, noted), 0 pre-existing; round 1 at 763462d25: 4 change fixed, 1 pre-existing (index cursor) left as a note for the person"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: items 1-7 and 9 hold in code, tests and a real run with two clones; no blocker, one fix-now edge (failed read mark retried on every key). Open for the person: item 8. Whole suite not run (tests: affected)"
review-round: 2
review-verdict-gaps: |-
  note: edge: fix-now: internal/tui/inbox.go markRead - when the write fails, keyComms tries it again on every key, on the UI thread: with a leftover inbox.lock each key (typing a chat message included) freezes the board 5 s until the lock is 30 s old, and each failure adds the same warning again. Fix: after a failed MarkRead do not try again until the next loadInbox (one flag on Model, reset there), with a test
  note: limit: a question or acceptance still open 30 days after it was looked at counts as new once more; decided on the ticket, it keeps the read marks bounded
  note: elsewhere: internal/tui/inbox.go commsIdx - the notification cursor is a list index, so an entry that arrives above it while Comms is open moves the selection, and x or enter then act on another row; there before this ticket, new ticket
review-check: "1. cd ~/code/X_General/jaira-571PM3 && go run ./cmd/jaira board  2. look top right: Notifications n and Chat n, each with its own number, highlighted when above zero  3. press i: the list has headings by kind with a count, what needs you first, and unseen rows say new  4. press esc: Notifications is 0, Chat is unchanged  5. press i, then C, then enter on a person with 'n new': the number beside the name goes, and after esc esc Chat is lower by exactly that number  6. press q and start again as in step 1: both numbers are as you left them"
stop-after-fix: "true"
---

# Comms im Board: Notifications und Chat getrennt zaehlen, Zahl sinkt nach dem Oeffnen, Notifications nach Art gruppiert

## Definition of Done

- [x] Der Kopf des Boards zeigt statt '@ N' zwei getrennte Zaehler mit Namen, Notifications und Chat, jeder mit seiner Zahl; bei wenig Platz eine Kurzform, die beide noch unterscheidet; Test
  proof: TestTheHeadCountsNotificationsAndChatApart, TestTheCommsBlockShrinksToItsShortFormWhenTheHeadIsFull (internal/tui/inbox_test.go)
- [x] Eine Chat-Nachricht zaehlt nur beim Chat, nicht auch bei den Notifications; Test
  proof: TestTheHeadCountsNotificationsAndChatApart
- [x] Oeffnet man die Notifications ueber i, gelten die gezeigten als gesehen und ihr Zaehler sinkt; die Eintraege bleiben in der Liste, bis x sie loescht; Test
  proof: TestOpeningTheNotificationsLowersTheirCounterOnly
- [x] Oeffnet man die Unterhaltung mit einer Person, gelten ihre Nachrichten als gelesen und der Chat-Zaehler sinkt um genau diese; Test
  proof: TestOpeningAConversationLowersTheChatCounterByItsMessages, TestTheChatCursorStaysOnItsPerson
- [x] Gesehen und gelesen bleibt nach einem Neustart des Boards erhalten, lokal in diesem Klon; eine neue Meldung erhoeht den Zaehler wieder; Test
  proof: TestOpeningTheNotificationsLowersTheirCounterOnly (reopened model, new entry counts again), TestOpeningAConversationLowersTheChatCounterByItsMessages
- [x] Die Notifications sind nach Art in Abschnitte mit Ueberschrift und Anzahl geteilt (was eine Handlung braucht zuerst), Ungesehenes ist erkennbar; Test
  proof: TestTheNotificationListIsInSectionsByKind
- [x] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
  proof: core/release/notes/571PM3.md; internal/tui/view.go renderHelp, TestHelpListsTheCommsKey, TestHelpExplainsEveryCardMark
- [ ] seen by a person: Kopf, Zaehler vor und nach dem Oeffnen, Abschnitte im Board ansehen
- [x] Zwei Schreiber gleichzeitig (Fetch schreibt neue Eintraege, Board markiert gelesen) verlieren nichts; gelesene Schluessel wachsen nicht unbegrenzt; jede Art steht in genau einem Abschnitt, eine unbekannte auch; Test
  proof: TestMarkReadBesideARecordLosesNothing, TestReadKeysGoWithTheirEntry, TestEveryKindHasOneSection (core/inbox/inbox_test.go)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/inbox: Read keys in the state file, MarkRead under the lock, pruned with their entry; test
- [x] core/inbox: one section per kind, those that need an action first; test over all kinds
- [x] tui: unread counts for notifications and per chat person, marked on showing the tab and on opening the conversation; tests
- [x] tui: head with two counters and a short form; sections and 'new' in the list, count beside the person in Chat; tests
- [x] help, README, docs, release note
- [x] look at it on a throwaway board

## Progress
- **2026-12-26 16:55 · Berk** — decision (main session 2026-12-26): 'opened' for notifications means the Notifications tab was shown with them in it; for chat, the conversation with that person was opened. Seen is separate from deleted: entries stay listed until x. i lands on the Notification tab, so that must not mark chat messages read.
- **2026-12-26 16:55 · Berk** — decisions (worker): (1) messages stay listed in the Notifications tab as a section of their own, because x lives there and an unreadable message is visible nowhere else; they count only at Chat. (2) Conversation opened = enter on the person or enter on their message; the preview beside the people list does not count. (3) Read keys live in inbox.json (new field read) next to acked: same lock, shared by the worktrees of the clone. (4) An entry seen while Comms is open keeps its 'new' until Comms is opened again, or nobody could see what was new. (5) The 'new' on a card stays as it is: it goes when the ticket is opened.
- **2026-12-26 17:07 · Berk** — per-person unread for 4PGXHM: Model.unreadFrom(slug) in internal/tui/inbox.go. An entry belongs to a person by the slug of the name it was sent under (sentBy), not by the canonical name: a person with two names has two refs, and opening one must not read the other's.
- **2026-12-26 17:07 · Berk** — found, not changed: the notification cursor is an index, so an entry that arrives above it while Comms is open moves the selection to another row (as before this ticket).
- **2026-12-26 17:07 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-26 17:08 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-26 17:10 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-26 17:11 · Berk** — waiting: bug hunt (agent) since 18:11
- **2026-12-26 17:17 · Berk** — bughunt: change: blocker: core/inbox/inbox.go:357 (pruneRead) - class: a read key of a derived entry (question:, acceptance:, pr_ready:, milestone_done:) is dropped only by x, never when the entry itself goes away. Two effects: read keys in inbox.json grow with every question or acceptance looked at, without limit; and an entry that returns under the same key is silently already read, so the counter does not rise. Example: 5 questions asked, looked at and answered leave 5 read keys and 0 entries; question 0 asked again shows N0 with 1 entry in the list. Same by construction for pr_ready:<id> (done, sent back, done again) and milestone_done:<id>. TestReadKeysGoWithTheirEntry asserts the keeping, so it does not catch this. ran: scratch test in internal/tui (move ticket to human with a question, i, esc, clear it, five times)
- **2026-12-26 17:17 · Berk** — bughunt: change: blocker: internal/tui/inbox.go:480 (loadChat; people list from core/inbox/chat.go:54 Partners) - class: a message is read only by opening the conversation with its sender, but messages exist whose sender has no conversation, so Chat n never drops except by x. That is every message sent under one of the reader own names: Partners leaves out pairs where both sides are mine, refsync messageEntries records them. Example: jaira msg <ticket assigned to me> (msg.go sends to the assignee, also when that is the sender); Chat 1, enter on the message lands on the people list, which does not have it, still Chat 1. ran: scratch test with inbox.Send ada to ada, Syncer.Incoming, i, enter: N0 C1 before and after, partners []
- **2026-12-26 17:17 · Berk** — bughunt: change: internal/tui/inbox.go:73 (loadInbox) and internal/tui/model.go:1816 - class: the Notification tab comes back on screen without readNotifications, which runs only on i, on N, and on a reload while Comms is the mode. Example: enter on a notification opens the ticket, a new entry arrives while the detail is open (mode is modeDetail, so not marked), esc shows the list with it, esc again: the board still says N1 for an entry that was shown. Heals on the next i. Not a blocker. model.go:1816 is old, unclear only in that; the rule that showing means read is new. ran: scratch test, N1 C0 in the list and on the board
- **2026-12-26 17:17 · Berk** — bughunt: change: internal/tui/inbox.go:510 (loadChat markRead) - class: the conversation is read from the git refs, markRead goes over m.inboxEntries from the last reload; a message on the ref and not yet recorded in inbox.json is shown but not marked, and nothing marks it when it is recorded later with the conversation still open. Example: a send from the Chat tab fetches (inbox.Send), so the reply of the other person appears in the open conversation; the next fetch records it and the head goes to Chat 1 for a message on screen, also after leaving. Heals when the conversation is opened again. Not a blocker. ran: scratch test with two clones: 3 lines shown at C0, then C1 after Syncer.Incoming and loadInbox
- **2026-12-26 17:17 · Berk** — bughunt: pre-existing: internal/tui/inbox.go:407 (selectedEntry) and :73 - class: the notification cursor is a list index, so an entry sorted in above it moves the selection to another row, and x or enter then act on that one. Example: cursor on a, reload brings newer b, x deletes b and a stays; an acked key never comes back, so b is lost. The chat cursor was given a stay-on-its-person fix, this one not. blame: eb0febd3b2 (before the ticket). ran: scratch test
- **2026-12-26 17:17 · Berk** — hunt report: 5 findings, 4 change (2 blockers) and 1 pre-existing, all as notes on 571PM3 | read whole: core/inbox (all non-test files), internal/tui/inbox.go; internal/tui/model.go and view.go NOT whole, only the hunks, reload, detail and Comms paths and header; inbox_test.go files as the diff; no earlier hunt | not fully blind: jaira show of the whole ticket ran before the skill was loaded, so goal, dod, outcome and notes were seen, and the blocker mark on the first finding leans on the dod item about read keys; not checked: Windows, the look in a real terminal, a full internal/tui test run (still running after 3 min when the hunt ended)
- **2026-12-26 17:17 · Berk** — bughunt: done at 763462d25 - 5 findings (4 change, 1 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/inbox.go core/inbox/inbox_test.go core/release/notes/571PM3.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-26 17:18 · Berk** — hunt report, line numbers corrected: read keys of derived entries is core/inbox/inbox.go:368 (not 357); message without a conversation is internal/tui/inbox.go:474 (not 480); message shown before it is recorded is internal/tui/inbox.go:495 (not 510). The full internal/tui test run was stopped unfinished; its result is unknown
- **2026-12-26 17:18 · Berk** — bughunt: done at 763462d25 - 5 findings (4 change, 1 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/inbox.go core/inbox/inbox_test.go core/release/notes/571PM3.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-26 17:19 · Berk** — worked: testing on opus-5-6 low (by jaira move)
- **2026-12-26 17:19 · Berk** — decision (worker): a read key of a derived entry is forgotten 30 days after it was read (as acks of recorded entries are). Not dropped as soon as the entry is gone: worktrees of one clone share the file and see different board states, so one would undo what was read in the other. An entry that returns under the same key (the same question asked again) therefore stays read, the same identity rule x already has.
- **2026-12-26 17:24 · Berk** — round 2: all four change findings fixed. Read keys carry a time and derived ones go after 30 days; enter on a message reads it even without a conversation; any key in Comms marks what is on screen (covers every way back into it); a message shown in the open conversation is read when it is recorded later. The index cursor (pre-existing) stays for the person.
- **2026-12-26 17:25 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-26 17:25 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-26 17:25 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-26 17:25 · Berk** — waiting: bug hunt round 2 (agent) since 18:25
- **2026-12-26 17:27 · Berk** — bughunt: change: core/inbox/inbox.go:375 (pruneRead) - class: the read key of a derived entry (question:, acceptance:, pr_ready:, milestone_done:) is dropped 30 days after it was read even while the entry still waits, and nothing renews its time; the next write of inbox.json (any fetch) drops it. Example: a question looked at on day 0 and still open on day 31 counts at Notifications again and shows 'new' although nothing came in; one look heals it for 30 more days. Acked derived keys are kept past pruneAfter for exactly this reason (derive.go:198). Not marked a blocker: rare, and a look heals it. ran: scratch test in core/inbox, read time set back 30 days and 1 hour: Read is empty after the write; that the entry then counts as unread is read in commsCounters
- **2026-12-26 17:27 · Berk** — bughunt: change: internal/tui/inbox.go:204 (keyComms calls readShown on every key) - class: when marking read fails, the entries stay unread, so every key in Comms tries the write again, on the UI thread; before e86d0c345 it was tried on i, on N and on a reload only. Two effects: with inbox.lock held or left behind by a killed process, each key freezes the board for the 5 s lock timeout until the lock is 30 s old (stale), arrows and typing in a conversation included; with a state directory that cannot be written, each key adds one more identical warning to the count in the footer. Example: leftover inbox.lock, then i, down, up: 5.0 s each. Not a blocker: needs a failing write, no data lost. ran: scratch tests in internal/tui (fresh lock file: 5.02 s, 5.01 s, 5.02 s, and 2, 3, 4 warnings; directory 0555: 2 to 6 warnings over five keys)
- **2026-12-26 17:27 · Berk** — hunt report: 2 findings, both change, no blocker, as notes on 571PM3 | follow-up hunt: read as the diff 763462d25..e86d0c345 with the functions around it (core/inbox/inbox.go, internal/tui/inbox.go and their tests); README, release note, model.go, view.go unchanged since; nothing new to read whole | not blind: the whole ticket was printed with jaira show in the same step that loaded the skill, so goal, dod, outcome and earlier notes, the 30-day decision included, were seen. Not a finding, but to know: Read changed from bool to time, so an inbox.json written by a build of 763462d25 no longer parses and is set aside as inbox.json.corrupt with its entries and acks (ran); no release wrote that format and no inbox.json under ~/.jaira/repo here has it. Ran: go test ./core/inbox and the Comms, chat and notification tests of internal/tui, green; the full internal/tui suite was not run, nor Windows or a real terminal
- **2026-12-26 17:27 · Berk** — bughunt: done at e86d0c345 - 2 findings (2 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/inbox.go core/inbox/inbox_test.go core/release/notes/571PM3.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-26 17:28 · Berk** — testing: note: edge: both findings of round 2 stay as they are, neither is a blocker. A question still open 30 days after it was looked at counts once more: the price of the bound, and it acts as a reminder. A held or unwritable inbox file is tried again on each key in Comms: needs a stale lock (cleared after 30 s) or a read-only state directory.
- **2026-12-26 17:28 · Berk** — worked: testing on opus-5-6 low (by jaira move)
- **2026-12-26 17:34 · Berk** — review: done at e86d0c345
- **2026-12-26 17:34 · Berk** — review: fix-now: internal/tui/inbox.go markRead - a failed MarkRead is tried again on every key in Comms, on the UI thread: 5 s freeze per key with a leftover inbox.lock, one more identical warning each. Do not try again until the next loadInbox (one flag, reset there); test
- **2026-12-26 17:34 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 17:38 · Berk** — fix-now closed: after a failed MarkRead nothing is written again until the next loadInbox (Model.inboxStuck); TestAFailedReadMarkIsNotRetriedOnEveryKey. stop-after-fix set by the worker: under 50 lines, no lock and no parser touched.
- **2026-12-26 17:38 · Berk** — for the review-check: the person must try this on a throwaway board, never on this repository's own (public remote, real messages, and an older installed jaira that fetches there drops the read marks). Script that builds one with 2 assignments, a milestone, 2 messages from grace and 1 from bob, and prints the line that starts it: bash /tmp/claude-1000/s/072678183298/scratchpad/demo-571.sh /tmp/claude-1000/s/072678183298/scratchpad/jaira-571 (binary: go build -o /tmp/claude-1000/s/072678183298/scratchpad/jaira-571 ./cmd/jaira). Start that line, enter on the launcher; expect Notifications 3, Chat 3; i -> 0 and 3; C, down to grace, enter -> Chat 1; quit and start again -> 0 and 1.
- **2026-12-26 17:38 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
